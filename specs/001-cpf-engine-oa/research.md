# Research: CPF Engine

## Technology Stack Research

### Backend Framework Selection
**Decision**: Go with Gin framework
**Rationale**:
- High performance for financial calculations requiring <200ms response time
- Strong typing system reduces calculation errors, critical for 99.99% accuracy requirement
- Excellent concurrency support for handling 1000+ concurrent projections
- Simple deployment and Docker containerization
- Active ecosystem with database drivers and testing frameworks

**Alternatives considered**:
- Echo framework (similar performance, less mature ecosystem)
- FastAPI/Python (slower for intensive calculations)
- Node.js/Express (single-threaded limitations for CPU-intensive tasks)

### Frontend Framework Selection
**Decision**: Next.js 14 with TypeScript and Tailwind CSS
**Rationale**:
- Server-side rendering improves mobile performance and SEO
- TypeScript provides type safety for financial data handling
- Built-in responsive design capabilities with Tailwind CSS
- Strong React ecosystem for complex financial UI components
- Excellent developer experience and hot reloading

**Alternatives considered**:
- Create React App (lacks SSR and optimization features)
- Vue.js/Nuxt.js (smaller ecosystem for financial components)
- Svelte/SvelteKit (newer, less mature for production financial apps)

### Database Selection
**Decision**: PostgreSQL 15+ with encryption at rest
**Rationale**:
- ACID compliance essential for financial data integrity
- Advanced data types (DECIMAL) for precise financial calculations
- Row-level security and encryption features for PDPA compliance
- Excellent JSON support for storing complex scenario data
- Mature ecosystem with Go database drivers (pgx, GORM)

**Alternatives considered**:
- MySQL (less precise decimal handling for financial data)
- MongoDB (lacks ACID guarantees needed for financial accuracy)
- SQLite (insufficient for multi-user concurrent access)

### Testing Strategy
**Decision**: Multi-layer testing approach
**Rationale**:
- Go built-in testing for backend unit tests with table-driven tests
- Jest + React Testing Library for frontend component testing
- Playwright for end-to-end scenario testing
- Property-based testing for financial calculation validation

**Alternatives considered**:
- Cypress (heavier, slower than Playwright)
- Selenium (outdated, maintenance overhead)
- Manual testing only (insufficient for financial accuracy requirements)

### Financial Calculation Precision
**Decision**: Use decimal.Decimal type in Go, avoid floating point
**Rationale**:
- Floating point arithmetic introduces rounding errors unacceptable for financial calculations
- Decimal types provide exact precision required for CPF calculations
- Shopspring/decimal library provides comprehensive decimal operations
- Matches CPF Board calculation standards

**Alternatives considered**:
- Built-in float64 (precision issues for financial calculations)
- Custom integer-based currency (complex implementation, error-prone)
- External calculation service (latency and availability concerns)

### Authentication & Security
**Decision**: JWT tokens with refresh mechanism, AES-256 encryption
**Rationale**:
- Stateless authentication scales well for concurrent users
- Refresh tokens provide security without constant re-authentication
- AES-256 meets constitutional encryption requirements
- Integration with Singapore SingPass planned for future versions

**Alternatives considered**:
- Session-based auth (server state complexity)
- OAuth only (dependency on external providers)
- Basic auth (insufficient security for financial data)

### Deployment Strategy
**Decision**: Docker containers with PostgreSQL, horizontal scaling capability
**Rationale**:
- Container isolation improves security for financial data
- Easy horizontal scaling for handling user growth
- Infrastructure as code for consistent deployments
- Health checks and monitoring integration

**Alternatives considered**:
- Traditional server deployment (harder to scale and maintain)
- Serverless functions (cold start latency affects calculation performance)
- Kubernetes (over-engineering for initial deployment)

## Singapore Financial Regulations Research

### CPF Calculation Standards
- CPF contribution rates: 20% employee, 20% employer (age-dependent variations)
- Interest rates: 2.5% for OA, 4% for SA/MA with additional interest
- Monthly compounding methodology
- Contribution ceiling: $6,000/month (2024 rates)
- Age-based rate reductions starting at 50/55/60

### HDB Financing Rules
- Maximum Loan-to-Value: 80% for HDB loans, 75% for bank loans
- Mortgage Servicing Ratio (MSR): 30% of gross monthly income
- Total Debt Servicing Ratio (TDSR): 60% of gross monthly income
- CPF Housing Grant eligibility criteria and amounts
- Ethnic Integration Policy considerations

### Tax Calculation Requirements
- Progressive tax brackets (0%, 2%, 3.5%, 7%, 11.5%, 15%, 18%, 19%, 19.5%, 20%)
- CPF relief up to $7,000 annually
- SRS contribution limits and tax benefits
- Personal relief amounts and eligibility

### PDPA Compliance Requirements
- Explicit consent for data collection and processing
- Data minimization and purpose limitation
- Right to access and portability
- Breach notification within 72 hours
- Data retention and deletion policies

## Performance Optimization Research

### Calculation Engine Design
- Pre-computed lookup tables for tax brackets and CPF rates
- Memoization for repeated scenario calculations
- Batch processing for multiple projection years
- Database connection pooling for concurrent users

### Frontend Optimization
- Code splitting for large financial calculation modules
- Lazy loading of scenario analysis components
- Service worker for offline calculation capabilities
- Progressive Web App features for mobile experience

### Monitoring and Observability
- Application Performance Monitoring (APM) for calculation latency
- Database query performance monitoring
- Error tracking for financial calculation failures
- User analytics for scenario usage patterns

## Conclusion

All technical decisions support the constitutional requirements for financial accuracy, user-driven data management, and performance benchmarks. The selected technology stack provides a solid foundation for building a scalable, secure, and accurate CPF financial planning platform.