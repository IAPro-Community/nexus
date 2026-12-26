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
const ANSWER_KEY = 'iapro:nexus:push-answer:v1';
const PUSH_AUTO_RESTORE_KEY = 'iapro:nexus:push-auto-restore:v1';
// A worker that never installs would leave `ready` pending for good.
const WORKER_WAIT_MS = 30_000;

// A subscription only works with the key it was created for.
function madeForKey(subscription: PushSubscription, publicKey: string): boolean {
  const used = subscription.options?.applicationServerKey;
  if (!used) return true;
  const expected = vapidKeyBytes(publicKey);
  const actual = new Uint8Array(used);
  return actual.length === expected.length && actual.every((byte, i) => byte === expected[i]);
}

async function currentSubscription(
  registration: ServiceWorkerRegistration,
  publicKey: string,
  createIfMissing = false,
): Promise<PushSubscription | null> {
  const existing = await registration.pushManager.getSubscription();
  if (!existing) {
    if (!createIfMissing || Notification.permission !== 'granted' || !publicKey) return null;
    return registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: vapidKeyBytes(publicKey),
    });
  }
  if (!publicKey || madeForKey(existing, publicKey)) return existing;
  await existing.unsubscribe();
  if (Notification.permission !== 'granted') return null;
  return registration.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: vapidKeyBytes(publicKey),
  });
}

interface NoticeChoices {
  showQuestion: boolean;
  /** Yes and No on the notice. Never without the question itself. */
  answer: boolean;
}

function readChoices(): NoticeChoices {
  try {
    const showQuestion = window.localStorage.getItem(QUESTION_KEY) === 'true';
    return {
      showQuestion,
      answer: showQuestion && window.localStorage.getItem(ANSWER_KEY) === 'true',
    };
  } catch {
    return { showQuestion: false, answer: false };
  }
}

/** Safari shows no buttons on web notices, so the choice would do nothing. */
function noticeButtonsSupported(): boolean {
  if (typeof Notification === 'undefined') return false;
  return ((Notification as unknown as { maxActions?: number }).maxActions ?? 0) >= 2;
}

function readPushAutoRestore(): boolean {
  try {
    return window.localStorage.getItem(PUSH_AUTO_RESTORE_KEY) === 'true';
  } catch {
    return false;
  }
}

function writePushAutoRestore(enabled: boolean): void {
  try {
    if (enabled) window.localStorage.setItem(PUSH_AUTO_RESTORE_KEY, 'true');
    else window.localStorage.removeItem(PUSH_AUTO_RESTORE_KEY);
  } catch {
    // Push remains usable even when the browser blocks local storage.
  }
}

async function waitForPushRegistration(
  pushSupported: boolean,
): Promise<ServiceWorkerRegistration | null> {
  if (!pushSupported) return null;
  let timer: number | undefined;
  try {
    return await Promise.race([
      navigator.serviceWorker.ready,
      new Promise<null>((resolve) => {
        timer = window.setTimeout(() => resolve(null), WORKER_WAIT_MS);
      }),
    ]);
  } catch {
    return null;
  } finally {
    window.clearTimeout(timer);
  }
}

async function syncCurrentPushSubscription(language: string): Promise<void> {
  if (typeof Notification === 'undefined' || Notification.permission !== 'granted') return;
  const info = await nexus.pushState().catch(() => null);
  if (!info) return;
  const registration = await waitForPushRegistration(
    typeof window !== 'undefined' &&
      'serviceWorker' in navigator &&
      typeof window.PushManager !== 'undefined',
  );
  if (!registration) return;
  const subscription = await currentSubscription(
    registration,
    info.public_key,
    readPushAutoRestore(),
  ).catch(() => null);
  if (!subscription) return;
  const { p256dh, auth } = subscription.toJSON().keys ?? {};
  if (!p256dh || !auth) return;
  const choices = readChoices();
  const registered = await nexus
    .subscribePush({
      endpoint: subscription.endpoint,
      keys: { p256dh, auth },
      language,
      include_question: choices.showQuestion,
      answer_from_notice: choices.answer,
    })
    .then(() => true)
    .catch(() => false);
  if (registered) writePushAutoRestore(true);
}

