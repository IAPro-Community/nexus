import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, InlineAlert } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { IntelligenceMemory } from '../../types';
import { SettingsCard } from '../../shared/SettingsCard';
import { asArray } from '../../lib/safeArray';
import styles from './IntelligenceMemoriesPanel.module.scss';

export const IntelligenceMemoriesPanel: React.FC<{ projectId?: string }> = ({ projectId }) => {
  const { t } = useTranslation();
  const [memories, setMemories] = useState<IntelligenceMemory[]>([]);
  const [error, setError] = useState('');
  const [busyId, setBusyId] = useState('');

  const refresh = useCallback(async () => {
    try {
      setError('');
      setMemories(asArray(await nexus.listIntelligenceMemories(projectId)));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, [projectId]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const forget = async (memory: IntelligenceMemory) => {
    setBusyId(memory.id);
    try {
      await nexus.deleteIntelligenceMemory(memory.scope, memory.id, memory.project_id || projectId);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusyId('');
    }
  };

  const groups = [
    { title: t('settings.memoriesInstall'), items: memories.filter((m) => m.scope === 'INSTALL') },
    { title: t('settings.memoriesProject'), items: memories.filter((m) => m.scope === 'PROJECT') },
  ].filter((group) => group.items.length > 0);

  return (
    <SettingsCard title={t('settings.memoriesTitle')} hint={t('settings.memoriesIntro')}>
      {error ? (
        <div>
          <InlineAlert tone="danger" title={t('settings.memoriesError')}>
            {error}
          </InlineAlert>
        </div>
      ) : groups.length === 0 ? (
        <p className={styles.empty}>{t('settings.memoriesEmpty')}</p>
      ) : null}
      {groups.map((group) => (
        <section key={group.title} className={styles.group} aria-label={group.title}>
          <h3>{group.title}</h3>
          <ul>
            {group.items.map((memory) => (
              <li key={memory.id}>
                <div>
                  <strong>{memory.key}</strong>
                  {memory.source ? <Badge>{memory.source}</Badge> : null}
                  <p>{memory.value}</p>
                </div>
                <Button
                  size="sm"
                  disabled={busyId === memory.id}
                  aria-label={t('settings.memoriesDeleteNamed', { name: memory.key })}
                  onClick={() => void forget(memory)}
                >
                  {t('settings.memoriesDelete')}
                </Button>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </SettingsCard>
  );
};
