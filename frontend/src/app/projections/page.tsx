'use client';

import React, { useState, useEffect } from 'react';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  Area,
  AreaChart
} from 'recharts';

interface ProjectionData {
  year: number;
  age: number;
  oaBalance: number;
  saBalance: number;
  maBalance: number;
  totalBalance: number;
  annualContribution: number;
  cumulativeContributions: number;
  interestEarned: number;
  cumulativeInterest: number;
}

interface ProjectionInput {
  currentAge: number;
  retirementAge: number;
  monthlySalary: number;
  currentOA: number;
  currentSA: number;
  currentMA: number;
  salaryGrowthRate: number;
  oaInterestRate: number;
  saInterestRate: number;
  maInterestRate: number;
}

export default function ProjectionsPage() {
  const [projectionInput, setProjectionInput] = useState<ProjectionInput>({
    currentAge: 30,
    retirementAge: 65,
    monthlySalary: 5000,
    currentOA: 50000,
    currentSA: 20000,
    currentMA: 15000,
    salaryGrowthRate: 3,
    oaInterestRate: 2.5,
    saInterestRate: 4.0,
    maInterestRate: 4.0
  });

  const [projectionData, setProjectionData] = useState<ProjectionData[]>([]);
  const [activeChart, setActiveChart] = useState<'balance' | 'growth' | 'breakdown' | 'contributions'>('balance');
  const [isCalculating, setIsCalculating] = useState(false);

  const calculateProjections = () => {
    setIsCalculating(true);

    const years = projectionInput.retirementAge - projectionInput.currentAge;
    const data: ProjectionData[] = [];

    let currentOA = projectionInput.currentOA;
    let currentSA = projectionInput.currentSA;
    let currentMA = projectionInput.currentMA;
    let currentSalary = projectionInput.monthlySalary;
    let cumulativeContributions = 0;
    let cumulativeInterest = 0;

    // CPF contribution rates (simplified)
    const totalContributionRate = 0.37; // 37% total
    const oaAllocation = 0.64; // 64% to OA
    const saAllocation = 0.17; // 17% to SA
    const maAllocation = 0.19; // 19% to MA

    for (let year = 0; year <= years; year++) {
      const age = projectionInput.currentAge + year;

      // Calculate annual contributions
      const annualContribution = currentSalary * 12 * totalContributionRate;
      const oaContribution = annualContribution * oaAllocation;
      const saContribution = annualContribution * saAllocation;
      const maContribution = annualContribution * maAllocation;

      // Add contributions to balances
      if (year > 0) { // No contribution in year 0
        currentOA += oaContribution;
        currentSA += saContribution;
        currentMA += maContribution;
        cumulativeContributions += annualContribution;
      }

      // Calculate interest
      const oaInterest = currentOA * (projectionInput.oaInterestRate / 100);
      const saInterest = currentSA * (projectionInput.saInterestRate / 100);
      const maInterest = currentMA * (projectionInput.maInterestRate / 100);
      const totalInterest = oaInterest + saInterest + maInterest;

      // Add interest to balances
      currentOA += oaInterest;
      currentSA += saInterest;
      currentMA += maInterest;
      cumulativeInterest += totalInterest;

      data.push({
        year: year,
        age: age,
        oaBalance: Math.round(currentOA),
        saBalance: Math.round(currentSA),
        maBalance: Math.round(currentMA),
        totalBalance: Math.round(currentOA + currentSA + currentMA),
        annualContribution: Math.round(annualContribution),
        cumulativeContributions: Math.round(cumulativeContributions),
        interestEarned: Math.round(totalInterest),
        cumulativeInterest: Math.round(cumulativeInterest)
      });

      // Increase salary for next year
      currentSalary *= (1 + projectionInput.salaryGrowthRate / 100);
    }

    setProjectionData(data);
    setIsCalculating(false);
  };

  useEffect(() => {
    calculateProjections();
  }, []);

  const updateInput = (field: keyof ProjectionInput, value: number) => {
    setProjectionInput(prev => ({ ...prev, [field]: value }));
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('en-SG', {
      style: 'currency',
      currency: 'SGD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0
    }).format(amount);
  };

  const pieChartData = projectionData.length > 0 ? [
    { name: 'Ordinary Account', value: projectionData[projectionData.length - 1].oaBalance, color: '#f97316' },
    { name: 'Special Account', value: projectionData[projectionData.length - 1].saBalance, color: '#a855f7' },
    { name: 'Medisave Account', value: projectionData[projectionData.length - 1].maBalance, color: '#14b8a6' }
  ] : [];

  const growthData = projectionData && projectionData.length > 0 ? projectionData.map(d => ({
    age: d.age,
    contributions: d.cumulativeContributions,
    interest: d.cumulativeInterest,
    total: d.totalBalance
  })) : [];

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">Financial Projections</h1>
          <p className="text-gray-600 mt-2">
            Visualize your CPF growth over time with detailed projections and interactive charts
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-4 gap-8">
          {/* Input Panel */}
          <div className="lg:col-span-1">
            <Card>
              <CardHeader>
                <CardTitle>Projection Parameters</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Current Age
                  </label>
                  <Input
                    type="number"
                    value={projectionInput.currentAge}
                    onChange={(e) => updateInput('currentAge', Number(e.target.value))}
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Retirement Age
                  </label>
                  <Input
                    type="number"
                    value={projectionInput.retirementAge}
                    onChange={(e) => updateInput('retirementAge', Number(e.target.value))}
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Monthly Salary (SGD)
                  </label>
                  <Input
                    type="number"
                    value={projectionInput.monthlySalary}
                    onChange={(e) => updateInput('monthlySalary', Number(e.target.value))}
                  />
                </div>

                <div className="grid grid-cols-3 gap-2">
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Current OA
                    </label>
                    <Input
                      type="number"
                      value={projectionInput.currentOA}
                      onChange={(e) => updateInput('currentOA', Number(e.target.value))}
                      className="text-sm"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Current SA
                    </label>
                    <Input
                      type="number"
                      value={projectionInput.currentSA}
                      onChange={(e) => updateInput('currentSA', Number(e.target.value))}
                      className="text-sm"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Current MA
                    </label>
                    <Input
                      type="number"
                      value={projectionInput.currentMA}
                      onChange={(e) => updateInput('currentMA', Number(e.target.value))}
                      className="text-sm"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Annual Salary Growth (%)
                  </label>
                  <Input
                    type="number"
                    step="0.1"
                    value={projectionInput.salaryGrowthRate}
                    onChange={(e) => updateInput('salaryGrowthRate', Number(e.target.value))}
                  />
                </div>

                <div className="border-t pt-4">
                  <h4 className="text-sm font-medium text-gray-700 mb-2">Interest Rates (%)</h4>
                  <div className="space-y-2">
                    <div>
                      <label className="block text-xs text-gray-600">OA Rate</label>
                      <Input
                        type="number"
                        step="0.1"
                        value={projectionInput.oaInterestRate}
                        onChange={(e) => updateInput('oaInterestRate', Number(e.target.value))}
                        className="text-sm"
                      />
                    </div>
                    <div>
                      <label className="block text-xs text-gray-600">SA Rate</label>
                      <Input
                        type="number"
                        step="0.1"
                        value={projectionInput.saInterestRate}
                        onChange={(e) => updateInput('saInterestRate', Number(e.target.value))}
                        className="text-sm"
                      />
                    </div>
                    <div>
                      <label className="block text-xs text-gray-600">MA Rate</label>
                      <Input
                        type="number"
                        step="0.1"
                        value={projectionInput.maInterestRate}
                        onChange={(e) => updateInput('maInterestRate', Number(e.target.value))}
                        className="text-sm"
                      />
                    </div>
                  </div>
                </div>

                <Button
                  onClick={calculateProjections}
                  disabled={isCalculating}
                  className="w-full"
                >
                  {isCalculating ? 'Calculating...' : 'Recalculate Projections'}
                </Button>
              </CardContent>
            </Card>
          </div>

          {/* Charts Panel */}
          <div className="lg:col-span-3 space-y-6">
            {/* Chart Navigation */}
            <div className="flex flex-wrap gap-2">
              <Button
                onClick={() => setActiveChart('balance')}
                variant={activeChart === 'balance' ? 'default' : 'outline'}
                size="sm"
              >
                Balance Projection
              </Button>
              <Button
                onClick={() => setActiveChart('growth')}
                variant={activeChart === 'growth' ? 'default' : 'outline'}
                size="sm"
              >
                Growth Analysis
              </Button>
              <Button
                onClick={() => setActiveChart('breakdown')}
                variant={activeChart === 'breakdown' ? 'default' : 'outline'}
                size="sm"
              >
                Account Breakdown
              </Button>
              <Button
                onClick={() => setActiveChart('contributions')}
                variant={activeChart === 'contributions' ? 'default' : 'outline'}
                size="sm"
              >
                Contributions
              </Button>
            </div>

            {/* Main Chart */}
            <Card>
              <CardHeader>
                <CardTitle>
                  {activeChart === 'balance' && 'CPF Balance Projection Over Time'}
                  {activeChart === 'growth' && 'Growth Analysis: Contributions vs Interest'}
                  {activeChart === 'breakdown' && 'Account Distribution at Retirement'}
                  {activeChart === 'contributions' && 'Annual Contributions Projection'}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-96">
                  {projectionData.length > 0 ? (
                    <>
                      {activeChart === 'balance' && (
                        <ResponsiveContainer width="100%" height="100%">
                          <LineChart data={projectionData}>
                            <CartesianGrid strokeDasharray="3 3" />
                            <XAxis dataKey="age" />
                            <YAxis tickFormatter={(value) => `$${(value / 1000).toFixed(0)}k`} />
                            <Tooltip formatter={(value: number) => formatCurrency(value)} />
                            <Legend />
                            <Line
                              type="monotone"
                              dataKey="oaBalance"
                              stroke="#f97316"
                              strokeWidth={2}
                              name="OA Balance"
                            />
                            <Line
                              type="monotone"
                              dataKey="saBalance"
                              stroke="#a855f7"
                              strokeWidth={2}
                              name="SA Balance"
                            />
                            <Line
                              type="monotone"
                              dataKey="maBalance"
                              stroke="#14b8a6"
                              strokeWidth={2}
                              name="MA Balance"
                            />
                            <Line
                              type="monotone"
                              dataKey="totalBalance"
                              stroke="#1f2937"
                              strokeWidth={3}
                              name="Total CPF"
                            />
                          </LineChart>
                        </ResponsiveContainer>
                      )}

                      {activeChart === 'growth' && growthData.length > 0 && (
                        <ResponsiveContainer width="100%" height="100%">
                          <AreaChart data={growthData}>
                            <CartesianGrid strokeDasharray="3 3" />
                            <XAxis dataKey="age" />
                            <YAxis tickFormatter={(value) => `$${(value / 1000).toFixed(0)}k`} />
                            <Tooltip formatter={(value: number) => formatCurrency(value)} />
                            <Legend />
                            <Area
                              type="monotone"
                              dataKey="contributions"
                              stackId="1"
                              stroke="#3b82f6"
                              fill="#3b82f6"
                              name="Cumulative Contributions"
                            />
                            <Area
                              type="monotone"
                              dataKey="interest"
                              stackId="1"
                              stroke="#10b981"
                              fill="#10b981"
                              name="Cumulative Interest"
                            />
                          </AreaChart>
                        </ResponsiveContainer>
                      )}

                      {activeChart === 'breakdown' && pieChartData.length > 0 && (
                        <ResponsiveContainer width="100%" height="100%">
                          <PieChart>
                            <Pie
                              data={pieChartData}
                              cx="50%"
                              cy="50%"
                              labelLine={false}
                              label={({ name, value, percent }) =>
                                `${name}: ${formatCurrency(value)} (${(percent * 100).toFixed(1)}%)`
                              }
                              outerRadius={120}
                              fill="#8884d8"
                              dataKey="value"
                            >
                              {pieChartData.map((entry, index) => (
                                <Cell key={`cell-${index}`} fill={entry.color} />
                              ))}
                            </Pie>
                            <Tooltip formatter={(value: number) => formatCurrency(value)} />
                          </PieChart>
                        </ResponsiveContainer>
                      )}

                      {activeChart === 'contributions' && projectionData.length > 1 && (
                        <ResponsiveContainer width="100%" height="100%">
                          <BarChart data={projectionData.slice(1)}>
                            <CartesianGrid strokeDasharray="3 3" />
                            <XAxis dataKey="age" />
                            <YAxis tickFormatter={(value) => `$${(value / 1000).toFixed(0)}k`} />
                            <Tooltip formatter={(value: number) => formatCurrency(value)} />
                            <Legend />
                            <Bar
                              dataKey="annualContribution"
                              fill="#6366f1"
                              name="Annual Contribution"
                            />
                            <Bar
                              dataKey="interestEarned"
                              fill="#10b981"
                              name="Annual Interest"
                            />
                          </BarChart>
                        </ResponsiveContainer>
                      )}
                    </>
                  ) : (
                    <div className="flex items-center justify-center h-full">
                      <div className="text-center">
                        <div className="text-gray-500 mb-2">No projection data available</div>
                        <div className="text-sm text-gray-400">
                          Please recalculate projections to view charts
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>

            {/* Summary Statistics */}
            {projectionData.length > 0 && (
              <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                <Card>
                  <CardContent className="p-4">
                    <div className="text-center">
                      <div className="text-2xl font-bold text-blue-900">
                        {formatCurrency(projectionData[projectionData.length - 1].totalBalance)}
                      </div>
                      <div className="text-sm text-gray-600">Total CPF at {projectionInput.retirementAge}</div>
                    </div>
                  </CardContent>
                </Card>

                <Card>
                  <CardContent className="p-4">
                    <div className="text-center">
                      <div className="text-2xl font-bold text-green-700">
                        {formatCurrency(projectionData[projectionData.length - 1].cumulativeInterest)}
                      </div>
                      <div className="text-sm text-gray-600">Total Interest Earned</div>
                    </div>
                  </CardContent>
                </Card>

                <Card>
                  <CardContent className="p-4">
                    <div className="text-center">
                      <div className="text-2xl font-bold text-purple-700">
                        {formatCurrency(projectionData[projectionData.length - 1].cumulativeContributions)}
                      </div>
                      <div className="text-sm text-gray-600">Total Contributions</div>
                    </div>
                  </CardContent>
                </Card>

                <Card>
                  <CardContent className="p-4">
                    <div className="text-center">
                      <div className="text-2xl font-bold text-orange-700">
                        {((projectionData[projectionData.length - 1].cumulativeInterest /
                           projectionData[projectionData.length - 1].cumulativeContributions) * 100).toFixed(1)}%
                      </div>
                      <div className="text-sm text-gray-600">Interest Return Ratio</div>
                    </div>
                  </CardContent>
                </Card>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}