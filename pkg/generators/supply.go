package generators

import (
	"main/pkg/config"
	"main/pkg/constants"
	fetchersPkg "main/pkg/fetchers"
	statePkg "main/pkg/state"
	"main/pkg/types"
	"strings"

	sdkmath "cosmossdk.io/math"
	"github.com/prometheus/client_golang/prometheus"
)

type SupplyGenerator struct {
	Chains []*config.Chain
}

func NewSupplyGenerator(chains []*config.Chain) *SupplyGenerator {
	return &SupplyGenerator{Chains: chains}
}

func (g *SupplyGenerator) Generate(state *statePkg.State) []prometheus.Collector {
	data, ok := statePkg.StateGet[fetchersPkg.SupplyData](state, constants.FetcherNameSupply)
	if !ok {
		return []prometheus.Collector{}
	}

	supplyGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: constants.MetricsPrefix + "supply",
			Help: "Total chain supply",
		},
		[]string{"chain", "denom"},
	)

	// Compared as decimals, not floats: a float64 holds about 16 significant
	// digits, so the supply gauge above cannot show a small change to a large
	// supply. The amounts go in labels, exact, for alert messages.
	mismatchGauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: constants.MetricsPrefix + "supply_expected_mismatch",
			Help: "1 if total supply differs from the denom's expected-supply, 0 if they are exactly equal; " +
				"expected, observed and diff (observed - expected) labels hold the exact amounts in the display denom",
		},
		[]string{"chain", "denom", "expected", "observed", "diff"},
	)

	set := func(chainName string, denoms config.DenomInfos, supplies []types.Amount) {
		for _, supply := range supplies {
			amountConverted := denoms.Convert(&supply)
			if amountConverted == nil {
				continue
			}

			supplyGauge.With(prometheus.Labels{
				"chain": chainName,
				"denom": amountConverted.Denom,
			}).Set(amountConverted.Amount)

			check := denoms.CheckSupply(&supply)
			if check == nil {
				continue
			}

			diff := decimalString(check.Diff)
			if check.Diff.IsPositive() {
				diff = "+" + diff
			}

			mismatch := 0.0
			if !check.Equal {
				mismatch = 1
			}

			mismatchGauge.With(prometheus.Labels{
				"chain":    chainName,
				"denom":    check.Denom,
				"expected": decimalString(check.Expected),
				"observed": decimalString(check.Observed),
				"diff":     diff,
			}).Set(mismatch)
		}
	}

	for _, chain := range g.Chains {
		for _, consumer := range chain.ConsumerChains {
			if consumerSupplies, ok := data.Supplies[consumer.Name]; ok {
				set(consumer.Name, consumer.Denoms, consumerSupplies)
			}
		}

		if chainSupplies, ok := data.Supplies[chain.Name]; ok {
			set(chain.Name, chain.Denoms, chainSupplies)
		}
	}

	return []prometheus.Collector{supplyGauge, mismatchGauge}
}

// decimalString formats a decimal without trailing zeros, so
// 10840004852.780000000000000000 becomes 10840004852.78.
func decimalString(value sdkmath.LegacyDec) string {
	text := value.String()
	if !strings.Contains(text, ".") {
		return text
	}

	return strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
}
