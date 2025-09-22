# Tasks: CPF Engine

**Input**: Design documents from `/specs/001-cpf-engine-oa/`
**Prerequisites**: plan.md (required), research.md, data-model.md, contracts/

## ⚠️ CONSTITUTIONAL REQUIREMENTS ⚠️

**Library-First Architecture (NON-NEGOTIABLE)**: Every feature MUST begin as a standalone library before application integration.

**Test-Driven Development (NON-NEGOTIABLE)**: No implementation code until:
1. Unit tests are written
2. Tests are validated and approved by user
3. Tests are confirmed to FAIL (Red phase)
4. Red-Green-Refactor cycle strictly enforced

## Execution Flow (main)
```
1. Load plan.md from feature directory
   → If not found: ERROR "No implementation plan found"
   → Extract: tech stack, libraries, structure
2. Load optional design documents:
   → data-model.md: Extract entities → model tasks
   → contracts/: Each file → contract test task
   → research.md: Extract decisions → setup tasks
3. Generate tasks by category:
   → Setup: project init, dependencies, linting, regional module framework
   → Library: extract features into standalone libraries, library testing and documentation
   → Tests: contract tests, integration tests, financial accuracy tests, regional compliance tests
   → Core: models, services, CLI commands, calculation engines, regional modules
   → Integration: DB, middleware, logging, user data input systems
   → Security: encryption, multi-regional compliance (GDPR/PDPA/PDPO), audit trails
   → Regional: module certification, data residency validation (cross-border testing optional)
   → Polish: unit tests, performance, docs
4. Apply task rules:
   → Different files = mark [P] for parallel
   → Same file = sequential (no [P])
   → Tests before implementation (TDD)
5. Number tasks sequentially (T001, T002...)
6. Generate dependency graph
7. Create parallel execution examples
8. Validate task completeness:
   → All contracts have tests?
   → All entities have models?
   → All endpoints implemented?
9. Return: SUCCESS (tasks ready for execution)
```

## Format: `[ID] [P?] Description`
- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

## Path Conventions
- **Web app**: `backend/src/`, `frontend/src/`
- **Libraries**: `lib/` for standalone libraries before application integration
- Paths based on plan.md structure decision: Option 2 (Web application)

## Phase 3.1: Setup & Project Structure
- [x] T001 Create web application project structure with backend/, frontend/, and lib/ directories
- [x] T002 Initialize Go backend with Gin framework and PostgreSQL dependencies in backend/
- [x] T003 [P] Initialize Next.js frontend with TypeScript and Tailwind CSS in frontend/
- [x] T004 [P] Configure Go linting (golangci-lint) and formatting tools in backend/
- [x] T005 [P] Configure ESLint, Prettier, and TypeScript config in frontend/
- [x] T006 [P] Setup Docker configuration for PostgreSQL database
- [x] T007 [P] Configure environment variables and secrets management
- [x] T008 [P] Initialize library directory structure in lib/ for standalone components

## Phase 3.2: Library-First Architecture (Constitutional Requirement)
**CRITICAL: All features MUST start as standalone libraries before application integration**
- [x] T009 [P] Create CPF calculation library in lib/cpf-calculator/
- [x] T010 [P] Create Singapore tax calculation library in lib/singapore-tax/
- [x] T011 [P] Create HDB affordability calculation library in lib/hdb-calculator/
- [x] T012 [P] Create CPF LIFE payout calculation library in lib/cpf-life/
- [x] T013 [P] Create scenario projection library in lib/scenario-projector/
- [x] T014 [P] Create financial accuracy validation library in lib/financial-validator/
- [x] T015 [P] Create Singapore compliance checking library in lib/singapore-compliance/
- [x] T016 [P] Create encryption utilities library in lib/encryption-utils/

## Phase 3.3: Library Tests (TDD) ⚠️ MUST COMPLETE AND GET USER APPROVAL BEFORE 3.4
**CRITICAL: Tests MUST be written, USER APPROVED, and CONFIRMED TO FAIL before ANY implementation**
**Constitutional Requirement: Tests → User Approval → Tests Fail → Implementation → Tests Pass → Refactor**

