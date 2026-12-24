package main

import (
	"fmt"
	"strconv"
	"strings"
)

// menuItem is one selectable line: a label and what it means.
type menuItem struct {
	label string
	blurb string
}

// menu draws a highlighted list and returns the index chosen. The arrows and
// the vi keys move, Enter chooses, a number jumps straight to an entry, and q
// backs out — which is what the false second return means.
//
// Without a terminal it prints the list and reads a number, so piped input and
// scripts still work.
func (t *term) menu(title string, items []menuItem, hints string) (int, bool) {
	if len(items) == 0 {
		return 0, false
	}
	at := 0
	for {
		if !t.raw {
			t.print("\n" + title + "\n\n")
			for i, it := range items {
				t.print(fmt.Sprintf("  %d) %-14s %s\n", i+1, it.label, it.blurb))
			}
			t.print("  q) Quit\n")
			choice, ok := t.askKey("\n Choice: ")
			if !ok || choice == keyQuit || choice == keyEsc {
				return 0, false
			}
			if n, err := strconv.Atoi(choice); err == nil && n >= 1 && n <= len(items) {
				return n - 1, true
			}
			t.print(" Pick a number from the list, or q.\n")
			continue
		}

		t.clear()
		t.print("\n " + title + "\n\n")
		for i, it := range items {
			line := fmt.Sprintf("  %d) %-14s %s", i+1, it.label, it.blurb)
			if i == at {
				t.print("\x1b[7m" + fit(line, t.cols-1) + "\x1b[0m\n")
				continue
			}
			t.print(strings.TrimRight(line, " ") + "\n")
		}
		t.print("  q) Quit\n")
		t.statusBar(" " + hints)

		key, ok, resized := t.keyOrResize()
		key = t.asMenu(key)
		if resized {
			continue
		}
		if !ok || key == keyQuit || key == keyEsc {
			return 0, false
		}
		switch key {
		case keyDown, "j":
			at = min(at+1, len(items)-1)
		case keyUp, "k":
			at = max(at-1, 0)
		case "g", keyHome:
			at = 0
		case "G", keyEnd:
			at = len(items) - 1
		case keyEnter, keyRight, "l", " ":
			return at, true
		default:
			if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(items) {
				return n - 1, true
			}
		}
	}
}

const menuKeys = "arrows or j/k move · enter chooses · a number jumps · m start menu · q quits"

// startMenu is the start menu, ready to print. Go the Dice and Sols Interactive draw the
// same one: the same words, look and keys.
func startMenu(name, about string, pick, cols, rows int) string {
	top, left := max(1, rows/2-5), max(2, cols/2-12)
	var sb strings.Builder
	sb.WriteString("\x1b[0m\x1b[2J")
	at := func(row, col int, style, text string) {
		text = text[:min(len(text), max(cols-col, 0))]
		fmt.Fprintf(&sb, "\x1b[%d;%dH%s%s\x1b[0m", row, col, style, text)
	}
	at(top, left, "\x1b[1;38;5;255m", strings.ToUpper(name))
	at(top+1, left, "\x1b[38;5;245m", about)
	for i, item := range []string{"Simple   s ", "Rich     r ", "Quit     q "} {
		if i == pick {
			at(top+3+i, left, "\x1b[7;1m", " > "+item)
		} else {
			at(top+3+i, left, "", "   "+item)
		}
	}
	at(top+7, left, "\x1b[38;5;240m", "up/down + enter, or s / r / q")
	if cols < 60 || rows < 20 {
		at(top+9, left, "\x1b[38;5;180m", "Rich needs a bigger window")
	}
	return sb.String()
}

// start asks which version to open, Simple unless told otherwise. It returns
// false if the reader quits.
func (u *ui) start() bool {
	at := 0
	for {
		fmt.Print(startMenu("Go the Tarot", "a card table at night, in text", at, u.t.cols, u.t.rows))
		key, ok, resized := u.t.keyOrResize()
		if resized {
			continue
		}
		if !ok {
			return false
		}
		switch key {
		case keyEnter, " ":
			key = []string{"s", "r", keyQuit}[at]
		case keyDown, "j":
			at = (at + 1) % 3
		case keyUp, "k":
			at = (at + 2) % 3
		}
		switch key {
		case "s", "r":
			u.rich = key == "r"
			u.t.clear()
			return true
		case keyQuit, keyEsc:
			return false
		}
	}
}
