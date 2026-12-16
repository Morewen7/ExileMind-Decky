package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"testing"
)

func TestHUD(t *testing.T) {
	mini = true
	if err := json.Unmarshal([]byte(`{"route":{"steps":["Подготовь 10 карт одного уровня"]},"index":0}`), &s); err != nil || s.Route == nil {
		t.Fatal("missing route", err)
	}
	im := render()
	if im.Bounds().Dx() != 320 || im.Bounds().Dy() != 32 {
		t.Fatal(im.Bounds())
	}
	s.Index = 1
	if bytes.Equal(im.Pix, render().Pix) {
		t.Fatal("completion message missing")
	}
}

func TestLanguage(t *testing.T) {
	mini = true
	s = State{Maps: 7, Boss: 2, Elapsed: 2284}
	ru := render()
	s.Lang = "en"
	en := render()
	if bytes.Equal(ru.Pix, en.Pix) {
		t.Fatal("missing English labels")
	}
	if os.Getenv("RENDER_DOCS") == "1" {
		for _, name := range []string{"HUD", "Step"} {
			if name == "Step" {
				s.Route = &struct{ Steps []string }{[]string{"Prepare 10 maps of the same tier", "", "", "", "", ""}}
			}
			f, err := os.Create("../docs/" + name + "-en.png")
			if err != nil {
				t.Fatal(err)
			}
			if err = png.Encode(f, render()); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
