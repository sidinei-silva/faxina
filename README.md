# Faxina

App desktop para Linux que mostra o que ocupa o disco, separa o que pode sair do que deve ficar e limpa só o que você confirmar.

Funciona em distros da família **Arch** (Arch, Garuda, Manjaro, EndeavourOS) e **Debian/Ubuntu** (Ubuntu 22.04+, Debian 12+, Mint, Pop!_OS). A distro é detectada sozinha, e cada uma usa as ferramentas que tem. Feito em Go + [Wails](https://wails.io) + Svelte, com interface em português.

![Tela inicial: sistema detectado e ferramentas encontradas](docs/screenshots/home.png)

## Como funciona

1. **Tela inicial.** Mostra a distro, o sistema de arquivos, o uso do disco e quais ferramentas foram encontradas, com o comando para instalar as que faltam.
2. **Varredura.** Só leitura. Percorre a pasta pessoal, o Docker e os pacotes do sistema, e classifica cada item.
3. **Escolha.** Os itens Removíveis já vêm marcados. O resto só entra se você marcar.
4. **Revisão.** Mostra cada comando que será executado. Antes de executar, o app confere cada item de novo e recusa o que mudou desde a varredura.

![Resultado da varredura agrupado por tipo](docs/screenshots/lista.png)

### Status dos itens

| Status | Significado | Limpeza |
|---|---|---|
| **Removível** | Uma regra explícita diz que pode sair | Já vem marcado |
| **Candidato** | Provavelmente dispensável | Só se você marcar |
| **Em uso** | Usado por container, pod do kind ou processo aberto | Recusada |
| **Protegido** | Dados pessoais, item sem regra ou que exige ação manual | Recusada |

Item sem regra conhecida é sempre Protegido.

### O que é analisado

| Item | Arch | Ubuntu | Limpeza |
|---|---|---|---|
| Caches, Lixeira, `node_modules`, módulos Go, backups, arquivos grandes | ✓ | ✓ | Pelo app |
| Docker: imagens, volumes e build cache, cruzando com os pods do kind | ✓ | ✓ | Pelo app |
| Jogos da Steam (nativa, snap ou flatpak) | ✓ | ✓ | Pela Steam |
| Cache de pacotes | `paccache` | `/var/cache/apt/archives` | Pelo app, pedindo senha |
| Pacotes sem uso | órfãos do pacman | `apt autoremove` simulado | Comando sugerido |
| Logs do journal | ✓ | ✓ | Comando sugerido |
| Snapshots do snapper | ✓ | se instalado | Comando sugerido |
| Revisões antigas de snaps | — | ✓ | Comando sugerido |

Em outras distros, a pasta pessoal, o Docker e os logs continuam funcionando. Só os pacotes do sistema ficam de fora.

### Segurança

![Revisão antes de limpar, com os comandos exatos](docs/screenshots/revisao.png)

- A interface envia só IDs. Status, ação e alvo vêm sempre da última varredura feita pelo backend.
- Cada prévia vale uma única vez, e cada item é revalidado logo antes de executar.
- Volumes e imagens Docker são removidos um a um, sem `-f` e sem `prune` global. A única exceção é `docker builder prune`.
- A remoção de caminhos não segue symlinks.
- `pkexec` só roda comandos fixos: `paccache` no Arch e `apt-get clean` no Ubuntu.
- Para saber o que há em volumes sem container, a varredura cria um container temporário de `alpine`, sem rede e com os volumes só para leitura, e o remove no fim.
- Toda limpeza real fica registrada em `~/.local/state/faxina/clean.jsonl`.

**Apagar não tem como desfazer.** Confira a revisão antes de confirmar.

## Instalação

Baixe o pacote da sua distro na [página de releases](https://github.com/sidinei-silva/faxina/releases/latest).

**Ubuntu 22.04+ / Debian 12+**

```sh
sudo apt install ./faxina_*_amd64.deb
```

**Arch / Garuda**

```sh
sudo pacman -U faxina-*-x86_64.pkg.tar.zst
```

Se preferir compilar pelo PKGBUILD, baixe o `PKGBUILD` do release e rode `makepkg -si` na mesma pasta.

Os pacotes já trazem as dependências obrigatórias e um atalho no menu de aplicativos. As ferramentas opcionais estão listadas abaixo. O arquivo `SHA256SUMS` de cada release confere a integridade dos pacotes.

## Dependências

O app usa o WebKitGTK **do sistema**, por isso essas bibliotecas não vão dentro do binário. **Compile na mesma distro onde o app vai rodar.** Um binário gerado no Arch costuma não abrir no Ubuntu, porque exige uma glibc mais nova.

### Arch / Garuda

```sh
# para compilar (Go 1.26+ e Node 22+)
sudo pacman -S --needed base-devel go nodejs npm gtk3 webkit2gtk-4.1
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1

# para usar tudo
sudo pacman -S --needed polkit pacman-contrib
```

### Ubuntu 22.04+ / Debian 12+

```sh
# para compilar (Go 1.26+ e Node 22+; se os do apt forem antigos, use mise, asdf ou os instaladores oficiais)
sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1

# para usar tudo (no 22.04, o pkexec vem no pacote policykit-1)
sudo apt install pkexec
```

### Opcionais, nas duas distros

- **Docker**, com seu usuário no grupo `docker`: análise de imagens, volumes e build cache.
- **`kind` e `kubectl`**: saber quais imagens o cluster local usa.
- **`snapper`** (Arch) ou **`snapd`** (Ubuntu).

Se faltar alguma ferramenta, os itens que dependem dela simplesmente não aparecem. A tela inicial mostra o que falta.

## Como rodar pelo código-fonte

```sh
make build             # gera build/bin/faxina
./build/bin/faxina     # abre o app

make dev               # modo desenvolvimento, com recarga automática
make check             # go vet, testes e svelte-check
make scan              # varredura em JSON, sem interface
make dry-run           # prévia da limpeza padrão, sem alterar nada
```

O Makefile já passa `-tags webkit2_41`, que serve para Arch e Ubuntu 22.04+.

### Pacotes e releases

```sh
make package-arch                    # pacote do Arch com o PKGBUILD (baixa a tag do GitHub)
make package-deb VERSION=0.1.0       # .deb gerado num Ubuntu 22.04 via Docker, em dist/
git tag v0.1.0 && git push origin v0.1.0   # publica o release
```

Enviar uma tag `vX.Y.Z` dispara o workflow `release`. Ele roda os testes, gera o `.deb` e o pacote do Arch e publica tudo no release, junto com o `PKGBUILD` e o `SHA256SUMS`.

## Por que o espaço liberado pode diferir da estimativa

Camadas de imagens Docker são compartilhadas e hardlinks apontam para os mesmos dados. No btrfs, a compressão faz o tamanho medido ser maior que o ocupado de fato, e snapshots podem manter dados apagados. A tela final mostra a diferença real no espaço livre e permite medir de novo.

## Limitações

- A detecção de arquivos abertos enxerga só os processos do seu usuário.
- Um volume Docker nomeado nunca é Removível, mesmo vazio.
- Subvolumes e pontos de montagem dentro da pasta pessoal são ignorados.
