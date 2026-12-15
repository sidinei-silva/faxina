package sysinfo

import (
	"errors"
	"testing"

	m "faxina/internal/model"
)

func TestFromOSRelease(t *testing.T) {
	tests := []struct {
		name, data string
		family     m.Family
		pm, pretty string
	}{
		{"garuda", "NAME=\"Garuda Linux\"\nPRETTY_NAME=\"Garuda Linux\"\nID=garuda\nID_LIKE=arch\n", m.FamilyArch, "pacman", "Garuda Linux"},
		{"arch", "NAME=\"Arch Linux\"\nID=arch\n", m.FamilyArch, "pacman", "Arch Linux"},
		{"manjaro", "PRETTY_NAME=\"Manjaro Linux\"\nID=manjaro\nID_LIKE=arch\n", m.FamilyArch, "pacman", "Manjaro Linux"},
		{"ubuntu", "PRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\nID=ubuntu\nID_LIKE=debian\n", m.FamilyDebian, "apt", "Ubuntu 24.04.1 LTS"},
		{"mint", "PRETTY_NAME=\"Linux Mint 22\"\nID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", m.FamilyDebian, "apt", "Linux Mint 22"},
		{"debian", "# comentário\nPRETTY_NAME='Debian GNU/Linux 12'\nID=debian\n", m.FamilyDebian, "apt", "Debian GNU/Linux 12"},
		{"fedora", "PRETTY_NAME=\"Fedora Linux 41\"\nID=fedora\n", m.FamilyUnknown, "", "Fedora Linux 41"},
		{"vazio", "", m.FamilyUnknown, "", "Linux"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromOSRelease(tt.data)
			if got.Family != tt.family || got.PackageManager != tt.pm || got.Name != tt.pretty {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func TestToolsPorFamilia(t *testing.T) {
	look := func(name string) (string, error) {
		if name == "docker" || name == "apt-get" {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("ausente")
	}
	found := map[string]m.Tool{}
	for _, tool := range Tools(m.FamilyDebian, look) {
		found[tool.Name] = tool
	}
	if _, ok := found["paccache"]; ok {
		t.Error("Ubuntu não lista paccache")
	}
	if !found["docker"].Found || !found["apt-get"].Found || found["snap"].Found {
		t.Errorf("detecção errada: %+v", found)
	}
	if found["pkexec"].Install != "sudo apt install pkexec" {
		t.Errorf("dica de instalação: %q", found["pkexec"].Install)
	}
	for _, tool := range Tools(m.FamilyArch, look) {
		if tool.Name == "apt-get" {
			t.Error("Arch não lista apt-get")
		}
		if tool.Name == "paccache" && tool.Install != "sudo pacman -S pacman-contrib" {
			t.Errorf("dica de instalação: %q", tool.Install)
		}
	}
}
