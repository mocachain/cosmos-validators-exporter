package generators

import (
	"main/pkg/config"
	"main/pkg/constants"
	"main/pkg/fetchers"
	statePkg "main/pkg/state"
	"main/pkg/types"
	"testing"

	"cosmossdk.io/math"
	"github.com/guregu/null/v5"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/stretchr/testify/assert"
)

func TestSupplyGeneratorNoState(t *testing.T) {
	t.Parallel()

	state := statePkg.NewState()
	generator := NewSupplyGenerator([]*config.Chain{})
	results := generator.Generate(state)
	assert.Empty(t, results)
}

func TestSupplyGeneratorNotEmptyState(t *testing.T) {
	t.Parallel()

	state := statePkg.NewState()
	state.Set(constants.FetcherNameSupply, fetchers.SupplyData{
		Supplies: map[string][]types.Amount{
			"chain": {
				{Amount: 100000, Denom: "uatom", Exact: math.LegacyNewDec(100000)},
				{Amount: 200000, Denom: "ustake"},
				{Amount: 300000, Denom: "uignored", Exact: math.LegacyNewDec(300000)},
			},
			"consumer": {
				{Amount: 100000, Denom: "untrn", Exact: math.LegacyMustNewDecFromStr("100000000000000000000000000001")},
				{Amount: 200000, Denom: "ustake"},
				{Amount: 300000, Denom: "uignored"},
			},
		},
	})

	chains := []*config.Chain{
		{
			Name:       "chain",
			Validators: []config.Validator{{Address: "validator"}, {Address: "validator2"}},
			Denoms: config.DenomInfos{
				{Denom: "uatom", DisplayDenom: "atom", DenomExponent: 6, ExpectedSupply: "0.1"},
				{Denom: "uignored", Ignore: null.BoolFrom(true), ExpectedSupply: "1"},
			},
			ConsumerChains: []*config.ConsumerChain{{
				Name: "consumer",
				Denoms: config.DenomInfos{
					// One base unit (0.000001) below the supply.
					{Denom: "untrn", DisplayDenom: "ntrn", DenomExponent: 6, ExpectedSupply: "100000000000000000000000"},
					{Denom: "uignored", Ignore: null.BoolFrom(true)},
				},
			}},
		},
		{
			Name:       "chain2",
			Validators: []config.Validator{{Address: "validator"}, {Address: "validator2"}},
			ConsumerChains: []*config.ConsumerChain{{
				Name: "consumer2",
			}},
		},
	}
	generator := NewSupplyGenerator(chains)
	results := generator.Generate(state)
	assert.Len(t, results, 2)

	gauge, ok := results[0].(*prometheus.GaugeVec)
	assert.True(t, ok)
	assert.Equal(t, 4, testutil.CollectAndCount(gauge))
	assert.InEpsilon(t, 0.1, testutil.ToFloat64(gauge.With(prometheus.Labels{
		"chain": "chain",
		"denom": "atom",
	})), 0.01)
	assert.InEpsilon(t, float64(200000), testutil.ToFloat64(gauge.With(prometheus.Labels{
		"chain": "chain",
		"denom": "ustake",
	})), 0.01)
	assert.InEpsilon(t, 0.1, testutil.ToFloat64(gauge.With(prometheus.Labels{
		"chain": "consumer",
		"denom": "ntrn",
	})), 0.01)
	assert.InEpsilon(t, float64(200000), testutil.ToFloat64(gauge.With(prometheus.Labels{
		"chain": "consumer",
		"denom": "ustake",
	})), 0.01)

	// supply_expected_mismatch: only amounts with Exact whose denom has
	// expected-supply; ignored denoms skipped; exact amounts in labels.
	mismatchGauge, ok := results[1].(*prometheus.GaugeVec)
	assert.True(t, ok)
	assert.Equal(t, 2, testutil.CollectAndCount(mismatchGauge))
	assert.Zero(t, testutil.ToFloat64(mismatchGauge.With(prometheus.Labels{
		"chain":    "chain",
		"denom":    "atom",
		"expected": "0.1",
		"observed": "0.1",
		"diff":     "0",
	})))
	assert.InDelta(t, 1, testutil.ToFloat64(mismatchGauge.With(prometheus.Labels{
		"chain":    "consumer",
		"denom":    "ntrn",
		"expected": "100000000000000000000000",
		"observed": "100000000000000000000000.000001",
		"diff":     "+0.000001",
	})), 0.01)
}

func TestDecimalString(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"8888888888":                     "8888888888",
		"10840004852.780000000000000000": "10840004852.78",
		"0.000000000000000001":           "0.000000000000000001",
		"-2.5":                           "-2.5",
		"0":                              "0",
	}
	for input, want := range cases {
		assert.Equal(t, want, decimalString(math.LegacyMustNewDecFromStr(input)), input)
	}
}
