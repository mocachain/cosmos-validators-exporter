package types

import (
	"testing"

	"cosmossdk.io/math"
	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestValidatorActive(t *testing.T) {
	t.Parallel()

	assert.False(t, Validator{Status: "BOND_STATUS_UNBONDED"}.Active())
	assert.True(t, Validator{Status: "BOND_STATUS_BONDED"}.Active())
}

func TestResponseAmountToAmount(t *testing.T) {
	t.Parallel()

	amount, err := math.LegacyNewDecFromStr("1.23")
	require.NoError(t, err)

	responseAmount := ResponseAmount{
		Amount: amount,
		Denom:  "ustake",
	}

	converted := responseAmount.ToAmount()

	assert.InDelta(t, 1.23, 0.0001, converted.Amount)
	assert.Equal(t, "ustake", converted.Denom)
}

func TestResponseAmountToExactAmount(t *testing.T) {
	t.Parallel()

	// 28 digits: more than a float64 holds exactly.
	big, err := math.LegacyNewDecFromStr("10840004852780000000000000001")
	require.NoError(t, err)

	converted := ResponseAmount{Amount: big, Denom: "amoca"}.ToExactAmount()
	assert.True(t, converted.Exact.Equal(big))
	assert.Equal(t, "10840004852780000000000000001", converted.Exact.TruncateInt().String())
	assert.Equal(t, "amoca", converted.Denom)
	assert.InEpsilon(t, 1.084000485278e28, converted.Amount, 1e-12)

	assert.True(t, ResponseAmount{Amount: big, Denom: "amoca"}.ToAmount().Exact.IsNil())
}
