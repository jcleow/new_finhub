# Data Model: CPF Engine

## Core Entities

### User Profile
**Purpose**: Represents a user of the CPF planning system
**Fields**:
- `id` (UUID): Primary key
- `email` (string): User email for authentication
- `created_at` (timestamp): Account creation date
- `updated_at` (timestamp): Last modification date
- `encrypted_data` (jsonb): Encrypted personal information

**Relationships**:
- One-to-many with CPF Account
- One-to-many with Projection Scenario
- One-to-many with Housing Option

**Validation Rules**:
- Email must be valid format and unique
- Created timestamp cannot be in future
- Encrypted data must be valid JSON

### CPF Account
**Purpose**: Stores CPF account balances and transaction history
**Fields**:
- `id` (UUID): Primary key
- `user_id` (UUID): Foreign key to User Profile
- `account_type` (enum): OA, SA, MA
- `current_balance` (decimal): Current account balance
- `interest_earned_ytd` (decimal): Year-to-date interest earned
- `contributions_ytd` (decimal): Year-to-date contributions
- `withdrawals_ytd` (decimal): Year-to-date withdrawals
- `last_contribution_date` (date): Date of last contribution
- `created_at` (timestamp): Account creation date
- `updated_at` (timestamp): Last modification date

**Relationships**:
- Many-to-one with User Profile
- One-to-many with CPF Transaction

**Validation Rules**:
- Balance must be non-negative
- Account type must be valid enum (OA, SA, MA)
- Interest and contribution amounts must be non-negative
- Withdrawal amounts must not exceed available balance

**State Transitions**:
- Account creation → Active
- Regular contributions → Balance updates
- Withdrawals → Balance reductions (with validation)
- Interest calculation → Monthly balance increments

### CPF Transaction
**Purpose**: Audit trail for all CPF account transactions
**Fields**:
- `id` (UUID): Primary key
- `cpf_account_id` (UUID): Foreign key to CPF Account
- `transaction_type` (enum): CONTRIBUTION, WITHDRAWAL, INTEREST, TRANSFER
- `amount` (decimal): Transaction amount
- `description` (string): Transaction description
- `reference_id` (string): External reference number
- `transaction_date` (date): Date of transaction
- `created_at` (timestamp): Record creation date

**Relationships**:
- Many-to-one with CPF Account

**Validation Rules**:
- Amount must be positive for contributions, negative for withdrawals
- Transaction date cannot be in future
- Description required for all transactions
- Reference ID must be unique per transaction type

### Projection Scenario
**Purpose**: Encapsulates assumptions for financial projections
**Fields**:
- `id` (UUID): Primary key
- `user_id` (UUID): Foreign key to User Profile
- `name` (string): User-defined scenario name
- `description` (text): Scenario description
- `current_age` (integer): User's current age
- `retirement_age` (integer): Target retirement age
- `current_monthly_income` (decimal): Current gross monthly income
- `salary_growth_rate` (decimal): Annual salary growth percentage
- `cpf_top_up_annual` (decimal): Annual voluntary CPF top-up amount
- `assumptions` (jsonb): Additional assumptions and parameters
- `created_at` (timestamp): Scenario creation date
- `updated_at` (timestamp): Last modification date
- `is_active` (boolean): Whether scenario is currently active

**Relationships**:
- Many-to-one with User Profile
- One-to-many with Projection Result
- One-to-many with Housing Option

**Validation Rules**:
- Current age must be between 18 and 67
- Retirement age must be between current age and 67
- Monthly income must be positive
- Growth rates must be between -10% and 50%
- Top-up amounts must be non-negative

### Projection Result
**Purpose**: Stores calculated projection results for scenarios
**Fields**:
- `id` (UUID): Primary key
- `scenario_id` (UUID): Foreign key to Projection Scenario
- `projection_year` (integer): Year of projection (age)
- `oa_balance` (decimal): Projected OA balance
- `sa_balance` (decimal): Projected SA balance
- `ma_balance` (decimal): Projected MA balance
- `annual_income` (decimal): Projected annual income
- `cpf_contributions` (decimal): Annual CPF contributions
- `tax_payable` (decimal): Annual tax liability
- `calculated_at` (timestamp): When projection was calculated

**Relationships**:
- Many-to-one with Projection Scenario

**Validation Rules**:
- All balance amounts must be non-negative
- Projection year must be valid future year
- Income and contribution amounts must be realistic (< $1M annually)

