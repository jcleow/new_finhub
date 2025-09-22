package scenarioprojector

import (
	"github.com/shopspring/decimal"
	"time"
)

// ScenarioBaseData represents the starting financial position
type ScenarioBaseData struct {
	Age              int
	CurrentSalary    decimal.Decimal // monthly
	CPFOABalance     decimal.Decimal
	CPFSABalance     decimal.Decimal
	CPFMABalance     decimal.Decimal
	Savings          decimal.Decimal
	Investments      decimal.Decimal
}

// ScenarioAssumptions represents assumptions for projections
type ScenarioAssumptions struct {
	SalaryGrowthRate       decimal.Decimal // annual growth rate
	InvestmentReturnRate   decimal.Decimal // annual return rate
	InflationRate          decimal.Decimal // annual inflation rate
	AdditionalSavingsRate  decimal.Decimal // as percentage of salary
	AnnualExpenses         decimal.Decimal // current annual expenses
}

// ScenarioInput represents input for creating a scenario
type ScenarioInput struct {
	Name        string
	Description string
	BaseData    ScenarioBaseData
	Assumptions ScenarioAssumptions
	CreatedAt   time.Time
}

// FinancialScenario represents a complete financial scenario
type FinancialScenario struct {
	ID          string
	Name        string
	Description string
	BaseData    ScenarioBaseData
	Assumptions ScenarioAssumptions
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CPFContributionBreakdown represents CPF contributions by account
type CPFContributionBreakdown struct {
	OA decimal.Decimal
	SA decimal.Decimal
	MA decimal.Decimal
}

// YearlyProjection represents financial projection for a single year
type YearlyProjection struct {
	Year               int
	Age                int
	Salary             decimal.Decimal
	CPFOABalance       decimal.Decimal
	CPFSABalance       decimal.Decimal
	CPFMABalance       decimal.Decimal
	TotalCPF           decimal.Decimal
	Savings            decimal.Decimal
	Investments        decimal.Decimal
	NetWorth           decimal.Decimal
	CPFContributions   CPFContributionBreakdown
	InvestmentReturns  decimal.Decimal
	AdjustedExpenses   decimal.Decimal
}

// ProjectionSummary represents summary statistics for a projection
type ProjectionSummary struct {
	InitialNetWorth        decimal.Decimal
	FinalNetWorth          decimal.Decimal
	NetWorthGrowth         decimal.Decimal
	NetWorthGrowthPercent  decimal.Decimal
	TotalCPFContributed    decimal.Decimal
	TotalInvestmentReturns decimal.Decimal
	FinalAge               int
}

// ScenarioProjectionResult represents the complete projection result
type ScenarioProjectionResult struct {
	ScenarioID        string
	ScenarioName      string
	ProjectionYears   int
	YearlyProjections []YearlyProjection
	Summary           ProjectionSummary
}

// ScenarioComparisonResult represents comparison of multiple scenarios
type ScenarioComparisonResult struct {
	ScenarioProjections map[string]*ScenarioProjectionResult
	BestScenario        string
	ComparisonInsights  []string
	ProjectionYears     int
}

// ScenarioProjector interface defines the public API for scenario projections
type ScenarioProjector interface {
	// CreateScenario creates a new financial scenario
	CreateScenario(input ScenarioInput) (*FinancialScenario, error)

	// GetScenario retrieves a scenario by ID
	GetScenario(scenarioID string) (*FinancialScenario, error)

	// UpdateScenario updates an existing scenario
	UpdateScenario(scenarioID string, input ScenarioInput) (*FinancialScenario, error)

	// DeleteScenario removes a scenario
	DeleteScenario(scenarioID string) error

	// ListScenarios returns all scenarios
	ListScenarios() []*FinancialScenario

	// ProjectScenario projects a scenario over multiple years
	ProjectScenario(scenarioID string, yearsToProject int) (*ScenarioProjectionResult, error)

	// CompareScenarios compares multiple scenarios
	CompareScenarios(scenarioIDs []string, yearsToProject int) (*ScenarioComparisonResult, error)
}