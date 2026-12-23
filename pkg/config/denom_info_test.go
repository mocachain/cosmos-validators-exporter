package config

import (
	"main/pkg/types"
	"strings"
	"testing"

	"cosmossdk.io/math"

	"github.com/guregu/null/v5"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
)

func TestDenomInfoValidateNoDenom(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{}
	err := denom.Validate()
	require.Error(t, err)
}

func TestDenomInfoValidateNoDisplayDenom(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake"}
	err := denom.Validate()
	require.Error(t, err)
}

func TestDenomInfoValidateNoDisplayDenomIgnored(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake", Ignore: null.BoolFrom(true)}
	err := denom.Validate()
	require.NoError(t, err)
}

func TestDenomInfoValidateValid(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake", DisplayDenom: "stake"}
	err := denom.Validate()
	require.NoError(t, err)
}

func TestDenomInfoDisplayWarningNoCoingecko(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake", DisplayDenom: "stake"}
	warnings := denom.DisplayWarnings(&Chain{Name: "test"})
	assert.NotEmpty(t, warnings)
}

func TestDenomInfoDisplayWarningNoCoingeckoDisabled(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake", DisplayDenom: "stake", Ignore: null.BoolFrom(true)}
	warnings := denom.DisplayWarnings(&Chain{Name: "test"})
	assert.Empty(t, warnings)
}

func TestDenomInfoDisplayWarningEmpty(t *testing.T) {
	t.Parallel()

	denom := DenomInfo{Denom: "ustake", DisplayDenom: "stake", CoingeckoCurrency: "test"}
	warnings := denom.DisplayWarnings(&Chain{Name: "test"})
	assert.Empty(t, warnings)
}

func TestDenomInfosFind(t *testing.T) {
	t.Parallel()

	denoms := DenomInfos{{Denom: "ustake"}}
	assert.NotNil(t, denoms.Find("ustake"))
	assert.Nil(t, denoms.Find("uatom"))
}

func TestDenomInfoValidateExpectedSupply(t *testing.T) {
	t.Parallel()

	valid := map[string]int64{
		"8888888888":              18,
		"10840004852.78":          18,
		"8888808887.899999999975": 18,
		"0.000000000000000001":    18,
		"0":                       18,
		"1.5":                     1,
		// 10^58 still fits in a LegacyDec after multiplying by 10^18 (the limit
		// is about 6.7 * 10^58).
		"1" + strings.Repeat("0", 58): 18,
	}
	for expected, exponent := range valid {
		denom := DenomInfo{Denom: "amoca", DisplayDenom: "moca", DenomExponent: exponent, ExpectedSupply: expected}
		require.NoError(t, denom.Validate(), expected)
	}

	invalid := []struct {
		expected string
		exponent int64
	}{
		{"abc", 18},
		{"-1", 18},
		{"1.5", 0},                    // more decimal places than the exponent
		{"0.0000000000000000001", 18}, // more than 18 decimal places
		// Exponents outside 0..18: -1 and 100 would panic in NewIntWithDecimal.
		{"1", -1},
		{"1", 19},
		{"1", 100},
		// 10^77 and up: LegacyNewDecFromStr rejects the value itself.
		{"1" + strings.Repeat("0", 77), 18},
	}
	for _, c := range invalid {
		denom := DenomInfo{Denom: "amoca", DisplayDenom: "moca", DenomExponent: c.exponent, ExpectedSupply: c.expected}
		require.Error(t, denom.Validate(), "%s with exponent %d", c.expected, c.exponent)
	}

	// From about 6.7 * 10^58 up to 10^76, the value parses but multiplying by
	// 10^18 overflows a LegacyDec, where MulInt would panic.
	for _, expected := range []string{
		strings.Repeat("9", 59),
		"1" + strings.Repeat("0", 59),
		"1" + strings.Repeat("0", 76),
	} {
		denom := DenomInfo{Denom: "amoca", DisplayDenom: "moca", DenomExponent: 18, ExpectedSupply: expected}
		require.ErrorContains(t, denom.Validate(), "too large", expected)
	}

	ignored := DenomInfo{Denom: "amoca", Ignore: null.BoolFrom(true), ExpectedSupply: "1"}
	require.ErrorContains(t, ignored.Validate(), "ignored denom")
}

func TestDenomInfosCheckSupply(t *testing.T) {
	t.Parallel()

	infos := DenomInfos{
		{Denom: "amoca", DisplayDenom: "moca", DenomExponent: 18, ExpectedSupply: "8888808887.899999999975"},
		{Denom: "uatom", DisplayDenom: "atom", DenomExponent: 6},
		{Denom: "uignored", Ignore: null.BoolFrom(true), ExpectedSupply: "1"},
	}

	cases := []struct {
		supply   string
		equal    bool
		observed string
		diff     string
	}{
		{"8888808887899999999975000000", true, "8888808887.899999999975000000", "0.000000000000000000"},
		{"8888808887899999999975000001", false, "8888808887.899999999975000001", "0.000000000000000001"},
		{"8888808887899999999974999999", false, "8888808887.899999999974999999", "-0.000000000000000001"},
		{"8888808889899999999975000000", false, "8888808889.899999999975000000", "2.000000000000000000"},
	}
	for _, c := range cases {
		check := infos.CheckSupply(&types.Amount{Denom: "amoca", Exact: math.LegacyMustNewDecFromStr(c.supply)})
		require.NotNil(t, check, c.supply)
		assert.Equal(t, "moca", check.Denom)
		assert.Equal(t, c.equal, check.Equal, c.supply)
		assert.Equal(t, "8888808887.899999999975000000", check.Expected.String(), c.supply)
		assert.Equal(t, c.observed, check.Observed.String(), c.supply)
		assert.Equal(t, c.diff, check.Diff.String(), c.supply)
	}

	// No exact value, no expected-supply, ignored or unknown denom.
	assert.Nil(t, infos.CheckSupply(&types.Amount{Denom: "amoca"}))
	assert.Nil(t, infos.CheckSupply(&types.Amount{Denom: "uatom", Exact: math.LegacyNewDec(1)}))
	assert.Nil(t, infos.CheckSupply(&types.Amount{Denom: "uignored", Exact: math.LegacyNewDec(1)}))
	assert.Nil(t, infos.CheckSupply(&types.Amount{Denom: "uother", Exact: math.LegacyNewDec(1)}))

	// A setting that would fail Validate returns nil instead of panicking.
	for _, exponent := range []int64{-1, 100} {
		bad := DenomInfos{{Denom: "abad", DisplayDenom: "bad", DenomExponent: exponent, ExpectedSupply: "1"}}
		assert.Nil(t, bad.CheckSupply(&types.Amount{Denom: "abad", Exact: math.LegacyNewDec(1)}), exponent)
	}
}
