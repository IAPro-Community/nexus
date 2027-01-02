import { useTranslation } from 'react-i18next';
import { PaceTrack } from './ManagerCharts';
import styles from './ManagerPaceLegend.module.scss';

const sections = [
  { id: 'columns', items: ['account', 'person', 'usage', 'renews', 'status'] },
  { id: 'limits', items: ['short', 'week'] },
  { id: 'statuses', items: ['ok', 'fast', 'low', 'limited', 'target', 'stale', 'login'] },
] as const;

/** How to read the bars, always visible; every term is one click away. */
export function ManagerPaceLegend({ columns = false }: { columns?: boolean }) {
  const { t } = useTranslation();
  return (
    <section className={styles.legend} aria-label={t('manager.portal.guide.title')}>
      <ul>
        <li>
          <span className={styles.sample} aria-hidden="true">
            <PaceTrack used={45} elapsed={null} />
          </span>
          {t('manager.portal.guide.bar')}
        </li>
        <li>
          <span className={styles.mark} aria-hidden="true" />
          {t('manager.portal.guide.mark')}
        </li>
        <li>
          <span className={styles.sample} aria-hidden="true">
            <PaceTrack used={35} elapsed={70} />
          </span>
          {t('manager.portal.guide.slack')}
        </li>
        <li>
          <span className={styles.sample} aria-hidden="true">
            <PaceTrack used={75} elapsed={40} attention />
          </span>
          {t('manager.portal.guide.fast')}
        </li>
      </ul>
      <details>
        <summary>{t('manager.portal.guide.more')}</summary>
        <div>
          {sections
            .filter(({ id }) => columns || id !== 'columns')
            .map(({ id, items }) => (
              <section key={id}>
                <h3>{t(`manager.portal.guide.${id}.title`)}</h3>
                <dl>
                  {items.map((item) => (
                    <div key={item}>
                      <dt>{t(`manager.portal.guide.${id}.${item}.name`)}</dt>
                      <dd>{t(`manager.portal.guide.${id}.${item}.text`)}</dd>
                    </div>
                  ))}
                </dl>
              </section>
            ))}
        </div>
      </details>
    </section>
  );
}
