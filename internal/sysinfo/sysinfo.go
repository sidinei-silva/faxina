// Package sysinfo identifica a distribuição, o sistema de arquivos e as ferramentas disponíveis.
package sysinfo

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"syscall"

	m "faxina/internal/model"
)

// Detect lê o os-release, o tipo do sistema de arquivos de root e procura as ferramentas.
func Detect() m.System {
	data, _ := os.ReadFile("/etc/os-release")
	if data == nil {
		data, _ = os.ReadFile("/usr/lib/os-release")
	}
	sys := FromOSRelease(string(data))
	sys.Filesystem = FSType("/")
	sys.Tools = Tools(sys.Family, exec.LookPath)
	return sys
}

// FromOSRelease monta a identificação a partir do conteúdo do os-release.
func FromOSRelease(data string) m.System {
	fields := parseOSRelease(data)
	sys := m.System{ID: fields["ID"], Name: fields["PRETTY_NAME"]}
	if sys.Name == "" {
		sys.Name = fields["NAME"]
	}
	if sys.Name == "" {
		sys.Name = "Linux"
	}
	sys.Family = family(fields["ID"], fields["ID_LIKE"])
	switch sys.Family {
	case m.FamilyArch:
		sys.PackageManager = "pacman"
	case m.FamilyDebian:
		sys.PackageManager = "apt"
	}
	return sys
}

func parseOSRelease(data string) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[key] = strings.Trim(value, `"'`)
	}
	return out
}

func family(id, idLike string) m.Family {
	ids := append([]string{strings.ToLower(id)}, strings.Fields(strings.ToLower(idLike))...)
	for _, v := range ids {
		switch v {
		case "arch", "archlinux":
			return m.FamilyArch
		case "debian", "ubuntu":
			return m.FamilyDebian
		}
	}
	return m.FamilyUnknown
}

// Números mágicos do statfs(2).
var fsMagic = map[uint32]string{
	0x9123683e: "btrfs",
	0xef53:     "ext4",
	0x58465342: "xfs",
	0x2fc12fc2: "zfs",
	0xf2f52010: "f2fs",
	0x01021994: "tmpfs",
	0x794c7630: "overlay",
}

// FSType devolve o nome do sistema de arquivos do caminho, ou "" se não reconhecido.
func FSType(path string) string {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return ""
	}
	return fsMagic[uint32(st.Type)]
}

// Tools lista as ferramentas usadas na família e se estão no PATH.
func Tools(f m.Family, lookPath func(string) (string, error)) []m.Tool {
	pkg := func(arch, debian string) string {
		switch {
		case f == m.FamilyArch && arch != "":
			return "sudo pacman -S " + arch
		case f == m.FamilyDebian && debian != "":
			return "sudo apt install " + debian
		}
		return ""
	}
	tools := []m.Tool{
		{Name: "docker", Purpose: "Imagens, volumes e cache de build do Docker", Optional: true, Install: "Instale o Docker Engine e adicione seu usuário ao grupo docker"},
		{Name: "kind", Purpose: "Saber quais imagens o cluster kind usa", Optional: true, Install: "go install sigs.k8s.io/kind@latest"},
		{Name: "kubectl", Purpose: "Consultar os pods do cluster kind", Optional: true, Install: "Veja kubernetes.io/docs/tasks/tools"},
		{Name: "journalctl", Purpose: "Tamanho dos logs do sistema", Optional: true},
		{Name: "pkexec", Purpose: "Pedir a senha para limpar o cache de pacotes", Install: pkg("polkit", "pkexec")},
	}
	switch f {
	case m.FamilyArch:
		tools = append(tools,
			m.Tool{Name: "pacman", Purpose: "Pacotes órfãos"},
			m.Tool{Name: "paccache", Purpose: "Estimar e limpar o cache do pacman", Install: pkg("pacman-contrib", "")},
			m.Tool{Name: "snapper", Purpose: "Indicar snapshots do btrfs", Optional: true, Install: pkg("snapper", "")},
		)
	case m.FamilyDebian:
		tools = append(tools,
			m.Tool{Name: "apt-get", Purpose: "Limpar o cache do apt e simular o autoremove"},
			m.Tool{Name: "dpkg-query", Purpose: "Medir os pacotes que o autoremove tiraria"},
			m.Tool{Name: "snap", Purpose: "Revisões antigas de snaps", Optional: true, Install: pkg("", "snapd")},
		)
	}
	for i := range tools {
		_, err := lookPath(tools[i].Name)
		tools[i].Found = err == nil
	}
	return tools
}
