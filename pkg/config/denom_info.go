package config

import (
	"errors"
	"fmt"
	"main/pkg/constants"
	"main/pkg/types"
	"math"
	"math/big"

	sdkmath "cosmossdk.io/math"
	"github.com/guregu/null/v5"
)

type DenomInfo struct {
	Denom             string    `toml:"denom"`
	DenomExponent     int64     `default:"6"               toml:"denom-exponent"`
	DisplayDenom      string    `toml:"display-denom"`
	CoingeckoCurrency string    `toml:"coingecko-currency"`
	Ignore            null.Bool `default:"false"           toml:"ignore"`
	// ExpectedSupply is the total supply this denom should have, in the display
	// denom, as a decimal string. Optional.
	ExpectedSupply string `toml:"expected-supply"`
}

func (d *DenomInfo) Validate() error {
	if d.Denom == "" {
		return errors.New("empty denom name")
	}

	if d.DisplayDenom == "" && !d.Ignore.Bool {
		return errors.New("empty display denom name")
	}

	if d.ExpectedSupply != "" {
		if d.Ignore.Bool {
			return errors.New("expected-supply is set on an ignored denom, which is never checked")
		}

		if _, err := d.ExpectedSupplyBase(); err != nil {
			return err
		}
	}

	return nil
}

// ExpectedSupplyBase returns expected-supply in the base denom. It is an error if
// the value is not a non-negative decimal, or has more decimal places than
// denom-exponent (the supply in the base denom is a whole number).
func (d *DenomInfo) ExpectedSupplyBase() (sdkmath.LegacyDec, error) {
	expected, err := sdkmath.LegacyNewDecFromStr(d.ExpectedSupply)
	if err != nil {
		return sdkmath.LegacyDec{}, fmt.Errorf("invalid expected-supply %q: %w", d.ExpectedSupply, err)
	}

	if expected.IsNegative() {
		return sdkmath.LegacyDec{}, fmt.Errorf("expected-supply %q is negative", d.ExpectedSupply)
	}

	if d.DenomExponent < 0 || d.DenomExponent > sdkmath.LegacyPrecision {
		return sdkmath.LegacyDec{}, fmt.Errorf(
			"denom-exponent must be between 0 and %d to use expected-supply",
			sdkmath.LegacyPrecision,
		)
	}

	multiplier := sdkmath.NewIntWithDecimal(1, int(d.DenomExponent))

	// MulInt panics ("Int overflow") when the result has more bits than a
	// LegacyDec holds (MaxBitLen + LegacyDecimalPrecisionBits - 1); check first.
	product := new(big.Int).Mul(expected.BigInt(), multiplier.BigInt())
	if product.BitLen() > sdkmath.MaxBitLen+sdkmath.LegacyDecimalPrecisionBits-1 {
		return sdkmath.LegacyDec{}, fmt.Errorf("expected-supply %q is too large", d.ExpectedSupply)
	}

	base := expected.MulInt(multiplier)
	if !base.IsInteger() {
		return sdkmath.LegacyDec{}, fmt.Errorf(
			"expected-supply %q has more decimal places than denom-exponent (%d)",
			d.ExpectedSupply,
			d.DenomExponent,
		)
	}

	return base, nil
}

func (d *DenomInfo) DisplayWarnings(chain *Chain) []Warning {
	warnings := []Warning{}
	if d.CoingeckoCurrency == "" && !d.Ignore.Bool {
		warnings = append(warnings, Warning{
			Message: "Currency code not set, not fetching exchange rate.",
			Labels: map[string]string{
				"chain": chain.Name,
				"denom": d.Denom,
			},
		})
	}

	return warnings
}

func (d *DenomInfo) PriceFetchers() []constants.PriceFetcherName {
	if d.CoingeckoCurrency != "" {
		return []constants.PriceFetcherName{constants.PriceFetcherNameCoingecko}
	}

	return []constants.PriceFetcherName{}
}

type DenomInfos []*DenomInfo

func (d DenomInfos) Find(denom string) *DenomInfo {
	for _, info := range d {
		if denom == info.Denom {
			return info
		}
	}

	return nil
}

func (d DenomInfos) Convert(amount *types.Amount) *types.Amount {
	for _, info := range d {
		if info.Denom == amount.Denom {
			if info.Ignore.Bool {
				return nil
			}

			return &types.Amount{
				Amount: amount.Amount / math.Pow(10, float64(info.DenomExponent)),
				Denom:  info.DisplayDenom,
			}
		}
	}

	return amount
}

// SupplyCheck is a total supply compared to its denom's expected-supply.
// Amounts are in the display denom.
type SupplyCheck struct {
	// Denom is the display denom.
	Denom string
	// Equal is true when the supply and expected-supply are exactly equal.
	Equal    bool
	Expected sdkmath.LegacyDec
	Observed sdkmath.LegacyDec
	// Diff is Observed minus Expected.
	Diff sdkmath.LegacyDec
}

// CheckSupply compares a total supply to its denom's expected-supply, as decimals,
// so any difference shows however large the supply is. It returns nil if the amount
// has no exact value, if its denom is unknown, ignored or has no expected-supply, or
// if the denom's settings would fail Validate (see ExpectedSupplyBase).
func (d DenomInfos) CheckSupply(supply *types.Amount) *SupplyCheck {
	if supply.Exact.IsNil() {
		return nil
	}

	info := d.Find(supply.Denom)
	if info == nil || info.Ignore.Bool || info.ExpectedSupply == "" {
		return nil
	}

	expected, err := info.ExpectedSupplyBase()
	if err != nil {
		return nil
	}

	divisor := sdkmath.NewIntWithDecimal(1, int(info.DenomExponent))

	return &SupplyCheck{
		Denom:    info.DisplayDenom,
		Equal:    supply.Exact.Equal(expected),
		Expected: expected.QuoInt(divisor),
		Observed: supply.Exact.QuoInt(divisor),
		Diff:     supply.Exact.Sub(expected).QuoInt(divisor),
	}
}
