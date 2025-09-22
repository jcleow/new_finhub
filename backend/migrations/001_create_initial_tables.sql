-- FinHub Database Migration: Initial Tables
-- Version: 001
-- Created: 2024-09-21
-- Description: Creates all initial tables for FinHub financial projection platform

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create user_profiles table
CREATE TABLE user_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Basic Information
    email VARCHAR(255) UNIQUE NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,

    -- Personal Details
    date_of_birth DATE,
    gender VARCHAR(10),
    marital_status VARCHAR(20),
    nationality VARCHAR(50),
    residency_status VARCHAR(30),

    -- Contact Information
    phone_number VARCHAR(20),
    address TEXT,
    postal_code VARCHAR(10),

    -- Employment Information
    employment_status VARCHAR(30),
    occupation VARCHAR(100),
    industry VARCHAR(100),
    monthly_salary DECIMAL(15,2) NOT NULL DEFAULT 0,
    annual_bonus DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Spouse Information
    spouse_name VARCHAR(100),
    spouse_age INTEGER,
    spouse_monthly_salary DECIMAL(15,2) NOT NULL DEFAULT 0,
    spouse_annual_bonus DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Dependents
    number_of_children INTEGER NOT NULL DEFAULT 0,
    number_of_elderly_parents INTEGER NOT NULL DEFAULT 0,

    -- Financial Goals & Risk Profile
    retirement_age INTEGER NOT NULL DEFAULT 65,
    expected_retirement_years INTEGER NOT NULL DEFAULT 20,
    risk_tolerance VARCHAR(20) DEFAULT 'Moderate',
    investment_experience VARCHAR(30) DEFAULT 'Beginner',
    financial_goals JSONB,
    monthly_expenses DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Privacy & Compliance
    data_consent_given BOOLEAN NOT NULL DEFAULT false,
    data_consent_date TIMESTAMP WITH TIME ZONE,
    marketing_consent_given BOOLEAN DEFAULT false,
    last_login_at TIMESTAMP WITH TIME ZONE,

    -- Security
    password_hash TEXT NOT NULL,
    is_email_verified BOOLEAN DEFAULT false,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    two_factor_enabled BOOLEAN DEFAULT false,
    account_status VARCHAR(20) DEFAULT 'active'
);

-- Create indexes for user_profiles
CREATE INDEX idx_user_profiles_email ON user_profiles(email);
CREATE INDEX idx_user_profiles_deleted_at ON user_profiles(deleted_at);
CREATE INDEX idx_user_profiles_account_status ON user_profiles(account_status);

-- Create cpf_accounts table
CREATE TABLE cpf_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign Key
    user_id UUID NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,

    -- Account Details
    account_type VARCHAR(2) NOT NULL CHECK (account_type IN ('OA', 'SA', 'MA')),
    current_balance DECIMAL(15,2) NOT NULL DEFAULT 0,
    interest_rate DECIMAL(5,4) NOT NULL DEFAULT 0.025,

    -- Contribution Tracking
    total_contributions DECIMAL(15,2) NOT NULL DEFAULT 0,
    employee_contributions DECIMAL(15,2) NOT NULL DEFAULT 0,
    employer_contributions DECIMAL(15,2) NOT NULL DEFAULT 0,
    voluntary_contributions DECIMAL(15,2) NOT NULL DEFAULT 0,
    government_top_ups DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Interest Tracking
    total_interest_earned DECIMAL(15,2) NOT NULL DEFAULT 0,
    ytd_interest DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Withdrawals and Usage
    total_withdrawals DECIMAL(15,2) NOT NULL DEFAULT 0,
    housing_withdrawals DECIMAL(15,2) NOT NULL DEFAULT 0,
    education_withdrawals DECIMAL(15,2) NOT NULL DEFAULT 0,
    investment_withdrawals DECIMAL(15,2) NOT NULL DEFAULT 0,
    medical_withdrawals DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Account Status
    is_active BOOLEAN DEFAULT true,
    last_contribution_date TIMESTAMP WITH TIME ZONE,
    last_withdrawal_date TIMESTAMP WITH TIME ZONE,
    meets_minimum_sum BOOLEAN DEFAULT false,
    minimum_sum_shortfall DECIMAL(15,2) DEFAULT 0
);

