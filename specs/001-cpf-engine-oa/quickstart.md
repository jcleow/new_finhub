# CPF Engine Quickstart Guide

## Test Scenarios for Acceptance Criteria

### Scenario 1: Basic CPF Projection
**Given** a user inputs their current age (30), income ($5,000/month), and current CPF balances
**When** they run a projection to age 55
**Then** the system displays accurate OA/SA/MA balances with year-by-year breakdowns

#### Test Steps:
1. Navigate to CPF Projections page
2. Input user details:
   - Current Age: 30
   - Monthly Income: $5,000
   - Current OA Balance: $50,000
   - Current SA Balance: $30,000
   - Current MA Balance: $15,000
   - Target Retirement Age: 55
   - Salary Growth Rate: 3% annually
3. Click "Calculate Projection"
4. Verify projection results show:
   - Year-by-year balance growth
   - Correct CPF contribution calculations (20% employee + 20% employer)
   - Proper interest application (2.5% OA, 4% SA/MA)
   - Total projected balances at age 55

#### Expected Results:
- OA Balance at 55: ~$200,000-250,000
- SA Balance at 55: ~$150,000-200,000
- MA Balance at 55: ~$75,000-100,000
- All calculations accurate to 2 decimal places
- Audit trail showing all assumptions

### Scenario 2: CPF LIFE Plan Comparison
**Given** a user reaches age 55 with projected CPF balances
**When** they explore CPF LIFE options
**Then** the system shows monthly payouts for Standard, Basic, and Escalating plans

#### Test Steps:
1. Use results from Scenario 1 (total CPF at 55)
2. Navigate to CPF LIFE calculator
3. Input retirement sum allocation
4. Select all three plan types
5. Generate CPF LIFE comparison

#### Expected Results:
- Standard Plan: Medium monthly payout, moderate bequest
- Basic Plan: Higher monthly payout, lower bequest
- Escalating Plan: Growing payouts, lowest initial payout
- Clear comparison table with pros/cons
- Recommendation based on user profile

### Scenario 3: HDB Affordability Analysis
**Given** a user wants to buy their first HDB flat
**When** they input flat price and household income
**Then** the system calculates affordability and applicable grants

#### Test Steps:
1. Navigate to Housing Affordability calculator
2. Input property details:
   - Property Type: HDB BTO
   - Property Price: $450,000
   - Household Income: $8,000/month
   - Current Age: 30
   - First-time buyer: Yes
   - Citizenship: Singapore Citizen
   - Current CPF OA: $100,000
3. Calculate affordability

#### Expected Results:
- Affordability assessment: AFFORDABLE
- Eligible grants identified (CPF Housing Grant, Family Grant)
- Total grant amount: $60,000-80,000
- Net property price after grants
- MSR/TDSR compliance check: PASS
- Loan options comparison (HDB vs Bank)

### Scenario 4: Retirement Age Impact Analysis
**Given** a user considering early retirement
**When** they adjust retirement age from 65 to 55
**Then** the system recalculates all projections

#### Test Steps:
1. Start with base scenario (Age 30, $5,000 income)
2. Create two scenarios:
   - Scenario A: Retire at 55
   - Scenario B: Retire at 65
3. Compare projected outcomes

#### Expected Results:
- 10-year difference shows significant impact
- Scenario B (retire at 65) shows ~50% higher CPF balances
- Monthly retirement income comparison
- Risk analysis highlighting early retirement impact
- Clear visualization of trade-offs

### Scenario 5: CPF Top-up Optimization
**Given** a user evaluating CPF optimization
**When** they compare scenarios with and without voluntary top-ups
**Then** the system shows long-term benefit difference

#### Test Steps:
1. Create base scenario without top-ups
2. Create comparison scenario with $7,000 annual top-up
3. Run side-by-side comparison
4. Analyze retirement income difference

#### Expected Results:
- Top-up scenario shows higher retirement balances
- Tax relief benefits calculated and displayed
- Break-even analysis showing payback period
- Recommendation based on age and current balances
- Monte Carlo simulation showing probability ranges

