# Feature Specification: CPF Engine

**Feature Branch**: `001-cpf-engine-oa`
**Created**: 2025-09-21
**Status**: Draft
**Input**: User description: "CPF Engine

OA/SA/MA contributions & interest by income/age

CPF LIFE payouts (Standard, Basic, Escalating)

Retirement Account formation at 55

Housing / HDB

BTO vs resale affordability & grants

HDB vs bank loan repayment simulation (MSR/TDSR)

Income & Tax

Salary progression + CPF employer/employee split

Progressive tax brackets + CPF relief + SRS contributions

Scenario Analysis

Retirement age slider (e.g. 55 vs 65)

Buy HDB vs Condo comparison

CPF top-up vs no top-up"

---

## User Scenarios & Testing *(mandatory)*

### Primary User Story
A Singapore resident planning their financial future needs to understand how their CPF contributions will grow over time, evaluate different retirement scenarios, and make informed decisions about housing options and retirement timing. They want to see projections of their CPF balances across OA/SA/MA accounts, compare different CPF LIFE payout options, and understand the financial impact of various life decisions like buying HDB vs condo or retiring at different ages.

### Acceptance Scenarios
1. **Given** a user inputs their current age (30), income ($5,000/month), and current CPF balances, **When** they run a projection to age 55, **Then** the system displays accurate OA/SA/MA balances with year-by-year breakdowns including contributions and interest
2. **Given** a user reaches age 55 with projected CPF balances, **When** they explore CPF LIFE options, **Then** the system shows monthly payouts for Standard, Basic, and Escalating plans with clear comparisons
3. **Given** a user wants to buy their first HDB flat, **When** they input flat price and household income, **Then** the system calculates affordability, applicable grants, and compares HDB loan vs bank loan scenarios with MSR/TDSR compliance
4. **Given** a user considering early retirement, **When** they adjust retirement age from 65 to 55, **Then** the system recalculates all projections and shows the financial impact of early retirement
5. **Given** a user evaluating CPF optimization, **When** they compare scenarios with and without voluntary CPF top-ups, **Then** the system shows the long-term benefit difference in retirement income

### Edge Cases
- What happens when user income exceeds CPF contribution ceiling?
- How does system handle mid-career income changes or unemployment periods?
- What if user has existing property when evaluating new housing options?
- How are irregular bonuses and variable income components handled?
- What happens if CPF interest rates change during projection period?

## Requirements *(mandatory)*

### Functional Requirements
- **FR-001**: System MUST calculate monthly CPF contributions based on current Singapore CPF rates (20% employer, 20% employee, with age-based variations)
- **FR-002**: System MUST project OA/SA/MA balances over time using current CPF interest rates (2.5% OA, 4% SA/MA base + extra interest)
- **FR-003**: System MUST simulate Retirement Account formation at age 55 with current Full Retirement Sum requirements
- **FR-004**: System MUST calculate CPF LIFE monthly payouts for Standard, Basic, and Escalating plans based on projected RA balance
- **FR-005**: System MUST evaluate HDB affordability including BTO vs resale pricing and applicable grants (e.g., CPF Housing Grant, Family Grant)
- **FR-006**: System MUST simulate HDB loan vs bank loan scenarios with MSR (30%) and TDSR (60%) compliance checking
- **FR-007**: System MUST calculate Singapore progressive tax brackets with CPF relief and SRS contribution benefits
- **FR-008**: System MUST support salary progression modeling with user-defined growth rates
- **FR-009**: System MUST enable retirement age scenario analysis with slider functionality (55-67 years)
- **FR-010**: System MUST compare HDB vs condominium purchase scenarios including opportunity cost analysis
- **FR-011**: System MUST model voluntary CPF top-up scenarios and their impact on retirement income
- **FR-012**: System MUST validate all calculations against current CPF Board rules and IRAS tax regulations
- **FR-013**: System MUST save and version different scenario comparisons for user analysis
- **FR-014**: System MUST display year-by-year projection breakdowns with clear assumptions
- **FR-015**: System MUST handle CPF contribution ceiling adjustments and age-based rate changes

### Key Entities *(include if feature involves data)*
- **CPF Account**: Represents OA/SA/MA balances with contribution history, interest earned, and withdrawal records
- **User Profile**: Contains age, income, employment status, existing property ownership, and financial goals
- **Projection Scenario**: Encapsulates assumptions like retirement age, salary growth, top-up amounts, and housing decisions
- **Housing Option**: Represents BTO/resale HDB or condo with price, grants eligibility, and financing terms
- **CPF LIFE Plan**: Contains Standard/Basic/Escalating plan details with payout calculations and bequest amounts
- **Tax Calculation**: Manages progressive tax brackets, CPF relief, SRS contributions, and net income calculations

### Financial Accuracy Requirements *(mandatory for financial features)*
- **Calculation Precision**: All monetary calculations to 2 decimal places, CPF interest calculations to exact monthly compounding, rounding follows CPF Board standards
- **Regional Compliance**: Full compliance with Singapore CPF Act, IRAS tax regulations, HDB financing rules, and MAS loan-to-value requirements
- **User Data Input**: Users input current age, monthly income, existing CPF balances, property ownership status, target retirement age, housing preferences, and financial goals
- **Scenario Modeling**: Support multiple parallel scenarios with Monte Carlo simulations for variable income and market conditions, clear assumption tracking and sensitivity analysis
- **Regional Module Impact**: Core Singapore regional module, requires CPF calculation engine, HDB pricing module, IRAS tax engine, and financial planning algorithms

---

## Review & Acceptance Checklist
*GATE: Automated checks run during main() execution*

### Content Quality
- [x] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written for non-technical stakeholders
- [x] All mandatory sections completed
- [x] Financial accuracy requirements specified (if applicable)
- [x] Regional compliance requirements identified (if applicable)
- [x] Regional module impacts documented (if applicable)

### Requirement Completeness
- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [x] Scope is clearly bounded
- [x] Dependencies and assumptions identified

---

## Execution Status
*Updated by main() during processing*

- [x] User description parsed
- [x] Key concepts extracted
- [x] Ambiguities marked
- [x] User scenarios defined
- [x] Requirements generated
- [x] Entities identified
- [x] Review checklist passed

---