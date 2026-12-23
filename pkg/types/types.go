package types

import (
	"time"

	"cosmossdk.io/math"
)

type QueryInfo struct {
	Chain    string
	URL      string
	Duration time.Duration
	Success  bool
}

type Amount struct {
	Amount float64
	Denom  string
	// Exact is the unrounded base-denom amount, set only for total supply.
	Exact math.LegacyDec
}
