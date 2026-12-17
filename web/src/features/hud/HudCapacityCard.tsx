import React from 'react';
import { useTranslation } from 'react-i18next';
import { Activity } from 'lucide-react';
import type { HudFocus } from './hudMiniModel';
import type { HudProvider, HudMode } from './hudModel';
import { hudPercentageFor, hudRemaining } from './hudMiniModel';
import styles from './NexusHud.module.scss';

const SOURCE_LABEL_KEYS: Record<string, string> = {
  CLI_OUTPUT: 'CLI',
  OFFICIAL_API: 'API',
  OBSERVATION: 'hud.capacity.sourceSession',
};

const formatSource = (source: string | undefined, t: (key: string) => string): string => {
  if (!source || source.toUpperCase() === 'NONE') return '';
  const label = SOURCE_LABEL_KEYS[source.toUpperCase()];
  return label ? (label.startsWith('hud.') ? t(label) : label) : source;
};

export interface HudCapacityCardProps {
  focus: HudFocus | null;
  offline: boolean;
  /** Quota evidence copy ('Ao vivo' | 'Em cache' | …) selected by the host. */
  evidenceCopy: string;
  tone: string;
  quotaEvidence: string;
  /** Full display name already title-cased by the host. */
  displayName: string;
  privacyMode: boolean;
  otherAccounts: HudProvider[];
  /** The host's own details toggle; the card never derives visibility. */
  showDetails: (target: HudMode) => boolean;
}

/**
 * The focused-capacity card plus the "other accounts" breakdown of the HUD
 * shell (review item 7): extracted from NexusHud with an explicit prop
 * contract. Presentation only — percentages, evidence labels and account
 * selection all arrive computed.
 */
export const HudCapacityCard: React.FC<HudCapacityCardProps> = ({
  focus,
  offline,
  evidenceCopy,
  tone,
  quotaEvidence,
  displayName,
  privacyMode,
  otherAccounts,
  showDetails,
}) => {
  const { t } = useTranslation();
  const displayPercent = hudPercentageFor(focus?.provider, offline);
  const quotaAccessibleText =
    focus?.remaining === null || focus?.remaining === undefined
      ? t('hud.capacity.unconfirmed')
      : `${displayPercent} · ${evidenceCopy}`;

  return (
    <>
      <div className={styles.sectionCaption}>
        {focus?.active ? t('hud.capacity.runningAccount') : t('hud.capacity.featuredResource')}
      </div>
      <div className={styles.accountCard} data-tone={tone} data-evidence={quotaEvidence}>
        <div className={styles.accountTop}>
          <span className={styles.accountTitle}>
            <span className={styles.statusDot} />
            {displayName}
            {!privacyMode && focus?.provider?.profile ? ` · ${focus.provider.profile}` : ''}
          </span>
          <strong>{displayPercent}</strong>
        </div>
        <div
          className={styles.track}
          role="progressbar"
          aria-label={t('hud.capacity.remainingWindowLabel')}
          aria-valuenow={focus?.remaining ?? undefined}
          aria-valuetext={quotaAccessibleText}
          aria-valuemin={0}
          aria-valuemax={100}
        >
          {focus?.remaining !== null && focus?.remaining !== undefined && (
            <div className={styles.fill} style={{ width: `${focus.remaining}%` }} />
          )}
        </div>
        {focus?.provider?.limiting_window &&
        focus.provider.limiting_window.kind &&
        focus.provider.limiting_window.kind.toLowerCase() !== 'unknown' ? (
          <div className={styles.accountMeta}>
            <span>
              {t('hud.capacity.windowLabel', {
                label: focus.provider.limiting_window.label || focus.provider.limiting_window.kind,
              })}
            </span>
            {focus.provider.limiting_window.reset_description && (
              <span>{focus.provider.limiting_window.reset_description}</span>
            )}
          </div>
        ) : focus?.remaining === null || focus?.remaining === undefined ? (
          <div className={styles.accountMeta}>
            <span>{t('hud.capacity.awaitingQuota')}</span>
          </div>
        ) : null}
        <div className={styles.evidence}>
          {(() => {
            const src = formatSource(focus?.provider?.source, t);
            return src ? `${src} · ${evidenceCopy}` : evidenceCopy;
          })()}
          {focus?.provider?.last_updated && focus?.remaining !== null
            ? ` · ${new Intl.DateTimeFormat(undefined, {
                dateStyle: 'short',
                timeStyle: 'short',
              }).format(new Date(focus.provider.last_updated))}`
            : ''}
        </div>
      </div>

      {showDetails('CAPACITY') && otherAccounts.length > 0 && (
        <div className={styles.accounts}>
          <div className={styles.sectionCaption}>{t('hud.capacity.otherAccounts')}</div>
          {otherAccounts.slice(0, 5).map((provider) => {
            const remaining = hudRemaining(provider, offline);
            return (
              <div className={styles.accountLine} key={`${provider.provider}:${provider.profile}`}>
                <span className={styles.accountIdentity}>
                  <Activity size={14} aria-hidden="true" />
                  <span>
                    {provider.provider}
                    {privacyMode ? '' : ` · ${provider.profile}`}
                  </span>
                </span>
                <span className={styles.smallTrack}>
                  {remaining !== null && <span style={{ width: `${remaining}%` }} />}
                </span>
                <strong>{hudPercentageFor(provider, offline)}</strong>
              </div>
            );
          })}
          {otherAccounts.length > 5 && (
            <span className={styles.evidence}>
              {t('hud.capacity.moreAccounts', { count: otherAccounts.length - 5 })}
            </span>
          )}
        </div>
      )}
    </>
  );
};
