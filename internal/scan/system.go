package scan

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	m "faxina/internal/model"
	"faxina/internal/runner"
)

var (
	paccacheSavedRe = regexp.MustCompile(`disk space saved: ([0-9.]+) ([KMGT]?i?B)`)
	pacmanSizeRe    = regexp.MustCompile(`(?m)^Installed Size\s*:\s*([0-9.]+) ([KMGT]?i?B)`)
	journalSizeRe   = regexp.MustCompile(`take up ([0-9.]+)([KMGT]?)`)
)

// Locais do apt e do snapd; variáveis para os testes.
var (
	aptArchives = "/var/cache/apt/archives"
	snapStore   = "/var/lib/snapd/snaps"
)

var (
	aptRemoveRe  = regexp.MustCompile(`(?m)^Remv (\S+)`)
	snapNameRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	snapRevRe    = regexp.MustCompile(`^x?[0-9]+$`)
	debPkgNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9+.\-]*(:[a-z0-9]+)?$`)
)

// collectSystem roda os coletores da família detectada e os comuns a todas.
func collectSystem(ctx context.Context, r runner.Runner, sys m.System) ([]m.Item, []string) {
	var items []m.Item
	var warnings []string
	switch sys.Family {
	case m.FamilyArch:
		items, warnings = collectPacman(ctx, r)
	case m.FamilyDebian:
		items, warnings = collectApt(ctx, r)
		items = append(items, collectSnap(ctx, r)...)
	default:
		warnings = append(warnings, "Distribuição não reconhecida: a análise de pacotes do sistema foi pulada.")
	}
	return append(items, collectCommon(ctx, r)...), warnings
}

func collectPacman(ctx context.Context, r runner.Runner) ([]m.Item, []string) {
	var items []m.Item
	var warnings []string

	var saved int64
	paccacheOK := true
	for _, args := range [][]string{{"-dk2"}, {"-duk0"}} {
		out, err := r.Run(ctx, "env", append([]string{"LC_ALL=C", "paccache"}, args...)...)
		if err != nil {
			paccacheOK = false
			warnings = append(warnings, "Não foi possível estimar o cache do pacman (instale pacman-contrib): "+err.Error())
			break
		}
		saved += parsePaccacheSaved(out)
	}
	if paccacheOK && saved > 0 {
		items = append(items, m.Item{
			ID: m.NewID(m.SourcePacmanCache, "pkg"), Source: m.SourcePacmanCache, Group: m.GroupSystem,
			Name: "Pacotes antigos do pacman", Path: "/var/cache/pacman/pkg",
			Detail:    "Estimativa do próprio paccache. Pede a senha do sistema ao limpar.",
			SizeBytes: saved, SizeEstimated: true,
		})
	}

	if out, err := r.Run(ctx, "pacman", "-Qdtq"); err == nil {
		if pkgs := strings.Fields(out); len(pkgs) > 0 {
			var size int64
			args := append([]string{"LC_ALL=C", "pacman", "-Qi"}, pkgs...)
			if info, err := r.Run(ctx, "env", args...); err == nil {
				for _, match := range pacmanSizeRe.FindAllStringSubmatch(info, -1) {
					size += parseBinarySize(match[1], match[2])
				}
			}
			items = append(items, m.Item{
				ID: m.NewID(m.SourceOrphanPkgs, "orphans"), Source: m.SourceOrphanPkgs, Group: m.GroupSystem,
				Name:      fmt.Sprintf("%d pacotes órfãos", len(pkgs)),
				Detail:    strings.Join(pkgs, ", "),
				SizeBytes: size, SizeEstimated: true,
				Facts: m.Facts{ManualHint: "sudo pacman -Rns " + strings.Join(pkgs, " ")},
			})
		}
	}
	return items, warnings
}

func collectApt(ctx context.Context, r runner.Runner) ([]m.Item, []string) {
	var items []m.Item
	var warnings []string

	// Os .deb baixados são legíveis pelo usuário; partial/ é só do root e fica de fora.
	debs, _ := filepath.Glob(filepath.Join(aptArchives, "*.deb"))
	var cache int64
	for _, p := range debs {
		if info, err := os.Lstat(p); err == nil && info.Mode().IsRegular() {
			cache += info.Size()
		}
	}
	if cache > 0 {
		items = append(items, m.Item{
			ID: m.NewID(m.SourceAptCache, "archives"), Source: m.SourceAptCache, Group: m.GroupSystem,
			Name: "Pacotes baixados pelo apt", Path: aptArchives,
			Detail:    fmt.Sprintf("%d arquivos .deb já instalados ou obsoletos. Pede a senha do sistema ao limpar.", len(debs)),
			SizeBytes: cache,
		})
	}

	out, err := r.Run(ctx, "env", "LC_ALL=C", "apt-get", "-s", "autoremove")
	if err != nil {
		warnings = append(warnings, "Não foi possível simular o apt autoremove: "+err.Error())
		return items, warnings
	}
	var pkgs []string
	for _, match := range aptRemoveRe.FindAllStringSubmatch(out, -1) {
		if debPkgNameRe.MatchString(match[1]) {
			pkgs = append(pkgs, match[1])
		}
	}
	if len(pkgs) == 0 {
		return items, warnings
	}
	var size int64
	args := append([]string{"-W", "-f=${Installed-Size}\n"}, pkgs...)
	if sizes, err := r.Run(ctx, "dpkg-query", args...); err == nil {
		for _, f := range strings.Fields(sizes) {
			if kib, err := strconv.ParseInt(f, 10, 64); err == nil {
				size += kib << 10
			}
		}
	}
	items = append(items, m.Item{
		ID: m.NewID(m.SourceAptAutoremove, "autoremove"), Source: m.SourceAptAutoremove, Group: m.GroupSystem,
		Name:      fmt.Sprintf("%d pacotes que o apt autoremove tiraria", len(pkgs)),
		Detail:    strings.Join(pkgs, ", "),
		SizeBytes: size, SizeEstimated: true,
		Facts: m.Facts{ManualHint: "sudo apt autoremove"},
	})
	return items, warnings
}

// collectSnap soma as revisões desativadas que o snapd guarda para rollback.
func collectSnap(ctx context.Context, r runner.Runner) []m.Item {
	out, err := r.Run(ctx, "env", "LC_ALL=C", "snap", "list", "--all")
	if err != nil {
		return nil
	}
	var size int64
	var names, cmds []string
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || !strings.Contains(f[len(f)-1], "disabled") {
			continue
		}
		name, rev := f[0], f[2]
		if !snapNameRe.MatchString(name) || !snapRevRe.MatchString(rev) {
			continue
		}
		if info, err := os.Lstat(filepath.Join(snapStore, name+"_"+rev+".snap")); err == nil {
			size += info.Size()
		}
		names = append(names, name+" ("+rev+")")
		cmds = append(cmds, "sudo snap remove "+name+" --revision="+rev)
	}
	if len(names) == 0 {
		return nil
	}
	return []m.Item{{
		ID: m.NewID(m.SourceSnapRevisions, "disabled"), Source: m.SourceSnapRevisions, Group: m.GroupSystem,
		Name:      fmt.Sprintf("%d revisões antigas de snaps", len(names)),
		Detail:    strings.Join(names, ", "),
		Path:      snapStore,
		SizeBytes: size, SizeEstimated: true,
		Facts: m.Facts{ManualHint: strings.Join(cmds, " && ")},
	}}
}

func collectCommon(ctx context.Context, r runner.Runner) []m.Item {
	var items []m.Item
	if out, err := r.Run(ctx, "env", "LC_ALL=C", "journalctl", "--disk-usage"); err == nil {
		if match := journalSizeRe.FindStringSubmatch(out); match != nil {
			items = append(items, m.Item{
				ID: m.NewID(m.SourceJournal, "journal"), Source: m.SourceJournal, Group: m.GroupSystem,
				Name: "Journal do sistema", Path: "/var/log/journal",
				SizeBytes: parseBinarySize(match[1], match[2]+"iB"), SizeEstimated: true,
				Facts: m.Facts{ManualHint: "sudo journalctl --vacuum-size=200M"},
			})
		}
	}

	detail := "Listar e medir snapshots exige root; use o comando sugerido."
	if _, err := os.Stat("/.snapshots"); os.IsNotExist(err) {
		detail = "/.snapshots não existe neste sistema; confira a configuração do snapper com o comando sugerido."
	}
	if out, err := r.Run(ctx, "snapper", "list-configs"); err == nil && strings.Contains(out, "root") {
		items = append(items, m.Item{
			ID: m.NewID(m.SourceSnapshots, "root"), Source: m.SourceSnapshots, Group: m.GroupSystem,
			Name: "Snapshots do snapper", Detail: detail, SizeEstimated: true,
			Facts: m.Facts{ManualHint: "sudo snapper -c root list"},
		})
	}
	return items
}

func parsePaccacheSaved(out string) int64 {
	match := paccacheSavedRe.FindStringSubmatch(out)
	if match == nil {
		return 0
	}
	return parseBinarySize(match[1], match[2])
}

func parseBinarySize(value, unit string) int64 {
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	mult := map[string]float64{"B": 1, "iB": 1, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40}[unit]
	return int64(v * mult)
}

// ReadDisk lê o uso do sistema de arquivos, com a mesma conta do df.
func ReadDisk(mount string) (m.Disk, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(mount, &st); err != nil {
		return m.Disk{Mount: mount}, err
	}
	bs := int64(st.Bsize)
	total := int64(st.Blocks) * bs
	free := int64(st.Bavail) * bs
	used := int64(st.Blocks-st.Bfree) * bs
	d := m.Disk{Mount: mount, TotalBytes: total, FreeBytes: free, UsedBytes: used}
	if used+free > 0 {
		d.UsedPercent = float64(used) / float64(used+free) * 100
	}
	return d, nil
}
