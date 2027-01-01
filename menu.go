package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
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
		Devices     []struct{ Address, Protocol, Name string }
		Connections *[]struct {
			Address, Protocol, Name string
			UHIDName                string `json:"uhid_name"`
			Ready                   *bool  `json:"hid_ready"`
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
		// BLE can report an empty session name even for a known remote.
		if c.Name == "" && c.Address != "" && c.Protocol != "" {
			for _, d := range s.Devices {
				if d.Protocol == c.Protocol && strings.EqualFold(d.Address, c.Address) {
					c.Name = d.Name
					break
				}
			}
		}
		if c.Name == "" {
			c.Name = c.UHIDName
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

var apps = [...]struct {
	file, required string
	args           []string
}{
	{"/mnt/us/kindle_hid_passthrough/illusion/BTManager.sh", hid, nil},
	{"/mnt/us/kindle-button-mapper/illusion/MapperManager.sh", "/mnt/us/kindle-button-mapper/kindle-button-mapper", nil},
	{"/mnt/us/koreader/koreader.sh", "/mnt/us/kmc/kpm/packages/koreader/launch.sh", []string{kpm, "launch", "koreader"}},
	{"/mnt/us/documents/jobman.sh", "/mnt/us/jobman/jobman", nil},
}

func regular(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func available(i int) bool {
	a := apps[i]
	return regular(a.required) && (regular(a.file) ||
		(cardIDs[i] == "jobman" && cardCommand("available", "jobman") == ""))
}

type layout struct {
	order  [len(apps)]int
	active int
}

func arrange(has func(int) bool) layout {
	var l layout
	var disabled []int
	for i := range apps {
		if has(i) {
			l.order[l.active] = i
			l.active++
		} else {
			disabled = append(disabled, i)
		}
	}
	copy(l.order[l.active:], disabled)
	return l
}

func (l layout) target(row int) int {
	if row < 0 || row >= len(apps) {
		return row
	}
	if row >= l.active {
		return -1
	}
	return l.order[row]
}

func (l layout) draw() error {
	for row, i := range l.order {
		name := cardIDs[i] + "-app"
		if row >= l.active {
			name += "-off"
		}
		if err := draw(name, strconv.Itoa(605+230*row)); err != nil {
			return err
		}
	}
	return nil
}

func run(i int) string {
	if !available(i) {
		return "missing"
	}
	a := apps[i]
	if cardIDs[i] == "jobman" && !regular(a.file) {
		if cardCommand("launch", "jobman") != "" {
			return "failed"
		}
		return ""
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
	var update updateUI
	if dir, err := os.MkdirTemp("/tmp", "kindle-tools-"); err == nil {
		defer os.RemoveAll(dir)
		update.dir = dir
		update.ready = make(chan string, 1)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go func() { update.ready <- checkUpdate(ctx) }()
	}
	state := probe()
	for {
		i := touch(state, &update)
		if i == updateButton {
			update.install()
			back()
			return
		}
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
