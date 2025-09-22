'use client';

import React, { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { Header } from '@/components/layout/Header';
import { CPFSummaryCard } from '@/components/cpf/CPFSummaryCard';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { apiClient, CPFSummary } from '@/services/api';
import {
  Calculator,
  PieChart,
  Building,
  TrendingUp,
  ArrowRight,
  DollarSign,
  Target,
  Calendar
} from 'lucide-react';

export default function DashboardPage() {
  const { user, isAuthenticated, isLoading } = useAuth();
  const router = useRouter();
  const [cpfSummary, setCpfSummary] = useState<CPFSummary | null>(null);
  const [isCpfLoading, setIsCpfLoading] = useState(true);

  useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      router.push('/login');
    }
  }, [isAuthenticated, isLoading, router]);

  useEffect(() => {
    if (isAuthenticated) {
      loadCPFSummary();
    }
  }, [isAuthenticated]);

  const loadCPFSummary = async () => {
    try {
      setIsCpfLoading(true);
      const summary = await apiClient.getCPFSummary();
      setCpfSummary(summary);
    } catch (error) {
      console.error('Failed to load CPF summary:', error);
      // Show mock data for demo purposes
      setCpfSummary({
        total_balance: 180000,
        oa_balance: 85000,
        sa_balance: 65000,
        ma_balance: 30000,
        annual_interest_earned: 7200,
        projected_retirement_sum: 400000,
        years_to_retirement: 25,
        monthly_contribution: 2400,
      });
    } finally {
      setIsCpfLoading(false);
    }
  };

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  if (!isAuthenticated) {
    return null; // Will redirect to login
  }

  const quickActions = [
    {
      icon: Calculator,
      title: 'CPF Calculator',
      description: 'Calculate contributions and projections',
      href: '/cpf',
      color: 'text-green-600',
      bgColor: 'bg-green-100 dark:bg-green-900/20',
    },
    {
      icon: PieChart,
      title: 'Create Projection',
      description: 'Model your financial scenarios',
      href: '/projections',
      color: 'text-blue-600',
      bgColor: 'bg-blue-100 dark:bg-blue-900/20',
    },
    {
      icon: Building,
      title: 'Housing Analysis',
      description: 'Check property affordability',
      href: '/housing',
      color: 'text-purple-600',
      bgColor: 'bg-purple-100 dark:bg-purple-900/20',
    },
    {
      icon: TrendingUp,
      title: 'CPF LIFE Planning',
      description: 'Plan your retirement income',
      href: '/cpf-life',
      color: 'text-orange-600',
      bgColor: 'bg-orange-100 dark:bg-orange-900/20',
    },
  ];

  const insights = [
    {
      icon: DollarSign,
      title: 'Monthly Savings Rate',
      value: '32%',
      description: 'Above recommended 20%',
      trend: '+2% from last month',
      color: 'text-green-600',
    },
    {
      icon: Target,
      title: 'Retirement Readiness',
      value: '68%',
      description: 'On track for comfortable retirement',
      trend: '+5% this quarter',
      color: 'text-blue-600',
    },
    {
      icon: Calendar,
      title: 'Years to Financial Freedom',
      value: '18',
      description: 'Based on current savings rate',
      trend: '-1 year improved',
      color: 'text-purple-600',
    },
  ];

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-900">
      <Header />

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* Welcome Section */}
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900 dark:text-white">
            Welcome back, {user?.first_name}!
          </h1>
          <p className="text-gray-600 dark:text-gray-400 mt-1">
            Here's an overview of your financial planning progress.
          </p>
        </div>

        {/* Main Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Left Column - CPF Summary */}
          <div className="lg:col-span-2">
            <CPFSummaryCard summary={cpfSummary} isLoading={isCpfLoading} />
          </div>

          {/* Right Column - Quick Actions */}
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle>Quick Actions</CardTitle>
                <CardDescription>Access your financial planning tools</CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                {quickActions.map((action, index) => {
                  const Icon = action.icon;
                  return (
                    <button
                      key={index}
                      onClick={() => router.push(action.href)}
                      className="w-full flex items-center space-x-3 p-3 rounded-lg border border-gray-200 hover:border-gray-300 hover:shadow-sm transition-all dark:border-gray-700 dark:hover:border-gray-600"
                    >
                      <div className={`w-10 h-10 rounded-lg flex items-center justify-center ${action.bgColor}`}>
                        <Icon className={`h-5 w-5 ${action.color}`} />
                      </div>
                      <div className="flex-1 text-left">
                        <div className="font-medium text-gray-900 dark:text-white">
                          {action.title}
                        </div>
                        <div className="text-sm text-gray-500 dark:text-gray-400">
                          {action.description}
                        </div>
                      </div>
                      <ArrowRight className="h-4 w-4 text-gray-400" />
                    </button>
                  );
                })}
              </CardContent>
            </Card>
          </div>
        </div>

        {/* Insights Row */}
        <div className="mt-8">
          <h2 className="text-xl font-semibold text-gray-900 dark:text-white mb-4">
            Financial Insights
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {insights.map((insight, index) => {
              const Icon = insight.icon;
              return (
                <Card key={index}>
                  <CardContent className="p-6">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center space-x-3">
                        <Icon className={`h-8 w-8 ${insight.color}`} />
                        <div>
                          <div className="text-2xl font-bold text-gray-900 dark:text-white">
                            {insight.value}
                          </div>
                          <div className="text-sm font-medium text-gray-600 dark:text-gray-400">
                            {insight.title}
                          </div>
                        </div>
                      </div>
                    </div>
                    <div className="mt-4 space-y-1">
                      <div className="text-sm text-gray-600 dark:text-gray-400">
                        {insight.description}
                      </div>
                      <div className={`text-sm font-medium ${insight.color}`}>
                        {insight.trend}
                      </div>
                    </div>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        </div>

        {/* Recent Activity */}
        <div className="mt-8">
          <Card>
            <CardHeader>
              <CardTitle>Recent Activity</CardTitle>
              <CardDescription>Your latest financial planning activities</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg dark:bg-gray-800">
                  <div className="w-2 h-2 bg-green-500 rounded-full"></div>
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-white">
                      CPF contribution processed
                    </div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">
                      Monthly contribution of $2,400 added to your accounts
                    </div>
                  </div>
                  <div className="text-xs text-gray-500 dark:text-gray-400">
                    2 days ago
                  </div>
                </div>

                <div className="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg dark:bg-gray-800">
                  <div className="w-2 h-2 bg-blue-500 rounded-full"></div>
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-white">
                      Projection scenario updated
                    </div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">
                      "Conservative Retirement Plan" scenario was modified
                    </div>
                  </div>
                  <div className="text-xs text-gray-500 dark:text-gray-400">
                    1 week ago
                  </div>
                </div>

                <div className="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg dark:bg-gray-800">
                  <div className="w-2 h-2 bg-purple-500 rounded-full"></div>
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-white">
                      Housing affordability analyzed
                    </div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">
                      4-room HDB in Tampines - within affordability range
                    </div>
                  </div>
                  <div className="text-xs text-gray-500 dark:text-gray-400">
                    2 weeks ago
                  </div>
                </div>
              </div>

              <div className="mt-4 pt-4 border-t border-gray-200 dark:border-gray-700">
                <Button variant="ghost" className="w-full" onClick={() => router.push('/activity')}>
                  View all activity
                  <ArrowRight className="ml-2 h-4 w-4" />
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      </main>
    </div>
  );
}