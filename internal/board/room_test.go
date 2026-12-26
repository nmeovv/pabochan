package board

import "testing"

func TestSkipsNeeded(t *testing.T) {
	for viewers, want := range []int{1, 1, 2, 2, 2, 3, 3, 4, 4, 5, 5, 5, 5} {
		if got := (Audience{Viewers: viewers}).SkipsNeeded(); got != want {
			t.Errorf("%d viewers need %d skips, want %d", viewers, got, want)
		}
	}
}
