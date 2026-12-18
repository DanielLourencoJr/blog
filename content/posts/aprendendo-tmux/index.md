---
date: "2026-12-03T08:30:48-03:00"
draft: false
syndications:
    substack: https://danielloureno1.substack.com/p/aprendendo-tmux
tags:
    - tmux
    - hyprland
    - omarchy
    - tecnologia
    - bash
title: Aprendendo tmux
---
---

## Introdução

Pra quem não sabe eu uso Omarchy como meu sistema operacional principal desde que o instalei no dia 6 de novembro (três semanas atrás). Usar um sistema totalmente novo vem com uma curva de aprendizado que pode desencorajar muitas pessoas. Não eu. Pelo contrário, testar um novo SO me encheu de motivação para estudar muitas coisas novas como Golang (ainda vou escrever um post sobre), Vim, TUIs, CLIs, QML e muitas outras coisas. Uma delas era o multiplexer *tmux*.

A primeira vez que ouvi falar de tmux foi em [um vídeo do Akita](https://youtu.be/epiyExCyb2s) onde ele ensina a configurar um Ubuntu do zero para desenvolvimento e programação. Inclusive, foi esse vídeo que me motivou a sair do Windows em primeiro lugar. Já falei isso antes no [primeiro post sobre Omarchy](https://daniellourencojr.github.io/blog/posts/experimentando-omarchy/), mas minha trajetória com SO foi: Windows 10 -> Ubuntu -> Arch Linux -> Omarchy.

Com o Omarchy conheci o conceito de hyprland, um tiling window manager. Isso é importante porque afetou diretamente a minha adoção do tmux. Nesse ponto minha visão sobre um multiplexer era de programa que te permitia fazer splits de uma janela para visualizar e usar mais de um terminal ao mesmo tempo. *Hyprland já me dava isso, então qual seria o benefício?*

Acontece que tmux e multiplexers em geral são bem mais que splits. Ele me permite ter sessões persistentes de terminal que continuam disponíveis mesmo depois do terminal em si fechar. Isso é bem útil para conexões remotas via SSH, quando você não tem uma interface gráfica rica ou uma conexão estável (no exato momento em que escrevo isso, estou sem internet). É útil quando você quer rodar um servidor local sem um terminal minimizado.

Outra vantagem do tmux aparece quando você usa terminais pesados em consumo de memória. Em vez de ter várias instâncias de terminal abertas com cada uma das suas operações, você pode ter várias sessões do tmux e acessar todas elas pela mesma instância de terminal. Isso também representa uma mudança de fluxo de trabalho, claro.

Já falei sobre o window manager, mas o principal motivo de ter adiado tanto para aprender a usar a ferramenta tmux foi o mundo inteiro de teclas de atalho que ele usa para gerenciar sessões, janelas, panes e layouts. Esse é um padrão que se repete bastante em ferramentas que podem ser usadas apenas pelo terminal e sem mouse: muitas teclas de atalho. Diferente de programas com interface gráfica, atalhos não são atalhos em interfaces de terminal, são a forma primária de usar a ferramenta.

Não adianta querer enfrentar a curva de aprendizado, dominar a ferramenta por completo antes de integrar ela ao seu uso diário. Usar ela na prática é a forma mais rápida, e eu diria que é a única, de dominá-la. Aprender algo para depois procurar onde aplicar é diferente de ter um problema e caçar a solução. Essa segunda forma internaliza pois te dá o uso contextualizado com o problema que ele resolve e o valor dele para você. Isso não é nada demais, só o que a neurologia diz ser o principal fator para retenção de informação: envolvimento emocional.

---

## Comandos básicos de sessão

Vou passar aqui os comandos que mais venho usando nos primeiros dias.

```bash
tmux new -s session-name
```

É melhor criar a sessão a partir do diretório raiz do projeto em que vai trabalhar. Gosto de usar `cd && tmux new -s monitoring`, por exemplo, para criar uma sessão a partir da minha *home* onde eu abro várias instâncias do `btop` com filtros para monitorar certos processos. Ao criar uma sessão, você deve entrar no tmux. Uma vez dentro, você pode usar as teclas de atalho propriamente ditas.

A primeira que você tem que aprender é `Ctrl + b d` para desanexar o terminal atual daquela sessão do tmux. Você aperta o prefixo `Ctrl + b`, que muda o modo de forma parecida com mudar do modo *insert* para o modo *normal* do Vim, e então aperta d sozinho. `Ctrl + b` é o principal atalho do tmux, chamado de *PREFIX*. É comum de qualquer programa de terminal usar PREFIX ou leader para designar o seu principal atalho, aliás.

Você já criou uma *sessão*, já fez *detach*, agora vamos fazer *attach*, isto é, anexar o terminal atual a ela.

```bash
tmux attach-session -t session-name
tmux attach         -t session-name
tmux a              -t session-name
```

Todos eles fazem a mesma coisa. Usar o comando completo no começo ajuda a relembrar o que você está fazendo. Começar com `tmux a -t 0` pode te fazer dissociar do que você está fazendo. "O que era pra ser esse comando mesmo? Uma magia?"

O próximo comando que devia aprender é `PREFIX ?` para listar as demais teclas de atalho. Não vou exemplificar uma por uma aqui.

![Tmux Keybindings](image1.webp)

Com várias sessões, você precisa de uma forma rápida de trocar entre elas caso você não queira abrir um terminal para cada sessão. Você faz isso dentro de um terminal com tmux usando os atalhos `PREFIX (` e `PREFIX )`.

> No Omarchy você também pode usar `Alt + up` e `Alt + down`.

PS: Depois de escrever boa parte do texto descobri que o Omarchy adiciona seus próprios atalhos. Eles são mais práticos que os originais, mas ainda vou ensinar como customizar até o fim do texto.

---

## Dividindo a tela em panes

Usar uma sessão sem split e sem janelas não é muito interessante. Vamos começar a dividir a tela em vários panes. Você pode criar panes com atalhos a seguir. Na dúvida, você sempre pode consultar com `PREFIX ?`.

Dentro do tmux, pressione `PREFIX %` para dividir o *pane* atual ao meio, criando um novo *pane* à direita da tela. Para matar o *pane* atual use `PREFIX x`.

> No Omarchy a forma de fazer isso por padrão é: `Alt + Shift + Enter` e `Alt + Esc`

Para dividir a *pane* entre cima e baixo, em vez de esquerda e direita, use `PREFIX "`. Sim, eu estou evitando os termos *split horizontal* e *split vertical* porque isso só me confunde mais.

> Você também pode usar `Alt + Enter` como substituto no Omarchy. Ou `PREFIX v` e `PREFIX h`

---

## Criando e organizando janelas

O limite prático de *panes* que consigo usar com a minha resolução é de 4 ou 5. Se você precisar de mais shells para aquele projeto, use *windows*.

Com `PREFIX c` você cria uma nova *window*. Todas elas são numeradas e você pode navegar entre elas como se fossem abas do navegador com `Alt 1,2,3...`. Tenta também no navegador se nunca soube disso. Tenho quase certeza que funciona em todos. No *tmux* vanilla, você navega entre janelas com `PREFIX 0,1,2...` ou `PREFIX p,n`.

Conforme cria mais *sessions*, você pode se cansar de usar `Alt + Up/Alt + Down` para navegar entre elas. Você pode usar `PREFIX w` para acessar uma árvore com todas as sessões e janelas abertas. Cada uma tem uma numeração que você pode usar para mudar entre elas com um número constante de teclas.

O comando `PREFIX r` renomeia a janela e `PREFIX k` fecha a janela — use `PREFIX ,` e `PREFIX &` no vanilla. Novas janelas e panes começam no diretório em que você criou a sessão, então decida de antemão onde você vai abrir para evitar o incômodo de ficar trocando de diretório para tudo.

> Os mesmos comandos das janelas servem para sessões se você trocar as letras minúsculas por maiúsculas, no Omarchy.

---

## Layouts personalizados

Depois de brincar com esses comandos e de tanto montar os mesmos layouts que uso para minhas tarefas, começou a ficar repetitivo. Ter que montar as sessões uma por uma toda vez que reinicio meu computador limita a complexidade dos layouts que uso. Portanto, decidi fazer scripts *bash* para usar como comandos no meu *PATH*.

```bash
#!/usr/bin/env bash

session="blog"
dir="$HOME/blog"

# Create the session only if it doesn't exist yet
if ! tmux has-session -t "$session" 2>/dev/null; then
    tmux new-session -d -s "$session" -c "$dir"
    tmux send-keys -t "$session" 'hugo server -D' Enter
    tmux split-window -v -t "$session" -c "$dir"
    tmux send-keys -t "$session" 'btop' Enter
    tmux split-window -h -t "$session" -c "$dir"
    tmux send-keys -t "$session" 'nvim hugo.toml' Enter

    #Open a new window at $HOME/blog/content/posts but don't change to it
    tmux new-window -d -t "$session:" -c "$dir/content/posts"
fi

# Enter the session avoiding nested sessions
if [[ -n "$TMUX" ]]; then
    tmux switch-client -t "$session"
else
    tmux attach -t "$session"
fi
```

Aciono esse script com o comando `blog` em qualquer diretório e não importa se a sessão existe ou não, recebo o ambiente pronto para a minha tarefa sem ter que gerenciar múltiplas janelas e divisões.

Não sei se esse tipo de uso é comum, mas foi a opção mais simples que achei para usar *tmux* no dia a dia. Mais importante do que escrever o script uma vez e esquecer ele no diretório em que criei, é entender o layout que ele monta e estendê-lo com o tempo. Cada parte desse texto foi escrito em dias diferentes e conforme eu descobria algo novo que me servia para alguma coisa. Aquilo que não precisei, não aprendi.

Aqui um outro layout que fiz para abrir com `monitoring`:

![Layout made with one command](image2.webp)

Ele tem duas janelas com várias instâncias do `btop` para monitorar vários processos ao mesmo tempo. Imagino que meus layouts vão evoluir bastante com o passar do tempo.

---

## Customizando shortcuts

Agora as customizações que prometi.

Basta abrir `~/.config/tmux/tmux.conf` e voilà — no meu caso havia um arquivo de configuração com 106 linhas alterando o comportamento padrão do meu tmux.

Li tudo, para ter uma ideia da sintaxe, e adicionei as seguintes linhas relacionadas a *panes*, a parte que menos gostei das configurações que o Omarchy traz por padrão.

```bash
bind -N "Split pane vertically"   -n M--      split-window -v -c "#{pane_current_path}"
bind -N "Split pane horizontally" -n M-=      split-window -h -c "#{pane_current_path}"
bind -N "Kill pane"               -n M-BSpace kill-pane

bind -N "Focus pane left"         -n M-h      select-pane  -L
bind -N "Focus pane right"        -n M-l      select-pane  -R
bind -N "Focus pane up"           -n M-k      select-pane  -U
bind -N "Focus pane down"         -n M-j      select-pane  -D

bind -N "Toggle resize mode on"  -n        M-r switch-client -T resize
bind -N "Toggle resize mode off" -T resize M-r switch-client -T root
bind -T resize h resize-pane -L 5 \; switch-client -T resize
bind -T resize l resize-pane -R 5 \; switch-client -T resize
bind -T resize k resize-pane -U 5 \; switch-client -T resize
bind -T resize j resize-pane -D 5 \; switch-client -T resize
```

Destrinchando alguns detalhes:

- Use `-N` para adicionar a descrição.
- Use `-n` para dispensar a necessidade de usar o *PREFIX*.

`bind` não quer dizer nada além de associar uma tecla com um comando *tmux* que você poderia usar na linha de comando. A lista de comandos é interminável e você pode conferir a descrição de cada um executando `man tmux`.

![select-pane instructions](image4.webp)

---

## Instalação

Sobre a instalação, pulei totalmente por um motivo simples: eu não instalei meu *tmux*. É uma ferramenta tão útil que já vem instalada por padrão não só no Omarchy, mas em imagens de distribuições voltadas para servidores como [Ubuntu Server](https://ubuntu.com/server/docs/reference/other-tools/terminal-multiplexers/).

![Ubuntu Server Documentation](image3.webp)

No pior dos casos, não é algo tão grave não ter ele instalado. É tão simples quanto digitar o comando `sudo pacman -S tmux`, se você estiver usando uma distribuição baseada em *Arch Linux*, ou [semelhantes para outros gerenciadores de pacotes](https://tmux.app/#install).

---

## Conclusão

Mesmo se você não tem costume de gerenciar máquinas remotamente, ainda acho que *tmux* pode ser útil para usuários avançados de terminal já que ele permite criar layouts complexos programaticamente, criando um tipo totalmente novo de experiência.
