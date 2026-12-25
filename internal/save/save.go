// Package save is the one saved state every version of Go the Tarot shares:
// the rich and the simple view, in a terminal (a file) and in a browser
// (localStorage "go-the-tarot:save", read and written by web/reading.js).
// A reading left in one of them carries on in any other.
//
//	{"v": 1, "readings": [{          newest first, at most 50
//	  "at":        when it was dealt, RFC 3339; also what tells readings apart
//	  "spread":    "three", "celtic", "worldbuilding" or "freeform"
//	  "trumps":    worldbuilding only: how many adventure starters, 1-3
//	  "courts":    worldbuilding only: how many NPCs, 1-3
//	  "query":     the question, or ""
//	  "reversals": whether cards may come up reversed
//	  "cards":     in the order of the spread, as assets/number_cards.dat
//	               numbers them: 1-78, and 78 more when reversed.
//	               Worldbuilding: starters, Pentacles, Swords, Cups, Wands,
//	               NPCs; older readings have the NPCs second (NPCsSecond)
//	  "turned":    how many of them have been turned over so far
//	  "journal":   the reader's own note, or ""
//	}]}
//
// Change it here and in web/reading.js, or not at all. A save with another
// "v", or one that can't be read, is left as it is and never written over.
package save

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	version = 1
	most    = 50   // readings kept
	longest = 1000 // cards in a free form reading
)

// Reading is one reading as it is saved.
type Reading struct {
	At        string `json:"at"`
	Spread    string `json:"spread"`
	Trumps    int    `json:"trumps,omitempty"`
	Courts    int    `json:"courts,omitempty"`
	Query     string `json:"query"`
	Reversals bool   `json:"reversals"`
	Cards     []int  `json:"cards"`
	Turned    int    `json:"turned"`
	Journal   string `json:"journal"`
}

// Now names a reading dealt at this moment.
func Now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000000Z07:00") }

// Size is how many cards the reading's spread holds, 0 for a free form one.
func (r Reading) Size() int {
	switch r.Spread {
	case "three":
		return 3
	case "celtic":
		return 10
	case "worldbuilding":
		return r.Trumps + r.Courts + 4
	}
	return 0
}

// NPCsSecond tells a worldbuilding reading from when the NPCs were dealt right
// after the starters: a court card lies where the first Pentacle now goes.
func (r Reading) NPCsSecond() bool {
	if r.Spread != "worldbuilding" || r.Trumps < 0 || r.Trumps >= len(r.Cards) {
		return false
	}
	n := (r.Cards[r.Trumps]-1)%78 + 1
	return n > 22 && (n-23)%14 >= 10
}

// Valid reports whether every version can open the reading.
func (r Reading) Valid() bool {
	switch r.Spread {
	case "three", "celtic":
	case "worldbuilding":
		if r.Trumps < 1 || r.Trumps > 3 || r.Courts < 1 || r.Courts > 3 {
			return false
		}
	case "freeform":
		if len(r.Cards) > longest {
			return false
		}
	default:
		return false
	}
	if n := r.Size(); n > 0 && len(r.Cards) != n {
		return false
	}
	for _, c := range r.Cards {
		if c < 1 || c > 156 {
			return false
		}
	}
	return r.At != "" && len(r.Cards) > 0 && r.Turned >= 0 && r.Turned <= len(r.Cards)
}

type file struct {
	V        int               `json:"v"`
	Readings []json.RawMessage `json:"readings"`
}

func parse(b []byte) (file, error) {
	f := file{V: version}
	if len(bytes.TrimSpace(b)) == 0 {
		return f, nil
	}
	f.V = 0
	if err := json.Unmarshal(b, &f); err != nil {
		return f, fmt.Errorf("the save can't be read: %w", err)
	}
	if f.V != version {
		return f, fmt.Errorf("the save has version %d, and this program knows version %d", f.V, version)
	}
	return f, nil
}

// List gives the readings in a save, newest first, passing over any that
// can't be opened.
func List(b []byte) ([]Reading, error) {
	f, err := parse(b)
	if err != nil {
		return nil, err
	}
	var out []Reading
	for _, raw := range f.Readings {
		var r Reading
		if json.Unmarshal(raw, &r) == nil && r.Valid() {
			out = append(out, r)
		}
	}
	return out, nil
}

// Put adds a reading to a save, or updates it, and moves it to the front.
func Put(b []byte, r Reading) ([]byte, error) {
	if !r.Valid() {
		return nil, errors.New("that reading can't be saved")
	}
	f, err := parse(b)
	if err != nil {
		return nil, err
	}
	raw, err := encode(r)
	if err != nil {
		return nil, err
	}
	all := []json.RawMessage{raw}
	for _, old := range f.Readings {
		var o struct {
			At string `json:"at"`
		}
		if json.Unmarshal(old, &o) == nil && o.At == r.At {
			continue
		}
		if len(all) < most {
			all = append(all, old)
		}
	}
	return encode(file{V: version, Readings: all})
}

func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	err := e.Encode(v)
	return bytes.TrimSpace(buf.Bytes()), err
}

// Store is a save in a file. A nil Store keeps nothing.
type Store struct{ Path string }

// Default is where the terminal versions keep their save.
func Default() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "go-the-tarot", "save.json"), err
}

func (s *Store) read() ([]byte, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

// List gives the saved readings, newest first.
func (s *Store) List() ([]Reading, error) {
	if s == nil {
		return nil, nil
	}
	b, err := s.read()
	if err != nil {
		return nil, err
	}
	return List(b)
}

// Put saves a reading. The file is read again first, so that two programs open
// at once keep each other's readings, and replaced whole, so that it is never
// left half written.
func (s *Store) Put(r Reading) error {
	if s == nil {
		return nil
	}
	b, err := s.read()
	if err != nil {
		return err
	}
	if b, err = Put(b, r); err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing once it has been renamed
	_, err = tmp.Write(append(b, '\n'))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}
