package paint

import (
	"image"
	"testing"

	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
)

// FR-080 and NFR-TOUCH-001: a hand of any size lies in its place in both layouts, each tile large enough for a finger
// and clear of the others.
func TestHandsOfOneToTwentyOne(t *testing.T) {
	t.Parallel()
	const most = 21
	for _, w := range []int{1530, gameroom.Upright} {
		r := rect(margin, 0, w, 392)
		for n := 1; n <= most; n++ {
			k, at := places(n, r)
			var boxes []image.Rectangle
			for _, p := range at {
				boxes = append(boxes, image.Rectangle{Min: p, Max: p.Add(image.Pt(k, 2*k))})
			}
			if len(boxes) != n || k < gamepage.Target {
				t.Fatalf("%d tiles: %d places of %d px", n, len(boxes), k)
			}
			for i, a := range boxes {
				if !a.In(r) {
					t.Errorf("%d tiles on %d px: %v is out of the hand", n, w, a)
				}
				for _, b := range boxes[i+1:] {
					if a.Overlaps(b) {
						t.Errorf("%d tiles on %d px: %v lies on %v", n, w, a, b)
					}
				}
			}
		}
	}
}
