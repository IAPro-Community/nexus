import { useTranslation } from 'react-i18next';
import { formatOpenedAgo } from '../../shared/relativeTime';
import type { AccountGlance } from './accountGlance';

/** Says a reading in words. Not knowing is said, never shown as a number. */
export function useQuotaText() {
  const { t, i18n } = useTranslation();
  return (glance: AccountGlance | undefined): string => {
    if (!glance) return t('quotaGlance.unknown');
    if (glance.status === 'signIn') return t('quotaGlance.signIn');
    const read = glance.readAt
      ? t('quotaGlance.read', { when: formatOpenedAgo(glance.readAt, i18n.language, '') })
      : '';
    if (glance.unlimited) return [t('quotaGlance.unlimited'), read].filter(Boolean).join(' · ');
    if (glance.remaining === null) return t('quotaGlance.unknown');
    const percent = new Intl.NumberFormat(i18n.language, {
      style: 'percent',
      maximumFractionDigits: 0,
    }).format(glance.remaining / 100);
    const window = glance.meter?.windowKey ? t(glance.meter.windowKey) : glance.meter?.label;
    return [
      window ? t('quotaGlance.leftIn', { percent, window }) : t('quotaGlance.left', { percent }),
      glance.resetTime
        ? t('quotaGlance.reset', { when: formatOpenedAgo(glance.resetTime, i18n.language, '') })
        : '',
      read,
    ]
      .filter(Boolean)
      .join(' · ');
  };
}
