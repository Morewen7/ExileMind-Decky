package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	x "github.com/jezek/xgb/xproto"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"strings"

	"log"

	"os"

	"time"
)

const W = 320

type State struct {
	Lang           string `json:"lang"`
	Route          *struct{ Steps []string }
	Index          int
	Start, Elapsed int64
	Maps, Boss     int
	Rows           []map[string]any `json:"rows"`
}

var s State

var mini, right bool
var faces = map[int]font.Face{}
var tf, _ = opentype.Parse(goregular.TTF)

func elapsed() int64 {
	v := s.Elapsed
	if s.Start != 0 {
		v += max(int64(0), time.Now().Unix()-s.Start)
	}
	return v
}
func height() int {
	if mini {
		return 32
	}
	return 302
}
func col(c int) color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }
func label(ru, en string) string {
	if s.Lang == "en" {
		return en
	}
	return ru
}
func render() *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, W, height()))
	rect := func(a, b, w, h, c int) {
		draw.Draw(im, image.Rect(a, b, a+w, b+h), image.NewUniform(col(c)), image.Point{}, draw.Src)
	}
	txt := func(a, b, size, c int, t string) {
		if faces[size] == nil {
			faces[size], _ = opentype.NewFace(tf, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		}
		d := font.Drawer{Dst: im, Src: image.NewUniform(col(c)), Face: faces[size], Dot: fixed.P(a, b)}
		d.DrawString(t)
	}
	const paper = 0xffeed4
	const gold = 0xf1b77f
	const dark = 0x12292b

	rect(0, 0, W, height(), dark)
	rect(0, 0, 4, height(), gold)
	if s.Route != nil && len(s.Route.Steps) > 0 {
		steps := s.Route.Steps
		if s.Index >= len(steps) {
			txt(14, 22, 16, gold, label("Маршрут завершён", "Route complete"))
			return im
		}
		txt(10, 21, 14, gold, fmt.Sprintf("%d/%d", s.Index+1, len(steps)))
		r := []rune(steps[s.Index])
		txt(58, 21, 15, paper, "")
		d := font.Drawer{Face: faces[15]}
		if d.MeasureString(string(r)).Ceil() > 254 {
			for len(r) > 0 && d.MeasureString(string(r)+"…").Ceil() > 254 {
				r = r[:len(r)-1]
			}
			r = append(r, '…')
		}
		txt(58, 21, 15, paper, string(r))
		return im
	}
	v := elapsed()
	clock := fmt.Sprintf("%02d:%02d:%02d", v/3600, v/60%60, v%60)
	if mini {
		if s.Start == 0 {
			rect(12, 10, 3, 12, gold)
			rect(18, 10, 3, 12, gold)
		} else {
			rect(12, 13, 7, 7, 0xaad8b0)
		}
		txt(28, 22, 16, gold, clock)
		txt(110, 22, 15, paper, fmt.Sprintf(label("Карт %d", "Maps %d"), s.Maps))
		txt(184, 22, 15, paper, fmt.Sprintf(label("Боссов %d", "Bosses %d"), s.Boss))
		rate := label("—/ч", "—/h")
		if v > 0 && s.Maps > 0 {
			rate = fmt.Sprintf(label("%.0f/ч", "%.0f/h"), float64(s.Maps)*3600/float64(v))
		}
		txt(263, 22, 15, gold, rate)
		return im
	}
	return im
}
func main() {
	mini = true
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() || json.Unmarshal(scanner.Bytes(), &s) != nil {
		return
	}
	c, e := xgb.NewConn()
	if e != nil {
		log.Fatal("HUD requires X11 / XWayland: ", e)
	}
	defer c.Close()
	if err := shape.Init(c); err != nil {
		log.Fatal(err)
	}
	ver, err := shape.QueryVersion(c).Reply()
	if err != nil || ver.MajorVersion < 1 || (ver.MajorVersion == 1 && ver.MinorVersion < 1) {
		log.Fatal("X Shape 1.1 required")
	}
	setup := x.Setup(c)
	scr := setup.DefaultScreen(c)
	if scr.RootDepth != 24 {
		log.Fatal("Requires 24-bit X11 root visual")
	}
	w, _ := x.NewWindowId(c)
	gc, _ := x.NewGcontextId(c)
	if e = x.CreateWindowChecked(c, 24, w, scr.Root, 12, 12, W, 32, 0, x.WindowClassInputOutput, scr.RootVisual, x.CwBackPixel|x.CwEventMask, []uint32{0x12292b, x.EventMaskExposure}).Check(); e != nil {
		log.Fatal(e)
	}
	atom := func(name string) x.Atom {
		r, e := x.InternAtom(c, false, uint16(len(name)), name).Reply()
		if e != nil {
			log.Fatal(e)
		}
		return r.Atom
	}
	prop := func(name string, typ x.Atom, vals ...uint32) {
		b := make([]byte, len(vals)*4)
		for i, v := range vals {
			xgb.Put32(b[i*4:], v)
		}
		x.ChangeProperty(c, x.PropModeReplace, w, atom(name), typ, 32, uint32(len(vals)), b)
	}
	prop("GAMESCOPE_EXTERNAL_OVERLAY", x.AtomCardinal, 1)
	prop("_NET_WM_STATE", x.AtomAtom, uint32(atom("_NET_WM_STATE_ABOVE")))
	prop("_MOTIF_WM_HINTS", atom("_MOTIF_WM_HINTS"), 2, 0, 0, 0, 0)
	prop("WM_HINTS", x.AtomWmHints, 1, 0, 0, 0, 0, 0, 0, 0, 0)
	closeAtom := atom("WM_DELETE_WINDOW")
	prop("WM_PROTOCOLS", x.AtomAtom, uint32(closeAtom))
	x.ChangeProperty(c, x.PropModeReplace, w, x.AtomWmName, x.AtomString, 8, 10, []byte("Exile Mind"))
	if err := x.CreateGCChecked(c, gc, x.Drawable(w), 0, nil).Check(); err != nil {
		log.Fatal(err)
	}

	move := func() {
		a := uint32(12)
		if right {
			a = uint32(scr.WidthInPixels) - W - 12
		}
		var area []x.Rectangle
		opacity := uint32(0xffffffff)
		if !mini {
			area = []x.Rectangle{{Width: W, Height: 302}}
			opacity = 0xffffffff
		}
		if e := shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w, 0, 0, area).Check(); e != nil {
			log.Fatal(e)
		}
		prop("_NET_WM_WINDOW_OPACITY", x.AtomCardinal, opacity)
		x.ConfigureWindow(c, w, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowHeight, []uint32{a, 12, uint32(height())})
	}
	paint := func() {
		im := render()
		p := im.Pix
		for i := 0; i < len(p); i += 4 {
			p[i], p[i+2] = p[i+2], p[i]
		}
		for y := 0; y < height(); y += 32 {
			h := min(32, height()-y)
			if err := x.PutImageChecked(c, x.ImageFormatZPixmap, x.Drawable(w), gc, W, uint16(h), 0, int16(y), 0, 24, p[y*W*4:(y+h)*W*4]).Check(); err != nil {
				log.Fatal(err)
			}
		}
	}
	move()
	if err := x.MapWindowChecked(c, w).Check(); err != nil {
		log.Fatal(err)
	}
	var mapped bool
	for i := 0; i < 25; i++ {
		attr, err := x.GetWindowAttributes(c, w).Reply()
		if err != nil {
			log.Fatal(err)
		}
		if attr.MapState == x.MapStateViewable {
			mapped = true
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !mapped {
		log.Fatal("X11: окно не показано")
	}
	paint()
	diag := func() {
		gamescope := false
		if list, err := x.ListProperties(c, scr.Root).Reply(); err == nil {
			for _, id := range list.Atoms {
				a, err := x.GetAtomName(c, id).Reply()
				if err == nil && strings.HasPrefix(a.Name, "GAMESCOPE_") {
					gamescope = true
					break
				}
			}
		}
		others := 0
		key := atom("GAMESCOPE_EXTERNAL_OVERLAY")
		if tree, err := x.QueryTree(c, scr.Root).Reply(); err == nil {
			for _, id := range tree.Children {
				if id == w {
					continue
				}
				prop, err := x.GetProperty(c, false, id, key, x.GetPropertyTypeAny, 0, 1).Reply()
				if err == nil && len(prop.Value) >= 4 && xgb.Get32(prop.Value) > 0 {
					if a, err := x.GetWindowAttributes(c, id).Reply(); err == nil && a.MapState == x.MapStateViewable {
						others++
					}
				}
			}
		}
		layer := "нет меток Gamescope"
		if gamescope {
			layer = "Gamescope"
		}
		fmt.Printf("X11 %s · %s · %dx%d · окно открыто · других HUD: %d\n", os.Getenv("DISPLAY"), layer, scr.WidthInPixels, scr.HeightInPixels, others)
	}
	diag()
	events := make(chan xgb.Event, 16)
	go func() {
		for {
			ev, err := c.WaitForEvent()
			if err != nil || ev == nil {
				close(events)
				return
			}
			events <- ev
		}
	}()
	updates := make(chan State)
	go func() {
		defer close(updates)
		for scanner.Scan() {
			var v State
			if json.Unmarshal(scanner.Bytes(), &v) == nil {
				updates <- v
			}
		}
	}()
	tick := time.NewTicker(time.Second)
	for {
		select {
		case value, ok := <-updates:
			if !ok {
				return
			}
			s = value
			paint()
		case ev := <-events:
			switch t := ev.(type) {
			case nil:
				return
			case x.ClientMessageEvent:
				if t.Data.Data32[0] == uint32(closeAtom) {
					return
				}
			case x.ExposeEvent:
				paint()
			}
		case <-tick.C:
			if s.Start != 0 {
				paint()
			}
		}
	}
}