### Housing Option
**Purpose**: Represents housing purchase scenarios
**Fields**:
- `id` (UUID): Primary key
- `user_id` (UUID): Foreign key to User Profile
- `scenario_id` (UUID): Foreign key to Projection Scenario
- `property_type` (enum): HDB_BTO, HDB_RESALE, CONDO, LANDED
- `property_price` (decimal): Total property price
- `down_payment` (decimal): Initial down payment amount
- `loan_amount` (decimal): Mortgage loan amount
- `loan_tenure_years` (integer): Loan tenure in years
- `interest_rate` (decimal): Annual interest rate
- `monthly_installment` (decimal): Calculated monthly payment
- `grants_eligible` (jsonb): Applicable grants and amounts
- `msr_ratio` (decimal): Mortgage Servicing Ratio
- `tdsr_ratio` (decimal): Total Debt Servicing Ratio
- `created_at` (timestamp): Record creation date

**Relationships**:
- Many-to-one with User Profile
- Many-to-one with Projection Scenario

**Validation Rules**:
- Property price must be positive and realistic (< $5M)
- Down payment cannot exceed property price
- Loan amount = property price - down payment
- Interest rate must be between 0.1% and 10%
- MSR ratio must not exceed 30%
- TDSR ratio must not exceed 60%

### CPF LIFE Plan
**Purpose**: Stores CPF LIFE payout calculations and options
**Fields**:
- `id` (UUID): Primary key
- `user_id` (UUID): Foreign key to User Profile
- `plan_type` (enum): STANDARD, BASIC, ESCALATING
- `retirement_sum` (decimal): Amount allocated to CPF LIFE
- `monthly_payout` (decimal): Calculated monthly payout
- `payout_start_age` (integer): Age when payouts begin
- `bequest_amount` (decimal): Amount available for bequest
- `calculated_at` (timestamp): When calculation was performed

**Relationships**:
- Many-to-one with User Profile

**Validation Rules**:
- Retirement sum must meet minimum Full Retirement Sum
- Monthly payout must be positive
- Start age must be between 55 and 70
- Plan type must be valid enum

### Tax Calculation
**Purpose**: Manages tax calculations and reliefs
**Fields**:
- `id` (UUID): Primary key
- `user_id` (UUID): Foreign key to User Profile
- `assessment_year` (integer): Tax assessment year
- `gross_income` (decimal): Total gross income
- `cpf_contributions` (decimal): Total CPF contributions for relief
- `srs_contributions` (decimal): SRS contributions for relief
- `personal_reliefs` (decimal): Other personal reliefs claimed
- `taxable_income` (decimal): Income after reliefs
- `tax_payable` (decimal): Calculated tax liability
- `calculated_at` (timestamp): Calculation timestamp

**Relationships**:
- Many-to-one with User Profile

**Validation Rules**:
- Assessment year must be valid year
- All income amounts must be non-negative
- Tax calculations must follow IRAS progressive brackets
- CPF relief cannot exceed statutory limits

## Data Relationships

```
User Profile (1) ←→ (M) CPF Account (1) ←→ (M) CPF Transaction
User Profile (1) ←→ (M) Projection Scenario (1) ←→ (M) Projection Result
User Profile (1) ←→ (M) Housing Option (M) ←→ (1) Projection Scenario
User Profile (1) ←→ (M) CPF LIFE Plan
User Profile (1) ←→ (M) Tax Calculation
```

## Indexing Strategy

### Primary Indexes
- All primary keys (UUID) with B-tree indexes
- User ID foreign keys for fast user data retrieval
- Scenario ID foreign keys for projection queries

### Secondary Indexes
- `user_id, account_type` for CPF account lookups
- `scenario_id, projection_year` for projection result queries
- `user_id, assessment_year` for tax calculation history
- `created_at` indexes for audit and reporting queries

## Security Considerations

### Encryption
- Personal identifiable information stored in `encrypted_data` JSONB fields
- Application-level encryption using AES-256
- Database-level encryption at rest for entire database

### Access Control
- Row-level security policies based on user ownership
- API-level authorization checks before database access
- Audit logging for all financial data modifications

### Data Retention
- Transaction audit trails retained for 7 years per regulatory requirements
- User account data deleted within 30 days of deletion request
- Projection scenarios can be archived after 2 years of inactivity