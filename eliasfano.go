package eliasfano

import (
	"errors"
	"fmt"
	"math/bits"

	"github.com/mikkharin/bitvector"
)

// ErrNotSorted is returned by New for unsorted input.
var ErrNotSorted = errors.New("eliasfano: input is not sorted in non-decreasing order")

// Sequence is an immutable Elias–Fano encoded non-decreasing sequence.
// The zero value is empty.
type Sequence struct {
	n   int
	max uint64
	l   uint // number of low bits stored per value
	low []uint64
	// high holds unary-coded high parts: value i sets bit (value>>l)+i.
	high *bitvector.RankSelectBitVector
}

// New encodes values, which must be sorted in non-decreasing order.
// The input is not retained.
func New(values []uint64) (*Sequence, error) {
	n := len(values)
	for i := 1; i < n; i++ {
		if values[i] < values[i-1] {
			return nil, fmt.Errorf("%w: values[%d]=%d < values[%d]=%d",
				ErrNotSorted, i, values[i], i-1, values[i-1])
		}
	}
	if n == 0 {
		return &Sequence{}, nil
	}

	last := values[n-1]
	// l = floor(log2(last/n)); last instead of last+1 avoids overflow.
	var l uint
	if q := last / uint64(n); q > 0 {
		l = uint(bits.Len64(q)) - 1
	}

	low := make([]uint64, wordsFor(uint64(n)*uint64(l)))
	high := bitvector.NewBuilder(uint64(n) + last>>l + 1)
	for i, v := range values {
		setBits(low, uint64(i)*uint64(l), l, v)
		high.Set(v>>l + uint64(i))
	}

	return &Sequence{
		n:    n,
		max:  last,
		l:    l,
		low:  low,
		high: high.BuildRankSelect(),
	}, nil
}

// Len returns the number of values.
func (s *Sequence) Len() int { return s.n }

// At returns the i-th value. It panics if i is out of range.
//
// It takes O(1) time on typical data and O(log Len()) in the worst case.
func (s *Sequence) At(i int) uint64 {
	if i < 0 || i >= s.n {
		panic(fmt.Sprintf("eliasfano: index %d out of range [0:%d)", i, s.n))
	}
	pos, _ := s.high.Select1(uint64(i))
	high := pos - uint64(i)
	low := getBits(s.low, uint64(i)*uint64(s.l), s.l)
	return high<<s.l | low
}

// LowerBound returns the smallest i with At(i) >= x, or Len() if none.
// It takes O(log n) time in the worst case: it never calls At.
func (s *Sequence) LowerBound(x uint64) int {
	if s.n == 0 || x > s.max {
		return s.n
	}
	h := x >> s.l
	// Values with high part h occupy indexes [lo, hi) and are sorted by their
	// low bits, so the answer is the first of them with low bits >= x's.
	lo, zeroLo := 0, 0
	if h > 0 {
		zeroLo = s.zeroPos(h-1, 0)
		lo = zeroLo - int(h-1)
	}
	hi := s.zeroPos(h, zeroLo) - int(h)

	xl := x & (1<<s.l - 1)
	l := uint64(s.l)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if getBits(s.low, uint64(mid)*l, s.l) < xl {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// zeroPos returns the position of the k-th (0-based) zero of the high bits,
// which must exist and not lie before from.
func (s *Sequence) zeroPos(k uint64, from int) int {
	lo, hi := uint64(from), s.high.Len()
	for lo < hi {
		mid := (lo + hi) >> 1
		// Zeros in [0, mid+1).
		if mid+1-s.high.Rank1(mid+1) <= k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return int(lo)
}

// SizeInBytes returns the approximate size of the encoded data.
func (s *Sequence) SizeInBytes() int {
	size := 8 * len(s.low)
	if s.high != nil {
		size += s.high.SizeInBytes()
	}
	return size
}
