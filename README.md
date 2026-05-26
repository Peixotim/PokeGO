<div align="center">

```
██████╗  ██████╗ ██╗  ██╗███████╗██████╗ ███████╗██╗  ██╗
██╔══██╗██╔═══██╗██║ ██╔╝██╔════╝██╔══██╗██╔════╝╚██╗██╔╝
██████╔╝██║   ██║█████╔╝ █████╗  ██║  ██║█████╗   ╚███╔╝
██╔═══╝ ██║   ██║██╔═██╗ ██╔══╝  ██║  ██║██╔══╝   ██╔██╗
██║     ╚██████╔╝██║  ██╗███████╗██████╔╝███████╗██╔╝ ██╗
╚═╝      ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═════╝ ╚══════╝╚═╝  ╚═╝
```

**Uma Pokédex que vive no seu terminal.**

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![PokeAPI](https://img.shields.io/badge/PokeAPI-integrado-EF5350?style=flat-square)](https://pokeapi.co)
[![License](https://img.shields.io/badge/licença-MIT-8B5CF6?style=flat-square)](LICENSE)
[![Author](https://img.shields.io/badge/por-Peixotim-F59E0B?style=flat-square&logo=github)](https://github.com/Peixotim)
[![Just for fun](https://img.shields.io/badge/feito_por-diversão_%26_aprendizado-FF69B4?style=flat-square)](https://github.com/Peixotim)

</div>

---

## O Prof. Carvalho tem algo a dizer...

```
 ________________________
| Olá! Bem-vindo ao      |
| mundo dos POKÉMON —    |
| e do Go!               |
|                        |
| Este projeto foi feito |
| por diversão e pra     |
| aprender. Sem drops    |
| lendários aqui —       |
| só código limpo        |
| e boas vibrações.      |
|________________________|
         \
          \   (\__/)
           \  (•ω•)
              / >🖥️
```

> **Aviso honesto:** Este é um **projeto de estudos e hobby**, feito para explorar Go enquanto me divertia com um tema que adoro. Sem ambições de produção — só um Treinador Pokémon aprendendo Go no tempo livre. Pensa nisso como uma missão secundária.

---

## O que é isso?

Uma **Pokédex interativa de terminal** escrita em Go — sem browser, sem Electron, sem JavaScript. Magia pura de terminal.

Abra e você tem sprites de Pokémon renderizados em **cor total** usando meios blocos Unicode, paletas ANSI específicas por tipo, e um layout de card que trata cada Pokémon como se ele merecesse estar ali.

```
  ."`".
.'     '.      __
/  _   _ \    (  )   Gotta catch 'em all...
| (o) (o) |   (  )   uma goroutine de cada vez.
\   ___   /  (__)
 '.     .'
   '"""'
  ⚡ Pikachu usou GOROUTINE! É super eficaz! ⚡
```

---

## Funcionalidades

```
╔══════════════════════════════════════════════╗
║              D  E  X     C  L  I             ║
╚══════════════════════════════════════════════╝
```

| Funcionalidade              | Detalhe                                                                                             |
| --------------------------- | --------------------------------------------------------------------------------------------------- |
| **Renderização de sprites** | Baixa e renderiza sprites de Pokémon como arte Unicode usando caracteres `▀` com cor RGB de 24 bits |
| **Cores por tipo**          | Cada tipo — Fogo, Água, Fantasma, Dragão — renderiza na sua própria paleta RGB precisa              |
| **Integração PokeAPI**      | Deixe a URL da imagem em branco e o app busca o sprite automaticamente pelo nome                    |
| **CRUD completo**           | Listar, buscar por ID, buscar por nome, adicionar e remover Pokémon — tudo pelo terminal            |
| **Carregamento paralelo**   | Sprites são buscados em goroutines paralelas, a lista renderiza sem travar                          |
| **Arquitetura limpa**       | Interface Repository desacopla a camada de armazenamento dos handlers e da UI                       |

---

## Como começar

**Requisitos:** Go 1.22+

```bash
git clone https://github.com/Peixotim/PokeDex.git
cd PokeDex
go run .
```

Sem arquivos de config. Sem variáveis de ambiente. Sem assistente de instalação. Aperta Enter e você já é um Treinador.

```
  __       _
 / _|_ __ (_)_ __   ___
| |_| '__|| | '_ \ / _ \
|  _| |   | | | | |  __/
|_| |_|   |_|_| |_|\___|

  > go run .

  Carregando Pokédex...  [ ████████████ ] 100%
  20 Pokémon registrados. Pronto, Treinador!
```

---

## Como funciona

### Pipeline de sprites

```
  ~( °▽°)~   ← eu tentando entender escape codes de cor às 2 da manhã
```

O renderizador de sprites no terminal é o coração do projeto. Quando você pede um Pokémon:

1. A URL da imagem é buscada via HTTP com timeout de 8 segundos
2. O PNG é decodificado em memória
3. Os pixels são reamostrados com nearest-neighbor para caber em 24 colunas
4. Os valores alpha são compostos contra um fundo escuro (`rgb(20, 20, 20)`)
5. Cada par de pixels verticais é colapsado em um único `▀` — pixel de cima vira foreground, o de baixo vira background
6. Cada caractere é embrulhado em escape codes `\033[38;2;R;G;Bm` / `\033[48;2;R;G;Bm` para saída true-color

O resultado é um sprite que parece pixel-perfeito em qualquer terminal true-color.

### Busca automática de imagem

```
   ( •_•)
   ( >🌐  "Só aperta Enter, eu cuido do resto."
    /  \
```

Quando você cria um Pokémon sem informar a URL da imagem, o app bate na [PokeAPI](https://pokeapi.co/api/v2/pokemon/{nome}) e extrai o `sprites.front_default` automaticamente. Só pressionar Enter.

---

## Arquitetura

```
.
├── main.go                  # Ponto de entrada, dados iniciais, loop principal
├── PokeDex/
│   └── pokedex.go           # Domínio: struct Pokemon, interface Repository, impl Pokedex
└── internal/
    ├── handler/
    │   └── handler.go       # Handlers de ação (List, Find, Create, Remove)
    └── ui/
        ├── colors.go        # Constantes ANSI, mapeamento tipo→cor
        ├── image.go         # Pipeline de download e renderização de sprites
        └── view.go          # Layout, cards, prompts, banner
```

A interface `Repository` mantém a camada de domínio honesta. Os handlers nunca tocam o armazenamento diretamente — eles passam pela interface. Troca o `Pokedex` em memória por um store em arquivo ou banco de dados sem mexer em um único handler.

```
  _______________
 |               |
 | REPOSITORY    |   ←  handlers falam com isso
 | INTERFACE     |       não com a impl diretamente
 |_______________|
        |
   _____|_____
  |           |
  | Pokedex{} |   ←  o store em memória de verdade
  |___________|

  (É como uma Pokébola — o que tá dentro pode mudar,
   mas o botão sempre funciona do mesmo jeito.)
```

---

## O sistema de cores por tipo

Cada tipo de Pokémon mapeia para um valor RGB ajustado na mão. Porque `rgb(255, 100, 30)` bate diferente do que só "laranja":

| Tipo        | Cor                  | Vibe                               |
| ----------- | -------------------- | ---------------------------------- |
| 🔥 Fogo     | `rgb(255, 100, 30)`  | Energia Charmander                 |
| 💧 Água     | `rgb(50, 150, 255)`  | Esquadrão Squirtle                 |
| ⚡ Elétrico | `rgb(255, 220, 0)`   | Pika pika                          |
| 🌿 Planta   | `rgb(100, 210, 60)`  | Bulbasaur melhor inicial (discuta) |
| 🔮 Psíquico | `rgb(255, 50, 150)`  | Olhar do Mewtwo                    |
| 👻 Fantasma | `rgb(130, 80, 220)`  | Vibe Gengar                        |
| 🐉 Dragão   | `rgb(60, 80, 220)`   | Modo Dragonite                     |
| 🧚 Fada     | `rgb(255, 150, 200)` | Rosa Jigglypuff                    |
| …           | 18 tipos no total    | gotta color 'em all                |

---

## Feito com

```
   /\_____/\
  /  o   o  \
 ( ==  ^  == )     "Você usou só a biblioteca padrão?!"
  )         (
 (           ))    Sim. Sem pacotes externos. Só Go.
(  (  )   (  ) )
 \_(__)___(__)_/
```

- **[Go 1.22](https://go.dev)** — a única dependência é a biblioteca padrão
- **[PokeAPI](https://pokeapi.co)** — dados de Pokémon gratuitos e abertos
- **Meios blocos Unicode** — `▀` fazendo o trabalho pesado
- **Escape codes ANSI 24-bit** — saída true-color no terminal

---

## Por que isso existe

```
  ____________________________
 |  CARTEIRA DE TREINADOR     |
 |  Nome   : Pedro Peixoto    |
 |  Insígnias: colecionando   |
 |  Objetivo: aprender Go     |
 |  Método  : se divertindo   |
 |____________________________|
```

Eu construí isso porque **aprender algo novo é muito mais divertido quando o projeto em si é divertido**. O modelo de concorrência do Go, o design baseado em interfaces e o poder da biblioteca padrão fazem dele uma linguagem incrível para explorar — e que melhor sandbox do que renderizar sprites de Pokémon num terminal?

Este projeto não tenta ser software de produção. É uma carta de amor para:

- Pokémon (Gen I pra sempre 🙏)
- TUIs de terminal que parecem vivas
- Aprender fazendo, não lendo documentação pra sempre

Se você também está aprendendo Go e quer inspiração para um projeto paralelo: **escolha algo ridículo e se comprometa de verdade**. Você vai aprender mais do que em qualquer tutorial.

---

## Sobre

Feito por **Pedro Peixoto** — [@Peixotim](https://github.com/Peixotim)

---

<div align="center">

```
   (\_/)
  ( •,•)
  (")_(")  ← Mew aprova este README
```

_"Não é sobre o destino. É sobre os Pokémon que você capturou no caminho."_

</div>
