import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios';

// Types for API responses
export interface ApiResponse<T> {
  message: string;
  data: T;
}

export interface ApiError {
  error: string;
  details?: string;
  request_id?: string;
}

// Auth types
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  first_name: string;
  last_name: string;
  password: string;
  confirm_password: string;
  data_consent: boolean;
  marketing_consent: boolean;
}

export interface AuthResponse {
  token: string;
  refresh_token: string;
  user: UserProfile;
  expires_at: string;
}

export interface UserProfile {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  account_status: string;
  created_at: string;
  updated_at: string;
}

// CPF types
export interface CPFAccount {
  id: string;
  user_id: string;
  account_type: 'OA' | 'SA' | 'MA';
  current_balance: number;
  interest_rate: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CPFSummary {
  total_balance: number;
  oa_balance: number;
  sa_balance: number;
  ma_balance: number;
  annual_interest_earned: number;
  projected_retirement_sum: number;
  years_to_retirement: number;
  monthly_contribution: number;
}

// Housing types
export interface HousingAffordabilityRequest {
  property_price: number;
  property_type: string;
  location: string;
  monthly_household_income: number;
  loan_tenure: number;
  interest_rate: number;
  down_payment_percent: number;
  cpf_oa_usage: number;
  has_existing_property: boolean;
  is_first_time_hdb_buyer: boolean;
}

export interface HousingAffordabilityResponse {
  affordable: boolean;
  property_details: any;
  loan_details: any;
  affordability_checks: any;
  monthly_breakdown: any;
  cpf_utilization: any;
  compliance_checks: any;
  recommendations: string[];
  alternative_scenarios: any[];
}

// Projection types
export interface ProjectionScenario {
  id: string;
  user_id: string;
  name: string;
  description: string;
  current_age: number;
  retirement_age: number;
  life_expectancy: number;
  monthly_salary: number;
  annual_bonus: number;
  monthly_expenses: number;
  inflation_rate: number;
  salary_growth_rate: number;
  investment_return_rate: number;
  created_at: string;
  updated_at: string;
}

// API Client class
class ApiClient {
  private client: AxiosInstance;
  private token: string | null = null;

