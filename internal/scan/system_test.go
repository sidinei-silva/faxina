package scan

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	m "faxina/internal/model"
	"faxina/internal/runner"
)

func TestSistemaDebian(t *testing.T) {
	dir := t.TempDir()
	oldApt, oldSnap := aptArchives, snapStore
	aptArchives, snapStore = filepath.Join(dir, "apt"), filepath.Join(dir, "snaps")
	t.Cleanup(func() { aptArchives, snapStore = oldApt, oldSnap })
	write(t, filepath.Join(aptArchives, "a_1.0_amd64.deb"), 3000, time.Time{})
	write(t, filepath.Join(aptArchives, "b_2.0_amd64.deb"), 2000, time.Time{})
	write(t, filepath.Join(snapStore, "firefox_4000.snap"), 7000, time.Time{})

	r := &runner.Fake{Outputs: map[string]string{
		"env LC_ALL=C apt-get -s autoremove":                                        "NOTE: simulation\nRemv libfoo1 [1.0]\nRemv linux-image-6.8.0-40-generic [6.8.0-40.40]\n",
		"dpkg-query -W -f=${Installed-Size}\n libfoo1 linux-image-6.8.0-40-generic": "100\n900\n",
		"env LC_ALL=C snap list --all": "Name     Version  Rev   Tracking       Publisher  Notes\n" +
			"firefox  130.0    4100  latest/stable  mozilla**  -\n" +
			"firefox  129.0    4000  latest/stable  mozilla**  disabled\n",
		"env LC_ALL=C journalctl --disk-usage": "Archived and active journals take up 1.5G in the file system.",
	}, Errors: map[string]error{"snapper list-configs": errors.New("ausente")}}

	items, warnings := collectSystem(context.Background(), r, m.System{Family: m.FamilyDebian})
	if len(warnings) != 0 {
		t.Fatalf("avisos inesperados: %v", warnings)
	}
	for _, call := range r.Calls {
		if strings.Contains(call, "pacman") || strings.Contains(call, "paccache") {
			t.Errorf("Ubuntu não deve chamar o pacman: %s", call)
		}
	}
	if c := bySource(items, m.SourceAptCache); len(c) != 1 || c[0].SizeBytes != 5000 {
		t.Errorf("cache do apt: %+v", c)
	}
	if a := bySource(items, m.SourceAptAutoremove); len(a) != 1 || a[0].SizeBytes != 1000<<10 || a[0].Facts.ManualHint != "sudo apt autoremove" {
		t.Errorf("autoremove: %+v", a)
	}
	s := bySource(items, m.SourceSnapRevisions)
	if len(s) != 1 || s[0].SizeBytes != 7000 || s[0].Facts.ManualHint != "sudo snap remove firefox --revision=4000" {
		t.Errorf("snap: %+v", s)
	}
	if len(bySource(items, m.SourceJournal)) != 1 {
		t.Error("journal deveria aparecer no Ubuntu")
	}
}

func TestSistemaArchNaoChamaApt(t *testing.T) {
	r := &runner.Fake{Outputs: map[string]string{
		"env LC_ALL=C paccache -dk2":  "==> finished dry run: 3 candidates (disk space saved: 1.00 GiB)",
		"env LC_ALL=C paccache -duk0": "==> no candidate packages found for pruning",
		"pacman -Qdtq":                "",
	}}
	items, warnings := collectSystem(context.Background(), r, m.System{Family: m.FamilyArch})
	if len(warnings) != 0 {
		t.Fatalf("avisos inesperados: %v", warnings)
	}
	for _, call := range r.Calls {
		if strings.Contains(call, "apt-get") || strings.Contains(call, "snap list") {
			t.Errorf("Arch não deve chamar o apt nem o snap: %s", call)
		}
	}
	if p := bySource(items, m.SourcePacmanCache); len(p) != 1 || p[0].SizeBytes != 1<<30 {
		t.Errorf("paccache: %+v", p)
	}
}

func TestSistemaDesconhecidoSoAvisa(t *testing.T) {
	r := &runner.Fake{}
	_, warnings := collectSystem(context.Background(), r, m.System{Family: m.FamilyUnknown})
	if len(warnings) != 1 {
		t.Fatalf("avisos: %v", warnings)
	}
	for _, call := range r.Calls {
		if strings.Contains(call, "pacman") || strings.Contains(call, "apt-get") || strings.Contains(call, "snap list") {
			t.Errorf("distro desconhecida não deve chamar gerenciador de pacotes: %s", call)
		}
	}
}

func TestSteamEmVariosLocais(t *testing.T) {
	home := t.TempDir()
	acf := `"AppState" { "appid" "620" "name" "Portal 2" "installdir" "Portal 2" "LastPlayed" "0" }`
	for _, root := range []string{"snap/steam/common/.local/share/Steam", ".var/app/com.valvesoftware.Steam/.local/share/Steam"} {
		write(t, filepath.Join(home, root, "steamapps/appmanifest_620.acf"), 0, time.Time{})
		if err := os.WriteFile(filepath.Join(home, root, "steamapps/appmanifest_620.acf"), []byte(acf), 0o644); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(home, root, "steamapps/common/Portal 2/game.bin"), 60<<20, time.Time{})
	}
	items, _ := ScanHome(context.Background(), home, time.Now(), nil)
	if g := bySource(items, m.SourceSteamGame); len(g) != 2 || g[0].Name != "Portal 2" {
		t.Errorf("jogos: %+v", g)
	}
}
