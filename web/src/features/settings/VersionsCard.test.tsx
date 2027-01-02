import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { SystemUpdates, useSystemUpdates } from './useSystemUpdates';

vi.mock('../../nexus/api', () => ({ nexus: {} }));

import { MaestroUpdateNotice } from './MaestroUpdateNotice';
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

  it('offers to install Maestro only where npm can do it', () => {
    const missing = {
      maestro_available: false,
      maestro_version: 'unknown',
      maestro_version_status: 'missing' as const,
    };
    const installable = show({ ...missing, maestro_installable: true });
    expect(installable).toContain('Não encontrado neste computador');
    expect(installable).toContain('Instalar Maestro');
    expect(installable).not.toContain('Atualizar Maestro');
    expect(installable).not.toContain('unknown');

    const withoutNpm = show({ ...missing, maestro_installable: false });
    expect(withoutNpm).toContain('Instale o Node.js');
    expect(withoutNpm).not.toContain('Instalar Maestro');
  });

  it('says which version an old Maestro needs to reach', () => {
    const html = show({
      maestro_available: false,
      maestro_installable: true,
      maestro_version: '1.1.1',
      maestro_version_status: 'incompatible',
      maestro_minimum_version: '1.2.0',
    });
    expect(html).toContain('Maestro 1.1.1');
    expect(html).toContain('precisa da 1.2.0 ou mais nova');
    expect(html).toContain('Atualizar Maestro');
  });

  it('shows a failed install as a failure, with its reason', () => {
    const html = renderToStaticMarkup(
      React.createElement(MaestroUpdateNotice, {
        result: {
          nexus_updated: false,
          nexus_version: '1.1.0',
          maestro_updated: false,
          maestro_version: '',
          maestro_error: 'install_failed',
          maestro_error_detail: 'npm error EACCES',
        },
      }),
    );
    expect(html).toContain('O Maestro não foi instalado');
    expect(html).toContain('npm error EACCES');
    expect(html).not.toContain('já está');
  });
});
