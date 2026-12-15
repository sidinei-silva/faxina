# Faxina

App desktop que mostra o que ocupa o disco, separa o que pode sair do que deve ficar e limpa só o que você confirmar. Funciona em distros da família **Arch** (Garuda, Manjaro, EndeavourOS) e **Debian/Ubuntu** (Ubuntu 22.04+, Mint, Pop!_OS), com atenção especial a btrfs, Docker e kind.

A tela inicial mostra a distro detectada (pelo `/etc/os-release`), o sistema de arquivos e quais ferramentas foram encontradas, com o comando para instalar as que faltam. Em outras distros, a home, o Docker e os logs funcionam, mas os pacotes do sistema ficam de fora.

## Status dos itens

| Status | Significado | Limpeza |
|---|---|---|
| Removível | Regra explícita diz que pode sair | Já vem marcado |
| Candidato | Provavelmente dispensável | Só se você marcar |
| Em uso | Usado por container, pod ou processo | Recusada |
| Protegido | Dados pessoais, gc-stack ou item sem regra | Recusada |

## Requisitos

O binário usa o WebKitGTK **do sistema** (ligação dinâmica), então essas bibliotecas não vão embarcadas: instale pelo gerenciador de pacotes. Gere o binário na mesma distro onde ele vai rodar, pois um binário feito no Arch costuma exigir uma glibc mais nova que a do Ubuntu.

### Para compilar

Go, Node e o CLI do Wails v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`), mais:

| | Arch / Garuda | Ubuntu 22.04+ / Debian 12+ |
|---|---|---|
| Compilador e GTK/WebKit | `sudo pacman -S base-devel gtk3 webkit2gtk-4.1` | `sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev` |

### Para rodar

| Função | Arch / Garuda | Ubuntu / Debian |
|---|---|---|
| Janela (obrigatório) | `gtk3 webkit2gtk-4.1` | `libgtk-3-0 libwebkit2gtk-4.1-0` (já vêm no Ubuntu desktop) |
| Pedir senha para limpar pacotes | `polkit` (`pkexec`) | `pkexec` (no 22.04: `policykit-1`) |
| Cache de pacotes | `pacman-contrib` (`paccache`) | `apt-get`, já incluído |
| Docker, kind (opcional) | Docker no grupo `docker`, `kind`, `kubectl` | idem |
| Snapshots (opcional) | `snapper` | — |
| Revisões de snaps (opcional) | — | `snapd` |

Ferramenta ausente não quebra nada: os itens que dependem dela simplesmente não aparecem.

## O que é analisado em cada sistema

| Item | Arch | Ubuntu | Limpeza |
|---|---|---|---|
| Pasta pessoal, caches, `node_modules`, Lixeira, Steam | ✓ | ✓ | Pelo app |
| Docker (imagens, volumes, build cache) e kind | ✓ | ✓ | Pelo app |
| Journal do systemd | ✓ | ✓ | Manual (comando sugerido) |
| Cache de pacotes | `paccache` | `/var/cache/apt/archives` | Pelo app, com senha |
| Pacotes sem uso | órfãos do pacman | `apt autoremove` simulado | Manual |
| Snapshots do snapper | ✓ | se instalado | Manual |
| Revisões antigas de snaps | — | ✓ | Manual |

A Steam é procurada na instalação nativa, em `~/.steam/debian-installation`, no snap e no flatpak.

## Uso

```sh
make build             # gera build/bin/faxina
./build/bin/faxina     # abre a tela inicial; a varredura começa no botão
make check             # vet, testes e svelte-check
make scan              # varredura em JSON, sem UI
make dry-run           # prévia do Clean padrão, sem alterar nada
```

## O que a varredura altera

Nada nos seus dados. Para saber o conteúdo dos volumes Docker sem container, ela cria um container temporário de `alpine:3.22`, com os volumes em modo somente leitura e sem rede, e o remove em seguida sem `-v`. Se a imagem não existir, ela é baixada e removida no fim. Se a inspeção falhar, os volumes ficam como Candidatos.

## Regras de volumes

| Volume sem container | Status |
|---|---|
| Anônimo, mais de 7 dias, só com dados de registry | Removível |
| Anônimo, mais de 7 dias, vazio | Removível |
| Anônimo com MySQL, Postgres, Redis ou conteúdo desconhecido | Candidato |
| Anônimo com menos de 7 dias | Candidato |
| Nomeado | Candidato |

## Regras de imagens

| Imagem sem container ou pod | Status |
|---|---|
| Sem tag | Removível |
| Tag mais antiga de um nome repetido, mesmo recente | Removível |
| Tag mais recente de cada nome | Candidato |
| Tags de versão em imagens externas, como `mysql:5.7` e `mysql:8.0` | Candidato |
| `registry` e `kindest/node` com tag | Protegido |

## Segurança da limpeza

- A UI envia só IDs. Status, ação e alvo vêm da última varredura no backend.
- Cada prévia vale uma única vez, e cada item é revalidado logo antes de executar.
- Volumes e imagens são removidos um a um, sem `-f` e sem prune global. A exceção é `docker builder prune`, sempre `-a -f`, com filtro de idade quando o item é o cache antigo.
- Caminhos seguem uma allowlist por tipo de item, sem seguir symlinks.
- `pkexec` só roda comandos fixos: o script de `paccache` no Arch e `/usr/bin/apt-get clean` no Ubuntu. Nenhum dado da varredura entra nesses comandos.
- Toda execução real fica em `~/.local/state/faxina/clean.jsonl`.

**Apagar não tem como desfazer.** Confira a prévia antes de confirmar.

## Por que o valor real difere da estimativa

Camadas de imagens Docker são compartilhadas e hardlinks apontam para os mesmos dados. No btrfs, `compress=zstd` faz o tamanho medido ser maior que o ocupado de fato, e snapshots podem manter dados apagados. Por isso a tela final mostra a diferença real no espaço livre, com a opção de medir de novo.

## Limitações conhecidas

- Mede só a biblioteca padrão de cada instalação da Steam e ignora subvolumes aninhados na home.
- No Ubuntu, `apt autoremove` e revisões de snaps são apenas indicados: a remoção é manual.
- Snapshots do snapper são apenas indicados: listar e medir exige root.
- Um volume nomeado nunca é Removível, mesmo vazio.
- A detecção de arquivos abertos enxerga apenas os processos do seu usuário.

## Origem do maior resíduo nesta máquina

O `gc cluster up` cria o `registry:3` sem volume nomeado. A imagem declara `VOLUME`, então cada container recriado gera um volume anônimo novo, e os antigos ficam para trás ao remover o container sem `-v`. Na primeira inspeção eram 31 volumes e 140 GB. Usar um volume nomeado em `cli/internal/actions/cluster.go` do gc-stack evitaria o acúmulo.