## API Testing Checklist

### CPF Projections API
- [ ] POST /api/cpf/projections with valid parameters returns 200
- [ ] Invalid age parameters return 400 with error details
- [ ] Projection results include all required fields
- [ ] Calculations match manual verification
- [ ] GET /api/cpf/projections/{id} retrieves saved projection

### CPF LIFE API
- [ ] POST /api/cpf-life/calculate returns all three plan options
- [ ] Payout calculations match CPF Board rates
- [ ] Plan comparison includes pros/cons analysis
- [ ] Invalid retirement sum returns appropriate error

### Housing Affordability API
- [ ] POST /api/housing/affordability processes all property types
- [ ] Grant eligibility logic follows HDB rules
- [ ] MSR/TDSR calculations are accurate
- [ ] Loan comparison shows realistic interest rates

### Scenarios API
- [ ] GET /api/scenarios returns user's scenarios
- [ ] POST /api/scenarios creates new scenario
- [ ] PUT /api/scenarios/{id} updates existing scenario
- [ ] POST /api/scenarios/compare handles multiple scenarios
- [ ] DELETE /api/scenarios/{id} removes scenario

## Performance Validation

### Calculation Performance
- [ ] CPF projections complete within 200ms
- [ ] Complex scenario comparisons under 500ms
- [ ] Housing calculations under 150ms
- [ ] Database queries optimized with proper indexing

### Concurrent User Testing
- [ ] System handles 100 concurrent projections
- [ ] Database connection pooling prevents bottlenecks
- [ ] Memory usage stays under 10MB per user session
- [ ] No calculation errors under load

### Mobile Responsiveness
- [ ] All forms usable on mobile screens
- [ ] Charts and graphs render properly on small screens
- [ ] Touch interactions work smoothly
- [ ] Performance acceptable on 3G connections

## Security Validation

### Authentication & Authorization
- [ ] JWT tokens required for all financial APIs
- [ ] Expired tokens return 401 Unauthorized
- [ ] Users can only access their own data
- [ ] Admin endpoints properly protected

### Data Protection
- [ ] Personal data encrypted in database
- [ ] HTTPS enforced for all communications
- [ ] No sensitive data in API logs
- [ ] Data export functionality works correctly
- [ ] Data deletion removes all user traces

### Input Validation
- [ ] SQL injection attempts blocked
- [ ] XSS attempts sanitized
- [ ] File upload restrictions enforced
- [ ] Rate limiting prevents abuse

## Regulatory Compliance Checks

### Singapore CPF Compliance
- [ ] Contribution rates match current CPF Board rules
- [ ] Interest calculations follow official methodology
- [ ] Contribution ceilings properly enforced
- [ ] Age-based rate changes implemented correctly

### IRAS Tax Compliance
- [ ] Progressive tax brackets current and accurate
- [ ] CPF relief calculations correct
- [ ] SRS contribution limits enforced
- [ ] Tax year handling proper

### PDPA Compliance
- [ ] Data collection consent obtained
- [ ] Privacy policy accessible and clear
- [ ] Data processing purposes explained
- [ ] User rights (access, deletion) functional

## Error Handling Validation

### Input Validation Errors
- [ ] Negative income values rejected
- [ ] Invalid age ranges handled gracefully
- [ ] Missing required fields show helpful messages
- [ ] Decimal precision maintained throughout

### System Error Recovery
- [ ] Database connection failures handled
- [ ] API timeout scenarios managed
- [ ] Invalid calculation results logged and reported
- [ ] User session recovery after errors

### User Experience
- [ ] Error messages user-friendly and actionable
- [ ] Loading states provide feedback
- [ ] Calculation progress indicators work
- [ ] Help documentation accessible

## Success Criteria

All test scenarios must pass with:
- 99.99% calculation accuracy verified against manual calculations
- <200ms response time for core calculations
- 100% mobile responsiveness across devices
- Zero security vulnerabilities in automated scans
- Full regulatory compliance with Singapore financial rules
- Comprehensive audit trails for all financial calculations