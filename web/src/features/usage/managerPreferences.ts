import { useCallback, useState } from 'react';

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
