# Smart & Dynamic Collateral Management System (CMS)

Bank-grade collateral management platform aligned with **Basel III** risk principles: dynamic LTV monitoring, RWA optimization, event-sourced audit trails, and a 3-layer margin call engine.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         API Gateway (:8080)                              │
│              JWT / RBAC │ Rate Limit │ Request Correlation               │
└──────┬──────────┬──────────┬──────────┬──────────┬─────────────────────┘
       │          │          │          │          │
       ▼          ▼          ▼          ▼          ▼
  Asset Svc  Valuation  Allocation  Margin Call  Agreement
   :8081       :8082      :8083       :8084       :8085
       │          │          │          │          │
       └──────────┴──────────┴────┬─────┴──────────┘
                                    ▼
                          PostgreSQL 16 (ACID)
                          Redis 7 (valuation cache)
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
            Stock Market API   Gold Hub API   Cadastral API
            (Webhook/CRON)     (Webhook)      (Webhook/CRON)
```

## Core Modules

| Module | Service | Responsibility |
|--------|---------|----------------|
| Multi-Asset Engine | `asset-service` | Onboard RE, vehicles, gold, stocks, gov hubs, SIM, promissory notes |
| Dynamic Valuation | `valuation-service` | Mark-to-market via webhooks & CRON; event-sourced `valuation_event` |
| Cross-Collateralization | `allocation-service` | M:N asset↔loan mapping; gradual/linear release |
| Margin Call Engine | `margin-call-service` | 3-layer LTV thresholds → notify / freeze / liquidate |
| Legal Pledging | `agreement-service` | Agreements, haircuts, digital signatures |

## Margin Call — 3-Layer Thresholds

| Level | Color | LTV Breach | Automated Action |
|-------|-------|------------|------------------|
| WARNING | Yellow | ≥ `warning_ltv_pct` | SMS + Push notification |
| MARGIN_CALL | Orange | ≥ `margin_call_ltv_pct` | Freeze minor retail accounts |
| LIQUIDATION | Red | ≥ `liquidation_ltv_pct` | Route dossier to Legal Foreclosure MS |

Sample evaluation flow (see `services/margin-call-service/internal/domain/margin/engine.go`):

```go
ltv := (loanExposure / collateralNet) * 100
level := classifyLTV(ltv, agreement)  // NORMAL → WARNING → MARGIN_CALL → LIQUIDATION
if levelEscalated { executeWorkflow(level) }
```

## Database Schema

Migrations live in `migrations/` (applied in order on `docker compose up`):

| Migration | Contents |
|-----------|----------|
| `001` | Extensions, enums, asset taxonomy, valuation providers |
| `002` | RBAC (Branch Officer, Valuator, Risk Manager, Legal Officer) |
| `003` | `collateral_asset`, `collateral_agreement`, `collateral_allocation`, `loan_account` |
| `004` | Event-sourced `valuation_event`, digital signatures, webhook inbox |
| `005` | Release schedules, portfolio LTV snapshots, RWA optimization runs |
| `006` | Margin events, account freezes, liquidation dossiers, notification outbox |
| `007` | Immutable `audit_trail` with hash-chain integrity |

### Entity Relationships

```
loan_account ◄──── collateral_allocation ────► collateral_asset
                         │                           ▲
                         ▼                           │
                collateral_agreement ──── agreement_asset
```

## Quick Start

```bash
cd cms
docker compose up -d --build   # Postgres + all services
make test                      # Run Go unit tests
```

Apply migrations manually:

```bash
make migrate
```

## API Endpoints (via Gateway)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/assets` | Onboard collateral asset |
| POST | `/api/v1/valuations` | Submit valuation |
| POST | `/api/v1/valuations/webhook/{provider}` | External API webhook |
| POST | `/api/v1/allocations` | Cross-collateralize asset to loan |
| POST | `/api/v1/allocations/{id}/release` | Gradual release |
| POST | `/api/v1/margin/evaluate` | Trigger LTV margin check |
| POST | `/api/v1/agreements` | Create pledging agreement |
| POST | `/api/v1/agreements/{id}/sign` | Digital signature |

## Non-Functional Design

- **ACID + Event Sourcing**: Append-only `valuation_event`, `margin_event`, `audit_trail` with UPDATE/DELETE triggers blocked
- **Non-Repudiation**: SHA-256 hash chains + RS256 digital signatures on agreements
- **Performance**: `portfolio_ltv_snapshot` denormalized table + Redis cache for sub-500ms valuation reads
- **Concurrency**: Optimistic locking (`version` column) + DB trigger preventing over-allocation
- **RBAC**: Granular permissions seeded for banking roles

## Project Structure

```
cms/
├── migrations/           # PostgreSQL DDL
├── shared/pkg/           # Domain models, events, audit, haircut calculator
├── services/
│   ├── api-gateway/
│   ├── asset-service/
│   ├── valuation-service/
│   ├── allocation-service/
│   ├── margin-call-service/   # ← Margin engine implementation
│   └── agreement-service/
├── docker-compose.yml
├── Dockerfile
└── docs/architecture.md
```

See [docs/architecture.md](docs/architecture.md) for detailed design decisions.