### Library Unit Tests (All must be written and approved before library implementation)
- [x] T017 [P] Unit tests for CPF calculation library in lib/cpf-calculator/tests/ - USER APPROVED
- [x] T018 [P] Unit tests for Singapore tax library in lib/singapore-tax/tests/ - USER APPROVED
- [x] T019 [P] Unit tests for HDB calculator library in lib/hdb-calculator/tests/ - USER APPROVED
- [x] T020 [P] Unit tests for CPF LIFE library in lib/cpf-life/tests/ - USER APPROVED
- [x] T021 [P] Unit tests for scenario projector library in lib/scenario-projector/tests/ - USER APPROVED
- [x] T022 [P] Unit tests for financial validator library in lib/financial-validator/tests/ - USER APPROVED
- [x] T023 [P] Unit tests for Singapore compliance library in lib/singapore-compliance/tests/ - USER APPROVED
- [x] T024 [P] Unit tests for encryption utils library in lib/encryption-utils/tests/ - USER APPROVED

### Contract Tests (All must be written and approved before API implementation)
- [ ] T025 [P] Contract test POST /api/cpf/projections in backend/tests/contract/test_cpf_projections.go
- [ ] T026 [P] Contract test POST /api/cpf-life/calculate in backend/tests/contract/test_cpf_life.go
- [ ] T027 [P] Contract test POST /api/housing/affordability in backend/tests/contract/test_housing_affordability.go
- [ ] T028 [P] Contract test GET /api/scenarios in backend/tests/contract/test_scenarios.go

### Integration Tests (All must be written and approved before system integration)
- [ ] T029 [P] Integration test basic CPF projection scenario in backend/tests/integration/test_cpf_projection_scenario.go
- [ ] T030 [P] Integration test CPF LIFE plan comparison in backend/tests/integration/test_cpf_life_comparison.go
- [ ] T031 [P] Integration test HDB affordability calculation in backend/tests/integration/test_hdb_affordability.go
- [ ] T032 [P] Integration test retirement age impact analysis in backend/tests/integration/test_retirement_age_impact.go
- [ ] T033 [P] Integration test CPF top-up optimization in backend/tests/integration/test_cpf_topup_optimization.go

### Compliance Tests (All must be written and approved before compliance implementation)
- [ ] T034 [P] Financial accuracy test 99.99% precision in backend/tests/compliance/test_calculation_accuracy.go
- [ ] T035 [P] Singapore CPF compliance test in backend/tests/compliance/test_cpf_compliance.go
- [ ] T036 [P] PDPA compliance test in backend/tests/compliance/test_pdpa_compliance.go

## ⚠️ CONSTITUTIONAL GATE: USER APPROVAL REQUIRED ⚠️
**All tests above (T017-T036) MUST be:**
1. ✅ Written with comprehensive test cases
2. ✅ Validated and approved by user
3. ✅ Confirmed to FAIL when run
**Only after user approval can implementation begin (Phase 3.4+)**

## Phase 3.4: Library Implementation (ONLY after tests approved and failing)
**Red Phase Complete → Green Phase: Implement libraries to make tests pass**
- [ ] T037 [P] Implement CPF calculation library in lib/cpf-calculator/
- [ ] T038 [P] Implement Singapore tax calculation library in lib/singapore-tax/
- [ ] T039 [P] Implement HDB affordability calculation library in lib/hdb-calculator/
- [ ] T040 [P] Implement CPF LIFE payout calculation library in lib/cpf-life/
- [ ] T041 [P] Implement scenario projection library in lib/scenario-projector/
- [ ] T042 [P] Implement financial accuracy validation library in lib/financial-validator/
- [ ] T043 [P] Implement Singapore compliance checking library in lib/singapore-compliance/
- [ ] T044 [P] Implement encryption utilities library in lib/encryption-utils/

## Phase 3.5: Database & Core Models (ONLY after library tests pass)
- [ ] T045 [P] User Profile model in backend/src/models/user_profile.go
- [ ] T046 [P] CPF Account model in backend/src/models/cpf_account.go
- [ ] T047 [P] CPF Transaction model in backend/src/models/cpf_transaction.go
- [ ] T048 [P] Projection Scenario model in backend/src/models/projection_scenario.go
- [ ] T049 [P] Projection Result model in backend/src/models/projection_result.go
- [ ] T050 [P] Housing Option model in backend/src/models/housing_option.go
- [ ] T051 [P] CPF LIFE Plan model in backend/src/models/cpf_life_plan.go
- [ ] T052 [P] Tax Calculation model in backend/src/models/tax_calculation.go
- [ ] T053 Database migration scripts for all entities in backend/migrations/
- [ ] T054 Database connection setup with encryption in backend/src/database/connection.go

