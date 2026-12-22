import type { ManagerWindowMetric, ProviderAccount } from '../../types';
import type { ManagerObservedWindow } from './managerAccountsModel';
import type { ManagerReportAccount } from './managerReportModel';

export interface ManagerOverviewObservedItem {
  account: ProviderAccount;
  window: ManagerObservedWindow;
  used: number;
}

export interface ManagerOverviewForecastItem {
  account: ProviderAccount;
  window: ManagerObservedWindow;
  metric: ManagerWindowMetric;
  projected: number;
}

export interface ManagerOverviewAttentionItem {
  account: ProviderAccount;
  reason: 'limited' | 'target' | 'forecast';
  forecast?: number;
}

export interface ManagerOverviewRenewal {
  account: ManagerReportAccount;
  date: string;
}
