# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`
**Prerequisites**: plan.md (required), research.md, data-model.md, contracts/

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
- **Single project**: `src/`, `tests/` at repository root
- **Web app**: `backend/src/`, `frontend/src/`
- **Mobile**: `api/src/`, `ios/src/` or `android/src/`
- Paths shown below assume single project - adjust based on plan.md structure

## Phase 3.1: Setup
- [ ] T001 Create project structure per implementation plan
- [ ] T002 Initialize [language] project with [framework] dependencies
- [ ] T003 [P] Configure linting and formatting tools

## Phase 3.2: Tests First (TDD) ⚠️ MUST COMPLETE BEFORE 3.3
**CRITICAL: These tests MUST be written, USER APPROVED, and CONFIRMED TO FAIL before ANY implementation**
**Constitutional Requirement: Tests → User Approval → Tests Fail → Implementation → Tests Pass → Refactor**
- [ ] T004 [P] Contract test POST /api/users in tests/contract/test_users_post.py
- [ ] T005 [P] Contract test GET /api/users/{id} in tests/contract/test_users_get.py
- [ ] T006 [P] Integration test user registration in tests/integration/test_registration.py
- [ ] T007 [P] Integration test auth flow in tests/integration/test_auth.py
- [ ] T008 [P] Financial accuracy test 99.99% precision in tests/financial/test_accuracy.py
- [ ] T009 [P] Regional compliance test SGP CPF calculations in tests/compliance/sgp/test_cpf.py
- [ ] T010 [P] Regional module framework test in tests/regional/test_module_interface.py

## Phase 3.3: Core Implementation (ONLY after tests are failing)
- [ ] T011 [P] User model in src/models/user.py
- [ ] T012 [P] UserService CRUD in src/services/user_service.py
- [ ] T013 [P] CLI --create-user in src/cli/user_commands.py
- [ ] T014 [P] Financial calculation engine in src/engines/financial_calculator.py
- [ ] T015 [P] Regional module interface in src/regional/module_interface.py
- [ ] T016 [P] Singapore regional module in src/regional/modules/singapore.py
- [ ] T017 POST /api/users endpoint
- [ ] T018 GET /api/users/{id} endpoint
- [ ] T019 Input validation with financial precision
- [ ] T020 Error handling and audit logging

## Phase 3.4: Integration
- [ ] T021 Connect UserService to DB with encryption
- [ ] T022 Auth middleware with MFA support
- [ ] T023 Request/response audit logging
- [ ] T024 CORS and security headers
- [ ] T025 User data input validation and processing
- [ ] T026 Regional module certification pipeline

## Phase 3.5: Polish
- [ ] T027 [P] Unit tests for validation in tests/unit/test_validation.py
- [ ] T028 Performance tests (<200ms financial calculations across regions)
- [ ] T029 [P] Update docs/api.md
- [ ] T030 Remove duplication
- [ ] T031 Run manual-testing.md
- [ ] T032 Multi-regional compliance verification (GDPR/PDPA/PDPO)
- [ ] T033 Regional regulatory compliance audit per jurisdiction
- [ ] T034 User data input validation testing

## Dependencies
- Tests (T004-T007) before implementation (T008-T014)
- T008 blocks T009, T015
- T016 blocks T018
- Implementation before polish (T019-T023)

## Parallel Example
```
# Launch T004-T007 together:
Task: "Contract test POST /api/users in tests/contract/test_users_post.py"
Task: "Contract test GET /api/users/{id} in tests/contract/test_users_get.py"
Task: "Integration test registration in tests/integration/test_registration.py"
Task: "Integration test auth in tests/integration/test_auth.py"
```

## Notes
- [P] tasks = different files, no dependencies
- **CONSTITUTIONAL REQUIREMENT**: Verify tests fail AND get user approval before implementing
- **Red-Green-Refactor**: Tests fail → implementation → tests pass → refactor
- Commit after each task
- Avoid: vague tasks, same file conflicts

## Task Generation Rules
*Applied during main() execution*

1. **From Contracts**:
   - Each contract file → contract test task [P]
   - Each endpoint → implementation task
   
2. **From Data Model**:
   - Each entity → model creation task [P]
   - Relationships → service layer tasks
   
3. **From User Stories**:
   - Each story → integration test [P]
   - Quickstart scenarios → validation tasks

4. **Ordering**:
   - Setup → Tests → Models → Services → Endpoints → Polish
   - Dependencies block parallel execution

## Validation Checklist
*GATE: Checked by main() before returning*

- [ ] All contracts have corresponding tests
- [ ] All entities have model tasks
- [ ] All tests come before implementation
- [ ] Parallel tasks truly independent
- [ ] Each task specifies exact file path
- [ ] No task modifies same file as another [P] task