/** Keep the server's endpoint in sync from the authenticated app shell. */
export function usePushSubscriptionChangeListener(): void {
  const { i18n } = useTranslation();
  const language = i18n.language;

  useEffect(() => {
    if (
      typeof window === 'undefined' ||
      !('serviceWorker' in navigator) ||
      typeof window.PushManager === 'undefined'
    ) {
      return;
    }
    const serviceWorker = navigator.serviceWorker;
    if (typeof serviceWorker.addEventListener !== 'function') return;
    void syncCurrentPushSubscription(language);
    const onMessage = (event: MessageEvent) => {
      if (event.data?.type === 'nexus:push-subscription-changed') {
        void syncCurrentPushSubscription(language);
      }
    };
    serviceWorker.addEventListener('message', onMessage);
    return () => serviceWorker.removeEventListener('message', onMessage);
  }, [language]);
}

/** Notifications of the browser this page is open in. */
export function usePushNotifications() {
  const { t, i18n } = useTranslation();
  const [choices, setChoicesState] = useState(readChoices);
  const [pushInfo, setPushInfo] = useState<PushState | null>(null);
  const [pushSubscribed, setPushSubscribed] = useState(false);
  const [pushBusy, setPushBusy] = useState(false);
  const [pushMessage, setPushMessage] = useState('');
  const pushSupported =
    typeof window !== 'undefined' &&
    'serviceWorker' in navigator &&
    typeof window.PushManager !== 'undefined';

  const pushRegistration = useCallback(async (): Promise<ServiceWorkerRegistration | null> => {
    return waitForPushRegistration(pushSupported);
  }, [pushSupported]);

  const language = i18n.language;
  const register = useCallback(
    async (subscription: PushSubscription, wanted: NoticeChoices) => {
      const { p256dh, auth } = subscription.toJSON().keys ?? {};
      if (!p256dh || !auth) throw new Error('subscription keys missing');
      await nexus.subscribePush({
        endpoint: subscription.endpoint,
        keys: { p256dh, auth },
        language,
        include_question: wanted.showQuestion,
        answer_from_notice: wanted.answer,
      });
    },
    [language],
  );

  // "On" is what the computer confirms, not what this browser remembers: its
  // list can lose a device and its key can change. Saving again is idempotent.
  const loadPush = useCallback(async () => {
    let info: PushState;
    try {
      info = await nexus.pushState();
    } catch {
      setPushInfo(null);
      return;
    }
    setPushInfo(info);
    try {
      const registration = await pushRegistration();
      const subscription = registration
        ? await currentSubscription(registration, info.public_key)
        : null;
      if (subscription) await register(subscription, readChoices());
      setPushSubscribed(Boolean(subscription));
    } catch {
      setPushSubscribed(false);
    }
  }, [pushRegistration, register]);

  useEffect(() => {
    void loadPush();
  }, [loadPush]);

  // The lock screen text is written by the computer, so it must know the choice.
  const setChoices = useCallback(
    async (next: NoticeChoices) => {
      setPushBusy(true);
      setPushMessage('');
      try {
        const registration = await pushRegistration();
        const subscription = await registration?.pushManager.getSubscription();
        if (subscription) await register(subscription, next);
        window.localStorage.setItem(QUESTION_KEY, String(next.showQuestion));
        window.localStorage.setItem(ANSWER_KEY, String(next.answer));
        setChoicesState(next);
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
        (await currentSubscription(registration, publicKey)) ??
        (await registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: vapidKeyBytes(publicKey),
        }));
      await register(subscription, choices);
      writePushAutoRestore(true);
      setPushSubscribed(true);
      setPushMessage(t('settings.remote.push.enabled'));
      await loadPush();
    } catch {
      setPushMessage(t('settings.remote.push.error'));
    } finally {
      setPushBusy(false);
    }
  }, [pushBusy, pushInfo, pushRegistration, register, choices, loadPush, t]);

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
      writePushAutoRestore(false);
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
          : result.delivered === 0
            ? t('settings.remote.push.refused')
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
    showQuestion: choices.showQuestion,
    setShowQuestion: (next: boolean) =>
      setChoices({ showQuestion: next, answer: next && choices.answer }),
    /** Connect owns the notices of its phones, and a viewer cannot answer. */
    canAnswer:
      noticeButtonsSupported() &&
      pushInfo?.role !== 'viewer' &&
      pushInfo?.connect_subscribed !== true,
    answer: choices.answer,
    setAnswer: (next: boolean) =>
      setChoices({ showQuestion: next || choices.showQuestion, answer: next }),
    supported: pushSupported,
    subscribed: pushSubscribed,
    busy: pushBusy,
    message: pushMessage,
    enable: enablePush,
    disable: disablePush,
    sendTest: sendPushTest,
  };
}
