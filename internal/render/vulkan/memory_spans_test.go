package vulkan

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSpansAlignSplitAndJoin(t *testing.T) {
	s := spans{{0, 1000}}
	a, _ := s.take(10, 1)
	b, ok := s.take(100, 256)
	if !ok || a != 0 || b != 256 || !slices.Equal(s, spans{{10, 246}, {356, 644}}) {
		t.Fatal(a, b, s)
	}
	if _, ok = s.take(645, 1); ok {
		t.Fatal("oversized range accepted")
	}
	s.put(a, 10)
	s.put(b, 100)
	if !slices.Equal(s, spans{{0, 1000}}) {
		t.Fatal("free ranges did not join", s)
	}
}

func TestSpansNeverOverlap(t *testing.T) {
	const size = 1 << 16
	s := spans{{0, size}}
	var held []span
	random := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		if len(held) != 0 && random.IntN(2) == 0 {
			i := random.IntN(len(held))
			s.put(held[i].offset, held[i].size)
			held = slices.Delete(held, i, i+1)
			continue
		}
		n, alignment := uint64(1+random.IntN(900)), uint64(1)<<random.IntN(9)
		offset, ok := s.take(n, alignment)
		if !ok {
			continue
		}
		if offset%alignment != 0 || offset+n > size {
			t.Fatal("bad range", offset, n, alignment)
		}
		for _, h := range held {
			if offset < h.offset+h.size && h.offset < offset+n {
				t.Fatal("overlap", offset, n, h)
			}
		}
		held = append(held, span{offset, n})
	}
	for _, h := range held {
		s.put(h.offset, h.size)
	}
	if !slices.Equal(s, spans{{0, size}}) {
		t.Fatal("leaked ranges", s)
	}
}
