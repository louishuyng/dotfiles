package dotbin

import (
	"encoding/json"
	"testing"
)

func TestAPopupIsRebuiltOnlyWhenItsRowsAreMissing(t *testing.T) {
	const rows = "_\tSong\twhite\t"
	for _, c := range []struct {
		name    string
		items   []string
		rebuilt bool
	}{
		{"after a reload", []string{}, true},
		{"unchanged", []string{"media.p.a", "media.p.t", "media.p.g", "media.p.0", "media.p.z"}, false},
		{"with an item of the caller", []string{"media.p.a", "media.p.t", "media.p.g", "media.slider", "media.p.0", "media.p.z"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newMachine(t)
			m.write(".cache/sketchybar/popup.media", "MEDIA\n"+rows)
			reply, err := json.Marshal(map[string]any{"popup": map[string]any{"items": c.items}})
			check(t, err)
			m.answers("sketchybar --query", string(reply))
			_, status := m.runWith(rows, dotbin, "bar", "rows", "media", "MEDIA")
			equal(t, status, 0)
			if c.rebuilt {
				contains(t, m.calls(), "--add", "media.p.0")
			} else {
				lacks(t, m.calls(), "--add", "--set")
			}
		})
	}
}
