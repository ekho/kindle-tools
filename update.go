package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	indexURL     = "https://ekho.github.io/kindle-tools/repo.json"
	repoID       = "kindle-tools-local"
	database     = "/mnt/us/kmc/kpm/kpm.db"
	updateButton = 7
)

type artifact struct {
	Version      []uint32
	URL          string
	Platforms    []string `json:"supported_platforms"`
	Dependencies []json.RawMessage
}

func versionText(v []uint32) string {
	return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
}

func currentVersion(dir string) []uint32 {
	var m struct {
		ID      string
		Version []uint32
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil || json.Unmarshal(b, &m) != nil || m.ID != "kindle-tools" || len(m.Version) != 3 {
		return nil
	}
	return m.Version
}

func candidate(data []byte, current []uint32) string {
	var index struct {
		Schema   int `json:"manifest_version"`
		ID       string
		Packages map[string]struct{ Artifacts []artifact }
	}
	if len(current) != 3 || len(data) > 65536 || json.Unmarshal(data, &index) != nil || index.Schema != 2 || index.ID != repoID {
		return ""
	}
	var best []uint32
	var version string
	for _, a := range index.Packages["kindle-tools"].Artifacts {
		if len(a.Version) == 3 && slices.Compare(a.Version, current) > 0 && slices.Compare(a.Version, best) > 0 &&
			slices.Contains(a.Platforms, "kindlehf") && len(a.Dependencies) == 0 && a.URL == "kindle-tools_"+versionText(a.Version)+"_kindlehf.kpkg" {
			best, version = a.Version, versionText(a.Version)
		}
	}
	return version
}

func checkUpdate(ctx context.Context) string {
	// Use the Kindle's curl and its trusted certificates, as on the PW5.
	current := currentVersion(".")
	if len(current) != 3 || query(database, installedSQL) != versionText(current) {
		return ""
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/curl", "-q", "-fsS", "--max-time", "6", "--max-filesize", "65536", indexURL)
	data, err := cmd.Output()
	if err != nil {
		return ""
	}
	return candidate(data, current)
}

func query(db, sql string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, "sqlite3", "-readonly", db, sql).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

const installedSQL = "SELECT version_major||'.'||version_minor||'.'||version_patch FROM installed_packages i JOIN repositories r ON i.repository=r.id WHERE i.id='kindle-tools' AND r.id='" + repoID + "' AND r.url='" + indexURL + "'"

// KPM 0.2.4 refreshes every index inside install and selects by ID across repositories.
// Inspect the actual plan and refreshed source while KPM is waiting for confirmation.
func approve(plan, db, version string) bool {
	expected := "Preparing to downgrade 0 packages\nPreparing to upgrade 1 packages\n- kindle-tools (" + version + ")\nPreparing to install 0 packages\nWould you like to proceed? [Y/n] "
	if !strings.HasSuffix(strings.ReplaceAll(plan, "\x1b[0m", ""), expected) {
		return false
	}
	const sources = "SELECT r.url,a.repository,a.url FROM artifacts a JOIN repositories r ON r.id=a.repository WHERE a.id='kindle-tools'"
	return query(db, sources) == indexURL+"|"+repoID+"|kindle-tools_"+version+"_kindlehf.kpkg"
}

func installUpdate(bin, db, dir, version string) bool {
	current := currentVersion(dir)
	if len(current) != 3 || query(db, installedSQL) != versionText(current) {
		return false
	}
	card, err := os.ReadFile(filepath.Join(dir, "KindleTools.sh"))
	if err != nil || !stockCard(dir, card) {
		return false
	}
	cmd := exec.Command(bin, "install", "kindle-tools")
	cmd.Dir = "/"
	input, err := cmd.StdinPipe()
	if err != nil {
		return false
	}
	output, err := cmd.StderrPipe()
	if err != nil || cmd.Start() != nil {
		return false
	}
	// Stop timing out once KPM can start replacing files.
	timer := time.AfterFunc(45*time.Second, func() { cmd.Process.Kill() })
	r := bufio.NewReader(output)
	var plan strings.Builder
	for plan.Len() < 65536 {
		b, err := r.ReadByte()
		if err != nil {
			break
		}
		plan.WriteByte(b)
		if b == ' ' && strings.HasSuffix(plan.String(), "[Y/n] ") {
			break
		}
	}
	ok := timer.Stop() && approve(plan.String(), db, version)
	// EOF is treated as yes by this CLI, so explicitly refuse any unexpected plan.
	if !ok {
		if strings.HasSuffix(plan.String(), "[Y/n] ") {
			io.WriteString(input, "n\n")
		} else {
			cmd.Process.Kill()
		}
	} else if _, err = io.WriteString(input, "y\n"); err != nil {
		cmd.Process.Kill()
		ok = false
	}
	input.Close()
	io.Copy(io.Discard, r)
	err = cmd.Wait()
	next := currentVersion(dir)
	return ok && err == nil && query(db, installedSQL) == version && len(next) == 3 &&
		slices.Compare(next, current) > 0 && versionText(next) == version
}

func stockCard(dir string, card []byte) bool {
	path := filepath.Join(dir, "../../../../documents/KindleTools.sh")
	if !regular(path) {
		return false
	}
	b, err := os.ReadFile(path)
	return err == nil && bytes.Equal(card, b)
}
