package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const sampleIndex = `{"manifest_version":2,"id":"kindle-tools-local","packages":{"kindle-tools":{"artifacts":[{"version":[0,12,0],"url":"kindle-tools_0.12.0_kindlehf.kpkg","supported_platforms":["kindlehf"],"dependencies":[]}]}}}`

func TestUpdateIndex(t *testing.T) {
	for _, test := range []struct {
		version []uint32
		want    string
	}{
		{[]uint32{0, 9, 10}, "0.12.0"}, {[]uint32{0, 12, 0}, ""}, {[]uint32{1, 0, 0}, ""}, {nil, ""},
	} {
		if got := candidate([]byte(sampleIndex), test.version); got != test.want {
			t.Fatal(test, got)
		}
	}
	for _, bad := range []string{"", "<html>", sampleIndex + strings.Repeat(" ", 65536),
		strings.Replace(sampleIndex, "kindle-tools-local", "other", 1),
		strings.Replace(sampleIndex, "kindlehf", "other", -1),
		strings.Replace(sampleIndex, "kindle-tools_", "../kindle-tools_", 1),
		strings.Replace(sampleIndex, "[0,12,0]", "[0,12]", 1),
		strings.Replace(sampleIndex, "[]", "[{}]", 1)} {
		if candidate([]byte(bad), []uint32{0, 11, 2}) != "" {
			t.Fatal("invalid update offered")
		}
	}
}

func TestUpdateButton(t *testing.T) {
	t.Chdir("src")
	dir := t.TempDir()
	if renderOffer("invalid", dir) || !renderOffer("0.12.0", dir) {
		t.Fatal("render")
	}
	data, err := os.ReadFile(filepath.Join(dir, "offer.png"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != 600 || img.Bounds().Dy() != 120 {
		t.Fatal("shape")
	}
	for _, test := range []struct {
		x, y       int
		show, want bool
	}{
		{500, 90, false, false}, {500, 90, true, true}, {420, 32, true, true}, {1020, 90, true, false}, {500, 152, true, false},
	} {
		if updateHit(test.show, test.x, test.y) != test.want {
			t.Fatal(test)
		}
	}
}

func TestInstallPlan(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "kmc/kpm/packages/kindle-tools")
	db := filepath.Join(root, "kpm.db")
	for _, d := range []string{dir, filepath.Join(root, "documents")} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "KindleTools.sh"), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sql := func(s string) {
		if b, err := exec.Command("sqlite3", db, s).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	sql(`CREATE TABLE repositories(id,url);
    CREATE TABLE artifacts(id,repository,url);
    CREATE TABLE installed_packages(id,repository,version_major,version_minor,version_patch);
    INSERT INTO repositories VALUES('kindle-tools-local','` + indexURL + `');
    INSERT INTO artifacts VALUES('kindle-tools','kindle-tools-local','kindle-tools_0.12.0_kindlehf.kpkg');
    INSERT INTO installed_packages VALUES('kindle-tools','kindle-tools-local',0,11,2);`)
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte(`{"id":"kindle-tools","version":[0,11,2]}`), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "kpm")
	t.Setenv("STORE", root)
	const plan = "Preparing to downgrade 0 packages\nPreparing to upgrade 1 packages\n- kindle-tools (0.12.0)\nPreparing to install 0 packages\nWould you like to proceed? [Y/n] "
	for _, bad := range []string{"", strings.Replace(plan, "upgrade 1", "upgrade 2", 1), strings.Replace(plan, "0.12.0", "0.12.1", 1), strings.Replace(plan, "install 0", "install 1", 1)} {
		if approve(bad, db, "0.12.0") {
			t.Fatal(bad)
		}
	}
	script := fmt.Sprintf(`#!/bin/sh
set -eu
[ "$*" = "install kindle-tools" ]
printf '%s' >&2
read -r answer
[ "$answer" = y ] || exit 1
touch "$STORE/approved"
[ ! -e "$STORE/fail" ] || exit 2
sqlite3 "$STORE/kpm.db" 'UPDATE installed_packages SET version_minor=12,version_patch=0'
echo '{"id":"kindle-tools","version":[0,12,0]}' > "$STORE/kmc/kpm/packages/kindle-tools/manifest.json"
`, plan)
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	install := func() bool { return installUpdate(bin, db, dir, "0.12.0") }
	sql("INSERT INTO artifacts SELECT * FROM artifacts")
	if install() || regular(filepath.Join(root, "approved")) {
		t.Fatal("ambiguous source")
	}
	sql("DELETE FROM artifacts WHERE rowid=2")
	if err := os.WriteFile(filepath.Join(root, "fail"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if install() || !regular(filepath.Join(root, "approved")) {
		t.Fatal("download failure")
	}
	if err := os.Remove(filepath.Join(root, "fail")); err != nil {
		t.Fatal(err)
	}
	if !install() {
		t.Fatal("expected verified upgrade")
	}
}
