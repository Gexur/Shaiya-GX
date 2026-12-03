package scene

import "testing"

func TestIsHiddenBoxMatchesCollisionBoxNames(t *testing.T) {
	for name, want := range map[string]bool{
		"G1_Cbox_64.SMOD": true, `entity/shape/g1_cbox_512.smod`: true, "c_box.smod": true,
		"A1_C_Box_01.SMOD": true, "transcbox_R1Dun2_3F.SMOD": false, "Box_C.SMOD": false, "out_fruitbox01.SMOD": false,
	} {
		if got := IsHiddenBox(name); got != want {
			t.Errorf("%s: %t", name, got)
		}
	}
}
