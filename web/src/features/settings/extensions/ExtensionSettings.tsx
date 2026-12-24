import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RefreshCw, Undo2 } from 'lucide-react';
import { NexusRequestError } from '../../../api';
import { Badge, Button, Card, InlineAlert, Segmented, Switch } from '../../../design-system';
import { Distribution } from './Distribution';
import { PackageList } from './PackageList';
import { SyncResults } from './SyncResults';
import {
  libraryRequest,
  participating,
  ready,
  type Operation,
  type Policy,
  type View,
} from './library';
import styles from './Extensions.module.scss';

export function ExtensionSettings() {
  const { t, i18n } = useTranslation();
  const [section, setSection] = useState('library');
  const [view, setView] = useState<View>();
  const [draft, setDraft] = useState<Policy>();
  const [preview, setPreview] = useState<{ operation: Operation; view: View }>();
  const [busy, setBusy] = useState(true);
  const [result, setResult] = useState('');
  const [error, setError] = useState('');
  const run = useCallback(async (operation?: Operation, token?: string) => {
    setError('');
    setResult('');
    setBusy(true);
    try {
      const next = await libraryRequest(operation, token);
      if (operation && !token) {
        if (!next.token) throw new Error();
        setPreview({ operation, view: next });
      } else {
        setView(next);
        setDraft(next.policy);
        setPreview(undefined);
        if (operation) {
          setSection('sync');
          setResult(next.actions.every(ready) ? 'complete' : 'partial');
        }
      }
    } catch (e) {
      setPreview(undefined);
      setError(
        e instanceof NexusRequestError && e.status === 403
          ? 'localOnly'
          : e instanceof NexusRequestError && e.status === 409
            ? 'stale'
            : 'error',
      );
    } finally {
      setBusy(false);
    }
  }, []);
  useEffect(() => {
    void run();
  }, [run]);
  const num = new Intl.NumberFormat(i18n.language);
  const dirty = draft && view && JSON.stringify(view.policy) !== JSON.stringify(draft);
  const choices = Object.keys(draft?.items ?? {}).length;
  const count = view && draft ? view.targets.filter((p) => participating(draft, p)).length : 0;
  const review = preview?.view;
  const warnings = view?.warnings ?? [];
  // Refresh external installs only while this library is visible and idle.
  useEffect(() => {
    if (!view || busy || dirty || preview || error) return;
    let active = true;
    const timer = window.setInterval(() => {
      if (document.visibilityState !== 'visible') return;
      void libraryRequest()
        .then((next) => {
          if (active) {
            setView(next);
            setDraft(next.policy);
          }
        })
        .catch(() => {
          if (active) setError('error');
        });
    }, 120000);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [view, busy, dirty, preview, error]);
  return (
    <section className={styles.root} data-tour="extension-library" aria-busy={busy}>
      <Card className={styles.stack}>
        <header className={styles.line}>
          <h2>{t('extensions.title')}</h2>
          <Button disabled={busy || Boolean(preview) || Boolean(dirty)} onClick={() => void run()}>
            <RefreshCw size={15} aria-hidden="true" />
            {t('extensions.refresh')}
          </Button>
        </header>
        <p>{t('extensions.intro')}</p>
        {error && <InlineAlert tone="danger">{t('extensions.' + error)}</InlineAlert>}
        {result && (
          <InlineAlert tone={result === 'complete' ? 'success' : 'warning'}>
            {t('extensions.' + result)}
          </InlineAlert>
        )}
        {busy && <p role="status">{t('extensions.loading')}</p>}
        {view && draft && (
          <>
            <div className={styles.line}>
              <Badge>
                {t('extensions.selection', {
                  items: num.format(choices),
                  profiles: num.format(count),
                })}
              </Badge>
              <Badge tone={draft.automatic ? 'success' : 'default'}>
                {t(draft.automatic ? 'extensions.autoOn' : 'extensions.manual')}
              </Badge>
            </div>
            {warnings.length > 0 && (
              <details>
                <summary>
                  {t('extensions.skipped', { total: num.format(warnings.length) })}
                </summary>
                {warnings.map((w, index) => (
                  <p key={w + index}>{w}</p>
                ))}
              </details>
            )}
            {review && preview ? (
              <>
                <h3>{t('extensions.review')}</h3>
                <p>{t('extensions.reviewHint')}</p>
                <p>
                  {t('extensions.selection', {
                    items: num.format(Object.keys(review.policy.items).length),
                    profiles: num.format(
                      review.targets.filter((p) => participating(review.policy, p)).length,
                    ),
                  })}
                </p>
                <div className={styles.line}>
                  <Button disabled={busy} onClick={() => setPreview(undefined)}>
                    {t('extensions.back')}
                  </Button>
                  <Button
                    disabled={busy}
                    tone="brand"
                    onClick={() => void run(preview.operation, review.token)}
                  >
                    {t('extensions.apply')}
                  </Button>
                </div>
                <SyncResults view={review} />
              </>
            ) : (
              <>
                <fieldset className={styles.editor} disabled={busy}>
                  <Switch
                    label={t('extensions.automatic')}
                    description={t('extensions.automaticHint')}
                    checked={draft.automatic}
                    onChange={(automatic) => setDraft({ ...draft, automatic })}
                  />
                </fieldset>
                <div className={styles.line}>
                  <Button
                    tone="brand"
                    disabled={busy || (!dirty && !choices && !view.actions.length)}
                    onClick={() =>
                      void run(
                        dirty
                          ? { operation: 'save', policy: draft, revision: view.revision }
                          : { operation: 'sync', revision: view.revision },
                      )
                    }
                  >
                    {t(dirty ? 'extensions.preview' : 'extensions.synchronize')}
                  </Button>
                  {dirty && (
                    <Button disabled={busy} onClick={() => setDraft(view.policy)}>
                      {t('extensions.discard')}
                    </Button>
                  )}
                </div>
                <fieldset className={styles.editor} disabled={busy}>
                  <Segmented
                    ariaLabel={t('extensions.title')}
                    value={section}
                    onChange={setSection}
                    options={['library', 'distribution', 'sync', 'history'].map((value) => ({
                      value,
                      label: t('extensions.' + value),
                    }))}
                  />
                  {section === 'library' && (
                    <PackageList view={view} policy={draft} change={setDraft} />
                  )}
                  {section === 'distribution' && (
                    <Distribution targets={view.targets} policy={draft} change={setDraft} />
                  )}
                  {section === 'sync' && <SyncResults view={view} />}
                  {section === 'history' && (
                    <>
                      {view.canRollback && (
                        <Button
                          disabled={Boolean(dirty)}
                          onClick={() =>
                            void run({ operation: 'rollback', revision: view.revision })
                          }
                        >
                          <Undo2 size={15} aria-hidden="true" />
                          {t('extensions.rollback')}
                        </Button>
                      )}
                      {!view.history.length && <p>{t('extensions.noHistory')}</p>}
                      {view.history.map((event, index) => (
                        <div key={event.at + index} className={styles.package}>
                          <strong>{t('extensions.operations.' + event.operation)}</strong>
                          <time dateTime={event.at}>
                            {new Intl.DateTimeFormat(i18n.language, {
                              dateStyle: 'short',
                              timeStyle: 'short',
                            }).format(new Date(event.at))}
                          </time>
                          <p>
                            {t('extensions.event', {
                              revision: num.format(event.revision),
                              changes: num.format(event.changes),
                              pending: num.format(event.pending),
                            })}
                          </p>
                        </div>
                      ))}
                    </>
                  )}
                </fieldset>
              </>
            )}
          </>
        )}
      </Card>
    </section>
  );
}
