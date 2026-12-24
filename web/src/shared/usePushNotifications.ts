import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../nexus/api';
import type { PushState } from '../nexus/api';

// PushManager.applicationServerKey wants raw bytes; the server hands out the
// uncompressed P-256 VAPID key as base64url.
const vapidKeyBytes = (base64url: string): Uint8Array<ArrayBuffer> => {
  const padded = base64url.replace(/-/g, '+').replace(/_/g, '/');
  const raw = atob(padded + '='.repeat((4 - (padded.length % 4)) % 4));
  const bytes = new Uint8Array(new ArrayBuffer(raw.length));
  for (let i = 0; i < raw.length; i += 1) bytes[i] = raw.charCodeAt(i);
  return bytes;
};

const QUESTION_KEY = 'iapro:nexus:push-question:v1';

function readShowQuestion(): boolean {
  try {
    return window.localStorage.getItem(QUESTION_KEY) === 'true';
  } catch {
    return false;
  }
}

/** Notifications of the browser this page is open in. */
export function usePushNotifications() {
  const { t, i18n } = useTranslation();
  const [showQuestion, setShowQuestionState] = useState(readShowQuestion);
  const [pushInfo, setPushInfo] = useState<PushState | null>(null);
  const [pushSubscribed, setPushSubscribed] = useState(false);
  const [pushBusy, setPushBusy] = useState(false);
  const [pushMessage, setPushMessage] = useState('');
  const pushSupported =
    typeof window !== 'undefined' &&
    'serviceWorker' in navigator &&
    typeof window.PushManager !== 'undefined';

  const pushRegistration = useCallback(async (): Promise<ServiceWorkerRegistration | null> => {
    if (!pushSupported) return null;
    try {
      return await navigator.serviceWorker.ready;
    } catch {
      return null;
    }
  }, [pushSupported]);

  const loadPush = useCallback(async () => {
    try {
      setPushInfo(await nexus.pushState());
    } catch {
      setPushInfo(null);
      return;
    }
    const registration = await pushRegistration();
    if (!registration) {
      setPushSubscribed(false);
      return;
    }
    const existing = await registration.pushManager.getSubscription();
    setPushSubscribed(Boolean(existing));
  }, [pushRegistration]);

  useEffect(() => {
    void loadPush();
  }, [loadPush]);

  const language = i18n.language;
  const register = useCallback(
    async (subscription: PushSubscription, includeQuestion: boolean) => {
      const { p256dh, auth } = subscription.toJSON().keys ?? {};
      if (!p256dh || !auth) throw new Error('subscription keys missing');
      await nexus.subscribePush({
        endpoint: subscription.endpoint,
        keys: { p256dh, auth },
        language,
        include_question: includeQuestion,
      });
    },
    [language],
  );

  // The lock screen text is written by the computer, so it must know the choice.
  const setShowQuestion = useCallback(
    async (next: boolean) => {
      setPushBusy(true);
      setPushMessage('');
      try {
        const registration = await pushRegistration();
        const subscription = await registration?.pushManager.getSubscription();
        if (subscription) await register(subscription, next);
        window.localStorage.setItem(QUESTION_KEY, String(next));
        setShowQuestionState(next);
      } catch {
        setPushMessage(t('settings.remote.push.error'));
      } finally {
        setPushBusy(false);
      }
    },
    [pushRegistration, register, t],
  );

  const enablePush = useCallback(async () => {
    if (pushBusy) return;
    const publicKey = pushInfo?.public_key;
    if (!publicKey) {
      setPushMessage(t('settings.remote.push.unavailable'));
      return;
    }
    setPushBusy(true);
    setPushMessage('');
    try {
      const permission = await Notification.requestPermission();
      if (permission !== 'granted') {
        setPushMessage(t('settings.remote.push.blocked'));
        return;
      }
      const registration = await pushRegistration();
      if (!registration) {
        setPushMessage(t('settings.remote.push.unsupported'));
        return;
      }
      const subscription =
        (await registration.pushManager.getSubscription()) ??
        (await registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: vapidKeyBytes(publicKey),
        }));
      await register(subscription, showQuestion);
      setPushSubscribed(true);
      setPushMessage(t('settings.remote.push.enabled'));
      await loadPush();
    } catch {
      setPushMessage(t('settings.remote.push.error'));
    } finally {
      setPushBusy(false);
    }
  }, [pushBusy, pushInfo, pushRegistration, register, showQuestion, loadPush, t]);

  const disablePush = useCallback(async () => {
    if (pushBusy) return;
    setPushBusy(true);
    setPushMessage('');
    try {
      const registration = await pushRegistration();
      const subscription = await registration?.pushManager.getSubscription();
      if (subscription) {
        await nexus.unsubscribePush(subscription.endpoint).catch(() => undefined);
        await subscription.unsubscribe();
      }
      setPushSubscribed(false);
      setPushMessage(t('settings.remote.push.disabled'));
      await loadPush();
    } catch {
      setPushMessage(t('settings.remote.push.error'));
    } finally {
      setPushBusy(false);
    }
  }, [pushBusy, pushRegistration, loadPush, t]);

  const sendPushTest = useCallback(async () => {
    if (pushBusy) return;
    setPushBusy(true);
    setPushMessage('');
    try {
      const result = await nexus.sendPushTest();
      setPushMessage(
        result.attempted === 0
          ? t('settings.remote.push.noSubscribers')
          : t('settings.remote.push.testSent', {
              count: result.delivered,
            }),
      );
    } catch {
      setPushMessage(t('settings.remote.push.error'));
    } finally {
      setPushBusy(false);
    }
  }, [pushBusy, t]);

  return {
    /** Null until the computer answered. */
    info: pushInfo,
    showQuestion,
    setShowQuestion,
    supported: pushSupported,
    subscribed: pushSubscribed,
    busy: pushBusy,
    message: pushMessage,
    enable: enablePush,
    disable: disablePush,
    sendTest: sendPushTest,
  };
}
