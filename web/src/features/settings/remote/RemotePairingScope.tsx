import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button, ChoiceGroup, ChoiceOption, InlineAlert } from '../../../design-system';
import styles from './RemoteAccess.module.scss';

export type RemoteScope = 'viewer' | 'controller';
const SCOPES: readonly RemoteScope[] = ['viewer', 'controller'];

interface RemotePairingScopeProps {
  value: RemoteScope;
  onChange: (scope: RemoteScope) => void;
  onContinue: () => void;
  busy: boolean;
  expired: boolean;
}

export const RemotePairingScope: React.FC<RemotePairingScopeProps> = ({
  value,
  onChange,
  onContinue,
  busy,
  expired,
}) => {
  const { t } = useTranslation();
  return (
    <>
      {expired && <InlineAlert tone="warning">{t('settings.remote.sdk.pair.expired')}</InlineAlert>}
      <ChoiceGroup className={styles.scopes} ariaLabel={t('settings.remote.sdk.pair.scopeTitle')}>
        {SCOPES.map((scope) => (
          <ChoiceOption
            key={scope}
            className={styles.scope}
            selected={value === scope}
            onSelect={() => onChange(scope)}
          >
            <span className={styles.radio} aria-hidden="true" />
            <span>
              <strong>{t(`settings.remote.sdk.scope.${scope}.name`)}</strong>
              <small>{t(`settings.remote.sdk.scope.${scope}.hint`)}</small>
            </span>
          </ChoiceOption>
        ))}
      </ChoiceGroup>
      <div className={styles.dialogActions}>
        <Button tone="brand" onClick={onContinue} disabled={busy}>
          {t('settings.remote.sdk.pair.createCode')}
        </Button>
      </div>
    </>
  );
};
