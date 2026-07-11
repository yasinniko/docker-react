package margin

import (
	"context"
	"fmt"
	"time"

	"github.com/bank/cms/shared/pkg/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// WorkflowAction describes side effects triggered by margin level changes.
type WorkflowAction struct {
	SendNotification   bool
	NotificationChannels []string
	FreezeAccounts     bool
	RouteToLegal       bool
	TemplateCode       string
}

// EvaluationResult is the output of a margin check cycle.
type EvaluationResult struct {
	Portfolio        domain.PortfolioLTV
	PreviousLevel    domain.MarginLevel
	NewLevel         domain.MarginLevel
	LevelChanged     bool
	Actions          WorkflowAction
	MarginEvent      *domain.MarginEvent
}

// Repository defines persistence for margin operations.
type Repository interface {
	GetAgreement(ctx context.Context, agreementID uuid.UUID) (*domain.CollateralAgreement, error)
	GetLoanAccount(ctx context.Context, loanID uuid.UUID) (*domain.LoanAccount, error)
	GetActiveAllocations(ctx context.Context, agreementID, loanID uuid.UUID) ([]domain.CollateralAllocation, error)
	GetAssetNetValue(ctx context.Context, assetID uuid.UUID) (decimal.Decimal, error)
	GetCurrentMarginState(ctx context.Context, agreementID, loanID uuid.UUID) (domain.MarginLevel, error)
	GetLatestMarginEventHash(ctx context.Context) (string, error)
	SaveMarginEvent(ctx context.Context, event domain.MarginEvent) error
	UpsertMarginState(ctx context.Context, agreementID, loanID uuid.UUID, level domain.MarginLevel, ltv decimal.Decimal, eventID uuid.UUID) error
	EnqueueNotification(ctx context.Context, customerID string, eventID uuid.UUID, channels []string, template string, payload map[string]any) error
	ApplyAccountFreeze(ctx context.Context, customerID string, eventID uuid.UUID, accountRefs []string) error
	CreateLiquidationDossier(ctx context.Context, eventID, agreementID, loanID uuid.UUID, customerID string, exposure, shortfall decimal.Decimal) (uuid.UUID, error)
	UpdatePortfolioSnapshot(ctx context.Context, snapshot domain.PortfolioLTV) error
}

// NotificationPort dispatches multichannel alerts.
type NotificationPort interface {
	Send(ctx context.Context, customerID string, channels []string, template string, data map[string]any) error
}

// LegalForeclosurePort routes dossiers to the Legal microservice.
type LegalForeclosurePort interface {
	RouteDossier(ctx context.Context, dossierID uuid.UUID, payload map[string]any) error
}

// CoreBankingPort integrates with core banking for account freezes.
type CoreBankingPort interface {
	FreezeMinorRetailAccounts(ctx context.Context, customerID string, reason string) ([]string, error)
}

// Engine evaluates portfolio LTV and triggers the 3-layer margin workflow.
type Engine struct {
	repo         Repository
	notifier     NotificationPort
	legal        LegalForeclosurePort
	coreBanking  CoreBankingPort
	cooldown     time.Duration
}

// NewEngine constructs a margin call engine with injected dependencies.
func NewEngine(repo Repository, notifier NotificationPort, legal LegalForeclosurePort, core CoreBankingPort) *Engine {
	return &Engine{
		repo:        repo,
		notifier:    notifier,
		legal:       legal,
		coreBanking: core,
		cooldown:    4 * time.Hour,
	}
}

// EvaluatePortfolio computes LTV and applies threshold logic for one agreement-loan pair.
func (e *Engine) EvaluatePortfolio(ctx context.Context, agreementID, loanID uuid.UUID) (*EvaluationResult, error) {
	agreement, err := e.repo.GetAgreement(ctx, agreementID)
	if err != nil {
		return nil, fmt.Errorf("get agreement: %w", err)
	}
	loan, err := e.repo.GetLoanAccount(ctx, loanID)
	if err != nil {
		return nil, fmt.Errorf("get loan: %w", err)
	}
	allocations, err := e.repo.GetActiveAllocations(ctx, agreementID, loanID)
	if err != nil {
		return nil, fmt.Errorf("get allocations: %w", err)
	}

	collateralNet, err := e.sumEffectiveCollateral(ctx, allocations)
	if err != nil {
		return nil, err
	}

	loanExposure := loan.OutstandingBalance
	ltv := computeLTV(loanExposure, collateralNet)
	newLevel := classifyLTV(ltv, agreement)
	previousLevel, err := e.repo.GetCurrentMarginState(ctx, agreementID, loanID)
	if err != nil {
		previousLevel = domain.MarginLevelNormal
	}

	portfolio := domain.PortfolioLTV{
		AgreementID:        agreementID,
		LoanAccountID:      loanID,
		TotalCollateralNet: collateralNet,
		TotalLoanExposure:  loanExposure,
		CurrentLTVPct:      ltv,
		MarginLevel:        newLevel,
		CalculatedAt:       time.Now().UTC(),
	}
	_ = e.repo.UpdatePortfolioSnapshot(ctx, portfolio)

	result := &EvaluationResult{
		Portfolio:     portfolio,
		PreviousLevel: previousLevel,
		NewLevel:      newLevel,
		LevelChanged:  newLevel != previousLevel,
	}

	if !result.LevelChanged && newLevel == domain.MarginLevelNormal {
		return result, nil
	}

	// Only escalate (never auto-de-escalate without manual resolution)
	if marginSeverity(newLevel) <= marginSeverity(previousLevel) && newLevel != domain.MarginLevelNormal {
		result.NewLevel = previousLevel
		result.LevelChanged = false
		return result, nil
	}

	if result.LevelChanged {
		actions := e.actionsForLevel(newLevel)
		result.Actions = actions

		correlationID := uuid.New()
		prevHash, _ := e.repo.GetLatestMarginEventHash(ctx)
		event := domain.MarginEvent{
			ID:                uuid.New(),
			AgreementID:       agreementID,
			LoanAccountID:     loanID,
			PreviousLevel:     previousLevel,
			NewLevel:          newLevel,
			CurrentLTVPct:     ltv,
			ThresholdBreached: thresholdForLevel(newLevel, agreement),
			CollateralNet:     collateralNet,
			LoanExposure:      loanExposure,
			CorrelationID:     correlationID,
			RecordedAt:        time.Now().UTC(),
		}
		event.ContentHash = hashMarginEvent(event, prevHash)
		result.MarginEvent = &event

		if err := e.repo.SaveMarginEvent(ctx, event); err != nil {
			return nil, fmt.Errorf("save margin event: %w", err)
		}
		if err := e.repo.UpsertMarginState(ctx, agreementID, loanID, newLevel, ltv, event.ID); err != nil {
			return nil, fmt.Errorf("upsert margin state: %w", err)
		}

		if err := e.executeWorkflow(ctx, loan.CustomerID, event, actions, collateralNet, loanExposure); err != nil {
			return nil, fmt.Errorf("execute workflow: %w", err)
		}
	}

	return result, nil
}

// EvaluateCustomerPortfolios runs margin checks across all active agreement-loan pairs.
func (e *Engine) EvaluateCustomerPortfolios(ctx context.Context, pairs []struct{ AgreementID, LoanID uuid.UUID }) ([]*EvaluationResult, error) {
	results := make([]*EvaluationResult, 0, len(pairs))
	for _, p := range pairs {
		r, err := e.EvaluatePortfolio(ctx, p.AgreementID, p.LoanID)
		if err != nil {
			return results, err
		}
		results = append(results, r)
	}
	return results, nil
}

func (e *Engine) sumEffectiveCollateral(ctx context.Context, allocations []domain.CollateralAllocation) (decimal.Decimal, error) {
	total := decimal.Zero
	for _, a := range allocations {
		net, err := e.repo.GetAssetNetValue(ctx, a.AssetID)
		if err != nil {
			return decimal.Zero, err
		}
		// Pro-rata share minus already released portion
		pledged := net.Mul(a.AllocatedPctOfAsset).Div(decimal.NewFromInt(100))
		released := pledged.Mul(a.ReleasedPct).Div(decimal.NewFromInt(100))
		total = total.Add(pledged.Sub(released))
	}
	return total, nil
}

// computeLTV returns Loan-to-Value as percentage: (Exposure / Collateral) * 100.
// Returns 999.99 when collateral is zero to force liquidation classification.
func computeLTV(exposure, collateralNet decimal.Decimal) decimal.Decimal {
	if collateralNet.IsZero() {
		return decimal.NewFromFloat(999.99)
	}
	return exposure.Div(collateralNet).Mul(decimal.NewFromInt(100))
}

// classifyLTV maps current LTV against agreement thresholds (Basel III dynamic monitoring).
func classifyLTV(ltv decimal.Decimal, agreement *domain.CollateralAgreement) domain.MarginLevel {
	switch {
	case ltv.GreaterThanOrEqual(agreement.LiquidationLTVPct):
		return domain.MarginLevelLiquidation
	case ltv.GreaterThanOrEqual(agreement.MarginCallLTVPct):
		return domain.MarginLevelMarginCall
	case ltv.GreaterThanOrEqual(agreement.WarningLTVPct):
		return domain.MarginLevelWarning
	default:
		return domain.MarginLevelNormal
	}
}

func thresholdForLevel(level domain.MarginLevel, agreement *domain.CollateralAgreement) decimal.Decimal {
	switch level {
	case domain.MarginLevelWarning:
		return agreement.WarningLTVPct
	case domain.MarginLevelMarginCall:
		return agreement.MarginCallLTVPct
	case domain.MarginLevelLiquidation:
		return agreement.LiquidationLTVPct
	default:
		return decimal.Zero
	}
}

func marginSeverity(level domain.MarginLevel) int {
	switch level {
	case domain.MarginLevelLiquidation:
		return 3
	case domain.MarginLevelMarginCall:
		return 2
	case domain.MarginLevelWarning:
		return 1
	default:
		return 0
	}
}

func (e *Engine) actionsForLevel(level domain.MarginLevel) WorkflowAction {
	switch level {
	case domain.MarginLevelWarning:
		return WorkflowAction{
			SendNotification:     true,
			NotificationChannels: []string{"SMS", "PUSH"},
			TemplateCode:         "MARGIN_WARNING_YELLOW",
		}
	case domain.MarginLevelMarginCall:
		return WorkflowAction{
			SendNotification:     true,
			NotificationChannels: []string{"SMS", "PUSH", "EMAIL"},
			FreezeAccounts:       true,
			TemplateCode:         "MARGIN_CALL_ORANGE",
		}
	case domain.MarginLevelLiquidation:
		return WorkflowAction{
			SendNotification:     true,
			NotificationChannels: []string{"SMS", "EMAIL"},
			RouteToLegal:         true,
			TemplateCode:         "MARGIN_LIQUIDATION_RED",
		}
	default:
		return WorkflowAction{}
	}
}

func (e *Engine) executeWorkflow(ctx context.Context, customerID string, event domain.MarginEvent, actions WorkflowAction, collateral, exposure decimal.Decimal) error {
	payload := map[string]any{
		"ltv_pct":        event.CurrentLTVPct.String(),
		"margin_level":   string(event.NewLevel),
		"collateral_net": collateral.String(),
		"loan_exposure":  exposure.String(),
	}

	if actions.SendNotification {
		if err := e.repo.EnqueueNotification(ctx, customerID, event.ID, actions.NotificationChannels, actions.TemplateCode, payload); err != nil {
			return err
		}
		if e.notifier != nil {
			_ = e.notifier.Send(ctx, customerID, actions.NotificationChannels, actions.TemplateCode, payload)
		}
	}

	if actions.FreezeAccounts && e.coreBanking != nil {
		frozen, err := e.coreBanking.FreezeMinorRetailAccounts(ctx, customerID, "MARGIN_CALL")
		if err != nil {
			return err
		}
		if len(frozen) > 0 {
			if err := e.repo.ApplyAccountFreeze(ctx, customerID, event.ID, frozen); err != nil {
				return err
			}
		}
	}

	if actions.RouteToLegal {
		shortfall := exposure.Sub(collateral)
		if shortfall.IsNegative() {
			shortfall = decimal.Zero
		}
		dossierID, err := e.repo.CreateLiquidationDossier(ctx, event.ID, event.AgreementID, event.LoanAccountID, customerID, exposure, shortfall)
		if err != nil {
			return err
		}
		if e.legal != nil {
			payload["dossier_id"] = dossierID.String()
			_ = e.legal.RouteDossier(ctx, dossierID, payload)
		}
	}

	return nil
}

func hashMarginEvent(event domain.MarginEvent, previousHash string) string {
	raw := fmt.Sprintf("%s|%s|%s|%s|%s",
		previousHash,
		event.AgreementID,
		event.LoanAccountID,
		event.NewLevel,
		event.CurrentLTVPct.String(),
	)
	// Simplified; production uses audit.Chain
	return fmt.Sprintf("%x", raw)
}
