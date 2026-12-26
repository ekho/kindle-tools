package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const hid = "/mnt/us/kindle_hid_passthrough/kindle-hid-passthrough"
const kpm = "/var/local/kmc/kindlehf/bin/kpm"
const home = "app://com.lab126.booklet.home"

func status(body io.Reader) string {
	var s struct {
		OK          *bool
		Running     *bool `json:"daemon_running"`
		Connections *[]struct {
			Name  string
			Ready *bool `json:"hid_ready"`
		}
	}
	data, err := io.ReadAll(io.LimitReader(body, 65537))
	if err != nil || len(data) > 65536 || json.Unmarshal(data, &s) != nil || s.Running == nil || (s.OK != nil && !*s.OK) {
		return "api"
	}
	if !*s.Running {
		return "stopped"
	}
	if s.Connections == nil {
		return "api"
	}
	for _, c := range *s.Connections {
		if c.Name == "" {
			return "api"
		}
		if c.Name == "Kobo Remote" {
			if c.Ready != nil && !*c.Ready {
				return "waiting"
			}
			return "online"
		}
	}
	return "offline"
}

func probe() string {
	_, err := os.Stat(hid)
	return readStatus(err, &http.Transport{DisableKeepAlives: true})
}

func readStatus(err error, transport http.RoundTripper) string {
	if os.IsNotExist(err) {
		return "absent"
	}
	if err != nil {
		return "api"
	}
	client := http.Client{Timeout: 1500 * time.Millisecond, Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := client.Get("http://127.0.0.1:8321/status")
	if err != nil {
		return "api"
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "api"
	}
	return status(r.Body)
}

var apps = []struct {
	file string
	args []string
}{
	{"/mnt/us/kindle_hid_passthrough/illusion/BTManager.sh", nil},
	{"/mnt/us/kindle-button-mapper/illusion/MapperManager.sh", nil},
	{"/mnt/us/koreader/koreader.sh", []string{kpm, "launch", "koreader"}},
	{"/mnt/us/documents/jobman.sh", nil},
}

func run(i int) string {
	a := apps[i]
	info, err := os.Lstat(a.file)
	if err != nil || !info.Mode().IsRegular() {
		return "missing"
	}
	args := a.args
	if args == nil {
		args = []string{"/bin/sh", a.file}
	}
	if exec.Command(args[0], args[1:]...).Run() != nil {
		return "failed"
	}
	return ""
}

func draw(name, y string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/var/local/kmc/bin/fbink", "-g", "file="+name+".png,y="+y).Run()
}

func main() {
	lock, err := os.Open("./menu")
	if err != nil {
		return
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return
	}
	back := func() { exec.Command("lipc-set-prop", "com.lab126.appmgrd", "start", home).Run() }
	state := probe()
	for {
		i := touch(state)
		if i < 0 || i == 5 {
			back()
			return
		}
		back()
		state = run(i)
		if state == "" {
			return
		}
	}
}

func button(x, y int) int {
	if x >= 58 && x <= 395 && y >= 32 && y <= 152 {
		return 6
	}
	if x >= 1076 && x <= 1196 && y >= 32 && y <= 152 {
		return 5
	}
	if x >= 1058 && x <= 1178 && y >= 425 && y <= 545 {
		return 4
	}
	if x < 58 || x > 1178 || y < 610 || y > 1488 || (y-610)%230 > 188 {
		return -1
	}
	return (y - 610) / 230
}
