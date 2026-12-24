// Package scene paints a card table at night as a grid of coloured characters,
// in the manner of Go the Dice, whose table, sky and candles these are.
//
// The still parts (hills, pines, grass, the table) are worked out once per
// size. Every frame then lights them, lays the cards over them, and picks a
// character for each cell: strokes along edges, a texture for each surface,
// and denser marks where the picture is brighter.
package scene

import "math"

const (
	tilt   = 1.12 // how far the view looks down, in radians
	tableH = 1.1  // height of the table
	trim   = 0.24 // from the edge of the cloth to its trim

	// ramp runs from the faintest mark to the heaviest.
	ramp = " .`':,;~-+=*ox%#&@"
)

type vec [3]float64

func (a vec) add(b vec) vec     { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec) sub(b vec) vec     { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a vec) mul(k float64) vec { return vec{a[0] * k, a[1] * k, a[2] * k} }
func (a vec) dot(b vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a vec) unit() vec         { return a.mul(1 / math.Sqrt(a.dot(a))) }

var (
	sinT, cosT = math.Sincos(tilt)
	upScr      = vec{0, sinT, cosT}
	moonDir    = vec{-0.42, 0.50, 0.92}.unit()
	moonCol    = vec{0.70, 0.80, 0.77}
	fireCol    = vec{0.95, 0.76, 0.54}
	dusk       = vec{0.045, 0.060, 0.075} // light from nowhere in particular
)

// what a cell is made of
const (
	mSky = iota
	mFar // hills and pines, dark against the sky
	mGrass
	mStone
	mBrick
	mCloth
	mTrim
	mWax
)

type ground struct {
	m    uint8
	ch   byte // a fixed character, or 0 to choose one by light
	p, n vec
	c    vec
	h    float64 // noise that belongs to this cell
	moon float64 // how much light arrives from the moon
	fire [4]float64
}

type candle struct {
	at   vec // the flame
	c, r int // and its cell
	lit  float64
}

// Rect is a part of the screen, in cells.
type Rect struct{ X, Y, W, H float64 }

// Scene is one table under one moon.
type Scene struct {
	Cols, Rows int
	Cells      []byte // character, red, green, blue for each cell
	Still      bool   // no animation, for people who asked for less motion

	asp        float64 // cell height over width
	open, hand Rect    // where the table goes, and where a held card goes
	unit       float64 // cells across for one unit of the table
	cx, cy     float64 // the middle of the cloth on screen
	bx, by     float64 // half the cloth
	hor        int
	mx, my, mr float64 // moon, in cells across
	grid       []ground
	fires      []candle

	slots []Slot
	cards []*card
	held  int // the card held up, or -1
	now   float64
}

func hash(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffff) / 65535
}