-- Create indexes for cpf_accounts
CREATE INDEX idx_cpf_accounts_user_id ON cpf_accounts(user_id);
CREATE INDEX idx_cpf_accounts_account_type ON cpf_accounts(account_type);
CREATE UNIQUE INDEX idx_cpf_accounts_user_type ON cpf_accounts(user_id, account_type);

-- Create cpf_transactions table
CREATE TABLE cpf_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign Keys
    cpf_account_id UUID NOT NULL REFERENCES cpf_accounts(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,

    -- Transaction Details
    transaction_type VARCHAR(20) NOT NULL CHECK (transaction_type IN ('contribution', 'withdrawal', 'interest', 'transfer', 'investment', 'investment_refund', 'correction')),
    transaction_source VARCHAR(20) NOT NULL CHECK (transaction_source IN ('employee', 'employer', 'voluntary', 'government', 'interest', 'system', 'user')),
    amount DECIMAL(15,2) NOT NULL,
    balance_after DECIMAL(15,2) NOT NULL,

    -- Transaction Metadata
    description TEXT,
    reference VARCHAR(100),
    processed_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    value_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Additional Details
    purpose VARCHAR(50),
    interest_rate DECIMAL(5,4),
    month_year VARCHAR(7) NOT NULL, -- YYYY-MM format

    -- Transfer-specific fields
    from_account_type VARCHAR(2) CHECK (from_account_type IN ('OA', 'SA', 'MA')),
    to_account_type VARCHAR(2) CHECK (to_account_type IN ('OA', 'SA', 'MA')),
    transfer_reference VARCHAR(100),

    -- Compliance and Audit
    is_reversible BOOLEAN DEFAULT true,
    is_reversed BOOLEAN DEFAULT false,
    reversed_by UUID REFERENCES user_profiles(id),
    reversed_at TIMESTAMP WITH TIME ZONE,
    reversal_reason TEXT,

    -- System Fields
    created_by UUID NOT NULL REFERENCES user_profiles(id),
    approved_by UUID REFERENCES user_profiles(id),
    approved_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) DEFAULT 'completed' CHECK (status IN ('pending', 'completed', 'failed', 'reversed'))
);

-- Create indexes for cpf_transactions
CREATE INDEX idx_cpf_transactions_cpf_account_id ON cpf_transactions(cpf_account_id);
CREATE INDEX idx_cpf_transactions_user_id ON cpf_transactions(user_id);
CREATE INDEX idx_cpf_transactions_month_year ON cpf_transactions(month_year);
CREATE INDEX idx_cpf_transactions_processed_date ON cpf_transactions(processed_date);
CREATE INDEX idx_cpf_transactions_type ON cpf_transactions(transaction_type);

-- Create projection_scenarios table
CREATE TABLE projection_scenarios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Foreign Key
    user_id UUID NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,

    -- Scenario Details
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_default BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,

    -- Base Financial Data
    current_age INTEGER NOT NULL,
    current_monthly_salary DECIMAL(15,2) NOT NULL,
    current_oa_balance DECIMAL(15,2) NOT NULL DEFAULT 0,
    current_sa_balance DECIMAL(15,2) NOT NULL DEFAULT 0,
    current_ma_balance DECIMAL(15,2) NOT NULL DEFAULT 0,
    current_savings DECIMAL(15,2) NOT NULL DEFAULT 0,
    current_investments DECIMAL(15,2) NOT NULL DEFAULT 0,

    -- Projection Assumptions
    projection_years INTEGER NOT NULL,
    target_retirement_age INTEGER NOT NULL,
    salary_growth_rate DECIMAL(5,4) NOT NULL DEFAULT 0.03,
    investment_return_rate DECIMAL(5,4) NOT NULL DEFAULT 0.06,
    inflation_rate DECIMAL(5,4) NOT NULL DEFAULT 0.025,
    additional_savings_rate DECIMAL(5,4) NOT NULL DEFAULT 0.10,

    -- Voluntary Contributions
    voluntary_oa_top_up DECIMAL(15,2) DEFAULT 0,
    voluntary_sa_top_up DECIMAL(15,2) DEFAULT 0,
    srs_contributions DECIMAL(15,2) DEFAULT 0,

    -- Lifestyle and Expenses
    current_monthly_expenses DECIMAL(15,2) NOT NULL,
    retirement_expenses_ratio DECIMAL(3,2) DEFAULT 0.70,

    -- Property Planning
    property_purchase_plan BOOLEAN DEFAULT false,
    property_purchase_year INTEGER,
    property_price DECIMAL(15,2) DEFAULT 0,
    property_down_payment DECIMAL(15,2) DEFAULT 0,
    property_loan_tenure INTEGER,
    property_loan_rate DECIMAL(5,4) DEFAULT 0.026,

    -- Children Planning
    number_of_children INTEGER DEFAULT 0,
    education_cost_per_child DECIMAL(15,2) DEFAULT 0,
    child_education_years JSONB,

    -- Healthcare Planning
    healthcare_inflation_rate DECIMAL(5,4) DEFAULT 0.05,
    long_term_care_reserve DECIMAL(15,2) DEFAULT 0,

    -- Risk Management
    risk_tolerance VARCHAR(20) DEFAULT 'Moderate',
    emergency_fund_months INTEGER DEFAULT 6,
    insurance_coverage_ratio DECIMAL(3,2) DEFAULT 0.10,

    -- Calculation Metadata
    last_calculated_at TIMESTAMP WITH TIME ZONE,
    calculation_version VARCHAR(20)
);

