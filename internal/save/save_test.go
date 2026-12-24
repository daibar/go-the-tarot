package save

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The same file is read by web/reading.test.js, which expects the same of it.
func fixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/save.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestList(t *testing.T) {
	rs, err := List(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rs {
		got = append(got, r.Spread)
	}
	if s := strings.Join(got, " "); s != "celtic worldbuilding three freeform" {
		t.Fatalf("listed %s", s)
	}
	if r := rs[0]; r.Turned != 4 || r.Query != `What now? <&> "café"` || r.Journal != "two\nlines" || r.Cards[1] != 156 {
		t.Errorf("read %+v", r)
	}
}

func TestPutUpdatesAndKeepsTheRest(t *testing.T) {
	b := fixture(t)
	rs, _ := List(b)
	r := rs[2] // the three card reading
	r.Turned = 2
	b, err := Put(b, r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"extra":{"kept":true}`) {
		t.Error("a reading this version can't open was lost")
	}
	rs, _ = List(b)
	if len(rs) != 4 || rs[0].At != r.At || rs[0].Turned != 2 {
		t.Errorf("after Put: %+v", rs)
	}
}

func TestBadSavesAreNotTouched(t *testing.T) {
	good := Reading{At: Now(), Spread: "three", Cards: []int{1, 2, 3}}
	for _, text := range []string{"{", "[]", `{"v":2,"readings":[]}`, `{"readings":[]}`} {
		path := filepath.Join(t.TempDir(), "save.json")
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		s := &Store{Path: path}
		if err := s.Put(good); err == nil {
			t.Errorf("wrote over %s", text)
		}
		if b, _ := os.ReadFile(path); string(b) != text {
			t.Errorf("%s became %s", text, b)
		}
	}
}

func TestValid(t *testing.T) {
	ok := Reading{At: "x", Spread: "three", Cards: []int{1, 2, 3}, Turned: 3}
	if !ok.Valid() {
		t.Error("a good reading was refused")
	}
	for name, change := range map[string]func(*Reading){
		"no name":        func(r *Reading) { r.At = "" },
		"spread":         func(r *Reading) { r.Spread = "nine" },
		"too few":        func(r *Reading) { r.Cards = r.Cards[:2] },
		"card 0":         func(r *Reading) { r.Cards = []int{0, 1, 2} },
		"card 157":       func(r *Reading) { r.Cards = []int{157, 1, 2} },
		"turned":         func(r *Reading) { r.Turned = 4 },
		"no counts":      func(r *Reading) { r.Spread, r.Cards = "worldbuilding", make([]int, 4) },
		"empty freeform": func(r *Reading) { r.Spread, r.Cards, r.Turned = "freeform", nil, 0 },
	} {
		r := ok
		change(&r)
		if r.Valid() {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestStore(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "new", "save.json")}
	if rs, err := s.List(); err != nil || len(rs) != 0 {
		t.Fatalf("an empty store: %v, %v", rs, err)
	}
	for i := 0; i < most+5; i++ {
		if err := s.Put(Reading{At: strings.Repeat("a", i+1), Spread: "freeform", Cards: []int{i + 1}, Turned: 1}); err != nil {
			t.Fatal(err)
		}
	}
	rs, err := s.List()
	if err != nil || len(rs) != most || rs[0].Cards[0] != most+5 {
		t.Errorf("%d readings, first %+v, %v", len(rs), rs[0], err)
	}
}
