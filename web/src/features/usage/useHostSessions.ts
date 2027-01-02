import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { summarizeHostSessionImports } from '../../lib/hostSessionImport';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';

/** Brings the provider logins this computer already has into isolated profiles. */
export function useHostSessions(reload: () => Promise<unknown>) {
  const { t } = useTranslation();
  const [importing, setImporting] = useState(false);
  const [summary, setSummary] = useState('');
  const [error, setError] = useState('');
  const [connecting, setConnecting] = useState<string | null>(null);

  const importAll = async () => {
    setImporting(true);
    setError('');
    setSummary('');
    try {
      const result = await nexus.importHostSessions();
      setSummary(
        t('usage.importHostSessionsResult', summarizeHostSessionImports(asArray(result.results))),
      );
      await reload();
    } catch {
      setError(t('usage.importHostSessionsError'));
    } finally {
      setImporting(false);
    }
  };

  const connect = async (providerId: string) => {
    setConnecting(providerId);
    try {
      const result = await nexus.registerProvider(providerId, providerId);
      toast.success(
        result.auth_source?.origin === 'host'
          ? t('usage.quickConnectSuccess', { provider: providerId })
          : t('usage.registerSuccess'),
      );
      await reload();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setConnecting(null);
    }
  };

  const connectAll = async (providerIds: string[]) => {
    for (const id of providerIds) await connect(id);
  };

  return { importing, summary, error, connecting, importAll, connect, connectAll };
}
