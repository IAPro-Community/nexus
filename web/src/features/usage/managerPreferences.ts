import { useCallback, useState } from 'react';
import {
  ACCOUNT_GROUPS,
  ACCOUNT_SORTS,
  type AccountGroup,
  type AccountSort,
  type SortDirection,
} from './managerPaceModel';

const COSTS_KEY = 'iapro:nexus:manager-show-costs';

const readCosts = (): boolean => {
  try {
    return window.localStorage.getItem(COSTS_KEY) === '1';
  } catch {
    return false;
  }
};

/**
 * Amounts and renewals are off until this browser asks for them. This is a
 * display preference, never an access rule: the API still decides who reads.
 */
export function useManagerCosts(): [boolean, (show: boolean) => void] {
  const [show, setShow] = useState(readCosts);
  const change = useCallback((next: boolean) => {
    setShow(next);
    try {
      window.localStorage.setItem(COSTS_KEY, next ? '1' : '0');
    } catch {
      // A restricted browser keeps the choice only while the page is open.
    }
  }, []);
  return [show, change];
}

const VIEW_KEY = 'iapro:nexus:manager-accounts-view';

export interface AccountsView {
  sort: AccountSort;
  direction: SortDirection;
  group: AccountGroup;
}

/** The end of the list people look for first: most used, fastest. */
export const firstDirection = (sort: AccountSort): SortDirection =>
  sort === 'used' || sort === 'pace' ? 'desc' : 'asc';

const defaultView: AccountsView = { sort: 'name', direction: 'asc', group: 'none' };

const readAccountsView = (): AccountsView => {
  try {
    const stored: unknown = JSON.parse(window.localStorage.getItem(VIEW_KEY) ?? 'null');
    if (typeof stored !== 'object' || stored === null) return defaultView;
    const { sort, direction, group } = stored as Partial<Record<keyof AccountsView, unknown>>;
    return {
      sort: ACCOUNT_SORTS.find((value) => value === sort) ?? defaultView.sort,
      direction: direction === 'desc' ? 'desc' : 'asc',
      group: ACCOUNT_GROUPS.find((value) => value === group) ?? defaultView.group,
    };
  } catch {
    return defaultView;
  }
};

/** Order and grouping of the accounts, remembered by this browser. */
export function useAccountsView(): [AccountsView, (view: AccountsView) => void] {
  const [view, setView] = useState(readAccountsView);
  const change = useCallback((next: AccountsView) => {
    setView(next);
    try {
      window.localStorage.setItem(VIEW_KEY, JSON.stringify(next));
    } catch {
      // A restricted browser keeps the choice only while the page is open.
    }
  }, []);
  return [view, change];
}
