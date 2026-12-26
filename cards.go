package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

var cardIDs = [...]string{"bt", "mapper", "ko", "jobman"}

type cardPage struct {
	rows   [len(cardIDs)]string
	notice string
}

func cardCommand(action, id string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "/bin/sh", "./cards.sh", action, id).Output()
	if err != nil {
		return "error"
	}
	return strings.TrimSpace(string(output))
}

func (p *cardPage) load() {
	for i, id := range cardIDs {
		state := cardCommand("status", id)
		switch state {
		case "visible", "hidden", "missing", "unknown", "corrupt", "removed":
			p.rows[i] = state
		default:
			p.rows[i] = "error"
		}
	}
}

func (p *cardPage) toggle(i int) {
	switch p.rows[i] {
	case "visible":
		p.rows[i] = "hide"
	case "hide":
		p.rows[i] = "visible"
	case "hidden":
		p.rows[i] = "show"
	case "show":
		p.rows[i] = "hidden"
	}
	p.notice = "choose"
}

func (p *cardPage) apply() {
	for i, action := range p.rows {
		if action != "hide" && action != "show" {
			continue
		}
		p.notice = "saved"
		if cardCommand(action, cardIDs[i]) != "" {
			p.notice = "problem"
			break
		}
	}
	p.load()
}

func (p *cardPage) drawRows() error {
	for i, id := range cardIDs {
		if err := draw(id+"-"+p.rows[i], strconv.Itoa(380+210*i)); err != nil {
			return err
		}
	}
	return draw(p.notice, "1220")
}

func cardButton(x, y int) int {
	if x < 58 || x > 1178 {
		return -1
	}
	if y >= 380 && y < 1220 && (y-380)%210 < 200 {
		return (y - 380) / 210
	}
	if y >= 1400 && y <= 1560 {
		if x <= 580 {
			return 4
		}
		if x >= 656 {
			return 5
		}
	}
	return -1
}
