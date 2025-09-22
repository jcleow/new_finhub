'use client';

import React, { useState } from 'react';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { AlertCircle, CheckCircle, Home, Calculator, TrendingUp } from 'lucide-react';

interface HousingInput {
  propertyPrice: number;
  propertyType: 'HDB_BTO' | 'HDB_RESALE' | 'PRIVATE_CONDO' | 'PRIVATE_LANDED';
  monthlyIncome: number;
  spouseIncome: number;
  monthlyDebt: number;
  downPaymentPercent: number;
  loanTenure: number;
  interestRate: number;
  cpfOAAvailable: number;
  isFirstTimeBuyer: boolean;
  hasExistingProperty: boolean;
}

interface AffordabilityResult {
  isAffordable: boolean;
  monthlyInstalment: number;
  totalLoanAmount: number;
  downPaymentAmount: number;
  msrRatio: number;
  tdsrRatio: number;
  cpfUsageAmount: number;
  cashRequired: number;
  stampDuty: number;
  legalFees: number;
  totalUpfrontCost: number;
  compliance: {
    msrCompliant: boolean;
    tdsrCompliant: boolean;
    ltvCompliant: boolean;
  };
  recommendations: string[];
}

export default function HousingPage() {
  const [activeTab, setActiveTab] = useState<'calculator' | 'eligibility' | 'grants'>('calculator');
  const [housingInput, setHousingInput] = useState<HousingInput>({
    propertyPrice: 500000,
    propertyType: 'HDB_RESALE',
    monthlyIncome: 6000,
    spouseIncome: 4000,
    monthlyDebt: 500,
    downPaymentPercent: 25,
    loanTenure: 25,
    interestRate: 2.6,
    cpfOAAvailable: 100000,
    isFirstTimeBuyer: true,
    hasExistingProperty: false
  });

  const [result, setResult] = useState<AffordabilityResult | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);

  const calculateAffordability = () => {
    setIsCalculating(true);

    const totalMonthlyIncome = housingInput.monthlyIncome + housingInput.spouseIncome;
    const loanAmount = housingInput.propertyPrice * (1 - housingInput.downPaymentPercent / 100);
    const monthlyInterestRate = housingInput.interestRate / 100 / 12;
    const totalPayments = housingInput.loanTenure * 12;

    // Calculate monthly instalment using PMT formula
    const monthlyInstalment = monthlyInterestRate > 0
      ? loanAmount * (monthlyInterestRate * Math.pow(1 + monthlyInterestRate, totalPayments)) /
        (Math.pow(1 + monthlyInterestRate, totalPayments) - 1)
      : loanAmount / totalPayments;

    // MSR and TDSR calculations
    const msrRatio = (monthlyInstalment / totalMonthlyIncome) * 100;
    const tdsrRatio = ((monthlyInstalment + housingInput.monthlyDebt) / totalMonthlyIncome) * 100;

    // Compliance checks
    const msrLimit = housingInput.propertyType.startsWith('HDB') ? 25 : 30;
    const tdsrLimit = 55;
    const ltvLimit = getLTVLimit(housingInput.propertyType, housingInput.isFirstTimeBuyer);

    const downPaymentAmount = housingInput.propertyPrice * (housingInput.downPaymentPercent / 100);
    const ltvRatio = (loanAmount / housingInput.propertyPrice) * 100;

    // CPF usage calculation
    const maxCPFUsage = Math.min(
      housingInput.cpfOAAvailable,
      downPaymentAmount * 0.8, // Max 80% of down payment from CPF for most cases
      housingInput.propertyPrice * 0.9 // Max 90% of property price
    );

    // Calculate costs
    const stampDuty = calculateStampDuty(housingInput.propertyPrice, housingInput.propertyType);
    const legalFees = housingInput.propertyPrice * 0.004; // Approx 0.4%
    const cashRequired = downPaymentAmount - maxCPFUsage + stampDuty + legalFees;
    const totalUpfrontCost = downPaymentAmount + stampDuty + legalFees;

    // Compliance
    const compliance = {
      msrCompliant: msrRatio <= msrLimit,
      tdsrCompliant: tdsrRatio <= tdsrLimit,
      ltvCompliant: ltvRatio <= ltvLimit
    };

    // Recommendations
    const recommendations: string[] = [];
    if (!compliance.msrCompliant) {
      recommendations.push(`Reduce property price to ${formatCurrency((totalMonthlyIncome * msrLimit / 100) / monthlyInstalment * housingInput.propertyPrice)} to meet MSR limit`);
    }
    if (!compliance.tdsrCompliant) {
      recommendations.push('Consider reducing existing debt obligations or increasing household income');
    }
    if (!compliance.ltvCompliant) {
      recommendations.push(`Increase down payment to ${(100 - ltvLimit).toFixed(0)}% to meet LTV requirements`);
    }
    if (cashRequired < 0) {
      recommendations.push('Sufficient CPF funds available for down payment');
    } else if (cashRequired > totalMonthlyIncome * 12) {
      recommendations.push('Consider saving more cash or using more CPF funds for down payment');
    }

    const affordabilityResult: AffordabilityResult = {
      isAffordable: compliance.msrCompliant && compliance.tdsrCompliant && compliance.ltvCompliant,
      monthlyInstalment: Math.round(monthlyInstalment),
      totalLoanAmount: Math.round(loanAmount),
      downPaymentAmount: Math.round(downPaymentAmount),
      msrRatio: Math.round(msrRatio * 10) / 10,
      tdsrRatio: Math.round(tdsrRatio * 10) / 10,
      cpfUsageAmount: Math.round(maxCPFUsage),
      cashRequired: Math.round(Math.max(0, cashRequired)),
      stampDuty: Math.round(stampDuty),
      legalFees: Math.round(legalFees),
      totalUpfrontCost: Math.round(totalUpfrontCost),
      compliance,
      recommendations
    };

    setResult(affordabilityResult);
    setIsCalculating(false);
  };

  const getLTVLimit = (propertyType: string, isFirstTime: boolean): number => {
    if (propertyType.startsWith('HDB')) {
      return isFirstTime ? 90 : 85;
    } else {
      return isFirstTime ? 80 : 75;
    }
  };

  const calculateStampDuty = (price: number, propertyType: string): number => {
    // Simplified BSD calculation for HDB
    if (propertyType.startsWith('HDB')) {
      if (price <= 180000) return price * 0.01;
      if (price <= 360000) return 1800 + (price - 180000) * 0.02;
      return 5400 + (price - 360000) * 0.03;
    }
    // Simplified BSD for private property (first residential property)
    else {
      if (price <= 180000) return price * 0.01;
      if (price <= 360000) return 1800 + (price - 180000) * 0.02;
      if (price <= 1000000) return 5400 + (price - 360000) * 0.03;
      return 24600 + (price - 1000000) * 0.04;
    }
  };

  const updateInput = (field: keyof HousingInput, value: any) => {
    setHousingInput(prev => ({ ...prev, [field]: value }));
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('en-SG', {
      style: 'currency',
      currency: 'SGD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0
    }).format(amount);
  };

  const formatPercent = (value: number) => {
    return `${value.toFixed(1)}%`;
  };

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">Housing Affordability Calculator</h1>
          <p className="text-gray-600 mt-2">
            Calculate your housing affordability with MSR/TDSR compliance and get personalized recommendations
          </p>
        </div>

        {/* Tab Navigation */}
        <div className="flex space-x-1 bg-blue-900/20 p-1 rounded-lg mb-6">
          <button
            onClick={() => setActiveTab('calculator')}
            className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'calculator'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Affordability Calculator
          </button>
          <button
            onClick={() => setActiveTab('eligibility')}
            className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'eligibility'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Eligibility Guide
          </button>
          <button
            onClick={() => setActiveTab('grants')}
            className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'grants'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Grants & Schemes
          </button>
        </div>

        {activeTab === 'calculator' && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
            {/* Input Form */}
            <Card>
              <CardHeader>
                <CardTitle>Property & Financial Details</CardTitle>
              </CardHeader>
              <CardContent className="space-y-6">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Property Type
                  </label>
                  <select
                    value={housingInput.propertyType}
                    onChange={(e) => updateInput('propertyType', e.target.value)}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="HDB_BTO">HDB BTO</option>
                    <option value="HDB_RESALE">HDB Resale</option>
                    <option value="PRIVATE_CONDO">Private Condominium</option>
                    <option value="PRIVATE_LANDED">Private Landed</option>
                  </select>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Property Price (SGD)
                  </label>
                  <Input
                    type="number"
                    value={housingInput.propertyPrice}
                    onChange={(e) => updateInput('propertyPrice', Number(e.target.value))}
                    placeholder="500000"
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Your Monthly Income
                    </label>
                    <Input
                      type="number"
                      value={housingInput.monthlyIncome}
                      onChange={(e) => updateInput('monthlyIncome', Number(e.target.value))}
                      placeholder="6000"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Spouse Income (if any)
                    </label>
                    <Input
                      type="number"
                      value={housingInput.spouseIncome}
                      onChange={(e) => updateInput('spouseIncome', Number(e.target.value))}
                      placeholder="4000"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Monthly Debt Obligations
                  </label>
                  <Input
                    type="number"
                    value={housingInput.monthlyDebt}
                    onChange={(e) => updateInput('monthlyDebt', Number(e.target.value))}
                    placeholder="500"
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Down Payment (%)
                    </label>
                    <Input
                      type="number"
                      step="0.1"
                      value={housingInput.downPaymentPercent}
                      onChange={(e) => updateInput('downPaymentPercent', Number(e.target.value))}
                      placeholder="25"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Loan Tenure (Years)
                    </label>
                    <Input
                      type="number"
                      value={housingInput.loanTenure}
                      onChange={(e) => updateInput('loanTenure', Number(e.target.value))}
                      placeholder="25"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Interest Rate (%)
                    </label>
                    <Input
                      type="number"
                      step="0.1"
                      value={housingInput.interestRate}
                      onChange={(e) => updateInput('interestRate', Number(e.target.value))}
                      placeholder="2.6"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      CPF OA Available
                    </label>
                    <Input
                      type="number"
                      value={housingInput.cpfOAAvailable}
                      onChange={(e) => updateInput('cpfOAAvailable', Number(e.target.value))}
                      placeholder="100000"
                    />
                  </div>
                </div>

                <div className="space-y-3">
                  <div className="flex items-center">
                    <input
                      type="checkbox"
                      id="firstTimeBuyer"
                      checked={housingInput.isFirstTimeBuyer}
                      onChange={(e) => updateInput('isFirstTimeBuyer', e.target.checked)}
                      className="w-4 h-4 text-blue-600 bg-gray-100 border-gray-300 rounded"
                    />
                    <label htmlFor="firstTimeBuyer" className="ml-2 text-sm text-gray-700">
                      First-time property buyer
                    </label>
                  </div>
                  <div className="flex items-center">
                    <input
                      type="checkbox"
                      id="hasExistingProperty"
                      checked={housingInput.hasExistingProperty}
                      onChange={(e) => updateInput('hasExistingProperty', e.target.checked)}
                      className="w-4 h-4 text-blue-600 bg-gray-100 border-gray-300 rounded"
                    />
                    <label htmlFor="hasExistingProperty" className="ml-2 text-sm text-gray-700">
                      Currently own property
                    </label>
                  </div>
                </div>

                <Button
                  onClick={calculateAffordability}
                  disabled={isCalculating}
                  className="w-full"
                >
                  {isCalculating ? 'Calculating...' : 'Calculate Affordability'}
                </Button>
              </CardContent>
            </Card>

            {/* Results */}
            {result && (
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center space-x-2">
                    {result.isAffordable ? (
                      <CheckCircle className="h-5 w-5 text-green-500" />
                    ) : (
                      <AlertCircle className="h-5 w-5 text-red-500" />
                    )}
                    <span>
                      {result.isAffordable ? 'Property is Affordable' : 'Affordability Issues Found'}
                    </span>
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-6">
                  {/* Key Metrics */}
                  <div className="grid grid-cols-2 gap-4">
                    <div className="bg-blue-50 p-4 rounded-lg">
                      <div className="text-sm text-blue-600 font-medium">Monthly Instalment</div>
                      <div className="text-2xl font-bold text-blue-900">
                        {formatCurrency(result.monthlyInstalment)}
                      </div>
                    </div>
                    <div className="bg-green-50 p-4 rounded-lg">
                      <div className="text-sm text-green-600 font-medium">Total Loan Amount</div>
                      <div className="text-2xl font-bold text-green-900">
                        {formatCurrency(result.totalLoanAmount)}
                      </div>
                    </div>
                  </div>

                  {/* Compliance Ratios */}
                  <div className="space-y-3">
                    <h4 className="font-medium text-gray-900">Compliance Ratios</h4>
                    <div className="space-y-2">
                      <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
                        <div className="flex items-center space-x-2">
                          <span className="text-gray-700">MSR (Mortgage Servicing Ratio)</span>
                          {result.compliance.msrCompliant ? (
                            <CheckCircle className="h-4 w-4 text-green-500" />
                          ) : (
                            <AlertCircle className="h-4 w-4 text-red-500" />
                          )}
                        </div>
                        <span className={`font-bold ${
                          result.compliance.msrCompliant ? 'text-green-700' : 'text-red-700'
                        }`}>
                          {formatPercent(result.msrRatio)}
                        </span>
                      </div>
                      <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
                        <div className="flex items-center space-x-2">
                          <span className="text-gray-700">TDSR (Total Debt Servicing Ratio)</span>
                          {result.compliance.tdsrCompliant ? (
                            <CheckCircle className="h-4 w-4 text-green-500" />
                          ) : (
                            <AlertCircle className="h-4 w-4 text-red-500" />
                          )}
                        </div>
                        <span className={`font-bold ${
                          result.compliance.tdsrCompliant ? 'text-green-700' : 'text-red-700'
                        }`}>
                          {formatPercent(result.tdsrRatio)}
                        </span>
                      </div>
                      <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
                        <div className="flex items-center space-x-2">
                          <span className="text-gray-700">LTV Compliance</span>
                          {result.compliance.ltvCompliant ? (
                            <CheckCircle className="h-4 w-4 text-green-500" />
                          ) : (
                            <AlertCircle className="h-4 w-4 text-red-500" />
                          )}
                        </div>
                        <span className={`font-bold ${
                          result.compliance.ltvCompliant ? 'text-green-700' : 'text-red-700'
                        }`}>
                          {result.compliance.ltvCompliant ? 'Compliant' : 'Non-compliant'}
                        </span>
                      </div>
                    </div>
                  </div>

                  {/* Financial Breakdown */}
                  <div className="border-t pt-4 space-y-2">
                    <h4 className="font-medium text-gray-900">Financial Breakdown</h4>
                    <div className="space-y-1 text-sm">
                      <div className="flex justify-between">
                        <span className="text-gray-600">Down Payment</span>
                        <span className="font-medium">{formatCurrency(result.downPaymentAmount)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">CPF Usage</span>
                        <span className="font-medium">{formatCurrency(result.cpfUsageAmount)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">Cash Required</span>
                        <span className="font-medium">{formatCurrency(result.cashRequired)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">Stamp Duty</span>
                        <span className="font-medium">{formatCurrency(result.stampDuty)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">Legal Fees</span>
                        <span className="font-medium">{formatCurrency(result.legalFees)}</span>
                      </div>
                      <div className="flex justify-between font-bold text-lg border-t pt-2">
                        <span className="text-gray-900">Total Upfront Cost</span>
                        <span className="text-gray-900">{formatCurrency(result.totalUpfrontCost)}</span>
                      </div>
                    </div>
                  </div>

                  {/* Recommendations */}
                  {result.recommendations.length > 0 && (
                    <div className="border-t pt-4">
                      <h4 className="font-medium text-gray-900 mb-2">Recommendations</h4>
                      <ul className="space-y-1">
                        {result.recommendations.map((rec, index) => (
                          <li key={index} className="text-sm text-orange-700 flex items-start space-x-2">
                            <AlertCircle className="h-4 w-4 mt-0.5 flex-shrink-0" />
                            <span>{rec}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}
                </CardContent>
              </Card>
            )}
          </div>
        )}

        {activeTab === 'eligibility' && (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <Home className="h-5 w-5" />
                  <span>HDB Eligibility</span>
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-3">
                  <h4 className="font-medium">BTO Eligibility:</h4>
                  <ul className="space-y-1 text-sm text-gray-600">
                    <li>• Singapore citizens aged 21 and above</li>
                    <li>• Monthly household income ≤ S$14,000</li>
                    <li>• Not own any private property locally/overseas</li>
                    <li>• Minimum occupation period: 5 years</li>
                  </ul>
                </div>
                <div className="space-y-3">
                  <h4 className="font-medium">Resale Eligibility:</h4>
                  <ul className="space-y-1 text-sm text-gray-600">
                    <li>• Singapore citizens aged 21 and above</li>
                    <li>• Monthly household income ≤ S$14,000 (for grants)</li>
                    <li>• Can buy immediately upon meeting eligibility</li>
                    <li>• Various grants available based on income</li>
                  </ul>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <Calculator className="h-5 w-5" />
                  <span>Loan Limits</span>
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-3">
                  <h4 className="font-medium">MSR Limits:</h4>
                  <ul className="space-y-1 text-sm text-gray-600">
                    <li>• HDB properties: 25% of gross monthly income</li>
                    <li>• Private properties: 30% of gross monthly income</li>
                  </ul>
                </div>
                <div className="space-y-3">
                  <h4 className="font-medium">TDSR Limit:</h4>
                  <ul className="space-y-1 text-sm text-gray-600">
                    <li>• Maximum 55% of gross monthly income</li>
                    <li>• Includes all debt obligations</li>
                  </ul>
                </div>
                <div className="space-y-3">
                  <h4 className="font-medium">LTV Limits:</h4>
                  <ul className="space-y-1 text-sm text-gray-600">
                    <li>• HDB: 90% (first-time), 85% (second-time)</li>
                    <li>• Private: 80% (first-time), 75% (second-time)</li>
                  </ul>
                </div>
              </CardContent>
            </Card>
          </div>
        )}

        {activeTab === 'grants' && (
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <TrendingUp className="h-5 w-5" />
                  <span>Available Housing Grants</span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                  <div className="space-y-4">
                    <h4 className="font-medium text-lg">HDB Grants</h4>
                    <div className="space-y-3">
                      <div className="p-4 bg-blue-50 rounded-lg">
                        <h5 className="font-medium text-blue-900">Enhanced CPF Housing Grant</h5>
                        <p className="text-sm text-blue-700 mt-1">Up to S$80,000 for first-time buyers</p>
                        <p className="text-xs text-blue-600 mt-2">Income ceiling: S$9,000</p>
                      </div>
                      <div className="p-4 bg-green-50 rounded-lg">
                        <h5 className="font-medium text-green-900">Family Grant</h5>
                        <p className="text-sm text-green-700 mt-1">S$40,000 for families with children</p>
                        <p className="text-xs text-green-600 mt-2">Married couples with Singapore citizen children</p>
                      </div>
                      <div className="p-4 bg-purple-50 rounded-lg">
                        <h5 className="font-medium text-purple-900">Proximity Housing Grant</h5>
                        <p className="text-sm text-purple-700 mt-1">S$30,000 for living near parents</p>
                        <p className="text-xs text-purple-600 mt-2">Within 4km or same town</p>
                      </div>
                    </div>
                  </div>

                  <div className="space-y-4">
                    <h4 className="font-medium text-lg">Private Property Grants</h4>
                    <div className="space-y-3">
                      <div className="p-4 bg-orange-50 rounded-lg">
                        <h5 className="font-medium text-orange-900">HDB to Private Scheme</h5>
                        <p className="text-sm text-orange-700 mt-1">Refund of HDB subsidies received</p>
                        <p className="text-xs text-orange-600 mt-2">Required when upgrading to private property</p>
                      </div>
                      <div className="p-4 bg-gray-100 rounded-lg">
                        <h5 className="font-medium text-gray-700">Note</h5>
                        <p className="text-sm text-gray-600 mt-1">
                          Most housing grants are specifically for HDB properties.
                          Private property buyers mainly benefit from CPF usage schemes.
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        )}
      </div>
    </div>
  );
}