## Phase 3.6: API Services & Integration (Using Libraries)
- [ ] T055 [P] User authentication service with JWT in backend/src/services/auth_service.go
- [ ] T056 [P] CPF Account service using CPF calculation library in backend/src/services/cpf_account_service.go
- [ ] T057 [P] Projection service using scenario projector library in backend/src/services/projection_service.go
- [ ] T058 [P] Housing service using HDB calculator library in backend/src/services/housing_service.go
- [ ] T059 [P] CPF LIFE service using CPF LIFE library in backend/src/services/cpf_life_service.go
- [ ] T060 POST /api/cpf/projections endpoint in backend/src/api/cpf_projections.go
- [ ] T061 POST /api/cpf-life/calculate endpoint in backend/src/api/cpf_life.go
- [ ] T062 POST /api/housing/affordability endpoint in backend/src/api/housing_affordability.go
- [ ] T063 GET/POST/PUT/DELETE /api/scenarios endpoints in backend/src/api/scenarios.go
- [ ] T064 POST /api/scenarios/compare endpoint in backend/src/api/scenarios_compare.go

## Phase 3.7: Frontend Components (Using Libraries via APIs)
- [ ] T065 [P] Authentication components (login, register) in frontend/src/components/auth/
- [ ] T066 [P] CPF projection form component in frontend/src/components/cpf/ProjectionForm.tsx
- [ ] T067 [P] CPF projection results display component in frontend/src/components/cpf/ProjectionResults.tsx
- [ ] T068 [P] CPF LIFE calculator component in frontend/src/components/cpf/CPFLifeCalculator.tsx
- [ ] T069 [P] CPF LIFE plan comparison component in frontend/src/components/cpf/PlanComparison.tsx
- [ ] T070 [P] Housing affordability calculator in frontend/src/components/housing/AffordabilityCalculator.tsx
- [ ] T071 [P] Loan comparison component in frontend/src/components/housing/LoanComparison.tsx
- [ ] T072 [P] Scenario management dashboard in frontend/src/components/scenarios/ScenarioDashboard.tsx
- [ ] T073 [P] Scenario comparison component in frontend/src/components/scenarios/ScenarioComparison.tsx
- [ ] T074 [P] Mobile-responsive navigation component in frontend/src/components/layout/Navigation.tsx

## Phase 3.8: Frontend Pages & Routing
- [ ] T075 CPF projections page in frontend/src/pages/cpf/projections.tsx
- [ ] T076 CPF LIFE analysis page in frontend/src/pages/cpf/life.tsx
- [ ] T077 Housing affordability page in frontend/src/pages/housing/affordability.tsx
- [ ] T078 Scenario management page in frontend/src/pages/scenarios/index.tsx
- [ ] T079 Dashboard page with overview in frontend/src/pages/dashboard.tsx
- [ ] T080 Next.js routing configuration in frontend/src/pages/_app.tsx

## Phase 3.9: Integration & Middleware
- [ ] T081 JWT authentication middleware in backend/src/middleware/auth.go
- [ ] T082 Request validation middleware in backend/src/middleware/validation.go
- [ ] T083 CORS and security headers middleware in backend/src/middleware/security.go
- [ ] T084 Audit logging middleware using encryption library in backend/src/middleware/audit.go
- [ ] T085 Rate limiting middleware in backend/src/middleware/rate_limit.go
- [ ] T086 Database transaction management in backend/src/database/transactions.go
- [ ] T087 Error handling and logging setup in backend/src/utils/error_handler.go

## Phase 3.10: Security & Compliance (Using Libraries)
- [ ] T088 [P] PDPA compliance data handling using encryption library in backend/src/security/pdpa_compliance.go
- [ ] T089 [P] Row-level security policies in database
- [ ] T090 [P] Data export functionality using compliance library in backend/src/services/data_export.go
- [ ] T091 [P] Data deletion functionality using compliance library in backend/src/services/data_deletion.go
- [ ] T092 [P] Session management with automatic timeout in backend/src/security/session.go

## Phase 3.11: Frontend State Management & API Integration
- [ ] T093 [P] API client setup with error handling in frontend/src/services/api.ts
- [ ] T094 [P] CPF projections API integration in frontend/src/services/cpfProjectionsApi.ts
- [ ] T095 [P] CPF LIFE API integration in frontend/src/services/cpfLifeApi.ts
- [ ] T096 [P] Housing API integration in frontend/src/services/housingApi.ts
- [ ] T097 [P] Scenarios API integration in frontend/src/services/scenariosApi.ts
- [ ] T098 [P] Authentication state management in frontend/src/context/AuthContext.tsx
- [ ] T099 [P] Form validation utilities in frontend/src/utils/validation.ts