  constructor() {
    this.client = axios.create({
      baseURL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1',
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Request interceptor to add auth token
    this.client.interceptors.request.use(
      (config) => {
        if (this.token) {
          config.headers.Authorization = `Bearer ${this.token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response?.status === 401) {
          this.clearToken();
          // Redirect to login if needed
          if (typeof window !== 'undefined') {
            window.location.href = '/login';
          }
        }
        return Promise.reject(error);
      }
    );

    // Load token from localStorage on client side
    if (typeof window !== 'undefined') {
      this.token = localStorage.getItem('auth_token');
    }
  }

  setToken(token: string) {
    this.token = token;
    if (typeof window !== 'undefined') {
      localStorage.setItem('auth_token', token);
    }
  }

  clearToken() {
    this.token = null;
    if (typeof window !== 'undefined') {
      localStorage.removeItem('auth_token');
      localStorage.removeItem('refresh_token');
    }
  }

  // Generic request method
  private async request<T>(config: AxiosRequestConfig): Promise<T> {
    try {
      const response: AxiosResponse<ApiResponse<T>> = await this.client.request(config);
      return response.data.data;
    } catch (error: any) {
      if (error.response?.data) {
        throw error.response.data;
      }
      throw { error: 'Network error', details: error.message };
    }
  }

  // Authentication methods
  async login(data: LoginRequest): Promise<AuthResponse> {
    const response = await this.request<AuthResponse>({
      method: 'POST',
      url: '/auth/login',
      data,
    });

    this.setToken(response.token);
    if (typeof window !== 'undefined') {
      localStorage.setItem('refresh_token', response.refresh_token);
    }

    return response;
  }

  async register(data: RegisterRequest): Promise<AuthResponse> {
    const response = await this.request<AuthResponse>({
      method: 'POST',
      url: '/auth/register',
      data,
    });

    this.setToken(response.token);
    if (typeof window !== 'undefined') {
      localStorage.setItem('refresh_token', response.refresh_token);
    }

    return response;
  }

  async refreshToken(): Promise<AuthResponse> {
    const refreshToken = typeof window !== 'undefined'
      ? localStorage.getItem('refresh_token')
      : null;

    if (!refreshToken) {
      throw { error: 'No refresh token available' };
    }

    const response = await this.request<AuthResponse>({
      method: 'POST',
      url: '/auth/refresh',
      data: { refresh_token: refreshToken },
    });

    this.setToken(response.token);
    if (typeof window !== 'undefined') {
      localStorage.setItem('refresh_token', response.refresh_token);
    }

    return response;
  }

  async logout(): Promise<void> {
    await this.request<void>({
      method: 'POST',
      url: '/auth/logout',
    });
    this.clearToken();
  }

  // User profile methods
  async getProfile(): Promise<UserProfile> {
    return this.request<UserProfile>({
      method: 'GET',
      url: '/profile',
    });
  }

  async updateProfile(data: Partial<UserProfile>): Promise<UserProfile> {
    return this.request<UserProfile>({
      method: 'PUT',
      url: '/profile',
      data,
    });
  }

  // CPF methods
  async getCPFAccounts(): Promise<CPFAccount[]> {
    return this.request<CPFAccount[]>({
      method: 'GET',
      url: '/cpf/accounts',
    });
  }

  async getCPFSummary(): Promise<CPFSummary> {
    return this.request<CPFSummary>({
      method: 'GET',
      url: '/cpf/summary',
    });
  }

  async getCPFTransactions(accountType?: string, limit = 50, offset = 0): Promise<any[]> {
    const params = new URLSearchParams();
    if (accountType) params.append('account_type', accountType);
    params.append('limit', limit.toString());
    params.append('offset', offset.toString());

    return this.request<any[]>({
      method: 'GET',
      url: `/cpf/transactions?${params.toString()}`,
    });
  }

  // Housing methods
  async analyzeHousingAffordability(
    data: HousingAffordabilityRequest
  ): Promise<HousingAffordabilityResponse> {
    return this.request<HousingAffordabilityResponse>({
      method: 'POST',
      url: '/housing/analyze',
      data,
    });
  }

  async getHousingOptions(): Promise<any[]> {
    return this.request<any[]>({
      method: 'GET',
      url: '/housing/options',
    });
  }

  async createHousingOption(data: HousingAffordabilityRequest): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/housing/options',
      data,
    });
  }

  // Projection methods
  async getProjectionScenarios(): Promise<ProjectionScenario[]> {
    return this.request<ProjectionScenario[]>({
      method: 'GET',
      url: '/projections',
    });
  }

  async createProjectionScenario(data: any): Promise<ProjectionScenario> {
    return this.request<ProjectionScenario>({
      method: 'POST',
      url: '/projections',
      data,
    });
  }

  async runProjection(scenarioId: string): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: `/projections/${scenarioId}/run`,
    });
  }

  async getProjectionResults(scenarioId: string): Promise<any> {
    return this.request<any>({
      method: 'GET',
      url: `/projections/${scenarioId}/results`,
    });
  }

  async compareScenarios(scenarioIds: string[]): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/projections/compare',
      data: { scenario_ids: scenarioIds },
    });
  }

  // CPF LIFE methods
  async projectCPFLIFE(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf-life/project',
      data,
    });
  }

  async getCPFLIFEQuote(cpfRAAmount: number, planType = 'Standard'): Promise<any> {
    const params = new URLSearchParams();
    params.append('cpf_ra_amount', cpfRAAmount.toString());
    params.append('plan_type', planType);

    return this.request<any>({
      method: 'GET',
      url: `/cpf-life/quote?${params.toString()}`,
    });
  }

  async compareCPFLIFEPlans(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf-life/compare',
      data,
    });
  }

  // CPF Calculator methods
  async calculateCPFProjection(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf/calculate-projection',
      data,
    });
  }

  async saveProjectionScenario(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf/scenarios',
      data,
    });
  }

  async getProjectionScenarios(): Promise<any[]> {
    return this.request<any[]>({
      method: 'GET',
      url: '/cpf/scenarios',
    });
  }

  // Housing affordability methods (enhanced)
  async calculateHousingAffordabilityDetailed(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/housing/calculate-detailed',
      data,
    });
  }

  // CPF LIFE methods (enhanced)
  async calculateCPFLifeProjection(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf-life/calculate',
      data,
    });
  }

  async optimizeCPFLife(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/cpf-life/optimize',
      data,
    });
  }

  // Financial projections methods
  async generateFinancialProjection(data: any): Promise<any> {
    return this.request<any>({
      method: 'POST',
      url: '/projections/generate',
      data,
    });
  }

  // Utility methods
  isAuthenticated(): boolean {
    // Check both memory and localStorage for token
    if (!this.token && typeof window !== 'undefined') {
      this.token = localStorage.getItem('auth_token');
    }
    return !!this.token;
  }

  getToken(): string | null {
    return this.token;
  }
}

// Create and export singleton instance
export const apiClient = new ApiClient();
export default apiClient;