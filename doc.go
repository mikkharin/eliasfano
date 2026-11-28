// Package eliasfano implements Elias–Fano encoding of non-decreasing uint64
// sequences.
//
// n values with maximum m take roughly n*(2 + log2(m/n)) bits, while At
// (random access) and LowerBound (successor search) work without
// decompressing the sequence.
//
// At takes O(1) time on typical data and O(log n) in the worst case;
// LowerBound takes O(log n).
//
// A Sequence is immutable and safe for concurrent use.
package eliasfano
