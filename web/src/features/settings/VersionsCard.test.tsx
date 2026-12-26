import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { SystemUpdates, useSystemUpdates } from './useSystemUpdates';

vi.mock('../../nexus/api', () => ({ nexus: {} }));

import { VersionsCard } from './VersionsCard';

const show = (info: Partial<SystemUpdates> | null, error = '') =>
  renderToStaticMarkup(
    React.createElement(VersionsCard, {
      updates: {
        info: info && { nexus_version: '1.0.0', maestro_available: false, ...info },
        checking: false,
        updating: false,
        result: null,
        error,
      } as ReturnType<typeof useSystemUpdates>,
    }),
  );

describe('VersionsCard', () => {
  it('says the version is current only when the server verified it', () => {
    expect(show({ nexus_update_status: 'up_to_date' })).toContain('versão mais recente');
    for (const info of [null, {}, { nexus_update_status: 'unavailable' as const }])
      expect(show(info)).not.toContain('versão mais recente');
    expect(show(null, 'sem rede')).toContain('sem rede');
  });

  it('offers the installer when there is one and the release page otherwise', () => {
    const update = {
      nexus_update_status: 'update_available' as const,
      nexus_update_available: true,
      nexus_latest_version: '1.1.0',
    };
    const installer = show({ ...update, nexus_installer_url: 'https://example.test/i' });
    expect(installer).toContain('Versão 1.1.0 disponível');
    expect(installer).toContain('Baixar instalador oficial');
    expect(show(update)).toContain('Ver versão oficial');
  });

  it('tells a new build of the same version apart from a new version', () => {
    const html = show({
      nexus_update_status: 'update_available',
      nexus_update_available: true,
      nexus_latest_version: '1.0.0',
      nexus_latest_sha: 'abcdef1234567890',
    });
    expect(html).toContain('Nova compilação desta versão disponível (abcdef12)');
  });

  it('does not offer to update a Maestro that is not installed', () => {
    const html = show({ maestro_available: false, maestro_version: 'unknown' });
    expect(html).toContain('Não encontrado neste computador');
    expect(html).not.toContain('Atualizar Maestro');
    expect(html).not.toContain('unknown');
  });
});
