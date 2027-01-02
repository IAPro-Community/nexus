const KEY = 'iapro:nexus:mobile-new-agent:v1';

export interface PhoneSessionChoice {
  projectId: string;
  accountId: string;
}

/** The last project and account a session was started with on this phone. */
export function lastPhoneSessionChoice(): PhoneSessionChoice {
  try {
    const saved = JSON.parse(
      window.localStorage.getItem(KEY) ?? '{}',
    ) as Partial<PhoneSessionChoice> | null;
    return {
      projectId: typeof saved?.projectId === 'string' ? saved.projectId : '',
      accountId: typeof saved?.accountId === 'string' ? saved.accountId : '',
    };
  } catch {
    return { projectId: '', accountId: '' };
  }
}

export function rememberPhoneSessionChoice(choice: PhoneSessionChoice): void {
  try {
    window.localStorage.setItem(KEY, JSON.stringify(choice));
  } catch {
    // Private mode: the next session starts from the recommendation.
  }
}

/** What to preselect: the last account while it is usable, or the suggestion. */
export function initialAccountId(
  accounts: Array<{ id: string }>,
  last: string,
  recommended: string,
): string {
  return [last, recommended].find((id) => accounts.some((account) => account.id === id)) ?? '';
}
