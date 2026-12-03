package proto

import "fmt"

// GXMobElement reports the selected mob's template element with any AI override.
// A zero element explicitly indicates that no element is active.
const GXMobElement Opcode = 0x7F30

func DecodeMobElement(p []byte) (id uint32, element uint8, err error) {
	if len(p) != 7 {
		return 0, 0, fmt.Errorf("invalid GX mob element length")
	}
	r := NewReader(p)
	id, element = r.U32(), r.U8()
	if element > 8 {
		return 0, 0, fmt.Errorf("invalid GX mob element %d", element)
	}
	return id, element, r.Err()
}
