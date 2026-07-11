package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// AssetClass represents supported collateral asset types.
type AssetClass string

const (
	AssetClassRealEstate           AssetClass = "REAL_ESTATE"
	AssetClassVehicle              AssetClass = "VEHICLE"
	AssetClassGoldPreciousMetal    AssetClass = "GOLD_PRECIOUS_METAL"
	AssetClassCorporateStock       AssetClass = "CORPORATE_STOCK"
	AssetClassGovernmentHub        AssetClass = "GOVERNMENT_COLLATERAL_HUB"
	AssetClassMobileSIM            AssetClass = "MOBILE_SIM"
	AssetClassDigitalPromissory    AssetClass = "DIGITAL_PROMISSORY_NOTE"
)

// MarginLevel represents the 3-layer LTV threshold mechanism.
type MarginLevel string

const (
	MarginLevelNormal      MarginLevel = "NORMAL"
	MarginLevelWarning     MarginLevel = "WARNING"     // Yellow
	MarginLevelMarginCall  MarginLevel = "MARGIN_CALL" // Orange
	MarginLevelLiquidation MarginLevel = "LIQUIDATION" // Red
)

// CollateralAsset is the aggregate root for pledged assets.
type CollateralAsset struct {
	ID              uuid.UUID
	AssetReference  string
	AssetClass      AssetClass
	CustomerID      string
	CurrencyCode    string
	CurrentValue    decimal.Decimal
	HaircutPct      decimal.Decimal
	NetValue        decimal.Decimal
	Status          string
	Metadata        map[string]any
	Version         int64
	LastValuedAt    *time.Time
}

// CollateralAgreement holds legal pledging terms and LTV thresholds.
type CollateralAgreement struct {
	ID                  uuid.UUID
	AgreementReference  string
	CustomerID          string
	MaxLTVPct           decimal.Decimal
	WarningLTVPct       decimal.Decimal
	MarginCallLTVPct    decimal.Decimal
	LiquidationLTVPct   decimal.Decimal
	AggregateHaircutPct decimal.Decimal
	ReleaseStrategy     string
	Status              string
}

// CollateralAllocation maps assets to loan accounts (cross-collateralization).
type CollateralAllocation struct {
	ID                       uuid.UUID
	AgreementID              uuid.UUID
	AssetID                  uuid.UUID
	LoanAccountID            uuid.UUID
	AllocatedAmount          decimal.Decimal
	AllocatedPctOfAsset      decimal.Decimal
	HaircutPctAtAllocation   decimal.Decimal
	EffectiveCollateralValue decimal.Decimal
	ReleasedAmount           decimal.Decimal
	ReleasedPct              decimal.Decimal
	Status                   string
	PriorityRank             int
}

// LoanAccount mirrors core banking loan exposure.
type LoanAccount struct {
	ID                 uuid.UUID
	CoreBankingRef     string
	CustomerID         string
	CurrencyCode       string
	OutstandingBalance decimal.Decimal
	Status             string
}

// PortfolioLTV is the computed risk snapshot for margin evaluation.
type PortfolioLTV struct {
	AgreementID        uuid.UUID
	LoanAccountID      uuid.UUID
	TotalCollateralNet decimal.Decimal
	TotalLoanExposure  decimal.Decimal
	CurrentLTVPct      decimal.Decimal
	MarginLevel        MarginLevel
	RWAEstimate        decimal.Decimal
	CalculatedAt       time.Time
}

// MarginEvent is an immutable record of a margin threshold breach.
type MarginEvent struct {
	ID                   uuid.UUID
	AgreementID          uuid.UUID
	LoanAccountID        uuid.UUID
	PreviousLevel        MarginLevel
	NewLevel             MarginLevel
	CurrentLTVPct        decimal.Decimal
	ThresholdBreached    decimal.Decimal
	CollateralNet        decimal.Decimal
	LoanExposure         decimal.Decimal
	CorrelationID        uuid.UUID
	ContentHash          string
	RecordedAt           time.Time
}

// HaircutInput drives dynamic haircut calculation.
type HaircutInput struct {
	AssetClass        AssetClass
	BaseHaircutPct    decimal.Decimal
	VolatilityFactor  decimal.Decimal
	MarketDeltaPct    decimal.Decimal // recent valuation change
	ConcentrationPct  decimal.Decimal // portfolio concentration
	CurrencyMismatch  bool
}

// HaircutResult is the output of dynamic haircut calculation.
type HaircutResult struct {
	AppliedHaircutPct decimal.Decimal
	NetValue          decimal.Decimal
	GrossValue        decimal.Decimal
	RuleCode          string
}
