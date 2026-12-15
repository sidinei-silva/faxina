# Faxina

App desktop (Go + Wails v2 + Svelte/TS) que varre o disco, classifica o que ocupa espaço e limpa só o que for seguro. Alvo: família Arch (Garuda) e Debian/Ubuntu, detectada em `internal/sysinfo`; btrfs, Docker/kind. UI em pt-BR.

## Comandos
- `make dev`: app em modo desenvolvimento
- `make build`: binário em `build/bin/faxina`
- `make check`: `go vet`, testes e `svelte-check`
- `make scan`: varredura em JSON, sem UI
- `make dry-run`: prévia do Clean, sem alterar nada
- `make dist`: binário de distribuição sem o CLI do Wails (usado pelo PKGBUILD e pelo .deb)
- `make package-deb VERSION=x.y.z` / `make package-arch`: pacotes locais; o release oficial sai do workflow `.github/workflows/release.yml` ao enviar uma tag `vX.Y.Z`

O build exige `-tags webkit2_41` (Arch e Ubuntu 22.04+ têm `webkit2gtk-4.1`). O Makefile já passa a tag. Gere o binário na distro de destino: a glibc do Arch é mais nova que a do Ubuntu.

## Regras invioláveis
- Item sem regra é **Protegido**.
- Em uso e Protegido são recusados no backend, independentemente do que a UI envie.
- O frontend envia apenas IDs. Status, ação e alvo vêm sempre da última varredura do backend.
- Nada de `docker system prune` ou `docker volume prune` globais. A única exceção é `docker builder prune`.
- `pkexec` só com comandos fixos, sem interpolar dados da varredura (`paccache` no Arch, `apt-get clean` no Ubuntu).
- Coletor de pacotes só roda na família detectada: Arch nunca chama `apt`, Ubuntu nunca chama `pacman`.
- Testes nunca tocam dados reais: usam `runner` falso, diretório temporário ou recursos Docker marcados `faxina-test`.

## Estrutura
- `internal/model`: tipos compartilhados
- `internal/runner`: execução de comandos, com fake para testes
- `internal/sysinfo`: distro (os-release), sistema de arquivos e ferramentas no PATH
- `internal/scan`: coletores que só levantam fatos
- `internal/classify`: tabela de regras que define status, motivo e ação
- `internal/clean`: prévia, revalidação, execução e auditoria
- `app.go`: bindings Wails finos
