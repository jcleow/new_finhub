'use client';

import React from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/Card';
import { CPFSummary } from '@/services/api';

interface CPFSummaryCardProps {
  summary: CPFSummary;
  isLoading?: boolean;
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('en-SG', {
    style: 'currency',
    currency: 'SGD',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(amount);
}

export function CPFSummaryCard({ summary, isLoading }: CPFSummaryCardProps) {
  if (isLoading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>CPF Summary</CardTitle>
          <CardDescription>Your CPF account overview</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {[1, 2, 3, 4].map((i) => (
              <div key={i} className="animate-pulse">
                <div className="h-4 bg-gray-200 rounded w-1/3 mb-2"></div>
                <div className="h-6 bg-gray-200 rounded w-1/2"></div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>CPF Summary</CardTitle>
        <CardDescription>Your Central Provident Fund overview</CardDescription>
      </CardHeader>
      <CardContent>
        <div className="space-y-6">
          {/* Total Balance */}
          <div className="text-center p-4 bg-blue-50 rounded-lg dark:bg-blue-900/20">
            <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Total CPF Balance</div>
            <div className="text-3xl font-bold text-blue-600 dark:text-blue-400">
              {formatCurrency(summary.total_balance)}
            </div>
          </div>

          {/* Account Breakdown */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="text-center p-3 border rounded-lg">
              <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Ordinary Account</div>
              <div className="text-xl font-semibold text-green-600 dark:text-green-400">
                {formatCurrency(summary.oa_balance)}
              </div>
              <div className="text-xs text-gray-500">2.5% interest</div>
            </div>

            <div className="text-center p-3 border rounded-lg">
              <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Special Account</div>
              <div className="text-xl font-semibold text-orange-600 dark:text-orange-400">
                {formatCurrency(summary.sa_balance)}
              </div>
              <div className="text-xs text-gray-500">4.0% interest</div>
            </div>

            <div className="text-center p-3 border rounded-lg">
              <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Medisave Account</div>
              <div className="text-xl font-semibold text-purple-600 dark:text-purple-400">
                {formatCurrency(summary.ma_balance)}
              </div>
              <div className="text-xs text-gray-500">4.0% interest</div>
            </div>
          </div>

          {/* Key Metrics */}
          <div className="space-y-3 pt-4 border-t">
            <div className="flex justify-between">
              <span className="text-sm text-gray-600 dark:text-gray-400">Annual Interest Earned</span>
              <span className="text-sm font-medium text-green-600 dark:text-green-400">
                {formatCurrency(summary.annual_interest_earned)}
              </span>
            </div>

            <div className="flex justify-between">
              <span className="text-sm text-gray-600 dark:text-gray-400">Monthly Contribution</span>
              <span className="text-sm font-medium">
                {formatCurrency(summary.monthly_contribution)}
              </span>
            </div>

            <div className="flex justify-between">
              <span className="text-sm text-gray-600 dark:text-gray-400">Years to Retirement</span>
              <span className="text-sm font-medium">
                {summary.years_to_retirement} years
              </span>
            </div>

            <div className="flex justify-between">
              <span className="text-sm text-gray-600 dark:text-gray-400">Projected Retirement Sum</span>
              <span className="text-sm font-medium text-blue-600 dark:text-blue-400">
                {formatCurrency(summary.projected_retirement_sum)}
              </span>
            </div>
          </div>

          {/* Progress Bar for Retirement Readiness */}
          <div className="pt-4 border-t">
            <div className="flex justify-between items-center mb-2">
              <span className="text-sm text-gray-600 dark:text-gray-400">Retirement Readiness</span>
              <span className="text-sm font-medium">
                {Math.round((summary.total_balance / summary.projected_retirement_sum) * 100)}%
              </span>
            </div>
            <div className="w-full bg-gray-200 rounded-full h-2 dark:bg-gray-700">
              <div
                className="bg-blue-600 h-2 rounded-full transition-all duration-300"
                style={{
                  width: `${Math.min(100, (summary.total_balance / summary.projected_retirement_sum) * 100)}%`
                }}
              ></div>
            </div>
            <div className="text-xs text-gray-500 mt-1">
              Based on current savings and contribution rate
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}