package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Linux input_absinfo, ABS_MT_POSITION_X/Y. Only accept native portrait coordinates.
func axis(fd uintptr, code uintptr, max int32) bool {
	var a [6]int32
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, 0x80184540+code, uintptr(unsafe.Pointer(&a)))
	return err == 0 && a[1] == 0 && (a[2] == max || a[2] == max-1)
}

func touch(state string, update *updateUI) int {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		fd := f.Fd()
		if !axis(fd, 53, 1236) || !axis(fd, 54, 1648) {
			f.Close()
			continue
		}
		defer f.Close()
		if syscall.SetNonblock(int(fd), true) != nil {
			return -1
		}
		if _, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, 0x40044590, 1); err != 0 {
			return -1
		}
		if draw("menu", "0") != nil {
			return -1
		}
		var page *cardPage
		offered := false
		var menu layout
		redraw := true
	screenLoop:
		for {
			if page != nil {
				if page.drawRows() != nil {
					return -1
				}
			} else {
				if redraw {
					offered = update.show()
					menu = arrange(available)
					if menu.draw() != nil {
						return -1
					}
					redraw = false
				}
				if draw(state, "410") != nil {
					return -1
				}
			}
			// Closing the descriptor releases EVIOCGRAB even on process exit.
			end := time.Now().Add(45 * time.Second)
			var e [16]byte // 32-bit ARM input_event
			active := false
			x, y := -1, -1
			for time.Now().Before(end) {
				n, err := syscall.Read(int(fd), e[:])
				if err == syscall.EAGAIN {
					if page == nil && !active && update.ready != nil {
						select {
						case v := <-update.ready:
							update.ready = nil
							if v != "" && renderOffer(v, update.dir) {
								update.version = v
								offered = update.show()
							}
						default:
						}
					}
					time.Sleep(15 * time.Millisecond)
					continue
				}
				if err != nil || n != 16 {
					return -1
				}
				if e[8] == 0 && e[10] == 3 {
					return -1
				}
				if e[8] != 3 {
					continue
				}
				v := int(int32(binary.LittleEndian.Uint32(e[12:])))
				switch e[10] {
				case 47:
					if v != 0 {
						return -1
					}
				case 57:
					if v >= 0 {
						active = true
						x, y = -1, -1
					} else if active {
						active = false
						if page != nil {
							switch i := cardButton(x, y); i {
							case 0, 1, 2, 3:
								page.toggle(i)
							case 4:
								redraw = true
								page = nil
								if draw("menu", "0") != nil {
									return -1
								}
							case 5:
								page.apply()
							default:
								continue
							}
							continue screenLoop
						}
						if updateHit(offered, x, y) {
							return updateButton
						}
						if i := menu.target(button(x, y)); i >= 0 {
							if i == 6 {
								page = &cardPage{notice: "choose"}
								page.load()
								if draw("cards", "0") != nil {
									return -1
								}
								continue screenLoop
							}
							if i == 4 {
								state = probe()
								continue screenLoop
							}
							return i
						}
					}
				case 53:
					x = v
				case 54:
					y = v
				}
			}
			return -1
		}
	}
	return -1
}
