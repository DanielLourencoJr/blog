package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type config struct {
	testAcc bool
	envFile string
	pubHost string
	send    bool
	dryRun  bool
	publish bool
	yes     bool
	post    string
	linkURL string
}

func parseFlags() config {
	var cfg config
	flag.BoolVar(&cfg.testAcc, "test", false, "Target TEST Substack account instead of MAIN")
	flag.StringVar(&cfg.envFile, "env", "", "Path to Substack .env credentials file (default: ~/Projects/.substack.main.env)")
	flag.StringVar(&cfg.pubHost, "pub", "", "Substack publication host (default: danielloureno1.substack.com for MAIN)")
	flag.BoolVar(&cfg.send, "send", false, "Send email to subscribers when publishing (default: false / --no-send)")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "Preview actions without modifying Substack or local files")
	flag.BoolVar(&cfg.publish, "publish", false, "Publish immediately instead of creating a draft only")
	flag.BoolVar(&cfg.yes, "yes", false, "Skip confirmation prompts when updating")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: publish-substack [flags] <path/to/post.md> [substack-url]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 || flag.NArg() > 2 {
		flag.Usage()
		os.Exit(1)
	}
	cfg.post = flag.Arg(0)
	if flag.NArg() == 2 {
		cfg.linkURL = flag.Arg(1)
	}

	if !cfg.testAcc {
		if cfg.envFile == "" {
			if env := os.Getenv("SUBSTACK_MAIN_ENV"); env != "" {
				cfg.envFile = env
			} else {
				home, err := os.UserHomeDir()
				if err != nil {
					fmt.Fprintf(os.Stderr, "error resolving home directory: %v\n", err)
					os.Exit(1)
				}
				cfg.envFile = filepath.Join(home, "Projects", ".substack.main.env")
			}
		}
		if cfg.pubHost == "" {
			cfg.pubHost = "danielloureno1.substack.com"
		}
	}
	return cfg
}

func splitFrontmatter(content string) (string, string, error) {
	if !strings.HasPrefix(content, "---\n") && !strings.HasPrefix(content, "---\r\n") {
		return "", "", fmt.Errorf("missing YAML frontmatter (---)")
	}
	rest := strings.TrimPrefix(content, "---\n")
	rest = strings.TrimPrefix(rest, "---\r\n")
	idx := strings.Index(rest, "\n---\n")
	if idx == -1 {
		idx = strings.Index(rest, "\r\n---\r\n")
		if idx == -1 {
			return "", "", fmt.Errorf("unclosed YAML frontmatter")
		}
		return rest[:idx], rest[idx+7:], nil
	}
	return rest[:idx], rest[idx+5:], nil
}

func getSubstackURL(fm map[string]any) string {
	syn, ok := fm["syndications"].(map[string]any)
	if !ok {
		return ""
	}
	u, _ := syn["substack"].(string)
	return strings.TrimSpace(u)
}

func setSubstackURL(postPath, fmRaw, body, substackURL string) error {
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(fmRaw), &fm); err != nil {
		return err
	}
	syn, ok := fm["syndications"].(map[string]any)
	if !ok || syn == nil {
		syn = map[string]any{}
	}
	syn["substack"] = substackURL
	fm["syndications"] = syn

	updatedFM, err := yaml.Marshal(fm)
	if err != nil {
		return err
	}
	out := fmt.Sprintf("---\n%s---\n%s", string(updatedFM), body)
	return os.WriteFile(postPath, []byte(out), 0644)
}

func runSubstack(dir string, args ...string) (string, error) {
	cmd := exec.Command("substack", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return stdout.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func appendAuthFlags(args []string, cfg config) []string {
	if cfg.envFile != "" {
		args = append(args, "--env", cfg.envFile)
	}
	if cfg.pubHost != "" {
		args = append(args, "--pub", cfg.pubHost)
	}
	return args
}

func publishNew(cfg config, fmRaw, body string) error {
	args := appendAuthFlags([]string{"drafts", "create", cfg.post, "--json"}, cfg)
	if cfg.dryRun {
		args = append(args, "--dry-run")
	}

	out, err := runSubstack("", args...)
	if err != nil {
		return fmt.Errorf("drafts create failed: %w", err)
	}
	if cfg.dryRun {
		fmt.Println(out)
		return nil
	}

	var createResp struct {
		ID  json.Number `json:"id"`
		URL string      `json:"url"`
	}
	if err := json.Unmarshal([]byte(out), &createResp); err != nil {
		return fmt.Errorf("failed to parse drafts create output: %w\nraw: %s", err, out)
	}

	var finalURL string
	if !cfg.publish {
		finalURL = createResp.URL
		if finalURL == "" {
			return fmt.Errorf("created draft %s, but no URL was returned", createResp.ID.String())
		}
	} else {
		pubArgs := []string{"drafts", "publish", createResp.ID.String(), "--yes", "--json"}
		if cfg.send {
			pubArgs = append(pubArgs, "--send")
		} else {
			pubArgs = append(pubArgs, "--no-send")
		}
		pubArgs = appendAuthFlags(pubArgs, cfg)

		pubOut, err := runSubstack("", pubArgs...)
		if err != nil {
			return fmt.Errorf("drafts publish failed: %w", err)
		}

		var pubResp struct {
			URL string `json:"url"`
		}
		_ = json.Unmarshal([]byte(pubOut), &pubResp)
		finalURL = pubResp.URL
		if finalURL == "" {
			finalURL = createResp.URL
		}
		if finalURL == "" {
			return fmt.Errorf("published draft %s, but no URL was returned", createResp.ID.String())
		}
	}

	if err := setSubstackURL(cfg.post, fmRaw, body, finalURL); err != nil {
		return fmt.Errorf("created/published to %s, but failed to update frontmatter: %w", finalURL, err)
	}

	if !cfg.publish {
		fmt.Printf("Created Substack draft: %s\nUpdated frontmatter in %s\n", finalURL, cfg.post)
	} else {
		fmt.Printf("Published to Substack: %s\nUpdated frontmatter in %s\n", finalURL, cfg.post)
	}
	return nil
}

func parseSubstackURL(raw string) (handle, slug string, err error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", err
	}
	hostParts := strings.Split(u.Hostname(), ".")
	if len(hostParts) < 3 || hostParts[1] != "substack" {
		return "", "", fmt.Errorf("unexpected Substack URL host: %s", u.Hostname())
	}
	handle = hostParts[0]
	pathParts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(pathParts) < 2 || pathParts[0] != "p" {
		return "", "", fmt.Errorf("unexpected Substack URL path: %s", u.Path)
	}
	slug = pathParts[1]
	return handle, slug, nil
}

func stripExportHeader(remoteBody string) string {
	lines := strings.Split(strings.TrimLeft(remoteBody, "\r\n"), "\n")
	i := 0
	// Skip leading # Title, > Subtitle, **Published:** ..., ![Cover]...
	for i < len(lines) {
		l := strings.TrimSpace(lines[i])
		if l == "" || strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "> ") ||
			strings.HasPrefix(l, "**Published:**") || strings.HasPrefix(l, "![Cover]") {
			i++
			continue
		}
		break
	}
	return strings.TrimSpace(strings.Join(lines[i:], "\n")) + "\n"
}

