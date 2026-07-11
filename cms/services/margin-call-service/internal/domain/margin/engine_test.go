package margin

import (
	"context"
	"testing"

	"github.com/bank/cms/shared/pkg/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestComputeLTV(t *testing.T) {
	exposure := decimal.NewFromInt(800000)
	collateral := decimal.NewFromInt(1000000)
	ltv := computeLTV(exposure, collateral)
	expected := decimal.NewFromInt(80)
	if !ltv.Equal(expected) {
		t.Fatalf("expected LTV 80%%, got %s", ltv)
	}
}

func TestComputeLTV_ZeroCollateral(t *testing.T) {
	ltv := computeLTV(decimal.NewFromInt(100), decimal.Zero)
	if !ltv.Equal(decimal.NewFromFloat(999.99)) {
		t.Fatalf("expected 999.99 for zero collateral, got %s", ltv)
	}
}

func TestClassifyLTV_ThreeLayers(t *testing.T) {
	agreement := &domain.CollateralAgreement{
		WarningLTVPct:     decimal.NewFromInt(70),
		MarginCallLTVPct:  decimal.NewFromInt(80),
		LiquidationLTVPct: decimal.NewFromInt(90),
		MaxLTVPct:         decimal.NewFromInt(95),
	}

	cases := []struct {
		ltv      string
		expected domain.MarginLevel
	}{
		{"65", domain.MarginLevelNormal},
		{"72", domain.MarginLevelWarning},
		{"85", domain.MarginLevelMarginCall},
		{"92", domain.MarginLevelLiquidation},
	}

	for _, tc := range cases {
		ltv, _ := decimal.NewFromString(tc.ltv)
		got := classifyLTV(ltv, agreement)
		if got != tc.expected {
			t.Errorf("LTV %s: expected %s, got %s", tc.ltv, tc.expected, got)
		}
	}
}

func TestEvaluatePortfolio_WarningTriggered(t *testing.T) {
	agreementID := uuid.New()
	loanID := uuid.New()
	assetID := uuid.New()

	repo := &mockRepo{
		agreement: &domain.CollateralAgreement{
			ID:                  agreementID,
			WarningLTVPct:       decimal.NewFromInt(70),
			MarginCallLTVPct:    decimal.NewFromInt(80),
			LiquidationLTVPct:   decimal.NewFromInt(90),
		},
		loan: &domain.LoanAccount{
			ID:                 loanID,
			CustomerID:         "CUST-001",
			OutstandingBalance: decimal.NewFromInt(750000),
		},
		allocations: []domain.CollateralAllocation{
			{AssetID: assetID, AllocatedPctOfAsset: decimal.NewFromInt(100)},
		},
		assetNetValues: map[uuid.UUID]decimal.Decimal{
			assetID: decimal.NewFromInt(1000000),
		},
		currentLevel: domain.MarginLevelNormal,
	}

	engine := NewEngine(repo, nil, nil, nil)
	result, err := engine.EvaluatePortfolio(context.Background(), agreementID, loanID)
	if err != nil {
		t.Fatal(err)
	}
	if result.NewLevel != domain.MarginLevelWarning {
		t.Fatalf("expected WARNING at 75%% LTV, got %s", result.NewLevel)
	}
	if !result.Actions.SendNotification {
		t.Fatal("expected notification action")
	}
}

// mockRepo is an in-memory stub for unit tests.
type mockRepo struct {
	agreement      *domain.CollateralAgreement
	loan           *domain.LoanAccount
	allocations    []domain.CollateralAllocation
	assetNetValues map[uuid.UUID]decimal.Decimal
	currentLevel   domain.MarginLevel
}

func (m *mockRepo) GetAgreement(_ context.Context, _ uuid.UUID) (*domain.CollateralAgreement, error) {
	return m.agreement, nil
}
func (m *mockRepo) GetLoanAccount(_ context.Context, _ uuid.UUID) (*domain.LoanAccount, error) {
	return m.loan, nil
}
func (m *mockRepo) GetActiveAllocations(_ context.Context, _, _ uuid.UUID) ([]domain.CollateralAllocation, error) {
	return m.allocations, nil
}
func (m *mockRepo) GetAssetNetValue(_ context.Context, id uuid.UUID) (decimal.Decimal, error) {
	return m.assetNetValues[id], nil
}
func (m *mockRepo) GetCurrentMarginState(_ context.Context, _, _ uuid.UUID) (domain.MarginLevel, error) {
	return m.currentLevel, nil
}
func (m *mockRepo) GetLatestMarginEventHash(_ context.Context) (string, error) { return "", nil }
func (m *mockRepo) SaveMarginEvent(_ context.Context, _ domain.MarginEvent) error { return nil }
func (m *mockRepo) UpsertMarginState(_ context.Context, _, _ uuid.UUID, _ domain.MarginLevel, _ decimal.Decimal, _ uuid.UUID) error {
	return nil
}
func (m *mockRepo) EnqueueNotification(_ context.Context, _ string, _ uuid.UUID, _ []string, _ string, _ map[string]any) error {
	return nil
}
func (m *mockRepo) ApplyAccountFreeze(_ context.Context, _ string, _ uuid.UUID, _ []string) error {
	return nil
}
func (m *mockRepo) CreateLiquidationDossier(_ context.Context, _, _, _ uuid.UUID, _ string, _, _ decimal.Decimal) (uuid.UUID, error) {
	return uuid.New(), nil
}
func (m *mockRepo) UpdatePortfolioSnapshot(_ context.Context, _ domain.PortfolioLTV) error { return nil }