## Phase 3.12: Polish & Performance (Refactor Phase)
- [ ] T100 [P] Refactor library code for performance optimization
- [ ] T101 [P] Frontend component refactoring for reusability
- [ ] T102 [P] Performance tests for <200ms calculations in backend/tests/performance/
- [ ] T103 [P] E2E tests with Playwright for critical user journeys in tests/e2e/
- [ ] T104 [P] Mobile responsiveness testing and optimization
- [ ] T105 [P] Database query optimization and indexing
- [ ] T106 [P] Error boundary components for frontend in frontend/src/components/ErrorBoundary.tsx
- [ ] T107 [P] Loading states and progress indicators in frontend components
- [ ] T108 [P] API documentation generation from OpenAPI specs
- [ ] T109 [P] Library documentation and usage examples

## Constitutional Dependencies (NON-NEGOTIABLE)

### Library-First Dependencies:
- All libraries (T009-T016) must be created before application code
- All library tests (T017-T024) must pass before library integration
- Libraries must be used by services (T056-T059) and compliance (T088-T091)

### TDD Dependencies:
- **Phase 3.3 Tests** (T017-T036) MUST complete with user approval before ANY implementation
- Tests must be confirmed to FAIL before moving to implementation phases
- **RED PHASE**: Tests written and failing → **GREEN PHASE**: Implementation → **REFACTOR PHASE**: Optimization

### Critical Path:
1. Setup & Libraries (T001-T016) →
2. **USER APPROVAL GATE** for Tests (T017-T036) →
3. Library Implementation (T037-T044) →
4. Application Integration (T045+)

## Parallel Execution Examples

### Setup Phase (can run in parallel):
```
Task: "Initialize Go backend with Gin framework in backend/"
Task: "Initialize Next.js frontend with TypeScript in frontend/"
Task: "Initialize library directory structure in lib/"
Task: "Configure linting tools"
```

### Library Creation Phase (can run in parallel):
```
Task: "Create CPF calculation library in lib/cpf-calculator/"
Task: "Create Singapore tax calculation library in lib/singapore-tax/"
Task: "Create HDB affordability calculation library in lib/hdb-calculator/"
Task: "Create CPF LIFE payout calculation library in lib/cpf-life/"
```

### Library Tests Phase (can run in parallel BEFORE implementation):
```
Task: "Unit tests for CPF calculation library in lib/cpf-calculator/tests/"
Task: "Unit tests for Singapore tax library in lib/singapore-tax/tests/"
Task: "Contract test POST /api/cpf/projections"
Task: "Integration test basic CPF projection scenario"
```

### Library Implementation Phase (can run in parallel AFTER user approval):
```
Task: "Implement CPF calculation library in lib/cpf-calculator/"
Task: "Implement Singapore tax calculation library in lib/singapore-tax/"
Task: "Implement HDB affordability calculation library in lib/hdb-calculator/"
Task: "Implement CPF LIFE payout calculation library in lib/cpf-life/"
```

## Notes
- **CONSTITUTIONAL REQUIREMENT**: Tests (T017-T036) need user approval before implementation
- **Red-Green-Refactor**: Tests fail → implementation → tests pass → refactor
- **Library-First**: All features start as libraries before application integration
- [P] tasks = different files, no dependencies
- Commit after each completed task
- Follow constitutional compliance throughout

## Task Generation Rules Applied
1. **Library-First Architecture**: 8 standalone libraries created before application code
2. **Test-Driven Development**: 20 test tasks requiring user approval before implementation
3. **From Contracts**: 4 contract tests for API endpoints [P]
4. **From Data Model**: 8 database models [P]
5. **From Quickstart**: 5 integration test scenarios [P]
6. **Technology Stack**: Go + Next.js + PostgreSQL with library abstraction
7. **Constitutional Compliance**: TDD workflow and library-first principles enforced

## Validation Checklist
- [x] All features start as standalone libraries (T009-T016)
- [x] All tests written before implementation (T017-T036 before T037+)
- [x] User approval gate for tests explicitly defined
- [x] Red-Green-Refactor cycle enforced
- [x] Library-first architecture maintained throughout
- [x] Constitutional requirements prominently displayed
- [x] All 4 contracts have corresponding tests
- [x] All 8 entities have model tasks
- [x] All 5 quickstart scenarios have integration tests
- [x] Technology stack properly implemented with library abstraction