func syncExisting(cfg config, existingURL, localBody string) error {
	handle, slug, err := parseSubstackURL(existingURL)
	if err != nil {
		return fmt.Errorf("invalid syndications.substack URL %q: %w", existingURL, err)
	}

	tmpDir, err := os.MkdirTemp("", "substack-lookup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	lookupArgs := []string{"lookup", handle, slug}
	if cfg.envFile != "" {
		lookupArgs = append(lookupArgs, "--env", cfg.envFile)
	}
	if _, err := runSubstack(tmpDir, lookupArgs...); err != nil {
		return fmt.Errorf("substack lookup failed: %w", err)
	}

	var remoteFile string
	_ = filepath.WalkDir(tmpDir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			remoteFile = path
			return filepath.SkipAll
		}
		return nil
	})
	if remoteFile == "" {
		return fmt.Errorf("could not find exported markdown for %s/%s", handle, slug)
	}

	remoteBytes, err := os.ReadFile(remoteFile)
	if err != nil {
		return err
	}
	_, remoteBodyRaw, err := splitFrontmatter(string(remoteBytes))
	if err != nil {
		remoteBodyRaw = string(remoteBytes)
	}

	remoteNorm := stripExportHeader(remoteBodyRaw)
	localNorm := strings.TrimSpace(localBody) + "\n"

	if remoteNorm == localNorm {
		fmt.Printf("Already up to date with %s\n", existingURL)
		return nil
	}

	remoteNormPath := filepath.Join(tmpDir, "remote.md")
	localNormPath := filepath.Join(tmpDir, "local.md")
	_ = os.WriteFile(remoteNormPath, []byte(remoteNorm), 0644)
	_ = os.WriteFile(localNormPath, []byte(localNorm), 0644)

	diffCmd := exec.Command("diff", "-u", "--label", "remote", "--label", "local", remoteNormPath, localNormPath)
	diffOut, _ := diffCmd.CombinedOutput()
	fmt.Println(string(diffOut))

	if cfg.dryRun {
		fmt.Println("Dry run: skipping update.")
		return nil
	}

	if !cfg.yes {
		fmt.Printf("Update %s on Substack? [y/N]: ", existingURL)
		reader := bufio.NewReader(os.Stdin)
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(strings.ToLower(ans))
		if ans != "y" && ans != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	editArgs := []string{"edit", handle, slug, "--body-file", cfg.post}
	if cfg.send {
		editArgs = append(editArgs, "--send")
	}
	if cfg.envFile != "" {
		editArgs = append(editArgs, "--env", cfg.envFile)
	}

	out, err := runSubstack("", editArgs...)
	if err != nil {
		return fmt.Errorf("substack edit failed: %w", err)
	}
	fmt.Println(strings.TrimSpace(out))
	return nil
}

func main() {
	cfg := parseFlags()

	raw, err := os.ReadFile(cfg.post)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", cfg.post, err)
		os.Exit(1)
	}

	fmRaw, body, err := splitFrontmatter(string(raw))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing frontmatter in %s: %v\n", cfg.post, err)
		os.Exit(1)
	}

	var fm map[string]any
	if err := yaml.Unmarshal([]byte(fmRaw), &fm); err != nil {
		fmt.Fprintf(os.Stderr, "error unmarshaling YAML in %s: %v\n", cfg.post, err)
		os.Exit(1)
	}

	draft, ok := fm["draft"].(bool)
	if !ok || draft {
		fmt.Fprintf(os.Stderr, "refusing to publish: %s does not have draft: false\n", cfg.post)
		os.Exit(1)
	}

	if cfg.linkURL != "" {
		if err := setSubstackURL(cfg.post, fmRaw, body, cfg.linkURL); err != nil {
			fmt.Fprintf(os.Stderr, "error updating syndications.substack: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Updated syndications.substack in %s -> %s\n", cfg.post, cfg.linkURL)
		return
	}

	if existingURL := getSubstackURL(fm); existingURL != "" {
		if err := syncExisting(cfg, existingURL, body); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := publishNew(cfg, fmRaw, body); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}
}