func noise(x, y float64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	i, j := int(fx), int(fy)
	x, y = x-fx, y-fy
	x, y = x*x*(3-2*x), y*y*(3-2*y)
	a, b := hash(i, j), hash(i+1, j)
	c, d := hash(i, j+1), hash(i+1, j+1)
	return a + (b-a)*x + (c-a)*y + (a-b-c+d)*x*y
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func lum(c vec) float64 { return 0.3*c[0] + 0.55*c[1] + 0.15*c[2] }

// Resize sets the grid of cells. The table is laid out inside open, and a held
// card inside hand; the scene carries on behind whatever covers the rest.
func (s *Scene) Resize(cols, rows int, aspect float64, open, hand Rect) {
	s.Cols, s.Rows, s.asp = max(cols, 8), max(rows, 6), aspect
	s.Cells = make([]byte, s.Cols*s.Rows*4)
	fit := func(r Rect) Rect {
		r.X, r.Y = clamp(r.X, 0, float64(s.Cols)-6), clamp(r.Y, 0, float64(s.Rows)-5)
		r.W = clamp(r.W, 6, float64(s.Cols)-r.X)
		r.H = clamp(r.H, 5, float64(s.Rows)-r.Y)
		return r
	}
	s.open, s.hand = fit(open), fit(hand)
	s.place()
}

// place fits the cloth round the cards and the screen round the cloth.
func (s *Scene) place() {
	if s.Cols == 0 {
		return
	}
	// how far the cards reach from the middle
	ex, ey := cardW/2, cardH/2
	for _, l := range s.slots {
		w, h := cardW/2, cardH/2
		if l.Across {
			w, h = h, w
		}
		ex, ey = math.Max(ex, math.Abs(l.X)+w), math.Max(ey, math.Abs(l.Y)+h)
	}
	w, h := s.open.W, s.open.H*s.asp
	rim := 0.85
	if w < h { // upright screens have no width to spare
		rim = 0.42
	}
	bx, by := ex+0.55, ey+0.5
	sky := 0.24 * h
	tall := func() float64 { return (by+rim)*2*sinT + 0.5*tableH*cosT }
	s.unit = math.Min(w/2/(bx+rim+0.05), (h-sky)/tall())
	// spare room goes to the cloth, within reason
	bx = clamp(w/2/s.unit-rim-0.05, bx, bx*1.5+1)
	by = clamp(((h-sky)/s.unit-0.5*tableH*cosT)/2/sinT-rim, by, by*1.25)
	s.bx, s.by = bx, by
	s.cx = s.open.X + w/2
	top := s.open.Y*s.asp + sky + ((h-sky)-s.unit*tall())*0.4
	s.cy = top + s.unit*(by+rim)*sinT
	s.hor = int(clamp(top/s.asp-math.Max(2, 0.03*float64(s.Rows)), 3, float64(s.Rows)))
	s.mr = math.Min(w*0.2, float64(s.hor)*s.asp*0.42)
	s.mx, s.my = s.cx, math.Max(s.mr+s.asp, float64(s.hor)*s.asp*0.47)
	s.paint(rim)
}

func (s *Scene) cell(c, r int) *ground { return &s.grid[r*s.Cols+c] }

// project gives the place on screen, in cells across from the left and top.
func (s *Scene) project(p vec) (float64, float64) {
	return s.cx + p[0]*s.unit, s.cy - p.dot(upScr)*s.unit
}

func (s *Scene) paint(rim float64) {
	s.grid = make([]ground, s.Cols*s.Rows)
	bx, by := s.bx, s.by
	ax, ay := bx+rim, by+rim // the table
	thin := 0.55 / s.unit    // half a cell on the table
	ty := s.asp * thin / sinT
	for r := 0; r < s.Rows; r++ {
		for c := 0; c < s.Cols; c++ {
			g := s.cell(c, r)
			g.h = hash(c, r)
			if r < s.hor {
				continue
			}
			x := (float64(c) + 0.5 - s.cx) / s.unit
			v := (s.cy - (float64(r)+0.5)*s.asp) / s.unit
			y := v / sinT
			g.p, g.n = vec{x, y, 0}, vec{0, 0, 1}
			fx, fy := math.Abs(x), math.Abs(y)
			switch {
			case fx < bx && fy < by:
				g.m, g.c = mCloth, vec{0.21, 0.17, 0.33}
				ex, ey := bx-fx, by-fy
				if ex < trim && ex > trim-2.2*thin && ey > trim-2.2*ty {
					g.m, g.ch = mTrim, '|'
				} else if ey < trim && ey > trim-2.2*ty && ex > trim-2.2*thin {
					g.m, g.ch = mTrim, '='
				}
				if g.m == mTrim {
					g.c = vec{0.62, 0.48, 0.22}
				}
				g.c = g.c.mul(0.7 + 0.6*noise(x*1.1+9, y*1.4)) // the nap of the velvet
			case fx < ax && fy < ay:
				g.m = mStone
				g.c = vec{0.36, 0.38, 0.42}.mul(0.65 + 0.7*noise(x*2.3, y*2.3))
				if fy < by {
					if math.Abs(math.Mod(y+50, 1.7)-0.85) < ty {
						g.ch = '_'
					}
				} else if math.Abs(math.Mod(x+50, 1.9)-0.95) < thin {
					g.ch = '|'
				}
				if ay-fy < 2*ty && y < 0 {
					g.ch = '='
				}
				if g.ch == 0 && hash(c/3+7, r) > 0.93 {
					g.ch = "~/\\,"[int(g.h*3.99)] // cracks
				}
			case fx < ax && y < 0 && v > -ay*sinT-tableH*cosT:
				z := (v + ay*sinT) / cosT
				g.m = mBrick
				g.p, g.n = vec{x, -ay, z}, vec{0, -1, 0}
				g.c = vec{0.30, 0.31, 0.36}.mul(0.7 + 0.6*noise(x*3, z*5))
				off := float64(int(-z/0.43)%2) * 0.7
				if math.Mod(-z, 0.43)*cosT*s.unit < s.asp {
					g.ch = '_'
				} else if math.Mod(x+50+off, 1.4) < 2*thin {
					g.ch = '|'
				}
			default:
				g.m = mGrass
				g.p = vec{x, (v + tableH*cosT) / sinT, -tableH}
				n := noise(x*0.7+3, y*0.9)
				g.c = vec{0.20, 0.27, 0.20}.mul(0.45 + 0.9*n)
				if n > 0.7 {
					g.c = vec{0.29, 0.30, 0.23}.mul(n)
				}
				// the table keeps the moon off the grass right beside it
				if d := math.Max(fx-ax, -ay-g.p[1]); d < 0.5 && y < ay {
					g.c = g.c.mul(0.35 + 1.3*math.Max(d, 0))
				}
			}
		}
	}
	s.skyline()
	s.candles(rim)
	for i := range s.grid {
		g := &s.grid[i]
		if g.m < mGrass {
			continue
		}
		g.moon = math.Max(0, g.n.dot(moonDir)) * 0.62
		for k, f := range s.fires {
			g.fire[k] = reach(f.at, g.p, g.n)
		}
	}
}

// skyline cuts hills and pines out of the bottom of the sky.
func (s *Scene) skyline() {
	w := float64(s.Cols)
	base := float64(s.hor) * s.asp
	big := clamp(base*0.6, 6, 44) // height of the tallest pines
	for r := 0; r < min(s.hor, s.Rows); r++ {
		for c := 0; c < s.Cols; c++ {
			x, h := float64(c)+0.5, base-(float64(r)+0.5)*s.asp
			g := s.cell(c, r)
			if h < big*(0.16+0.16*noise(x*0.05, 4)) {
				g.m, g.ch, g.c = mFar, ".:,"[int(g.h*2.99)], vec{0.07, 0.09, 0.10}
			}
			// pines in front, thick at the sides and low in the middle
			for k := 0; k < 2; k++ {
				gap := 7.5 - 2.5*float64(k)
				i := math.Floor(x / gap)
				for j := i - 1; j <= i+1; j++ {
					q := hash(int(j)+100, k+20)
					tx := (j + 0.2 + 0.6*q) * gap
					edge := math.Abs(tx-w/2) / (w / 2)
					th := big * (0.2 + 0.45*edge*edge + 0.25*q) * (1 - 0.35*float64(k))
					if h > th {
						continue
					}
					half := (th-h)*0.22 + math.Mod(th-h, 4.2)/4.2*1.5
					if dx := x - tx; math.Abs(dx) < half {
						g.m, g.ch = mFar, "^:;"[int(g.h*2.99)]
						g.c = vec{0.09, 0.13, 0.125}.mul(0.8 + 0.5*q + 0.3*float64(k))
						if math.Abs(dx) > half-1 {
							g.ch = '/'
							if dx > 0 {
								g.ch = '\\'
							}
							g.c = g.c.mul(1.6)
						}
					}
				}
			}
		}
	}
}

func (s *Scene) candles(rim float64) {
	s.fires = s.fires[:0]
	for i, k := range [][3]float64{{-1, 1, 1.5}, {1, 1, 1.15}, {-1, -1, 0.75}, {1, -1, 1.0}} {
		foot := vec{k[0] * (s.bx + rim*0.5), k[1] * (s.by + rim*0.5), 0}
		x, y0 := s.project(foot)
		_, y1 := s.project(foot.add(vec{0, 0, k[2]}))
		half := math.Max(1, s.unit*math.Min(0.17, rim*0.3))
		for r := int(y1 / s.asp); r <= int(y0/s.asp); r++ {
			for c := int(x - half); c <= int(x+half); c++ {
				if r < 0 || r >= s.Rows || c < 0 || c >= s.Cols {
					continue
				}
				g := s.cell(c, r)
				u := (float64(c) + 0.5 - x) / half
				g.m, g.n, g.p = mWax, vec{u, -1, 0.2}.unit(), foot
				melt := clamp(1-(float64(r)*s.asp-y1)/(y0-y1+1), 0, 1)
				g.c = vec{0.80, 0.68, 0.48}.mul(0.35 + 0.65*melt)
				g.ch = "|:;"[int(hash(c, r+i)*2.99)]
				if r == int(y0/s.asp) {
					g.ch = '_'
				}
			}
		}
		s.fires = append(s.fires, candle{at: foot.add(vec{0, 0, k[2] + 0.35}), c: int(x), r: int(y1/s.asp) - 1})
	}
}

// reach is how strongly a candle at f lights a surface at p that faces n.
func reach(f, p, n vec) float64 {
	to := f.sub(p)
	d2 := to.dot(to)
	k := n.dot(to) / math.Sqrt(d2)
	if k <= 0 || d2 > 81 {
		return 0
	}
	return (0.25 + 0.75*k) * 2.2 / (1 + 0.42*d2) * (1 - d2/81)
}

// put stores a cell. The colour is lifted, since a thin stroke covers little
// of its cell.
func (s *Scene) put(c, r int, ch byte, col vec) {
	i := (r*s.Cols + c) * 4
	s.Cells[i] = ch
	for k := 0; k < 3; k++ {
		v := col[k] * 1.55
		v /= 1 + 0.35*v // bright parts roll off instead of clipping
		s.Cells[i+1+k] = byte(clamp(v*255+6, 0, 255))
	}
}

// Text writes words into the picture, for a terminal, which has nowhere else
// to put them.
func (s *Scene) Text(c, r int, text string, red, green, blue byte) {
	for _, ch := range []byte(text) {
		if c >= 0 && c < s.Cols && r >= 0 && r < s.Rows {
			copy(s.Cells[(r*s.Cols+c)*4:], []byte{ch, red, green, blue})
		}
		c++
	}
}

// dim darkens the whole picture.
func (s *Scene) dim(k float64) {
	for i := 0; i < len(s.Cells); i += 4 {
		for j := 1; j < 4; j++ {
			s.Cells[i+j] = byte(float64(s.Cells[i+j]) * k)
		}
	}
}

// light is what falls on a cell of the table at this moment.
func (s *Scene) light(g *ground, moon vec) vec {
	in := dusk.add(moon.mul(g.moon))
	for k := range g.fire {
		if g.fire[k] > 0 {
			in = in.add(fireCol.mul(g.fire[k] * s.fires[k].lit))
		}
	}
	return in
}

// Frame paints the moment t, in seconds. It reports whether anything but the
// weather and the candles is moving.
func (s *Scene) Frame(t float64) bool {
	s.now = t
	for i := range s.fires {
		q := float64(i)*7.3 + 1
		s.fires[i].lit = 0.86 + 0.22*(noise(t*5.5+q, q)-0.5) + 0.12*(noise(t*14, q+3)-0.5)
	}
	moon := moonCol.mul(0.82 + 0.3*noise(t*0.12, 40)) // clouds passing over the moon
	s.backdrop(t, moon)
	return s.drawCards(moon)
}

func (s *Scene) backdrop(t float64, moon vec) {
	for r := 0; r < s.Rows; r++ {
		for c := 0; c < s.Cols; c++ {
			g := s.cell(c, r)
			switch g.m {
			case mSky:
				s.sky(c, r, g, t)
				continue
			case mFar:
				x, y := float64(c)-s.mx, float64(r)*s.asp-s.my
				s.put(c, r, g.ch, g.c.mul(1+1.6*math.Exp(-math.Hypot(x, y)/s.mr*0.9)))
				continue
			}
			in := s.light(g, moon)
			if g.m == mBrick { // turned from the moon: only what the grass throws back
				in = in.add(moon.mul(0.42)).add(fireCol.mul(0.30 * s.fires[2].lit))
			}
			col := vec{g.c[0] * in[0], g.c[1] * in[1], g.c[2] * in[2]}
			b := lum(col)
			ch := g.ch
			switch {
			case g.m == mGrass:
				wind := noise(float64(c)*0.05-t*0.5, float64(r)*0.09) - 0.5 + (g.h-0.5)*0.9
				switch {
				case g.h > 0.86 || b < 0.012:
					ch = " .,"[int(hash(r, c)*2.99)]
				case wind > 0.17:
					ch = '/'
				case wind < -0.2:
					ch = '\\'
				default:
					ch = "|',|"[int(hash(r, c)*3.99)]
				}
				col = col.mul(1.5)
			case g.m == mCloth:
				// woven threads, closer together where there is more light
				v := int(clamp((clamp(b*8, 0, 1)*0.75+g.h*0.25)*5.99, 0, 5))
				ch = " .:;=*"[v]
				if (c+r)&1 == 1 {
					ch = " `.:~+"[v]
				}
				col = col.mul(1.9)
			case ch == 0:
				v := clamp(math.Sqrt(b)*1.25+(g.h-0.5)*0.2, 0, 1)
				ch = ramp[int(v*float64(len(ramp)-1)*0.8)]
				col = col.mul(1.25)
			case g.m == mStone || g.m == mBrick:
				col = col.mul(0.6)
			default:
				col = col.mul(1.4)
			}
			if lum(col) < 0.008 {
				ch = ' '
			}
			s.put(c, r, ch, col)
		}
	}
	s.flames(t)
}

func (s *Scene) sky(c, r int, g *ground, t float64) {
	x, y := float64(c)+0.5, (float64(r)+0.5)*s.asp
	dx, dy := (x-s.mx)/s.mr, (y-s.my)/s.mr
	d := math.Hypot(dx, dy)
	cloud := noise(x*0.035-t*0.10, y*0.085+3)*0.62 + noise(x*0.10-t*0.19, y*0.2)*0.38
	cloud = clamp((cloud-0.50)*3.2, 0, 1)
	if d < 1 {
		z := math.Sqrt(1 - d*d)
		// seas and craters
		sea := noise(dx*2.1+7, dy*2.1+z)*0.6 + noise(dx*5+1, dy*5)*0.4
		v := 0.62 + 0.45*z - 0.50*clamp((sea-0.45)*2.6, 0, 1)
		for i := 0; i < 7; i++ {
			a, q := float64(i)*2.4, 0.25+0.6*hash(i, 9)
			k := math.Hypot(dx-q*math.Cos(a), dy-q*math.Sin(a)) / (0.07 + 0.11*hash(i, 8))
			if k < 1 {
				v -= 0.16
			} else if k < 1.35 {
				v += 0.13
			}
		}
		v = clamp(v*(1-0.45*cloud), 0.06, 1)
		s.put(c, r, ramp[2+int(clamp(v+(g.h-0.5)*0.1, 0, 1)*float64(len(ramp)-3))], moonCol.mul(0.22+1.05*v))
		return
	}
	glow := math.Exp(-(d-1)*2.1) * 0.42
	col := vec{0.020, 0.036, 0.050}.add(moonCol.mul(glow * 0.5))
	if cloud > 0.04 {
		col = col.add(vec{0.08, 0.13, 0.14}.mul(cloud * (0.35 + 3*glow)))
		v := clamp(cloud*0.55+glow*0.5+(g.h-0.5)*0.22, 0, 1)
		s.put(c, r, " .-~=+*"[int(v*6.99)], col)
		return
	}
	if g.h > 0.985 {
		tw := 0.35 + 0.65*noise(t*1.7+g.h*4000, 2)
		s.put(c, r, ".+*'"[int(hash(r, c)*3.99)], vec{0.62, 0.76, 0.74}.mul(tw))
		return
	}
	if v := glow + (g.h-0.5)*0.22; v > 0.05 {
		s.put(c, r, " .`:;"[int(clamp(v*9, 0, 4))], col)
		return
	}
	s.put(c, r, ' ', col)
}

// flames adds what burns: the candles, and fireflies over the grass.
func (s *Scene) flames(t float64) {
	set := func(c, r int, ch byte, col vec) {
		if c >= 0 && c < s.Cols && r >= 0 && r < s.Rows {
			s.put(c, r, ch, col)
		}
	}
	tall := max(2, int(s.unit*0.5/s.asp))
	for i, f := range s.fires {
		for k := 0; k <= tall; k++ {
			sway := int(math.Round((noise(t*4+float64(i)*9, 5) - 0.5) * 2.4 * float64(k) / float64(tall)))
			ch, col := byte('('), vec{1, 0.86, 0.45}
			switch k {
			case tall:
				ch, col = '\'', vec{1, 0.45, 0.12}
			case 0:
				ch, col = 'V', vec{0.6, 0.5, 0.9}
			case tall - 1:
				ch, col = '^', vec{1, 0.66, 0.22}
			default:
				set(f.c+sway+1, f.r-k, ')', col.mul(f.lit))
			}
			set(f.c+sway, f.r-k, ch, col.mul(f.lit*1.2))
		}
	}
	for i := 0; i < 14; i++ {
		q := float64(i)
		glow := noise(t*0.9+q*11, 6)*2.4 - 1
		if glow <= 0 {
			continue
		}
		c := int((noise(t*0.06+q*3.1, q)*1.3 - 0.15) * float64(s.Cols))
		lo := float64(s.hor) * 0.75
		r := int(lo + noise(q, t*0.08+q*5.7)*(float64(s.Rows)-lo))
		if c < 0 || c >= s.Cols || r < 0 || r >= s.Rows || s.cell(c, r).m >= mStone && i%4 != 0 {
			continue
		}
		s.put(c, r, "*+.o"[i%4], vec{0.80, 0.95, 0.35}.mul(glow))
	}
}
