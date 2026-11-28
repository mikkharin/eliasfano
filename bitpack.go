package eliasfano

const wordBits = 64

func wordsFor(nbits uint64) int {
	return int((nbits + wordBits - 1) / wordBits)
}

// getBits reads a width-bit field (0..64) at pos; it may straddle two words.
func getBits(v []uint64, pos uint64, width uint) uint64 {
	if width == 0 {
		return 0
	}
	w, off := pos/wordBits, uint(pos%wordBits)
	x := v[w] >> off
	if off+width > wordBits {
		x |= v[w+1] << (wordBits - off)
	}
	if width < wordBits {
		x &= 1<<width - 1
	}
	return x
}

// setBits ORs the low width bits of val in at pos; the target must be zero.
func setBits(v []uint64, pos uint64, width uint, val uint64) {
	if width == 0 {
		return
	}
	if width < wordBits {
		val &= 1<<width - 1
	}
	w, off := pos/wordBits, uint(pos%wordBits)
	v[w] |= val << off
	if off+width > wordBits {
		v[w+1] |= val >> (wordBits - off)
	}
}
