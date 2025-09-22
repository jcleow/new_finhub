<!--
Sync Impact Report:
Version Change: 2.2.0 → 2.3.0
Added Principles: VII. Test-Driven Development (NON-NEGOTIABLE) - strict TDD methodology requirement
Added Sections: None
Modified Sections: Core Principles (renumbered existing principles)
Removed Sections: None
Templates Requiring Updates: ✅ plan-template.md, ✅ spec-template.md, ✅ tasks-template.md
Follow-up TODOs: None - all placeholders filled with concrete values
-->

# FinHub Constitution

## Core Principles

### I. Library-First Architecture (NON-NEGOTIABLE)
Every feature in Specify MUST begin its existence as a standalone library. No feature shall be implemented directly within application code without first being abstracted into a reusable library component. Libraries MUST be self-contained, independently testable, and documented with clear APIs. Each library MUST have a defined purpose and scope - organizational-only libraries without functional value are prohibited. This ensures code reusability, testability, and maintainability across the platform.

### II. Test-Driven Development (NON-NEGOTIABLE)
All implementation MUST follow strict Test-Driven Development methodology. No implementation code shall be written before: (1) Unit tests are written, (2) Tests are validated and approved by the user, (3) Tests are confirmed to FAIL (Red phase). The Red-Green-Refactor cycle MUST be strictly enforced: tests written → tests fail → implementation → tests pass → refactor. This ensures code quality, prevents regression, and maintains comprehensive test coverage across the platform.

### III. Financial Data Accuracy (NON-NEGOTIABLE)
All financial calculations, projections, and data processing MUST achieve 99.99% accuracy with full audit trails. Every calculation MUST be independently verifiable and traceable to source data. Regional tax calculations MUST comply with local regulations and be updated within 30 days of any regulatory changes. All financial formulas MUST be peer-reviewed and tested against known scenarios before deployment.

### IV. Regional-Modular Design
Platform MUST support modular regional financial ecosystems with pluggable country-specific modules. Core architecture MUST separate universal financial logic from region-specific implementations. Each regional module MUST include: local tax systems, retirement schemes, housing financing, investment vehicles, and regulatory frameworks. Platform MUST launch with Singapore module and be architected for APAC expansion (Hong Kong, Malaysia, Thailand) followed by EMEA markets (UK, Germany, UAE).

### V. Scenario-Driven Architecture
Every financial projection MUST support multiple scenario modeling with Monte Carlo simulations. Users MUST be able to create, compare, and analyze at minimum: conservative, moderate, and aggressive scenarios for income, expenses, investment returns, and major life events. All scenarios MUST be saved, versioned, and shareable with detailed assumptions tracking. Cross-border functionality is planned for future versions but not required for initial implementation.

### VI. User-Driven Data Management
Platform MUST prioritize user-input data over external data sources for prototype development. Users MUST be able to manually input all financial data including income, expenses, investment returns, tax rates, and market assumptions. Platform SHOULD provide data validation and reasonable defaults based on regional standards. External data integration and real-time updates are planned for future versions but not required for initial implementation. Data consistency within user sessions is more important than real-time accuracy.

### VII. Privacy-by-Design Security
All financial data MUST be encrypted at rest and in transit using AES-256 standards. User data MUST be compartmentalized with zero-knowledge architecture where possible. Platform MUST support data portability (export all user data) and complete data deletion within 30 days of request. Authentication MUST include multi-factor authentication and session management with automatic timeout. Regional data residency requirements MUST be respected for each jurisdiction.

## Regional Modularity Architecture

Platform MUST implement pluggable regional modules with standardized interfaces for: tax calculation engines, retirement scheme calculators, investment vehicle catalogs, and regulatory compliance checkers. Each regional module MUST pass certification testing for financial accuracy and regulatory compliance before deployment. Module versioning MUST follow semantic versioning with rollback capabilities. External data integration capabilities SHOULD be designed into interfaces but are not required for initial module implementations.

## Multi-Regional Compliance Framework

Platform MUST comply with data protection regulations in each operational region including Singapore PDPA, EU GDPR, Hong Kong PDPO, and Malaysia PDPA. Financial calculations MUST align with local financial authority guidelines (Singapore MAS, UK FCA, Hong Kong SFC, etc.). Platform MUST maintain audit logs for all financial calculations and user interactions per regional requirements (minimum 7 years). Compliance reviews MUST be conducted quarterly with annual external audits for each region. Cross-border data transfers MUST comply with applicable data transfer frameworks.

## Governance

Constitution supersedes all development practices and technical decisions. All feature development MUST pass constitutional compliance review before implementation. Regional module additions require technical lead approval, regional compliance expert review, and impact assessment. Performance benchmarks MUST be maintained: <200ms response time for calculations, 99.9% uptime, and <10MB memory usage per concurrent user across all regions. All constitutional violations MUST be documented with justification and remediation timeline.

**Version**: 2.3.0 | **Ratified**: 2025-09-21 | **Last Amended**: 2025-09-21