-- Create indexes for projection_scenarios
CREATE INDEX idx_projection_scenarios_user_id ON projection_scenarios(user_id);
CREATE INDEX idx_projection_scenarios_deleted_at ON projection_scenarios(deleted_at);
CREATE INDEX idx_projection_scenarios_is_default ON projection_scenarios(is_default);

-- Create projection_results table
CREATE TABLE projection_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign Keys
    scenario_id UUID NOT NULL REFERENCES projection_scenarios(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,

    -- Projection Metadata
    projection_year INTEGER NOT NULL,
    age_at_year INTEGER NOT NULL,
    calendar_year INTEGER NOT NULL,

    -- Income and Salary
    monthly_salary DECIMAL(15,2) NOT NULL,
    annual_salary DECIMAL(15,2) NOT NULL,
    annual_bonus DECIMAL(15,2) DEFAULT 0,
    total_income DECIMAL(15,2) NOT NULL,

    -- CPF Balances
    oa_balance DECIMAL(15,2) NOT NULL,
    sa_balance DECIMAL(15,2) NOT NULL,
    ma_balance DECIMAL(15,2) NOT NULL,
    total_cpf DECIMAL(15,2) NOT NULL,

    -- CPF Contributions
    oa_contribution DECIMAL(15,2) DEFAULT 0,
    sa_contribution DECIMAL(15,2) DEFAULT 0,
    ma_contribution DECIMAL(15,2) DEFAULT 0,
    total_cpf_contribution DECIMAL(15,2) DEFAULT 0,
    voluntary_contribution DECIMAL(15,2) DEFAULT 0,

    -- CPF Interest
    oa_interest DECIMAL(15,2) DEFAULT 0,
    sa_interest DECIMAL(15,2) DEFAULT 0,
    ma_interest DECIMAL(15,2) DEFAULT 0,
    total_interest DECIMAL(15,2) DEFAULT 0,

    -- Other Assets
    cash_savings DECIMAL(15,2) DEFAULT 0,
    investments DECIMAL(15,2) DEFAULT 0,
    srs_balance DECIMAL(15,2) DEFAULT 0,
    property_value DECIMAL(15,2) DEFAULT 0,
    property_debt DECIMAL(15,2) DEFAULT 0,
    property_equity DECIMAL(15,2) DEFAULT 0,

    -- Investment Returns
    cash_savings_growth DECIMAL(15,2) DEFAULT 0,
    investment_returns DECIMAL(15,2) DEFAULT 0,
    property_appreciation DECIMAL(15,2) DEFAULT 0,
    total_investment_gains DECIMAL(15,2) DEFAULT 0,

    -- Expenses and Cash Flow
    monthly_expenses DECIMAL(15,2) DEFAULT 0,
    annual_expenses DECIMAL(15,2) DEFAULT 0,
    additional_savings DECIMAL(15,2) DEFAULT 0,
    net_cash_flow DECIMAL(15,2) DEFAULT 0,

    -- Tax Calculations
    taxable_income DECIMAL(15,2) DEFAULT 0,
    income_tax DECIMAL(15,2) DEFAULT 0,
    effective_tax_rate DECIMAL(5,4) DEFAULT 0,

    -- Insurance and Protection
    insurance_premiums DECIMAL(15,2) DEFAULT 0,
    healthcare_costs DECIMAL(15,2) DEFAULT 0,
    education_expenses DECIMAL(15,2) DEFAULT 0,

    -- Net Worth
    total_assets DECIMAL(15,2) NOT NULL,
    total_liabilities DECIMAL(15,2) DEFAULT 0,
    net_worth DECIMAL(15,2) NOT NULL,

    -- Growth Metrics
    net_worth_growth DECIMAL(15,2) DEFAULT 0,
    net_worth_growth_rate DECIMAL(5,4) DEFAULT 0,

    -- Retirement Readiness
    retirement_progress DECIMAL(5,4) DEFAULT 0,
    months_of_expenses_covered INTEGER DEFAULT 0,

    -- Milestone Flags
    reached_brs BOOLEAN DEFAULT false,
    reached_frs BOOLEAN DEFAULT false,
    reached_ers BOOLEAN DEFAULT false,
    has_emergency_fund BOOLEAN DEFAULT false,
    is_retirement_ready BOOLEAN DEFAULT false,

    -- Calculation Metadata
    calculated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    calculation_version VARCHAR(20)
);

