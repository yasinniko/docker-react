package haircut

import (
	"github.com/bank/cms/shared/pkg/domain"
	"github.com/shopspring/decimal"
)

// Calculator applies Basel III-inspired dynamic haircut rules.
type Calculator struct {
	MaxHaircutPct decimal.Decimal
	MinHaircutPct decimal.Decimal
}

// NewCalculator returns a calculator with sensible defaults.
func NewCalculator() *Calculator {
	return &Calculator{
		MaxHaircutPct: decimal.NewFromInt(50),
		MinHaircutPct: decimal.NewFromInt(0),
	}
}

// Compute derives the applied haircut and net collateral value.
func (c *Calculator) Compute(input domain.HaircutInput, grossValue decimal.Decimal) domain.HaircutResult {
	haircut := input.BaseHaircutPct

	// Volatility add-on: larger recent market moves increase haircut
	if input.MarketDeltaPct.Abs().GreaterThan(decimal.NewFromFloat(5)) {
		addOn := input.MarketDeltaPct.Abs().Mul(decimal.NewFromFloat(0.1))
		haircut = haircut.Add(addOn)
	}

	// Concentration penalty
	if input.ConcentrationPct.GreaterThan(decimal.NewFromInt(25)) {
		haircut = haircut.Add(decimal.NewFromFloat(2.5))
	}

	// Currency mismatch penalty
	if input.CurrencyMismatch {
		haircut = haircut.Add(decimal.NewFromFloat(8))
	}

	// Asset-class volatility factor
	haircut = haircut.Mul(input.VolatilityFactor)

	// Clamp to bounds
	if haircut.LessThan(c.MinHaircutPct) {
		haircut = c.MinHaircutPct
	}
	if haircut.GreaterThan(c.MaxHaircutPct) {
		haircut = c.MaxHaircutPct
	}

	net := grossValue.Mul(decimal.NewFromInt(100).Sub(haircut)).Div(decimal.NewFromInt(100))

	return domain.HaircutResult{
		AppliedHaircutPct: haircut,
		NetValue:          net,
		GrossValue:        grossValue,
		RuleCode:          ruleCodeForClass(input.AssetClass),
	}
}

func ruleCodeForClass(ac domain.AssetClass) string {
	switch ac {
	case domain.AssetClassCorporateStock:
		return "STOCK_VOL_ADJ"
	case domain.AssetClassGoldPreciousMetal:
		return "GOLD_STD"
	case domain.AssetClassRealEstate:
		return "RE_CADASTRAL"
	default:
		return "DEFAULT_BASE"
	}
}
