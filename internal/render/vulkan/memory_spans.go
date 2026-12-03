package vulkan

import "slices"

// span is a free byte range of a memory block.
type span struct{ offset, size uint64 }

// spans lists a block's free ranges, ordered by offset and never adjacent.
type spans []span

// take reserves size bytes at an aligned offset from the first range that fits.
func (s *spans) take(size, alignment uint64) (uint64, bool) {
	alignment = max(alignment, 1)
	for i, free := range *s {
		offset := (free.offset + alignment - 1) / alignment * alignment
		padding := offset - free.offset
		if padding > free.size || size > free.size-padding {
			continue
		}
		rest := span{offset + size, free.size - padding - size}
		switch {
		case padding != 0 && rest.size != 0:
			(*s)[i].size = padding
			*s = slices.Insert(*s, i+1, rest)
		case padding != 0:
			(*s)[i].size = padding
		case rest.size != 0:
			(*s)[i] = rest
		default:
			*s = slices.Delete(*s, i, i+1)
		}
		return offset, true
	}
	return 0, false
}

// put returns a range taken earlier and joins it with its free neighbors.
func (s *spans) put(offset, size uint64) {
	i := 0
	for i < len(*s) && (*s)[i].offset < offset {
		i++
	}
	*s = slices.Insert(*s, i, span{offset, size})
	if i+1 < len(*s) && offset+size == (*s)[i+1].offset {
		(*s)[i].size += (*s)[i+1].size
		*s = slices.Delete(*s, i+1, i+2)
	}
	if i > 0 && (*s)[i-1].offset+(*s)[i-1].size == offset {
		(*s)[i-1].size += (*s)[i].size
		*s = slices.Delete(*s, i, i+1)
	}
}
