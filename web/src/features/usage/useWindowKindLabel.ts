import { useTranslation } from 'react-i18next';
import { windowDurationMinutes, windowKindLabelKey } from './usageModel';

/** Localized name of a quota window, such as "5 horas" or "Semanal". */
export function useWindowKindLabel(): (kind: string) => string {
  const { t } = useTranslation();
  return (kind) => {
    const key = windowKindLabelKey(kind);
    if (key) return t(key);
    const minutes = windowDurationMinutes(kind);
    return minutes === null ? kind : t('usage.window.minutes', { count: minutes });
  };
}
