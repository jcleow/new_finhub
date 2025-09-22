'use client';

import React, { useState } from 'react';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { apiClient } from '@/services/api';

interface CPFCalculationInput {
  monthlySalary: number;
  age: number;
  currentOA: number;
  currentSA: number;
  currentMA: number;
  contributionYears: number;
  retirementAge: number;
  annualSalaryIncrement: number;
}

interface CPFProjectionResult {
  projectedOA: number;
  projectedSA: number;
  projectedMA: number;
  totalCPF: number;
  monthlyContribution: number;
  totalContributions: number;
  totalInterest: number;
  retirementSum: number;
}

interface Scenario {
  id: string;
  name: string;
  input: CPFCalculationInput;
  result?: CPFProjectionResult;
}

export default function CPFCalculatorPage() {
  const [activeTab, setActiveTab] = useState<'calculator' | 'scenarios' | 'compare'>('calculator');
  const [scenarios, setScenarios] = useState<Scenario[]>([]);
  const [selectedScenarios, setSelectedScenarios] = useState<string[]>([]);
  const [currentScenario, setCurrentScenario] = useState<Scenario>({
    id: 'current',
    name: 'Current Scenario',
    input: {
      monthlySalary: 5000,
      age: 30,
      currentOA: 50000,
      currentSA: 20000,
      currentMA: 15000,
      contributionYears: 25,
      retirementAge: 55,
      annualSalaryIncrement: 3
    }
  });

  const [isCalculating, setIsCalculating] = useState(false);

  const calculateCPFProjection = async (input: CPFCalculationInput): Promise<CPFProjectionResult> => {
    try {
      // Try to use backend API first
      const response = await apiClient.calculateCPFProjection({
        monthly_salary: input.monthlySalary,
        age: input.age,
        current_oa: input.currentOA,
        current_sa: input.currentSA,
        current_ma: input.currentMA,
        contribution_years: input.contributionYears,
        retirement_age: input.retirementAge,
        annual_salary_increment: input.annualSalaryIncrement
      });

      return {
        projectedOA: response.projected_oa,
        projectedSA: response.projected_sa,
        projectedMA: response.projected_ma,
        totalCPF: response.total_cpf,
        monthlyContribution: response.monthly_contribution,
        totalContributions: response.total_contributions,
        totalInterest: response.total_interest,
        retirementSum: response.retirement_sum
      };
    } catch (error) {
      console.warn('Backend calculation failed, using frontend fallback:', error);

      // Fallback to frontend calculation
      const totalContributionRate = input.age <= 50 ? 0.37 : 0.345;
      const monthlyContribution = input.monthlySalary * totalContributionRate;

      // Calculate projections with compound interest
      const oaRate = 0.025; // 2.5% for OA
      const saRate = 0.04; // 4% for SA
      const maRate = 0.04; // 4% for MA

      let projectedOA = input.currentOA;
      let projectedSA = input.currentSA;
      let projectedMA = input.currentMA;
      let totalContributions = 0;
      let currentSalary = input.monthlySalary;

      for (let year = 0; year < input.contributionYears; year++) {
        const yearlyOAContribution = currentSalary * 12 * 0.64 * totalContributionRate;
        const yearlySAContribution = currentSalary * 12 * 0.17 * totalContributionRate;
        const yearlyMAContribution = currentSalary * 12 * 0.19 * totalContributionRate;

        projectedOA = (projectedOA + yearlyOAContribution) * (1 + oaRate);
        projectedSA = (projectedSA + yearlySAContribution) * (1 + saRate);
        projectedMA = (projectedMA + yearlyMAContribution) * (1 + maRate);

        totalContributions += yearlyOAContribution + yearlySAContribution + yearlyMAContribution;
        currentSalary *= (1 + input.annualSalaryIncrement / 100);
      }

      const totalCPF = projectedOA + projectedSA + projectedMA;
      const totalInterest = totalCPF - (input.currentOA + input.currentSA + input.currentMA) - totalContributions;
      const retirementSum = Math.min(projectedSA + projectedOA * 0.5, 198800); // Basic Retirement Sum 2024

      return {
        projectedOA: Math.round(projectedOA),
        projectedSA: Math.round(projectedSA),
        projectedMA: Math.round(projectedMA),
        totalCPF: Math.round(totalCPF),
        monthlyContribution: Math.round(monthlyContribution),
        totalContributions: Math.round(totalContributions),
        totalInterest: Math.round(totalInterest),
        retirementSum: Math.round(retirementSum)
      };
    }
  };

  const handleCalculate = async () => {
    setIsCalculating(true);
    try {
      const result = await calculateCPFProjection(currentScenario.input);
      setCurrentScenario(prev => ({ ...prev, result }));
    } catch (error) {
      console.error('Calculation error:', error);
    } finally {
      setIsCalculating(false);
    }
  };

  const saveAsScenario = () => {
    const scenarioName = prompt('Enter scenario name:');
    if (scenarioName && currentScenario.result) {
      const newScenario: Scenario = {
        id: Date.now().toString(),
        name: scenarioName,
        input: { ...currentScenario.input },
        result: { ...currentScenario.result }
      };
      setScenarios(prev => [...prev, newScenario]);
    }
  };

  const loadScenario = (scenario: Scenario) => {
    setCurrentScenario(scenario);
    setActiveTab('calculator');
  };

  const toggleScenarioSelection = (scenarioId: string) => {
    setSelectedScenarios(prev => {
      if (prev.includes(scenarioId)) {
        return prev.filter(id => id !== scenarioId);
      } else if (prev.length < 3) { // Limit to 3 scenarios for comparison
        return [...prev, scenarioId];
      }
      return prev;
    });
  };

  const getSelectedScenariosData = () => {
    return scenarios.filter(s => selectedScenarios.includes(s.id));
  };

  const createQuickScenarios = () => {
    if (!currentScenario.result) return;

    const baseInput = currentScenario.input;
    const quickScenarios = [
      {
        name: 'Conservative (+2% salary growth)',
        input: { ...baseInput, annualSalaryIncrement: 2 }
      },
      {
        name: 'Aggressive (+5% salary growth)',
        input: { ...baseInput, annualSalaryIncrement: 5 }
      },
      {
        name: 'Early Retirement (Age 60)',
        input: { ...baseInput, retirementAge: 60 }
      },
      {
        name: 'Late Retirement (Age 67)',
        input: { ...baseInput, retirementAge: 67 }
      }
    ];

    quickScenarios.forEach(async (scenario) => {
      const result = await calculateCPFProjection(scenario.input);
      const newScenario: Scenario = {
        id: Date.now().toString() + Math.random(),
        name: scenario.name,
        input: scenario.input,
        result
      };
      setScenarios(prev => [...prev, newScenario]);
    });
  };

  const updateInput = (field: keyof CPFCalculationInput, value: number) => {
    setCurrentScenario(prev => ({
      ...prev,
      input: { ...prev.input, [field]: value },
      result: undefined // Clear result when input changes
    }));
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('en-SG', {
      style: 'currency',
      currency: 'SGD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0
    }).format(amount);
  };

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">CPF Calculator & Projections</h1>
          <p className="text-gray-600 mt-2">
            Calculate your CPF contributions and project your retirement savings with scenario analysis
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
            Calculator
          </button>
          <button
            onClick={() => setActiveTab('scenarios')}
            className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'scenarios'
                ? 'bg-white text-blue-900 shadow-sm'
                : 'text-blue-700 hover:text-blue-900'
            }`}
          >
            Scenarios ({scenarios.length})
          </button>
          <button
            onClick={() => setActiveTab('compare')}
            disabled={selectedScenarios.length < 2}
            className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
              activeTab === 'compare'
                ? 'bg-white text-blue-900 shadow-sm'
                : selectedScenarios.length >= 2
                  ? 'text-blue-700 hover:text-blue-900'
                  : 'text-blue-400 cursor-not-allowed'
            }`}
          >
            Compare ({selectedScenarios.length})
          </button>
        </div>

        {activeTab === 'calculator' && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
            {/* Input Form */}
            <Card>
              <CardHeader>
                <CardTitle>CPF Projection Inputs</CardTitle>
                <CardDescription>
                  Enter your current financial details to calculate CPF projections
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-6">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Monthly Salary (SGD)
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.monthlySalary}
                      onChange={(e) => updateInput('monthlySalary', Number(e.target.value))}
                      placeholder="5000"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Current Age
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.age}
                      onChange={(e) => updateInput('age', Number(e.target.value))}
                      placeholder="30"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Current OA Balance
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.currentOA}
                      onChange={(e) => updateInput('currentOA', Number(e.target.value))}
                      placeholder="50000"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Current SA Balance
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.currentSA}
                      onChange={(e) => updateInput('currentSA', Number(e.target.value))}
                      placeholder="20000"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Current MA Balance
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.currentMA}
                      onChange={(e) => updateInput('currentMA', Number(e.target.value))}
                      placeholder="15000"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Retirement Age
                    </label>
                    <Input
                      type="number"
                      value={currentScenario.input.retirementAge}
                      onChange={(e) => updateInput('retirementAge', Number(e.target.value))}
                      placeholder="65"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Annual Salary Increment (%)
                    </label>
                    <Input
                      type="number"
                      step="0.1"
                      value={currentScenario.input.annualSalaryIncrement}
                      onChange={(e) => updateInput('annualSalaryIncrement', Number(e.target.value))}
                      placeholder="3"
                    />
                  </div>
                </div>

                <div className="flex space-x-4">
                  <Button
                    onClick={handleCalculate}
                    disabled={isCalculating}
                    className="flex-1"
                  >
                    {isCalculating ? 'Calculating...' : 'Calculate Projections'}
                  </Button>
                  {currentScenario.result && (
                    <>
                      <Button
                        onClick={saveAsScenario}
                        variant="outline"
                      >
                        Save Scenario
                      </Button>
                      <Button
                        onClick={createQuickScenarios}
                        variant="outline"
                      >
                        Generate Quick Scenarios
                      </Button>
                    </>
                  )}
                </div>
              </CardContent>
            </Card>

            {/* Results */}
            {currentScenario.result && (
              <Card>
                <CardHeader>
                  <CardTitle>Projection Results</CardTitle>
                  <CardDescription>
                    Your CPF balances at retirement age {currentScenario.input.retirementAge}
                  </CardDescription>
                </CardHeader>
                <CardContent className="space-y-6">
                  {/* Summary Cards */}
                  <div className="grid grid-cols-2 gap-4">
                    <div className="bg-blue-50 p-4 rounded-lg">
                      <div className="text-sm text-blue-600 font-medium">Total CPF</div>
                      <div className="text-2xl font-bold text-blue-900">
                        {formatCurrency(currentScenario.result.totalCPF)}
                      </div>
                    </div>
                    <div className="bg-green-50 p-4 rounded-lg">
                      <div className="text-sm text-green-600 font-medium">Retirement Sum</div>
                      <div className="text-2xl font-bold text-green-900">
                        {formatCurrency(currentScenario.result.retirementSum)}
                      </div>
                    </div>
                  </div>

                  {/* Account Breakdown */}
                  <div className="space-y-3">
                    <h4 className="font-medium text-gray-900">Account Breakdown</h4>
                    <div className="space-y-2">
                      <div className="flex justify-between items-center p-3 bg-orange-50 rounded">
                        <span className="text-orange-700 font-medium">Ordinary Account (OA)</span>
                        <span className="font-bold text-orange-900">
                          {formatCurrency(currentScenario.result.projectedOA)}
                        </span>
                      </div>
                      <div className="flex justify-between items-center p-3 bg-purple-50 rounded">
                        <span className="text-purple-700 font-medium">Special Account (SA)</span>
                        <span className="font-bold text-purple-900">
                          {formatCurrency(currentScenario.result.projectedSA)}
                        </span>
                      </div>
                      <div className="flex justify-between items-center p-3 bg-teal-50 rounded">
                        <span className="text-teal-700 font-medium">Medisave Account (MA)</span>
                        <span className="font-bold text-teal-900">
                          {formatCurrency(currentScenario.result.projectedMA)}
                        </span>
                      </div>
                    </div>
                  </div>

                  {/* Contribution Summary */}
                  <div className="border-t pt-4 space-y-2">
                    <div className="flex justify-between">
                      <span className="text-gray-600">Monthly Contribution</span>
                      <span className="font-medium">{formatCurrency(currentScenario.result.monthlyContribution)}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-gray-600">Total Contributions</span>
                      <span className="font-medium">{formatCurrency(currentScenario.result.totalContributions)}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-gray-600">Total Interest Earned</span>
                      <span className="font-medium text-green-600">{formatCurrency(currentScenario.result.totalInterest)}</span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            )}
          </div>
        )}

        {activeTab === 'scenarios' && (
          <div className="space-y-6">
            <div className="flex justify-between items-center">
              <h2 className="text-xl font-semibold text-gray-900">Saved Scenarios</h2>
              <div className="flex space-x-2">
                {selectedScenarios.length >= 2 && (
                  <Button
                    onClick={() => setActiveTab('compare')}
                    variant="outline"
                  >
                    Compare Selected ({selectedScenarios.length})
                  </Button>
                )}
                <Button onClick={() => setActiveTab('calculator')}>
                  Create New Scenario
                </Button>
              </div>
            </div>

            {scenarios.length === 0 ? (
              <Card>
                <CardContent className="text-center py-12">
                  <div className="text-gray-500">
                    No scenarios saved yet. Create and save scenarios to compare different projection outcomes.
                  </div>
                </CardContent>
              </Card>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {scenarios.map((scenario) => (
                  <Card
                    key={scenario.id}
                    className={`cursor-pointer hover:shadow-lg transition-shadow ${
                      selectedScenarios.includes(scenario.id) ? 'ring-2 ring-blue-500' : ''
                    }`}
                  >
                    <CardHeader>
                      <div className="flex items-center justify-between">
                        <CardTitle className="text-lg">{scenario.name}</CardTitle>
                        <input
                          type="checkbox"
                          checked={selectedScenarios.includes(scenario.id)}
                          onChange={() => toggleScenarioSelection(scenario.id)}
                          className="w-4 h-4 text-blue-600 bg-gray-100 border-gray-300 rounded"
                        />
                      </div>
                    </CardHeader>
                    <CardContent>
                      <div className="space-y-3">
                        <div className="text-sm text-gray-600">
                          <div>Salary: {formatCurrency(scenario.input.monthlySalary)}/month</div>
                          <div>Age: {scenario.input.age} → {scenario.input.retirementAge}</div>
                          <div>Current CPF: {formatCurrency(scenario.input.currentOA + scenario.input.currentSA + scenario.input.currentMA)}</div>
                        </div>
                        {scenario.result && (
                          <div className="border-t pt-3">
                            <div className="text-lg font-bold text-blue-900">
                              {formatCurrency(scenario.result.totalCPF)}
                            </div>
                            <div className="text-sm text-gray-600">Projected Total CPF</div>
                          </div>
                        )}
                        <Button
                          onClick={() => loadScenario(scenario)}
                          variant="outline"
                          size="sm"
                          className="w-full"
                        >
                          Load Scenario
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            )}
          </div>
        )}

        {activeTab === 'compare' && (
          <div className="space-y-6">
            <div className="flex justify-between items-center">
              <h2 className="text-xl font-semibold text-gray-900">Scenario Comparison</h2>
              <Button onClick={() => setActiveTab('scenarios')} variant="outline">
                Back to Scenarios
              </Button>
            </div>

            {getSelectedScenariosData().length < 2 ? (
              <Card>
                <CardContent className="text-center py-12">
                  <div className="text-gray-500">
                    Select at least 2 scenarios from the Scenarios tab to compare them.
                  </div>
                </CardContent>
              </Card>
            ) : (
              <div className="space-y-6">
                {/* Comparison Overview */}
                <Card>
                  <CardHeader>
                    <CardTitle>Comparison Overview</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="overflow-x-auto">
                      <table className="w-full text-sm">
                        <thead>
                          <tr className="border-b">
                            <th className="text-left py-2 pr-4">Metric</th>
                            {getSelectedScenariosData().map((scenario) => (
                              <th key={scenario.id} className="text-center py-2 px-4 min-w-[150px]">
                                {scenario.name}
                              </th>
                            ))}
                          </tr>
                        </thead>
                        <tbody className="divide-y">
                          <tr>
                            <td className="py-3 pr-4 font-medium">Monthly Salary</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {formatCurrency(scenario.input.monthlySalary)}
                              </td>
                            ))}
                          </tr>
                          <tr>
                            <td className="py-3 pr-4 font-medium">Retirement Age</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {scenario.input.retirementAge}
                              </td>
                            ))}
                          </tr>
                          <tr>
                            <td className="py-3 pr-4 font-medium">Salary Growth (%)</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {scenario.input.annualSalaryIncrement}%
                              </td>
                            ))}
                          </tr>
                          <tr className="bg-blue-50">
                            <td className="py-3 pr-4 font-medium">Total CPF at Retirement</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4 font-bold text-blue-900">
                                {scenario.result ? formatCurrency(scenario.result.totalCPF) : 'N/A'}
                              </td>
                            ))}
                          </tr>
                          <tr>
                            <td className="py-3 pr-4 font-medium">Ordinary Account (OA)</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {scenario.result ? formatCurrency(scenario.result.projectedOA) : 'N/A'}
                              </td>
                            ))}
                          </tr>
                          <tr>
                            <td className="py-3 pr-4 font-medium">Special Account (SA)</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {scenario.result ? formatCurrency(scenario.result.projectedSA) : 'N/A'}
                              </td>
                            ))}
                          </tr>
                          <tr>
                            <td className="py-3 pr-4 font-medium">Medisave Account (MA)</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4">
                                {scenario.result ? formatCurrency(scenario.result.projectedMA) : 'N/A'}
                              </td>
                            ))}
                          </tr>
                          <tr className="bg-green-50">
                            <td className="py-3 pr-4 font-medium">Total Interest Earned</td>
                            {getSelectedScenariosData().map((scenario) => (
                              <td key={scenario.id} className="text-center py-3 px-4 font-medium text-green-700">
                                {scenario.result ? formatCurrency(scenario.result.totalInterest) : 'N/A'}
                              </td>
                            ))}
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </CardContent>
                </Card>

                {/* Visual Comparison */}
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                  {getSelectedScenariosData().map((scenario, index) => (
                    <Card key={scenario.id}>
                      <CardHeader>
                        <CardTitle className="flex items-center space-x-2">
                          <div className={`w-3 h-3 rounded-full ${
                            index === 0 ? 'bg-blue-500' : index === 1 ? 'bg-green-500' : 'bg-purple-500'
                          }`} />
                          <span>{scenario.name}</span>
                        </CardTitle>
                      </CardHeader>
                      <CardContent>
                        {scenario.result && (
                          <div className="space-y-4">
                            <div className="text-center">
                              <div className="text-2xl font-bold text-gray-900">
                                {formatCurrency(scenario.result.totalCPF)}
                              </div>
                              <div className="text-sm text-gray-600">Total CPF at Retirement</div>
                            </div>

                            <div className="space-y-2">
                              <div className="flex justify-between items-center">
                                <span className="text-sm text-gray-600">OA</span>
                                <span className="font-medium">{formatCurrency(scenario.result.projectedOA)}</span>
                              </div>
                              <div className="w-full bg-gray-200 rounded-full h-2">
                                <div
                                  className="bg-orange-500 h-2 rounded-full"
                                  style={{ width: `${(scenario.result.projectedOA / scenario.result.totalCPF) * 100}%` }}
                                />
                              </div>

                              <div className="flex justify-between items-center">
                                <span className="text-sm text-gray-600">SA</span>
                                <span className="font-medium">{formatCurrency(scenario.result.projectedSA)}</span>
                              </div>
                              <div className="w-full bg-gray-200 rounded-full h-2">
                                <div
                                  className="bg-purple-500 h-2 rounded-full"
                                  style={{ width: `${(scenario.result.projectedSA / scenario.result.totalCPF) * 100}%` }}
                                />
                              </div>

                              <div className="flex justify-between items-center">
                                <span className="text-sm text-gray-600">MA</span>
                                <span className="font-medium">{formatCurrency(scenario.result.projectedMA)}</span>
                              </div>
                              <div className="w-full bg-gray-200 rounded-full h-2">
                                <div
                                  className="bg-teal-500 h-2 rounded-full"
                                  style={{ width: `${(scenario.result.projectedMA / scenario.result.totalCPF) * 100}%` }}
                                />
                              </div>
                            </div>
                          </div>
                        )}
                      </CardContent>
                    </Card>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}