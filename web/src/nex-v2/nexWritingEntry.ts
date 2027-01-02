import i18n from './i18n';

// Keep the editor and its full catalog out of the HUD startup bundle.
for (const [locale, open] of Object.entries({ 'pt-BR': 'Escrita', en: 'Writing', es: 'Redacción' }))
  i18n.addResourceBundle(locale, 'nexWriting', { open });
