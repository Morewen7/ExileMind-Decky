package session

import (
	"encoding/json"
	"testing"
)

func TestSnapshot(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"lang":"en","route":{"steps":["Map"]},"index":0,"Start":10,"Elapsed":30,"Maps":2,"Boss":1}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Route == nil || s.Route.Steps[0] != "Map" || s.Lang != "en" || s.Maps != 2 || s.Boss != 1 {
		t.Fatal(s)
	}
	if s.Seconds(15) != 35 || s.Seconds(5) != 30 {
		t.Fatal("running timer")
	}
	s.Start = 0
	if s.Seconds(50) != 30 {
		t.Fatal("paused timer")
	}
}
