//go:build js && wasm

// Command web is the card table for the browser. The pages (web/) own the
// deck, the words, the save and the drawing of glyphs; this is the picture.
package main

import (
	"syscall/js"

	"github.com/daibar/go-the-tarot/internal/scene"
)

func main() {
	s := &scene.Scene{}
	var cells js.Value
	rect := func(v js.Value) scene.Rect {
		return scene.Rect{X: v.Index(0).Float(), Y: v.Index(1).Float(), W: v.Index(2).Float(), H: v.Index(3).Float()}
	}
	// places({spread, trumps, courts, n, tall})
	places := func(v js.Value) []scene.Slot {
		return scene.Places(v.Get("spread").String(), v.Get("trumps").Int(), v.Get("courts").Int(),
			v.Get("n").Int(), v.Get("tall").Bool())
	}
	fns := map[string]func(a []js.Value) any{
		// resize(cols, rows, aspect, table, hand) gives the array frame fills
		"resize": func(a []js.Value) any {
			s.Resize(a[0].Int(), a[1].Int(), a[2].Float(), rect(a[3]), rect(a[4]))
			cells = js.Global().Get("Uint8Array").New(len(s.Cells))
			return cells
		},
		"frame": func(a []js.Value) any {
			moving := s.Frame(a[0].Float())
			js.CopyBytesToJS(cells, s.Cells)
			return moving
		},
		// lay(places, cards, turned, now, deal)
		"lay": func(a []js.Value) any {
			cards := make([]int, a[1].Length())
			for i := range cards {
				cards[i] = a[1].Index(i).Int()
			}
			s.Lay(places(a[0]), cards, a[2].Int(), a[3].Float(), a[4].Bool())
			return nil
		},
		"add":  func(a []js.Value) any { s.Add(places(a[0]), a[1].Float()); return nil },
		"turn": func(a []js.Value) any { s.Turn(a[0].Int(), a[1].Int(), a[2].Float()); return nil },
		"hold": func(a []js.Value) any { s.Hold(a[0].Int(), a[1].Float()); return nil },
		"at":   func(a []js.Value) any { return s.At(a[0].Float(), a[1].Float()) },
		// under() says where captions go: [[column, row], ...], width, height
		"under": func([]js.Value) any {
			spots, w, h := s.Under()
			at := make([]any, len(spots))
			for i, p := range spots {
				at[i] = []any{p[0], p[1]}
			}
			return map[string]any{"at": at, "w": w, "h": h}
		},
		"still": func(a []js.Value) any { s.Still = a[0].Bool(); return nil },
	}
	api := map[string]any{}
	for name, f := range fns {
		api[name] = js.FuncOf(func(_ js.Value, a []js.Value) any { return f(a) })
	}
	js.Global().Call("tarotReady", api)
	select {}
}
