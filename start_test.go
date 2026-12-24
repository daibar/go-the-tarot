package main

import (
	"bufio"
	"strings"
	"testing"
)

func startUI(keys string) *ui {
	return &ui{t: &term{in: bufio.NewReader(strings.NewReader(keys)), raw: true, rows: 24, cols: 80}}
}

func TestStartMenu(t *testing.T) {
	for _, tc := range []struct {
		keys     string
		ok, rich bool
	}{
		{"\r", true, false}, {"s", true, false}, {"r", true, true}, {"q", false, false},
		{"j\r", true, true}, {"jj\r", false, false}, {"jk\r", true, false},
	} {
		u := startUI(tc.keys)
		if ok := u.start(); ok != tc.ok || u.rich != tc.rich {
			t.Errorf("start after %q = %v, rich %v; want %v, %v", tc.keys, ok, u.rich, tc.ok, tc.rich)
		}
	}
	if s := startMenu("Go the Tarot", "", 0, 40, 12); !strings.Contains(s, "bigger window") {
		t.Error("a small window should say Rich needs a bigger one")
	}
}

func TestMenuKeyLeavesForTheStartMenu(t *testing.T) {
	u := startUI("m")
	if _, ok := chooseMode(u); ok || !u.t.toStart {
		t.Errorf("m at the readings menu: ok %v, toStart %v", ok, u.t.toStart)
	}
	// where a key types rather than steers, m is only a letter
	u = startUI("moon\r")
	if s, ok := u.t.askText(""); !ok || s != "moon" || u.t.toStart {
		t.Errorf("typing a question gave %q, %v, toStart %v", s, ok, u.t.toStart)
	}
}

func TestCarryingOnRemembersTheReading(t *testing.T) {
	u, r := startUI(""), &Reading{}
	if got, ok := u.past(plan{again: r}); !ok || got != r || u.now != r {
		t.Error("the reading under way should still be known, to change version again")
	}
}
