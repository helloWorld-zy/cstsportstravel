<!-- SPECKIT START -->
## Project Constitution
Constitution: `.specify/memory/constitution.md` (v1.0.0)

## Current Plan
Plan: `specs/003-cruise-analytics-tenant/plan.md`
Feature: `specs/003-cruise-analytics-tenant/spec.md`
Data Model: `specs/003-cruise-analytics-tenant/data-model.md`
API Contracts: `specs/003-cruise-analytics-tenant/contracts/`
Tasks: `specs/003-cruise-analytics-tenant/tasks.md` (196 tasks)
Quickstart: `specs/003-cruise-analytics-tenant/quickstart.md`

## Previous Plan (completed)
Plan: `specs/002-outbound-supplier-distribution/plan.md` (193 tasks)

## Key Constraints (from Constitution)
- Backend: Go 1.26+, Gin, GORM v2 + pgx
- Database: PostgreSQL 17.x (dev)
- Security: TLS 1.3, AES-256-GCM field encryption, JWT RS256, RBAC, audit logs ≥6 months
- Deployment: Windows Server 2022, WinSW services
- Delivery: MVP (domestic tour) → Phase 2 (outbound + supplier) → Phase 3 (cruise + analytics + multi-tenant)
<!-- SPECKIT END -->
