package models

import "errors"

// User Profile validation errors
var (
	ErrEmailRequired         = errors.New("email is required")
	ErrFirstNameRequired     = errors.New("first name is required")
	ErrLastNameRequired      = errors.New("last name is required")
	ErrInvalidSalary         = errors.New("monthly salary cannot be negative")
	ErrInvalidSpouseSalary   = errors.New("spouse monthly salary cannot be negative")
	ErrInvalidRetirementAge  = errors.New("retirement age must be between 55 and 70")
	ErrInvalidRiskTolerance  = errors.New("invalid risk tolerance level")
)

// CPF Account validation errors
var (
	ErrInvalidCPFBalance     = errors.New("CPF balance cannot be negative")
	ErrInvalidCPFAccountType = errors.New("invalid CPF account type")
	ErrCPFAccountNotFound    = errors.New("CPF account not found")
)

// Projection validation errors
var (
	ErrInvalidProjectionYears = errors.New("projection years must be between 1 and 50")
	ErrInvalidGrowthRate     = errors.New("growth rate must be between -50% and 100%")
	ErrScenarioNotFound      = errors.New("projection scenario not found")
)

// Housing validation errors
var (
	ErrInvalidPropertyPrice  = errors.New("property price must be positive")
	ErrInvalidDownPayment    = errors.New("down payment must be between 5% and 50%")
	ErrInvalidLoanTenure     = errors.New("loan tenure must be between 5 and 35 years")
	ErrHousingOptionNotFound = errors.New("housing option not found")
)

// General database errors
var (
	ErrRecordNotFound    = errors.New("record not found")
	ErrDuplicateRecord   = errors.New("duplicate record")
	ErrInvalidUUID       = errors.New("invalid UUID format")
	ErrUnauthorized      = errors.New("unauthorized access")
	ErrForbidden         = errors.New("forbidden operation")
)