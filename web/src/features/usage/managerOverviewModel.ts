import type { ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import type { ManagerObservedWindow } from './managerAccountsModel';
import type { ManagerReportAccount } from './managerReportModel';

export interface ManagerOverviewObservedItem {
  account: ManagerProviderResource;
  window: ManagerObservedWindow;
  used: number;
}

export interface ManagerOverviewForecastItem {
  account: ManagerProviderResource;
  window: ManagerObservedWindow;
  metric: ManagerWindowMetric;
  projected: number;
}

export interface ManagerOverviewAttentionItem {
  account: ManagerProviderResource;
  person?: string;
  team?: string;
  reason: 'limited' | 'target' | 'forecast';
  forecast?: number;
}

export interface ManagerOverviewRenewal {
  account: ManagerReportAccount;
  date: string;
  state: 'past' | 'upcoming';
}

export interface ManagerOverviewTeam {
  team: string;
  accounts: number;
  attention: number;
}
