import { useTranslation } from 'react-i18next';
import { providers, toggle, type Policy, type Target } from './library';
import styles from './Extensions.module.scss';

export function Distribution({
  targets,
  policy,
  change,
}: {
  targets: Target[];
  policy: Policy;
  change: (next: Policy) => void;
}) {
  const { t } = useTranslation();
  return (
    <div className={styles.stack}>
      <p>{t('extensions.excludedHint')}</p>
      <div className={styles.groups}>
        {providers.map((provider) => {
          const enabled = policy.providers.includes(provider);
          const profiles = targets.filter((p) => p.provider === provider);
          return (
            <fieldset key={provider} className={styles.provider}>
              <legend>
                <label>
                  <input
                    type="checkbox"
                    checked={enabled}
                    onChange={() =>
                      change({ ...policy, providers: toggle(policy.providers, provider) })
                    }
                  />
                  {provider}
                </label>
              </legend>
              <small>
                {t(
                  ['codex', 'claude'].includes(provider)
                    ? 'extensions.both'
                    : 'extensions.skillsOnly',
                )}
              </small>
              {profiles.length === 0 && <p>{t('extensions.noProfiles')}</p>}
              {profiles.map((p) => (
                <label key={p.id}>
                  <input
                    type="checkbox"
                    disabled={!enabled}
                    checked={enabled && !policy.excluded.includes(p.id)}
                    onChange={() => change({ ...policy, excluded: toggle(policy.excluded, p.id) })}
                  />
                  {p.name}
                </label>
              ))}
            </fieldset>
          );
        })}
      </div>
    </div>
  );
}
