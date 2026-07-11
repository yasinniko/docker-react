# CMS Architecture — Design Document

## 1. Strategic Context

The Collateral Management System (CMS) sits between **Core Banking** (loan accounts, customer accounts) and **external valuation platforms** (stock exchanges, gold hubs, cadastral registries, government collateral hubs). It enforces Basel III-inspired dynamic risk monitoring without replacing the bank's general ledger.

## 2. Clean Architecture Layers

Each microservice follows:

```
cmd/server/          → composition root, DI wiring
internal/handler/    → HTTP/GRPC adapters (inbound)
internal/domain/     → business logic (margin engine, release calculator)
internal/repository/ → PostgreSQL adapters (outbound) [stub in skeleton]
internal/port/       → interfaces for external systems
```

Dependencies point inward: handlers → domain → ports. Infrastructure implements ports.

## 3. Data Model — Many-to-Many Collateralization

### collateral_asset
Physical or financial asset metadata. `metadata JSONB` accommodates class-specific fields without schema churn.

### collateral_agreement
Legal wrapper defining LTV thresholds, haircuts, release strategy, and digital signature. One customer may have multiple agreements.

### collateral_allocation
The **join entity** enabling:
- One asset → multiple loans (split `allocated_pct_of_asset`)
- Multiple assets → one loan (multiple allocation rows)

DB trigger `check_asset_allocation_capacity` enforces that total pledged percentage never exceeds `100 - encumbrance_pct`.

## 4. Event Sourcing & Audit

State changes that require non-repudiation append to immutable tables:

| Table | Events |
|-------|--------|
| `valuation_event` | Mark-to-market updates |
| `margin_event` | Threshold breaches |
| `audit_trail` | All CRUD / workflow actions |

Each row carries `content_hash` linked to `previous_hash` forming a tamper-evident chain. Triggers reject UPDATE/DELETE.

## 5. Dynamic Valuation Pipeline

```
External API ──webhook──► valuation_webhook_inbox
                              │
CRON scheduler ──────────────►│──► valuation_event (append)
                              │
                              ▼
                    asset_valuation_snapshot (projection)
                              │
                              ▼
                    margin-call-service (LTV re-evaluation)
```

Idempotency via `(provider_id, idempotency_key)` on webhook inbox.

## 6. Margin Call State Machine

```mermaid
stateDiagram-v2
    [*] --> NORMAL
    NORMAL --> WARNING : LTV >= warning_ltv_pct
    WARNING --> MARGIN_CALL : LTV >= margin_call_ltv_pct
    MARGIN_CALL --> LIQUIDATION : LTV >= liquidation_ltv_pct
    WARNING --> NORMAL : Manual resolution / collateral top-up
    MARGIN_CALL --> WARNING : Partial remediation
    LIQUIDATION --> [*] : Foreclosure complete
```

Escalation is automatic; de-escalation requires manual resolution (configurable in engine).

## 7. Gradual Release

`release_schedule_entry` links allocation releases to installment numbers. On core banking payment event:

1. Match installment to schedule entry
2. Reduce `effective_collateral_value` pro-rata
3. Emit `CollateralReleasedEvent`
4. Re-run margin evaluation

## 8. RWA Optimization (Basel III)

`allocation_optimization_run` stores solver output proposing allocation reshuffling to minimize RWA while respecting LTV caps. Risk Manager approves before application.

## 9. Integration Points

| System | Protocol | Purpose |
|--------|----------|---------|
| Core Banking | REST/gRPC | Loan balances, account freeze |
| Legal Foreclosure MS | Async message | Liquidation dossiers |
| Notification Hub | Outbox pattern | SMS, Push, Email |
| Stock/Gold/Cadastral APIs | Webhook + CRON | Mark-to-market |

## 10. Performance Considerations

- **Read path**: `portfolio_ltv_snapshot` + Redis cache → target < 500ms P99
- **Write path**: Append-only events + async projection updates
- **Batch revaluation**: `revaluation_job` with parallel asset processing
- **Indexes**: Partial indexes on active statuses; GIN on JSONB metadata

## 11. Security & RBAC

Permissions are resource-action pairs (e.g. `margin:liquidate`). Gateway validates JWT claims against `cms_role_permission` before proxying.

| Role | Key Permissions |
|------|-----------------|
| Branch Officer | asset:create, agreement:create, allocation:create |
| Valuator | valuation:create, valuation:approve |
| Risk Manager | margin:configure, allocation:optimize |
| Legal Officer | margin:liquidate, audit:read |

## 12. Deployment Topology

Kubernetes recommended: each service as Deployment + HPA. Postgres as managed RDS/Cloud SQL. Redis cluster for cache. Event bus (Kafka/NATS) for cross-service async workflows in production.
