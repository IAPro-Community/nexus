import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexProjectChoices } from './nexV2Client';
import { authedFetch } from './nexTransport';
import styles from './NexAttentionTab.module.scss';

type Preview = { project: string; browser: string; ticket: string; title: string; url: string };
export type ResearchPage = Omit<Preview, 'browser' | 'ticket'> & {
  text: string;
  date: number;
  truncated: boolean;
};
type Step = 'idle' | 'loading' | 'projects' | 'sessions' | 'preview' | 'unavailable';

async function post(
  operation: string,
  project: string,
  browser?: string,
  ticket?: string,
  signal?: AbortSignal,
) {
  const response = await authedFetch('/api/v1/nex/research', {
    method: 'POST',
    includeJson: true,
    retryAuth: false,
    redirect: 'error',
    signal,
    body: JSON.stringify({ operation, project_id: project, browser_id: browser, ticket }),
  });
  if (response.status !== 200) throw Error();
  return (await response.json()) as Record<string, unknown>;
}
export default function NexResearchPicker({
  projectId,
  onPage,
}: {
  projectId: string;
  onPage: (page: ResearchPage) => void;
}) {
  const { t } = useTranslation('nexSources');
  const [step, setStep] = useState<Step>('idle');
  const [projects, setProjects] = useState<Awaited<ReturnType<typeof nexProjectChoices>>>([]);
  const [sessions, setSessions] = useState<string[]>([]);
  const [project, setProject] = useState(projectId);
  const [preview, setPreview] = useState<Preview>();
  const active = useRef<AbortController | null>(null);
  const pending = useRef<Preview | null>(null);
  function revoke() {
    active.current?.abort();
    const p = pending.current;
    pending.current = null;
    if (p) void post('cancel', p.project, p.browser, p.ticket).catch(() => undefined);
  }
  useEffect(() => revoke, []);
  function cancel() {
    revoke();
    setProjects([]);
    setSessions([]);
    setPreview(undefined);
    setStep('idle');
  }
  async function run(work: (signal: AbortSignal) => Promise<Step>) {
    active.current?.abort();
    const controller = new AbortController();
    active.current = controller;
    setStep('loading');
    try {
      const next = await work(controller.signal);
      if (!controller.signal.aborted) setStep(next);
    } catch {
      if (!controller.signal.aborted) setStep('unavailable');
    }
  }
  function list(id: string) {
    void run(async (signal) => {
      if (!id) {
        const choices = await nexProjectChoices();
        signal.throwIfAborted();
        setProjects(choices);
        return choices.length ? 'projects' : 'unavailable';
      }
      const { sessions: ids } = await post('list', id, undefined, undefined, signal);
      signal.throwIfAborted();
      if (
        !Array.isArray(ids) ||
        !ids.length ||
        !ids.every((x) => typeof x === 'string' && x.length === 32)
      )
        throw Error();
      setSessions(ids);
      setProject(id);
      return 'sessions';
    });
  }
  function inspect(browser: string) {
    void run(async (signal) => {
      const { title, url, ticket } = await post('preview', project, browser, undefined, signal);
      signal.throwIfAborted();
      if (
        typeof title !== 'string' ||
        typeof url !== 'string' ||
        typeof ticket !== 'string' ||
        !ticket ||
        !url.startsWith('https://')
      )
        throw Error();
      pending.current = { title, url, ticket, project, browser };
      setPreview(pending.current);
      return 'preview';
    });
  }
  function read(p: Preview) {
    void run(async (signal) => {
      const { title, url, text, truncated, captured_at, untrusted } = await post(
        'read',
        p.project,
        p.browser,
        p.ticket,
        signal,
      );
      signal.throwIfAborted();
      if (
        title !== p.title ||
        url !== p.url ||
        typeof text !== 'string' ||
        !text.trim() ||
        text.length > 12000 ||
        typeof truncated !== 'boolean' ||
        untrusted !== true ||
        typeof captured_at !== 'string' ||
        !Number.isFinite(Date.parse(captured_at))
      )
        throw Error();
      pending.current = null;
      onPage({ project: p.project, title, url, text, truncated, date: Date.parse(captured_at) });
      return 'idle';
    });
  }
  if (step === 'idle')
    return (
      <button
        type="button"
        className={styles.secondaryBtn}
        data-tour="nex-research"
        onClick={() => list(projectId)}
      >
        {t('browser')}
      </button>
    );
  return (
    <div className={styles.group} data-research={step}>
      {step === 'projects' &&
        projects.map((p) => (
          <button
            type="button"
            key={p.id}
            className={styles.secondaryBtn}
            onClick={() => list(p.id)}
          >
            <bdi>{p.name}</bdi>
          </button>
        ))}
      {step === 'sessions' &&
        sessions.map((id, index) => (
          <button
            type="button"
            key={id}
            className={styles.secondaryBtn}
            onClick={() => inspect(id)}
          >
            {t('inspect', { number: index + 1 })}
          </button>
        ))}
      {step === 'preview' && preview && (
        <>
          <bdi>{preview.title}</bdi>
          <bdi>{preview.url}</bdi>
          <span>{t('disclosure')}</span>
          <button type="button" className={styles.primaryBtn} onClick={() => read(preview)}>
            {t('readOnce')}
          </button>
        </>
      )}
      {(step === 'loading' || step === 'unavailable') && <span role="status">{t(step)}</span>}
      <button type="button" className={styles.secondaryBtn} onClick={cancel}>
        {t('cancelResearch')}
      </button>
    </div>
  );
}
