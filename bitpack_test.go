package eliasfano

import (
	"math/bits"
	"math/rand/v2"
	"testing"
)

var boundaryPositions = []uint64{0, 1, 62, 63, 64, 65, 126, 127, 128, 129, 191, 192, 193}

func TestWordsFor(t *testing.T) {
	for nbits, want := range map[uint64]int{0: 0, 1: 1, 63: 1, 64: 1, 65: 2, 127: 2, 128: 2, 129: 3} {
		if got := wordsFor(nbits); got != want {
			t.Errorf("wordsFor(%d) = %d, want %d", nbits, got, want)
		}
	}
}

func TestSetGetBits(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for width := uint(0); width <= 64; width++ {
		for _, pos := range boundaryPositions {
			v := make([]uint64, 5)
			val := r.Uint64()
			if width < 64 {
				val &= 1<<width - 1
			}
			setBits(v, pos, width, val)
			if got := getBits(v, pos, width); got != val {
				t.Fatalf("width=%d pos=%d: getBits = %#x, want %#x", width, pos, got, val)
			}
			// No bits outside the field may be set.
			total := 0
			for _, w := range v {
				total += bits.OnesCount64(w)
			}
			if want := bits.OnesCount64(val); total != want {
				t.Fatalf("width=%d pos=%d: %d bits set overall, want %d", width, pos, total, want)
			}
		}
	}
}

func TestSetBitsMasksValue(t *testing.T) {
	v := make([]uint64, 2)
	setBits(v, 60, 8, 0xFFFF) // only the low 8 bits may be written
	if got := getBits(v, 60, 8); got != 0xFF {
		t.Errorf("getBits = %#x, want 0xff", got)
	}
	if got := getBits(v, 68, 8); got != 0 {
		t.Errorf("bits beyond the field were written: %#x", got)
	}
}

func TestGetBitsAdjacentFields(t *testing.T) {
	for width := uint(1); width <= 64; width++ {
		const count = 150
		v := make([]uint64, wordsFor(count*uint64(width)))
		r := rand.New(rand.NewPCG(uint64(width), 99))
		want := make([]uint64, count)
		for i := range want {
			want[i] = r.Uint64()
			if width < 64 {
				want[i] &= 1<<width - 1
			}
			setBits(v, uint64(i)*uint64(width), width, want[i])
		}
		for i, w := range want {
			if got := getBits(v, uint64(i)*uint64(width), width); got != w {
				t.Fatalf("width=%d field %d: got %#x, want %#x", width, i, got, w)
			}
		}
	}
}
