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
	// Exact is the amount in the base denom as the chain returned it, without the
	// float64 rounding of Amount. It is set only for total supply, and nil
	// (Exact.IsNil()) otherwise. DenomInfos.Convert does not copy it, so it is
	// never in the display denom.
	Exact math.LegacyDec
}
