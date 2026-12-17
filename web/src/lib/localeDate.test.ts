import { describe, expect, it } from 'vitest';
import { formatLocaleDateTime, formatLocaleTime, intlLocale } from './localeDate';

describe('localeDate', () => {
  it('maps i18next language tags to Intl locales', () => {
    expect(intlLocale('pt-BR')).toBe('pt-BR');
    expect(intlLocale('pt')).toBe('pt-BR');
    expect(intlLocale('es-MX')).toBe('es');
    expect(intlLocale('en-US')).toBe('en');
    expect(intlLocale('')).toBeUndefined();
    expect(intlLocale(undefined)).toBeUndefined();
  });

  it('formats the clock in the app language, not the browser locale', () => {
    const value = new Date('2026-12-16T14:36:59Z');
    const pt = formatLocaleTime(value, 'pt-BR');
    const en = formatLocaleTime(value, 'en');
    expect(pt).toMatch(/\d{1,2}:\d{2}/);
    expect(pt).not.toMatch(/AM|PM/);
    expect(en).toMatch(/\d{1,2}:\d{2}/);
  });

  it('never renders an invalid date', () => {
    expect(formatLocaleTime('not a date', 'pt-BR')).toBe('');
    expect(formatLocaleDateTime('unknown', 'pt-BR')).toBe('');
    expect(formatLocaleTime(null, 'pt-BR')).toBe('');
    expect(formatLocaleTime(undefined, 'pt-BR')).toBe('');
  });

  it('formats a full timestamp with the requested style', () => {
    const formatted = formatLocaleDateTime(new Date('2026-12-16T14:36:59Z'), 'pt-BR');
    expect(formatted).toMatch(/\d{1,2}\/\d{1,2}\/\d{2,4}/);
  });
});
