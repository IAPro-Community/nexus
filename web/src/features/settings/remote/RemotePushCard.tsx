import React from 'react';
import { Bell } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert, Switch } from '../../../design-system';
import { usePushNotifications } from '../../../shared/usePushNotifications';
import styles from './RemoteAccess.module.scss';

export const RemotePushCard: React.FC = () => {
  const { t } = useTranslation();
  const push = usePushNotifications();
  return (
    <Card className={`nx-settings-card ${styles.card}`} data-tour="remote-push-card">
      <div className="nx-settings-card__title">
        <Bell size={17} aria-hidden="true" />
        <div>
          <strong>{t('settings.remote.push.title')}</strong>
          <small className={styles.wrap}>{t('settings.remote.push.subtitle')}</small>
        </div>
      </div>
      <div className={styles.action}>
        <p>
          {!push.supported
            ? t('settings.remote.push.unsupported')
            : push.subscribed
              ? t('settings.remote.push.on')
              : t('settings.remote.push.off')}
        </p>
        {push.supported && (
          <div className={styles.buttons}>
            {push.subscribed && (
              <Button onClick={() => void push.sendTest()} disabled={push.busy}>
                {t('settings.remote.push.test')}
              </Button>
            )}
            <Button
              onClick={() => void (push.subscribed ? push.disable() : push.enable())}
              disabled={push.busy}
            >
              {push.subscribed
                ? t('settings.remote.push.disable')
                : t('settings.remote.push.enable')}
            </Button>
          </div>
        )}
      </div>
      {push.supported && push.subscribed && (
        <Switch
          checked={push.showQuestion}
          onChange={(next) => void push.setShowQuestion(next)}
          label={t('settings.remote.push.showQuestion')}
          description={t('settings.remote.push.showQuestionHint')}
        />
      )}
      {push.supported && push.subscribed && push.canAnswer && (
        <Switch
          checked={push.answer}
          onChange={(next) => void push.setAnswer(next)}
          label={t('settings.remote.push.answer')}
          description={t('settings.remote.push.answerHint')}
        />
      )}
      {push.message && <InlineAlert tone="info">{push.message}</InlineAlert>}
    </Card>
  );
};
