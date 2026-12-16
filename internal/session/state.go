// Package session contains shared HUD data without platform dependencies.
package session

// State carries the current HUD snapshot across client boundaries.
type State struct {
	Lang           string `json:"lang"`
	Route          *struct{ Steps []string }
	Index          int
	Start, Elapsed int64
	Maps, Boss     int
	Rows           []map[string]any `json:"rows"`
}

// Seconds returns the active duration at a given Unix timestamp.
func (s State) Seconds(now int64) int64 {
	v := s.Elapsed
	if s.Start != 0 {
		v += max(int64(0), now-s.Start)
	}
	return v
}
