package main

import (
	"image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestStatus(t *testing.T) {
	for body, want := range map[string]string{
		`{"ok":false,"daemon_running":false}`:                                              "api",
		`{"daemon_running":false}`:                                                         "stopped",
		`{"daemon_running":true,"connections":[]}`:                                         "offline",
		`{"daemon_running":true,"connections":[{"name":"Keyboard"}]}`:                      "offline",
		`{"daemon_running":true,"connections":[{"name":"Kobo Remote"}]}`:                   "online",
		`{"daemon_running":true,"connections":[{"name":"Kobo Remote","hid_ready":false}]}`: "waiting",
		`{"daemon_running":true}`:                                                          "api", `{}`: "api", `{}` + "bad": "api",
	} {
		if got := status(strings.NewReader(body)); got != want {
			t.Errorf("%s: %s", body, got)
		}
	}
}
func TestButtons(t *testing.T) {
	for i := 0; i < 4; i++ {
		y := 610 + 230*i
		for _, x := range []int{90, 600, 1130} {
			if button(x, y+30) != i || button(x, y+110) != i || button(x, y+210) != -1 {
				t.Fatal(i, x)
			}
		}
	}
	if button(1118, 485) != 4 || button(1057, 485) != -1 || button(1118, 546) != -1 {
		t.Fatal("refresh")
	}
	if button(1136, 92) != 5 || button(1075, 92) != -1 || button(1136, 153) != -1 ||
		button(600, 485) != -1 || button(50, 650) != -1 || button(600, 1570) != -1 {
		t.Fatal("close or margin")
	}
}

type fixture func(*http.Request) (*http.Response, error)

func (f fixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestReadOnly(t *testing.T) {
	if readStatus(os.ErrNotExist, nil) != "absent" {
		t.Fatal("missing service")
	}
	for _, code := range []int{200, 302, 503} {
		calls := 0
		got := readStatus(nil, fixture(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != "GET" || r.URL.String() != "http://127.0.0.1:8321/status" {
				t.Fatal(r)
			}
			return &http.Response{StatusCode: code, Header: http.Header{"Location": []string{"/stop"}}, Body: io.NopCloser(strings.NewReader(`{"daemon_running":false}`))}, nil
		}))
		if calls != 1 || (code == 200 && got != "stopped") || (code != 200 && got != "api") {
			t.Fatal(code, got)
		}
	}
}
func TestImages(t *testing.T) {
	for _, name := range []string{"menu", "absent", "api", "stopped", "online", "offline", "waiting", "failed", "missing"} {
		f, err := os.Open("src/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		im, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		height := 150
		if name == "menu" {
			height = 1648
		}
		if im.Bounds().Dx() != 1236 || im.Bounds().Dy() != height {
			t.Fatal(name)
		}
		black := 0
		for y := 0; y < height; y++ {
			for x := 0; x < 1236; x++ {
				r, g, b, a := im.At(x, y).RGBA()
				if a != 65535 || r != g || g != b || (r != 0 && r != 65535) {
					t.Fatal(name)
				}
				if r == 0 {
					if name != "menu" && x >= 1020 && x < 1054 {
						t.Fatal(name, "status overlaps refresh margin")
					}
					black++
				}
			}
		}
		if black < 1000 || black > 1236*height/2 {
			t.Fatal(name, black)
		}
	}
}

func TestMissingApplication(t *testing.T) {
	old := apps[0]
	defer func() { apps[0] = old }()
	apps[0].file = t.TempDir() + "/missing"
	if run(0) != "missing" {
		t.Fatal("missing scriptlet")
	}
}

func TestCardSelection(t *testing.T) {
	if button(190, 90) != 6 || cardButton(300, 1400) != 3 || cardButton(960, 1400) != 4 || cardButton(618, 1400) != -1 {
		t.Fatal("controls")
	}
	p := cardPage{rows: [3]string{"visible", "hidden", "unknown"}}
	initial := p.rows
	for i := range initial {
		if cardButton(600, 490+i*240) != i || cardButton(600, 610+i*240) != -1 {
			t.Fatal(i)
		}
		p.toggle(i)
	}
	if p.rows != [3]string{"hide", "show", "unknown"} {
		t.Fatal(p.rows)
	}
	for i := range initial {
		p.toggle(i)
	}
	if p.rows != initial {
		t.Fatal("undo")
	}
}

func TestCardApply(t *testing.T) {
	t.Chdir(t.TempDir())
	script := `case "$1:$2" in
 status:bt) if [ -e done ]; then echo hidden; else echo visible; fi ;;
 status:mapper) echo hidden ;;
 status:ko) echo visible ;;
 hide:bt) touch done ;;
 show:mapper) exit 1 ;;
 hide:ko) touch unexpected ;;
 esac`
	if err := os.WriteFile("cards.sh", []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	var p cardPage
	p.load()
	for i := range p.rows {
		p.toggle(i)
	}
	p.apply()
	if p.notice != "problem" || p.rows != [3]string{"hidden", "hidden", "visible"} {
		t.Fatal(p)
	}
	if _, err := os.Stat("unexpected"); !os.IsNotExist(err) {
		t.Fatal("continued after error")
	}
}
