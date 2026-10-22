package mdx

import "math"

// ClassicAlphaByte packs a GEOA or KMTA alpha at external model opacity 255.
// The explicit float32 steps match the classic SSE path: its rounding just
// below integer boundaries differs from floor(alpha*255). Raw sampled floats
// remain separate; this byte only establishes the independent draw eligibility.
// Malformed non-finite assets are diagnosed by their parsing/export callers.
func ClassicAlphaByte(alpha float32) uint8 {
	if !(alpha > 0) {
		return 0
	}
	if alpha > 1 {
		alpha = 1
	}
	product := float32(alpha * 255)
	packed := float32(product + 512)
	return uint8(math.Float32bits(packed) >> 14)
}