-- Create indexes for projection_results
CREATE INDEX idx_projection_results_scenario_id ON projection_results(scenario_id);
CREATE INDEX idx_projection_results_user_id ON projection_results(user_id);
CREATE INDEX idx_projection_results_projection_year ON projection_results(projection_year);
CREATE UNIQUE INDEX idx_projection_results_scenario_year ON projection_results(scenario_id, projection_year);

-- Create housing_options table
CREATE TABLE housing_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Foreign Key
    user_id UUID NOT NULL REFERENCES user_profiles(id) ON DELETE CASCADE,

    -- Property Details
    name VARCHAR(200) NOT NULL,
    property_type VARCHAR(20) NOT NULL CHECK (property_type IN ('HDB', 'Condo', 'Landed', 'Executive')),
    property_sub_type VARCHAR(20) CHECK (property_sub_type IN ('BTO', 'Resale', 'New')),
    hdb_flat_type VARCHAR(20) CHECK (hdb_flat_type IN ('2-room', '3-room', '4-room', '5-room', 'executive')),
    address TEXT,
    postal_code VARCHAR(10),
    district VARCHAR(50),
    floor_area DECIMAL(8,2) DEFAULT 0,
    bedrooms INTEGER DEFAULT 0,
    bathrooms INTEGER DEFAULT 0,

    -- Pricing
    property_price DECIMAL(15,2) NOT NULL,
    valuation_price DECIMAL(15,2),
    price_per_sqft DECIMAL(10,2) DEFAULT 0,

    -- Grants and Subsidies
    cpf_housing_grant DECIMAL(15,2) DEFAULT 0,
    family_grant DECIMAL(15,2) DEFAULT 0,
    proximity_grant DECIMAL(15,2) DEFAULT 0,
    other_grants DECIMAL(15,2) DEFAULT 0,
    total_grants DECIMAL(15,2) DEFAULT 0,

    -- Down Payment
    down_payment_amount DECIMAL(15,2) NOT NULL,
    down_payment_percent DECIMAL(5,4) NOT NULL,
    cpf_usage_oa DECIMAL(15,2) DEFAULT 0,
    cash_payment DECIMAL(15,2) DEFAULT 0,

    -- Additional Costs
    stamp_duty DECIMAL(15,2) DEFAULT 0,
    legal_fees DECIMAL(15,2) DEFAULT 0,
    survey_fees DECIMAL(15,2) DEFAULT 0,
    renovation_costs DECIMAL(15,2) DEFAULT 0,
    total_upfront_costs DECIMAL(15,2) DEFAULT 0,

    -- Loan Details
    loan_type VARCHAR(20) NOT NULL CHECK (loan_type IN ('HDB', 'Bank')),
    loan_amount DECIMAL(15,2) NOT NULL,
    loan_tenure INTEGER NOT NULL,
    interest_rate DECIMAL(5,4) NOT NULL,
    monthly_payment DECIMAL(15,2) NOT NULL,
    total_interest DECIMAL(15,2) DEFAULT 0,
    total_loan_payment DECIMAL(15,2) DEFAULT 0,

    -- Affordability Analysis
    household_income DECIMAL(15,2) DEFAULT 0,
    monthly_expenses DECIMAL(15,2) DEFAULT 0,
    msr DECIMAL(5,4) DEFAULT 0,
    tdsr DECIMAL(5,4) DEFAULT 0,
    msr_compliant BOOLEAN DEFAULT false,
    tdsr_compliant BOOLEAN DEFAULT false,
    is_affordable BOOLEAN DEFAULT false,

    -- Timeline
    expected_purchase_date TIMESTAMP WITH TIME ZONE,
    completion_date TIMESTAMP WITH TIME ZONE,
    move_in_date TIMESTAMP WITH TIME ZONE,

    -- Status
    status VARCHAR(30) DEFAULT 'considering' CHECK (status IN ('considering', 'shortlisted', 'offered', 'purchased', 'rejected')),
    priority INTEGER DEFAULT 0,
    notes TEXT,
    is_bookmarked BOOLEAN DEFAULT false,

    -- Future Projections
    property_appreciation_rate DECIMAL(5,4) DEFAULT 0.025,
    projected_value_5_years DECIMAL(15,2) DEFAULT 0,
    projected_value_10_years DECIMAL(15,2) DEFAULT 0
);

