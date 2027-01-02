import React, { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { Select } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { agentLabel } from '../../../shared/runtimeAgent';
import type { ToolConversation, ToolFolder, TypedAgentAccount } from '../../../types';
import {
  chooseAccount,
  chosenConversation,
  isFull,
  toggleConversation,
  type ToolSelection,
} from './toolImportModel';
import styles from './ToolImport.module.scss';

export const ToolImportConversation: React.FC<{
  folder: ToolFolder;
  conversation: ToolConversation;
  selection: ToolSelection;
  disabled: boolean;
  onChange: (next: ToolSelection) => void;
}> = ({ folder, conversation, selection, disabled, onChange }) => {
  const { t, i18n } = useTranslation();
  const reason = useId();
  const chosen = chosenConversation(selection, conversation);
  const accounts = asArray<TypedAgentAccount>(conversation.accounts);
  const title = conversation.title || t('toolImport.untitled');
  const when = new Date(conversation.updated_at);
  return (
    <li className={styles.conversation} data-conversation>
      <label className={styles.row}>
        <input
          type="checkbox"
          checked={Boolean(chosen)}
          disabled={disabled || Boolean(conversation.blocked) || (!chosen && isFull(selection))}
          aria-describedby={conversation.blocked ? reason : undefined}
          onChange={() => onChange(toggleConversation(selection, folder, conversation))}
        />
        <span className={styles.talk}>
          <span>{title}</span>
          <small>
            {agentLabel(conversation.provider)}
            {' · '}
            <time dateTime={conversation.updated_at}>
              {new Intl.DateTimeFormat(i18n.language, {
                dateStyle: 'medium',
                timeStyle: 'short',
              }).format(when)}
            </time>
          </small>
        </span>
      </label>
      {conversation.blocked ? (
        <p id={reason} className={styles.reason}>
          {t(`apiErrors.${conversation.blocked}`)}
        </p>
      ) : null}
      {chosen ? (
        <Select
          className={styles.account}
          aria-label={t('toolImport.accountFor', { title })}
          value={chosen.profile}
          disabled={disabled}
          onChange={(profile) => onChange(chooseAccount(selection, conversation, profile))}
          options={accounts.map((item) => ({
            value: item.profile_id,
            label: item.same_as_computer
              ? t('typedAgent.sameAccount', { account: item.profile_id })
              : item.profile_id,
          }))}
        />
      ) : null}
    </li>
  );
};
