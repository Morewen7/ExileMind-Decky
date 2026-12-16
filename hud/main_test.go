package main

import (
	"bytes"
	"encoding/json"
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