-- Create indexes for housing_options
CREATE INDEX idx_housing_options_user_id ON housing_options(user_id);
CREATE INDEX idx_housing_options_deleted_at ON housing_options(deleted_at);
CREATE INDEX idx_housing_options_property_type ON housing_options(property_type);
CREATE INDEX idx_housing_options_status ON housing_options(status);
CREATE INDEX idx_housing_options_is_bookmarked ON housing_options(is_bookmarked);

-- Create update timestamp trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at columns
CREATE TRIGGER update_user_profiles_updated_at BEFORE UPDATE ON user_profiles FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_cpf_accounts_updated_at BEFORE UPDATE ON cpf_accounts FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_cpf_transactions_updated_at BEFORE UPDATE ON cpf_transactions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_projection_scenarios_updated_at BEFORE UPDATE ON projection_scenarios FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_projection_results_updated_at BEFORE UPDATE ON projection_results FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_housing_options_updated_at BEFORE UPDATE ON housing_options FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create row-level security policies (to be enabled per table as needed)
-- ALTER TABLE user_profiles ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE cpf_accounts ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE cpf_transactions ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE projection_scenarios ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE projection_results ENABLE ROW LEVEL SECURITY;
-- ALTER TABLE housing_options ENABLE ROW LEVEL SECURITY;

-- Grant permissions (adjust as needed for your application user)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO finhub_app;
-- GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO finhub_app;

-- Create function to initialize default CPF accounts for a user
CREATE OR REPLACE FUNCTION create_default_cpf_accounts(p_user_id UUID)
RETURNS VOID AS $$
BEGIN
    -- Create OA account
    INSERT INTO cpf_accounts (user_id, account_type, interest_rate)
    VALUES (p_user_id, 'OA', 0.025);

    -- Create SA account
    INSERT INTO cpf_accounts (user_id, account_type, interest_rate)
    VALUES (p_user_id, 'SA', 0.04);

    -- Create MA account
    INSERT INTO cpf_accounts (user_id, account_type, interest_rate)
    VALUES (p_user_id, 'MA', 0.04);
END;
$$ LANGUAGE plpgsql;

-- Create function to get user's total CPF balance
CREATE OR REPLACE FUNCTION get_total_cpf_balance(p_user_id UUID)
RETURNS DECIMAL AS $$
DECLARE
    total_balance DECIMAL(15,2);
BEGIN
    SELECT COALESCE(SUM(current_balance), 0)
    INTO total_balance
    FROM cpf_accounts
    WHERE user_id = p_user_id AND is_active = true;

    RETURN total_balance;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE user_profiles IS 'Core user profile information including personal details, employment, and financial goals';
COMMENT ON TABLE cpf_accounts IS 'CPF account balances and transaction history for each user';
COMMENT ON TABLE cpf_transactions IS 'Detailed CPF transaction log with audit trail';
COMMENT ON TABLE projection_scenarios IS 'Financial projection scenarios with assumptions and parameters';
COMMENT ON TABLE projection_results IS 'Year-by-year projection results for each scenario';
COMMENT ON TABLE housing_options IS 'Housing purchase options being considered by users';

-- Migration completed successfully
SELECT 'Initial database schema created successfully' AS migration_status;