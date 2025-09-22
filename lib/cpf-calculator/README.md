# CPF Calculator Library

## Purpose
Standalone library for Singapore CPF calculations including OA, SA, and MA account projections, interest calculations, and contribution computations.

## Constitutional Compliance
This library follows the Library-First Architecture principle - it is a standalone, independently testable component before any application integration.

## Features
- CPF contribution calculations based on salary and age
- Interest calculations for all three accounts (OA: 2.5%, SA/MA: 4%)
- Age-based contribution rate adjustments
- Contribution ceiling enforcement
- Accurate decimal precision for financial calculations

## Structure
```
src/         # Library implementation
tests/       # Comprehensive test suite
docs/        # Library documentation
```

## Usage
This library will be imported and used by the backend API services after implementation and testing phases are complete.