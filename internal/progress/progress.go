// Package progress lets downloads report how far along they are.
package progress

type Reporter interface {
	Total(n int)       // number of songs expected
	Saved(path string) // one song finished
}

// Discard ignores all progress.
var Discard Reporter = discard{}

type discard struct{}

func (discard) Total(int)    {}
func (discard) Saved(string) {}
