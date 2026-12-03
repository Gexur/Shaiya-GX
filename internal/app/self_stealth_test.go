package app

import "testing"

func TestInvisibleGMKeepsOwnTrailAndFootsteps(t *testing.T) {
	a := inputApp()
	for _, tc := range []struct{ concealed, gm, quiet bool }{
		{false, false, false}, {false, true, false}, {true, false, true}, {true, true, false},
	} {
		a.state.Self.Concealed, a.state.Self.IsGM = tc.concealed, tc.gm
		if got := a.selfStealthQuiet(); got != tc.quiet {
			t.Fatalf("%+v: %v", tc, got)
		}
	}
}
