// Package units converts raw values into the numbers shown on screen.
package units

import (
	"math"
	"time"
)

// Round2 rounds to two decimals.
func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// BytesToGB uses 1 GB = 1024³ bytes, the usual measure for memory and disks.
func BytesToGB(b uint64) float64 {
	return Round2(float64(b) / (1 << 30))
}

// BytesToMbps gives a network rate in megabits (10⁶ bits) per second.
func BytesToMbps(b uint64, seconds float64) float64 {
	if seconds <= 0 {
		return 0
	}
	return Round2(float64(b) * 8 / 1e6 / seconds)
}

// Ms converts a duration to milliseconds, keeping the decimals.
func Ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
