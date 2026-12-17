// Locale-aware date/time formatting.
//
// `toLocaleTimeString()` without an argument follows the *browser* locale, not
// the app language: a pt-BR session in an en-US browser rendered
// "Atualizado: 2:36:59 PM". Every user-facing timestamp must pass the active
// language through here so the clock format matches the interface language.

const SUPPORTED: Record<string, string> = {
  'pt-BR': 'pt-BR',
  es: 'es',
  en: 'en',
};

/** Maps an i18next language tag to the Intl locale used for formatting. */
export function intlLocale(language?: string): string | undefined {
  const normalized = (language || '').trim().toLowerCase();
  if (normalized.startsWith('pt')) return SUPPORTED['pt-BR'];
  if (normalized.startsWith('es')) return SUPPORTED.es;
  if (normalized.startsWith('en')) return SUPPORTED.en;
  // Unknown language: fall back to the runtime default instead of inventing a
  // locale that the platform may not support.
  return undefined;
}

const toDate = (value: Date | string | number | null | undefined): Date | null => {
  if (value === null || value === undefined || value === '') return null;
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
};

/** Formats only the clock (e.g. "14:36:59" in pt-BR, "2:36:59 PM" in en). */
export function formatLocaleTime(
  value: Date | string | number | null | undefined,
  language?: string,
  options: Intl.DateTimeFormatOptions = { hour: '2-digit', minute: '2-digit', second: '2-digit' },
): string {
  const date = toDate(value);
  if (!date) return '';
  return new Intl.DateTimeFormat(intlLocale(language), options).format(date);
}

/** Formats date and time (e.g. "16/12/2026, 14:36"). */
export function formatLocaleDateTime(
  value: Date | string | number | null | undefined,
  language?: string,
  options: Intl.DateTimeFormatOptions = { dateStyle: 'short', timeStyle: 'short' },
): string {
  return formatLocaleTime(value, language, options);
}
