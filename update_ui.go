package main

import (
	"image"
	imagedraw "image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The device has FBInk but no dependency on the desktop fonts used to build the UI.
func renderOffer(version, dir string) bool {
	f, err := os.Open("update.png")
	if err != nil {
		return false
	}
	defer f.Close()
	sheet, err := png.Decode(f)
	if err != nil || len(version) > 14 {
		return false
	}
	button := image.NewGray(image.Rect(0, 0, 600, 120))
	imagedraw.Draw(button, button.Bounds(), sheet, image.Point{}, imagedraw.Src)
	// Center the label and the variable-length number as a single line.
	start := (600 - 248 - 20*len(version)) / 2
	imagedraw.Draw(button, image.Rect(20, 12, 580, 108), image.Black, image.Point{}, imagedraw.Src)
	imagedraw.Draw(button, image.Rect(start, 12, start+232, 108), sheet, image.Pt(32, 12), imagedraw.Src)
	for i, c := range version {
		pos := strings.IndexRune("0123456789.", c)
		if pos < 0 {
			return false
		}
		x := start + 248 + i*20
		imagedraw.Draw(button, image.Rect(x, 27, x+20, 83), sheet, image.Pt(20*pos, 120), imagedraw.Src)
	}
	out, err := os.Create(filepath.Join(dir, "offer.png"))
	if err != nil {
		return false
	}
	err = png.Encode(out, button)
	return out.Close() == nil && err == nil
}

type updateUI struct {
	dir, version string
	ready        chan string
}

func (u *updateUI) show() bool {
	return u.version != "" && draw(filepath.Join(u.dir, "offer"), "32,x=420") == nil
}

func (u *updateUI) install() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	// KPM removes the directory containing the running program.
	for _, state := range []string{"updated", "update-error"} {
		b, err := os.ReadFile(state + ".png")
		if err != nil || os.WriteFile(filepath.Join(u.dir, state+".png"), b, 0600) != nil {
			return
		}
	}
	if draw("updating", "32,x=420") != nil || os.Chdir("/") != nil {
		return
	}
	state := "update-error"
	if installUpdate(kpm, database, dir, u.version) {
		state = "updated"
	}
	draw(filepath.Join(u.dir, state), "32,x=420")
	time.Sleep(2500 * time.Millisecond)
}

func updateHit(offered bool, x, y int) bool {
	return offered && x >= 420 && x < 1020 && y >= 32 && y < 152
}
