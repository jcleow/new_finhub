'use client';

import React, { useState, useEffect } from 'react';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell
} from 'recharts';
import { Heart, DollarSign, TrendingUp, Calculator, Info } from 'lucide-react';

interface CPFLifeInput {
  currentAge: number;
  gender: 'male' | 'female';
  currentRA: number;
  projectedRA: number;
  retirementAge: number;
  lifeExpectancy: number;
  planType: 'Standard' | 'Basic' | 'Escalating';
  topUpAmount: number;
  monthlyTopUp: number;
}

interface CPFLifeResult {
  monthlyPayout: number;
  totalPayout: number;
  bequest: number;
  breakEvenAge: number;
  planComparison: {
    standard: { monthlyPayout: number; totalPayout: number; bequest: number };
    basic: { monthlyPayout: number; totalPayout: number; bequest: number };
    escalating: { monthlyPayout: number; totalPayout: number; bequest: number };
  };
  payoutProjection: Array<{
    age: number;
    standardPayout: number;
    basicPayout: number;
    escalatingPayout: number;
    cumulativeStandard: number;
    cumulativeBasic: number;
    cumulativeEscalating: number;
  }>;
  optimizationSuggestions: string[];
}

export default function CPFLifePage() {
  const [activeTab, setActiveTab] = useState<'calculator' | 'comparison' | 'optimization' | 'guide'>('calculator');
  const [cpfLifeInput, setCpfLifeInput] = useState<CPFLifeInput>({
    currentAge: 55,
    gender: 'male',
    currentRA: 198800, // 2024 Basic Retirement Sum
    projectedRA: 198800,
    retirementAge: 65,
    lifeExpectancy: 85,
    planType: 'Standard',
    topUpAmount: 0,
    monthlyTopUp: 0
  });

  const [result, setResult] = useState<CPFLifeResult | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);

  const calculateCPFLife = () => {
    setIsCalculating(true);

    const finalRA = cpfLifeInput.projectedRA + cpfLifeInput.topUpAmount +
                    (cpfLifeInput.monthlyTopUp * 12 * (cpfLifeInput.retirementAge - cpfLifeInput.currentAge));

    // CPF LIFE payout rates (simplified - actual rates are more complex)
    const payoutRates = {
      Standard: { rate: 0.062, escalationRate: 0 }, // ~6.2% annually
      Basic: { rate: 0.068, escalationRate: 0 }, // ~6.8% annually
      Escalating: { rate: 0.055, escalationRate: 0.02 } // ~5.5% starting, 2% annual increase
    };

    const calculatePlan = (planType: keyof typeof payoutRates) => {
      const { rate, escalationRate } = payoutRates[planType];
      let monthlyPayout = (finalRA * rate) / 12;
      let totalPayout = 0;
      const payoutYears = cpfLifeInput.lifeExpectancy - cpfLifeInput.retirementAge;

      for (let year = 0; year < payoutYears; year++) {
        const yearlyPayout = monthlyPayout * 12;
        totalPayout += yearlyPayout;

        if (escalationRate > 0) {
          monthlyPayout *= (1 + escalationRate);
        }
      }

      // Bequest calculation (simplified)
      const totalPayouts = totalPayout;
      const bequest = Math.max(0, finalRA * 0.5 - (totalPayouts * 0.3)); // Simplified bequest formula

      return {
        monthlyPayout: Math.round(monthlyPayout / (escalationRate > 0 ? Math.pow(1 + escalationRate, payoutYears - 1) : 1)),
        totalPayout: Math.round(totalPayout),
        bequest: Math.round(bequest)
      };
    };

    const standardResult = calculatePlan('Standard');
    const basicResult = calculatePlan('Basic');
    const escalatingResult = calculatePlan('Escalating');

    // Calculate break-even age
    const selectedResult = cpfLifeInput.planType === 'Standard' ? standardResult :
                          cpfLifeInput.planType === 'Basic' ? basicResult : escalatingResult;

    const breakEvenAge = cpfLifeInput.retirementAge + (finalRA / (selectedResult.monthlyPayout * 12));

    // Generate payout projection
    const payoutProjection = [];
    let cumulativeStandard = 0;
    let cumulativeBasic = 0;
    let cumulativeEscalating = 0;
    let escalatingMonthly = escalatingResult.monthlyPayout;

    for (let age = cpfLifeInput.retirementAge; age <= cpfLifeInput.lifeExpectancy; age++) {
      const yearlyStandard = standardResult.monthlyPayout * 12;
      const yearlyBasic = basicResult.monthlyPayout * 12;
      const yearlyEscalating = escalatingMonthly * 12;

      cumulativeStandard += yearlyStandard;
      cumulativeBasic += yearlyBasic;
      cumulativeEscalating += yearlyEscalating;

      payoutProjection.push({
        age,
        standardPayout: standardResult.monthlyPayout,
        basicPayout: basicResult.monthlyPayout,
        escalatingPayout: Math.round(escalatingMonthly),
        cumulativeStandard: Math.round(cumulativeStandard),
        cumulativeBasic: Math.round(cumulativeBasic),
        cumulativeEscalating: Math.round(cumulativeEscalating)
      });

      escalatingMonthly *= 1.02; // 2% annual increase
    }

    // Optimization suggestions
    const optimizationSuggestions = [];
    if (finalRA < 396600) { // 2024 Enhanced Retirement Sum
      optimizationSuggestions.push('Consider topping up to Enhanced Retirement Sum for higher payouts');
    }
    if (cpfLifeInput.topUpAmount === 0 && cpfLifeInput.currentAge < 55) {
      optimizationSuggestions.push('Regular top-ups before age 55 can significantly increase your retirement sum');
    }
    if (cpfLifeInput.planType === 'Basic' && cpfLifeInput.lifeExpectancy > 85) {
      optimizationSuggestions.push('Consider Standard or Escalating plan for longer life expectancy');
    }
    if (cpfLifeInput.planType === 'Escalating' && cpfLifeInput.lifeExpectancy < 80) {
      optimizationSuggestions.push('Basic plan might be more suitable for shorter life expectancy');
    }

    const cpfLifeResult: CPFLifeResult = {
      monthlyPayout: selectedResult.monthlyPayout,
      totalPayout: selectedResult.totalPayout,
      bequest: selectedResult.bequest,
      breakEvenAge: Math.round(breakEvenAge * 10) / 10,
      planComparison: {
        standard: standardResult,
        basic: basicResult,
        escalating: escalatingResult
      },
      payoutProjection,
      optimizationSuggestions
    };

    setResult(cpfLifeResult);
    setIsCalculating(false);
  };

  useEffect(() => {
    calculateCPFLife();
  }, []);

  const updateInput = (field: keyof CPFLifeInput, value: any) => {
    setCpfLifeInput(prev => ({ ...prev, [field]: value }));
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('en-SG', {
      style: 'currency',
      currency: 'SGD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0
    }).format(amount);
  };

  const planColors = {
    standard: '#3b82f6',
    basic: '#10b981',
    escalating: '#f59e0b'
  };

  const pieData = result ? [
    { name: 'Monthly Payout Value', value: result.totalPayout, color: '#3b82f6' },
    { name: 'Bequest', value: result.bequest, color: '#10b981' }
  ] : [];

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">CPF LIFE Projections & Optimization</h1>
          <p className="text-gray-600 mt-2">
            Calculate your CPF LIFE payouts, compare plans, and optimize your retirement income
          </p>
        </div>

        {/* Tab Navigation */}
        <div className="flex flex-wrap gap-1 bg-blue-900/20 p-1 rounded-lg mb-6">
          <button
            onClick={() => setActiveTab('calculator')}
            className={`flex-1 min-w-0 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'calculator'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Calculator
          </button>
          <button
            onClick={() => setActiveTab('comparison')}
            className={`flex-1 min-w-0 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'comparison'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Plan Comparison
          </button>
          <button
            onClick={() => setActiveTab('optimization')}
            className={`flex-1 min-w-0 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'optimization'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Optimization
          </button>
          <button
            onClick={() => setActiveTab('guide')}
            className={`flex-1 min-w-0 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'guide'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Guide
          </button>
        </div>

        {activeTab === 'calculator' && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
            {/* Input Panel */}
            <div className="lg:col-span-1">
              <Card>
                <CardHeader>
                  <CardTitle>CPF LIFE Parameters</CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        Current Age
                      </label>
                      <Input
                        type="number"
                        value={cpfLifeInput.currentAge}
                        onChange={(e) => updateInput('currentAge', Number(e.target.value))}
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        Gender
                      </label>
                      <select
                        value={cpfLifeInput.gender}
                        onChange={(e) => updateInput('gender', e.target.value)}
                        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                      >
                        <option value="male">Male</option>
                        <option value="female">Female</option>
                      </select>
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">
                      Current RA Balance (SGD)
                    </label>
                    <Input
                      type="number"
                      value={cpfLifeInput.currentRA}
                      onChange={(e) => updateInput('currentRA', Number(e.target.value))}
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">
                      Projected RA at 65 (SGD)
                    </label>
                    <Input
                      type="number"
                      value={cpfLifeInput.projectedRA}
                      onChange={(e) => updateInput('projectedRA', Number(e.target.value))}
                    />
                  </div>

                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        Retirement Age
                      </label>
                      <Input
                        type="number"
                        value={cpfLifeInput.retirementAge}
                        onChange={(e) => updateInput('retirementAge', Number(e.target.value))}
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        Life Expectancy
                      </label>
                      <Input
                        type="number"
                        value={cpfLifeInput.lifeExpectancy}
                        onChange={(e) => updateInput('lifeExpectancy', Number(e.target.value))}
                      />
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">
                      CPF LIFE Plan
                    </label>
                    <select
                      value={cpfLifeInput.planType}
                      onChange={(e) => updateInput('planType', e.target.value)}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    >
                      <option value="Standard">Standard Plan</option>
                      <option value="Basic">Basic Plan</option>
                      <option value="Escalating">Escalating Plan</option>
                    </select>
                  </div>

                  <div className="border-t pt-4">
                    <h4 className="text-sm font-medium text-gray-700 mb-2">Optional Top-ups</h4>
                    <div className="space-y-3">
                      <div>
                        <label className="block text-xs text-gray-600">One-time Top-up (SGD)</label>
                        <Input
                          type="number"
                          value={cpfLifeInput.topUpAmount}
                          onChange={(e) => updateInput('topUpAmount', Number(e.target.value))}
                          className="text-sm"
                        />
                      </div>
                      <div>
                        <label className="block text-xs text-gray-600">Monthly Top-up (SGD)</label>
                        <Input
                          type="number"
                          value={cpfLifeInput.monthlyTopUp}
                          onChange={(e) => updateInput('monthlyTopUp', Number(e.target.value))}
                          className="text-sm"
                        />
                      </div>
                    </div>
                  </div>

                  <Button
                    onClick={calculateCPFLife}
                    disabled={isCalculating}
                    className="w-full"
                  >
                    {isCalculating ? 'Calculating...' : 'Calculate CPF LIFE'}
                  </Button>
                </CardContent>
              </Card>
            </div>

            {/* Results Panel */}
            <div className="lg:col-span-2 space-y-6">
              {result && (
                <>
                  {/* Key Results */}
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <Card>
                      <CardContent className="p-4 text-center">
                        <div className="flex items-center justify-center mb-2">
                          <DollarSign className="h-5 w-5 text-blue-600" />
                        </div>
                        <div className="text-2xl font-bold text-blue-900">
                          {formatCurrency(result.monthlyPayout)}
                        </div>
                        <div className="text-sm text-gray-600">Monthly Payout</div>
                      </CardContent>
                    </Card>

                    <Card>
                      <CardContent className="p-4 text-center">
                        <div className="flex items-center justify-center mb-2">
                          <TrendingUp className="h-5 w-5 text-green-600" />
                        </div>
                        <div className="text-2xl font-bold text-green-900">
                          {formatCurrency(result.totalPayout)}
                        </div>
                        <div className="text-sm text-gray-600">Total Lifetime Payout</div>
                      </CardContent>
                    </Card>

                    <Card>
                      <CardContent className="p-4 text-center">
                        <div className="flex items-center justify-center mb-2">
                          <Heart className="h-5 w-5 text-purple-600" />
                        </div>
                        <div className="text-2xl font-bold text-purple-900">
                          {result.breakEvenAge}
                        </div>
                        <div className="text-sm text-gray-600">Break-even Age</div>
                      </CardContent>
                    </Card>
                  </div>

                  {/* Payout Projection Chart */}
                  <Card>
                    <CardHeader>
                      <CardTitle>Monthly Payout Projection</CardTitle>
                    </CardHeader>
                    <CardContent>
                      <div className="h-80">
                        {result.payoutProjection && result.payoutProjection.length > 0 ? (
                          <ResponsiveContainer width="100%" height="100%">
                            <LineChart data={result.payoutProjection}>
                            <CartesianGrid strokeDasharray="3 3" />
                            <XAxis dataKey="age" />
                            <YAxis tickFormatter={(value) => `$${(value / 1000).toFixed(0)}k`} />
                            <Tooltip formatter={(value: number) => formatCurrency(value)} />
                            <Legend />
                            <Line
                              type="monotone"
                              dataKey="standardPayout"
                              stroke={planColors.standard}
                              strokeWidth={2}
                              name="Standard Plan"
                            />
                            <Line
                              type="monotone"
                              dataKey="basicPayout"
                              stroke={planColors.basic}
                              strokeWidth={2}
                              name="Basic Plan"
                            />
                            <Line
                              type="monotone"
                              dataKey="escalatingPayout"
                              stroke={planColors.escalating}
                              strokeWidth={2}
                              name="Escalating Plan"
                            />
                          </LineChart>
                          </ResponsiveContainer>
                        ) : (
                          <div className="flex items-center justify-center h-full">
                            <div className="text-center">
                              <div className="text-gray-500 mb-2">No projection data available</div>
                              <div className="text-sm text-gray-400">
                                Please calculate CPF LIFE projections to view charts
                              </div>
                            </div>
                          </div>
                        )}
                      </div>
                    </CardContent>
                  </Card>

                  {/* Bequest Analysis */}
                  <Card>
                    <CardHeader>
                      <CardTitle>Payout vs Bequest Analysis</CardTitle>
                    </CardHeader>
                    <CardContent>
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                        <div className="h-64">
                          {pieData && pieData.length > 0 ? (
                            <ResponsiveContainer width="100%" height="100%">
                              <PieChart>
                              <Pie
                                data={pieData}
                                cx="50%"
                                cy="50%"
                                labelLine={false}
                                label={({ name, value, percent }) =>
                                  `${name}: ${formatCurrency(value)} (${(percent * 100).toFixed(1)}%)`
                                }
                                outerRadius={80}
                                fill="#8884d8"
                                dataKey="value"
                              >
                                {pieData.map((entry, index) => (
                                  <Cell key={`cell-${index}`} fill={entry.color} />
                                ))}
                              </Pie>
                              <Tooltip formatter={(value: number) => formatCurrency(value)} />
                            </PieChart>
                            </ResponsiveContainer>
                          ) : (
                            <div className="flex items-center justify-center h-full">
                              <div className="text-center">
                                <div className="text-gray-500 mb-2">No data available</div>
                                <div className="text-sm text-gray-400">
                                  Calculate projections to view analysis
                                </div>
                              </div>
                            </div>
                          )}
                        </div>
                        <div className="space-y-4">
                          <div className="bg-blue-50 p-4 rounded-lg">
                            <div className="text-sm text-blue-600 font-medium">Lifetime Payouts</div>
                            <div className="text-xl font-bold text-blue-900">
                              {formatCurrency(result.totalPayout)}
                            </div>
                            <div className="text-xs text-blue-600 mt-1">
                              Total amount you'll receive over {cpfLifeInput.lifeExpectancy - cpfLifeInput.retirementAge} years
                            </div>
                          </div>
                          <div className="bg-green-50 p-4 rounded-lg">
                            <div className="text-sm text-green-600 font-medium">Bequest</div>
                            <div className="text-xl font-bold text-green-900">
                              {formatCurrency(result.bequest)}
                            </div>
                            <div className="text-xs text-green-600 mt-1">
                              Estimated amount for beneficiaries
                            </div>
                          </div>
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                </>
              )}
            </div>
          </div>
        )}

        {activeTab === 'comparison' && result && (
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle>CPF LIFE Plan Comparison</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b">
                        <th className="text-left py-3 pr-4">Feature</th>
                        <th className="text-center py-3 px-4">Standard Plan</th>
                        <th className="text-center py-3 px-4">Basic Plan</th>
                        <th className="text-center py-3 px-4">Escalating Plan</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y">
                      <tr>
                        <td className="py-3 pr-4 font-medium">Monthly Payout (Initial)</td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.standard.monthlyPayout)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.basic.monthlyPayout)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.escalating.monthlyPayout)}
                        </td>
                      </tr>
                      <tr>
                        <td className="py-3 pr-4 font-medium">Total Lifetime Payout</td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.standard.totalPayout)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.basic.totalPayout)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.escalating.totalPayout)}
                        </td>
                      </tr>
                      <tr>
                        <td className="py-3 pr-4 font-medium">Bequest</td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.standard.bequest)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.basic.bequest)}
                        </td>
                        <td className="text-center py-3 px-4">
                          {formatCurrency(result.planComparison.escalating.bequest)}
                        </td>
                      </tr>
                      <tr>
                        <td className="py-3 pr-4 font-medium">Payout Increase</td>
                        <td className="text-center py-3 px-4">None</td>
                        <td className="text-center py-3 px-4">None</td>
                        <td className="text-center py-3 px-4">2% annually</td>
                      </tr>
                      <tr>
                        <td className="py-3 pr-4 font-medium">Best For</td>
                        <td className="text-center py-3 px-4 text-xs">Balanced approach</td>
                        <td className="text-center py-3 px-4 text-xs">Higher immediate income</td>
                        <td className="text-center py-3 px-4 text-xs">Inflation protection</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Cumulative Payout Comparison</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-80">
                  <ResponsiveContainer width="100%" height="100%">
                    <LineChart data={result.payoutProjection}>
                      <CartesianGrid strokeDasharray="3 3" />
                      <XAxis dataKey="age" />
                      <YAxis tickFormatter={(value) => `$${(value / 1000).toFixed(0)}k`} />
                      <Tooltip formatter={(value: number) => formatCurrency(value)} />
                      <Legend />
                      <Line
                        type="monotone"
                        dataKey="cumulativeStandard"
                        stroke={planColors.standard}
                        strokeWidth={2}
                        name="Standard Plan (Cumulative)"
                      />
                      <Line
                        type="monotone"
                        dataKey="cumulativeBasic"
                        stroke={planColors.basic}
                        strokeWidth={2}
                        name="Basic Plan (Cumulative)"
                      />
                      <Line
                        type="monotone"
                        dataKey="cumulativeEscalating"
                        stroke={planColors.escalating}
                        strokeWidth={2}
                        name="Escalating Plan (Cumulative)"
                      />
                    </LineChart>
                  </ResponsiveContainer>
                </div>
              </CardContent>
            </Card>
          </div>
        )}

        {activeTab === 'optimization' && result && (
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <Calculator className="h-5 w-5" />
                  <span>Optimization Recommendations</span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {result.optimizationSuggestions.map((suggestion, index) => (
                    <div key={index} className="p-4 bg-blue-50 rounded-lg border-l-4 border-blue-400">
                      <div className="flex items-start space-x-3">
                        <Info className="h-5 w-5 text-blue-600 mt-0.5 flex-shrink-0" />
                        <p className="text-blue-800">{suggestion}</p>
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <Card>
                <CardHeader>
                  <CardTitle>Top-up Impact Analysis</CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="space-y-4">
                    <div className="bg-green-50 p-4 rounded-lg">
                      <h4 className="font-medium text-green-900">Current Scenario</h4>
                      <div className="mt-2 space-y-1">
                        <div className="flex justify-between text-sm">
                          <span>RA Amount:</span>
                          <span className="font-medium">{formatCurrency(cpfLifeInput.projectedRA)}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span>Monthly Payout:</span>
                          <span className="font-medium">{formatCurrency(result.monthlyPayout)}</span>
                        </div>
                      </div>
                    </div>

                    <div className="bg-blue-50 p-4 rounded-lg">
                      <h4 className="font-medium text-blue-900">With Enhanced RS (S$396,600)</h4>
                      <div className="mt-2 space-y-1">
                        <div className="flex justify-between text-sm">
                          <span>Additional Top-up Needed:</span>
                          <span className="font-medium">{formatCurrency(Math.max(0, 396600 - cpfLifeInput.projectedRA))}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span>Enhanced Monthly Payout:</span>
                          <span className="font-medium">{formatCurrency(Math.round((396600 * 0.062) / 12))}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span>Additional Monthly Income:</span>
                          <span className="font-medium text-green-600">
                            +{formatCurrency(Math.round((396600 * 0.062) / 12) - result.monthlyPayout)}
                          </span>
                        </div>
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Life Expectancy Impact</CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="space-y-4">
                    <div className="text-sm text-gray-600 mb-3">
                      How different life expectancies affect your total CPF LIFE benefits:
                    </div>
                    {[80, 85, 90, 95].map(age => {
                      const years = age - cpfLifeInput.retirementAge;
                      const totalPayout = result.monthlyPayout * 12 * years;
                      const roi = ((totalPayout / cpfLifeInput.projectedRA) - 1) * 100;

                      return (
                        <div key={age} className="flex justify-between items-center p-3 bg-gray-50 rounded">
                          <div>
                            <div className="font-medium">Age {age}</div>
                            <div className="text-xs text-gray-600">{years} years of payouts</div>
                          </div>
                          <div className="text-right">
                            <div className="font-medium">{formatCurrency(totalPayout)}</div>
                            <div className={`text-xs ${roi > 0 ? 'text-green-600' : 'text-red-600'}`}>
                              {roi > 0 ? '+' : ''}{roi.toFixed(1)}% ROI
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>
        )}

        {activeTab === 'guide' && (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle>CPF LIFE Basics</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <h4 className="font-medium mb-2">What is CPF LIFE?</h4>
                  <p className="text-sm text-gray-600">
                    CPF LIFE (Lifelong Income For the Elderly) is a national longevity insurance scheme
                    that provides you with monthly payouts for as long as you live.
                  </p>
                </div>
                <div>
                  <h4 className="font-medium mb-2">Eligibility</h4>
                  <ul className="text-sm text-gray-600 space-y-1">
                    <li>• Singapore Citizens and PRs born in 1958 or later</li>
                    <li>• Automatic enrollment when you turn 65</li>
                    <li>• Must have at least S$60,000 in RA at age 65</li>
                  </ul>
                </div>
                <div>
                  <h4 className="font-medium mb-2">Key Benefits</h4>
                  <ul className="text-sm text-gray-600 space-y-1">
                    <li>• Guaranteed monthly payouts for life</li>
                    <li>• Protection against longevity risk</li>
                    <li>• Potential for higher returns vs. traditional savings</li>
                    <li>• Bequest for beneficiaries</li>
                  </ul>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Plan Selection Guide</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="p-4 bg-blue-50 rounded-lg">
                  <h4 className="font-medium text-blue-900">Standard Plan</h4>
                  <p className="text-sm text-blue-700 mt-1">
                    Balanced approach with moderate payouts and bequest. Good for most people.
                  </p>
                  <div className="text-xs text-blue-600 mt-2">
                    ✓ Moderate monthly payouts<br/>
                    ✓ Reasonable bequest amount<br/>
                    ✓ Suitable for average life expectancy
                  </div>
                </div>

                <div className="p-4 bg-green-50 rounded-lg">
                  <h4 className="font-medium text-green-900">Basic Plan</h4>
                  <p className="text-sm text-green-700 mt-1">
                    Higher immediate payouts with lower bequest. Best for maximizing income.
                  </p>
                  <div className="text-xs text-green-600 mt-2">
                    ✓ Highest monthly payouts<br/>
                    ✓ Lower bequest amount<br/>
                    ✓ Good for shorter life expectancy
                  </div>
                </div>

                <div className="p-4 bg-orange-50 rounded-lg">
                  <h4 className="font-medium text-orange-900">Escalating Plan</h4>
                  <p className="text-sm text-orange-700 mt-1">
                    Lower initial payouts that increase annually. Best for inflation protection.
                  </p>
                  <div className="text-xs text-orange-600 mt-2">
                    ✓ Annual 2% payout increases<br/>
                    ✓ Inflation protection<br/>
                    ✓ Good for longer life expectancy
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