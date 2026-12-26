import type { TerminalKey } from './terminalKeys';

export type HarnessId =
  'codex' | 'claude' | 'agy' | 'gemini' | 'opencode' | 'cursor' | 'zcode' | 'shell';

export interface HarnessCommand {
  /** Exact text inserted into the composer or sent directly (trailing space for args). */
  text: string;
  descriptionKey: string;
  category: 'plan' | 'inspect' | 'session' | 'shell';
  /** True only for safe read-only/mode commands that may expose the explicit Send button. */
  canSendDirect: boolean;
}

export interface HarnessShortcut {
  id: string;
  label: string;
  key?: TerminalKey;
  sequence?: string;
  descriptionKey: string;
}

export interface HarnessProfile {
  id: HarnessId;
  name: string;
  primaryKey: TerminalKey;
  primaryKeyLabel: string;
  attachPrefix: '@' | '';
  commands: readonly HarnessCommand[];
  shortcuts: readonly HarnessShortcut[];
}

export const SUPPORTED_HARNESS_PROFILES: readonly HarnessProfile[] = [
  {
    id: 'codex',
    name: 'Codex',
    primaryKey: 'shiftTab',
    primaryKeyLabel: '⇧ Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/diff',
        descriptionKey: 'mobile.harnessDesc.diff',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/skills',
        descriptionKey: 'mobile.harnessDesc.skills',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/mention ',
        descriptionKey: 'mobile.harnessDesc.mention',
        category: 'inspect',
        canSendDirect: false,
      },
      {
        text: '/model',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/goal ',
        descriptionKey: 'mobile.harnessDesc.goal',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/review',
        descriptionKey: 'mobile.harnessDesc.review',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/compact',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/recap',
        descriptionKey: 'mobile.harnessDesc.recap',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/status',
        descriptionKey: 'mobile.harnessDesc.status',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/fast',
        descriptionKey: 'mobile.harnessDesc.fast',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/permissions',
        descriptionKey: 'mobile.harnessDesc.permissions',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/approvals',
        descriptionKey: 'mobile.harnessDesc.approvals',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/resume',
        descriptionKey: 'mobile.harnessDesc.resume',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/new',
        descriptionKey: 'mobile.harnessDesc.new',
        category: 'session',
        canSendDirect: false,
      },
    ],
    shortcuts: [
      {
        id: 'codex-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyShiftTab',
      },
      {
        id: 'codex-shift-left',
        label: '⇧ ←',
        key: 'shiftLeft',
        descriptionKey: 'mobile.harnessDesc.keyShiftLeft',
      },
      {
        id: 'codex-shift-right',
        label: '⇧ →',
        key: 'shiftRight',
        descriptionKey: 'mobile.harnessDesc.keyShiftRight',
      },
      {
        id: 'codex-shift-up',
        label: '⇧ ↑',
        key: 'shiftUp',
        descriptionKey: 'mobile.harnessDesc.keyShiftUp',
      },
      {
        id: 'codex-shift-down',
        label: '⇧ ↓',
        key: 'shiftDown',
        descriptionKey: 'mobile.harnessDesc.keyShiftDown',
      },
      {
        id: 'codex-alt-lt',
        label: 'Alt + <',
        key: 'altLt',
        descriptionKey: 'mobile.harnessDesc.keyAltLt',
      },
      {
        id: 'codex-esc-esc',
        label: 'Esc Esc',
        key: 'doubleEsc',
        descriptionKey: 'mobile.harnessDesc.keyDoubleEscFork',
      },
      {
        id: 'codex-ctrl-o',
        label: 'Ctrl + O',
        sequence: '\x0f',
        descriptionKey: 'mobile.harnessDesc.keyCopyOutput',
      },
      {
        id: 'codex-ctrl-r',
        label: 'Ctrl + R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.keySearchHistory',
      },
      {
        id: 'codex-ctrl-g',
        label: 'Ctrl + G',
        sequence: '\x07',
        descriptionKey: 'mobile.harnessDesc.keyExternalEditor',
      },
      {
        id: 'codex-alt-r',
        label: 'Alt + R',
        sequence: '\x1br',
        descriptionKey: 'mobile.harnessDesc.keyRawScrollback',
      },
      {
        id: 'codex-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      { id: 'codex-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
      { id: 'codex-bang', label: '!', sequence: '!', descriptionKey: 'mobile.harnessDesc.keyBang' },
      {
        id: 'codex-dollar',
        label: '$',
        sequence: '$',
        descriptionKey: 'mobile.harnessDesc.keyDollar',
      },
    ],
  },
  {
    id: 'claude',
    name: 'Claude',
    primaryKey: 'shiftTab',
    primaryKeyLabel: '⇧ Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/status',
        descriptionKey: 'mobile.harnessDesc.status',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/usage',
        descriptionKey: 'mobile.harnessDesc.usage',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/context',
        descriptionKey: 'mobile.harnessDesc.context',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/compact',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/review',
        descriptionKey: 'mobile.harnessDesc.review',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/model',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/effort',
        descriptionKey: 'mobile.harnessDesc.effort',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/rewind',
        descriptionKey: 'mobile.harnessDesc.rewind',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/resume',
        descriptionKey: 'mobile.harnessDesc.resume',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/memory',
        descriptionKey: 'mobile.harnessDesc.memory',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/mcp',
        descriptionKey: 'mobile.harnessDesc.mcp',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/clear',
        descriptionKey: 'mobile.harnessDesc.clear',
        category: 'session',
        canSendDirect: false,
      },
    ],
    shortcuts: [
      {
        id: 'claude-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyCycleMode',
      },
      {
        id: 'claude-esc-esc',
        label: 'Esc Esc',
        key: 'doubleEsc',
        descriptionKey: 'mobile.harnessDesc.keyRewind',
      },
      {
        id: 'claude-ctrl-o',
        label: 'Ctrl + O',
        sequence: '\x0f',
        descriptionKey: 'mobile.harnessDesc.keyVerbose',
      },
      {
        id: 'claude-ctrl-b',
        label: 'Ctrl + B',
        sequence: '\x02',
        descriptionKey: 'mobile.harnessDesc.keyBackground',
      },
      {
        id: 'claude-ctrl-r',
        label: 'Ctrl + R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.keySearchHistory',
      },
      {
        id: 'claude-ctrl-s',
        label: 'Ctrl + S',
        sequence: '\x13',
        descriptionKey: 'mobile.harnessDesc.keyStash',
      },
      {
        id: 'claude-ctrl-g',
        label: 'Ctrl + G',
        sequence: '\x07',
        descriptionKey: 'mobile.harnessDesc.keyExternalEditor',
      },
      {
        id: 'claude-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      {
        id: 'claude-bang',
        label: '!',
        sequence: '!',
        descriptionKey: 'mobile.harnessDesc.keyBang',
      },
      { id: 'claude-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
    ],
  },
  {
    id: 'agy',
    name: 'AGY',
    primaryKey: 'shiftTab',
    primaryKeyLabel: '⇧ Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/clear',
        descriptionKey: 'mobile.harnessDesc.clear',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/stats',
        descriptionKey: 'mobile.harnessDesc.stats',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/model',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/goal ',
        descriptionKey: 'mobile.harnessDesc.goal',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/compact',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/grill-me ',
        descriptionKey: 'mobile.harnessDesc.grillMe',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/boost ',
        descriptionKey: 'mobile.harnessDesc.boost',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/teamwork ',
        descriptionKey: 'mobile.harnessDesc.teamwork',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/learn ',
        descriptionKey: 'mobile.harnessDesc.learn',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/browser ',
        descriptionKey: 'mobile.harnessDesc.browser',
        category: 'inspect',
        canSendDirect: false,
      },
      {
        text: '/schedule ',
        descriptionKey: 'mobile.harnessDesc.schedule',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/artifact',
        descriptionKey: 'mobile.harnessDesc.artifact',
        category: 'inspect',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      {
        id: 'agy-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyCycleMode',
      },
      { id: 'agy-esc', label: 'Esc', key: 'esc', descriptionKey: 'mobile.harnessDesc.keyEsc' },
      {
        id: 'agy-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      {
        id: 'agy-ctrl-r',
        label: 'Ctrl + R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.keySearchHistory',
      },
      { id: 'agy-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
      { id: 'agy-bang', label: '!', sequence: '!', descriptionKey: 'mobile.harnessDesc.keyBang' },
    ],
  },
  {
    id: 'gemini',
    name: 'Gemini',
    primaryKey: 'shiftTab',
    primaryKeyLabel: '⇧ Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/clear',
        descriptionKey: 'mobile.harnessDesc.clear',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/stats',
        descriptionKey: 'mobile.harnessDesc.stats',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/model',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/compress',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/memory',
        descriptionKey: 'mobile.harnessDesc.memory',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/settings',
        descriptionKey: 'mobile.harnessDesc.settings',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/skills reload',
        descriptionKey: 'mobile.harnessDesc.reloadSkills',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/agents reload',
        descriptionKey: 'mobile.harnessDesc.reloadAgents',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/mcp reload',
        descriptionKey: 'mobile.harnessDesc.reloadMcp',
        category: 'session',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      {
        id: 'gemini-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyCycleMode',
      },
      {
        id: 'gemini-esc-esc',
        label: 'Esc Esc',
        key: 'doubleEsc',
        descriptionKey: 'mobile.harnessDesc.keyRewind',
      },
      {
        id: 'gemini-ctrl-r',
        label: 'Ctrl + R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.keySearchHistory',
      },
      {
        id: 'gemini-ctrl-x',
        label: 'Ctrl + X',
        sequence: '\x18',
        descriptionKey: 'mobile.harnessDesc.keyExternalEditor',
      },
      {
        id: 'gemini-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      { id: 'gemini-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
      {
        id: 'gemini-bang',
        label: '!',
        sequence: '!',
        descriptionKey: 'mobile.harnessDesc.keyBang',
      },
      {
        id: 'gemini-question',
        label: '?',
        sequence: '?',
        descriptionKey: 'mobile.harnessDesc.keyHelpSheet',
      },
    ],
  },
  {
    id: 'opencode',
    name: 'OpenCode',
    primaryKey: 'tab',
    primaryKeyLabel: 'Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/sessions',
        descriptionKey: 'mobile.harnessDesc.sessions',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/models',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/agents',
        descriptionKey: 'mobile.harnessDesc.agents',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/compact',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/undo',
        descriptionKey: 'mobile.harnessDesc.undo',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/redo',
        descriptionKey: 'mobile.harnessDesc.redo',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/new',
        descriptionKey: 'mobile.harnessDesc.new',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/share',
        descriptionKey: 'mobile.harnessDesc.share',
        category: 'inspect',
        canSendDirect: false,
      },
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      { id: 'oc-tab', label: 'Tab', key: 'tab', descriptionKey: 'mobile.harnessDesc.keyCycleMode' },
      {
        id: 'oc-ctrl-p',
        label: 'Ctrl + P',
        sequence: '\x10',
        descriptionKey: 'mobile.harnessDesc.keyPalette',
      },
      {
        id: 'oc-ctrl-x',
        label: 'Ctrl + X',
        sequence: '\x18',
        descriptionKey: 'mobile.harnessDesc.keyLeader',
      },
      { id: 'oc-esc', label: 'Esc', key: 'esc', descriptionKey: 'mobile.harnessDesc.keyEsc' },
      {
        id: 'oc-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      { id: 'oc-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
    ],
  },
  {
    id: 'cursor',
    name: 'Cursor',
    primaryKey: 'shiftTab',
    primaryKeyLabel: '⇧ Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/goal ',
        descriptionKey: 'mobile.harnessDesc.goal',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/ask ',
        descriptionKey: 'mobile.harnessDesc.ask',
        category: 'inspect',
        canSendDirect: false,
      },
      {
        text: '/debug ',
        descriptionKey: 'mobile.harnessDesc.debug',
        category: 'inspect',
        canSendDirect: false,
      },
      {
        text: '/review',
        descriptionKey: 'mobile.harnessDesc.review',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/model ',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/run-everything',
        descriptionKey: 'mobile.harnessDesc.runEverything',
        category: 'session',
        canSendDirect: false,
      },
      {
        text: '/compress',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      {
        id: 'cursor-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyCycleMode',
      },
      {
        id: 'cursor-ctrl-j',
        label: 'Ctrl + J',
        sequence: '\n',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      {
        id: 'cursor-ctrl-r',
        label: 'Ctrl + R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.review',
      },
      {
        id: 'cursor-ctrl-d',
        label: 'Ctrl + D',
        key: 'eof',
        descriptionKey: 'mobile.harnessDesc.keyEof',
      },
      { id: 'cursor-esc', label: 'Esc', key: 'esc', descriptionKey: 'mobile.harnessDesc.keyEsc' },
      { id: 'cursor-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
      {
        id: 'cursor-amp',
        label: '&',
        sequence: '&',
        descriptionKey: 'mobile.harnessDesc.keyCloudAgent',
      },
    ],
  },
  {
    id: 'zcode',
    name: 'ZCode',
    primaryKey: 'tab',
    primaryKeyLabel: 'Tab',
    attachPrefix: '@',
    commands: [
      {
        text: '/plan ',
        descriptionKey: 'mobile.harnessDesc.plan',
        category: 'plan',
        canSendDirect: false,
      },
      {
        text: '/diff',
        descriptionKey: 'mobile.harnessDesc.diff',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/review',
        descriptionKey: 'mobile.harnessDesc.review',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/compact',
        descriptionKey: 'mobile.harnessDesc.compact',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/status',
        descriptionKey: 'mobile.harnessDesc.status',
        category: 'inspect',
        canSendDirect: true,
      },
      {
        text: '/model',
        descriptionKey: 'mobile.harnessDesc.model',
        category: 'session',
        canSendDirect: true,
      },
      {
        text: '/help',
        descriptionKey: 'mobile.harnessDesc.help',
        category: 'inspect',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      { id: 'zcode-tab', label: 'Tab', key: 'tab', descriptionKey: 'mobile.harnessDesc.keyTab' },
      {
        id: 'zcode-shift-tab',
        label: '⇧ Tab',
        key: 'shiftTab',
        descriptionKey: 'mobile.harnessDesc.keyShiftTab',
      },
      { id: 'zcode-esc', label: 'Esc', key: 'esc', descriptionKey: 'mobile.harnessDesc.keyEsc' },
      {
        id: 'zcode-shift-enter',
        label: '⇧ Enter',
        key: 'shiftEnter',
        descriptionKey: 'mobile.harnessDesc.keyShiftEnter',
      },
      { id: 'zcode-at', label: '@', sequence: '@', descriptionKey: 'mobile.harnessDesc.keyAt' },
    ],
  },
  {
    id: 'shell',
    name: 'Shell',
    primaryKey: 'tab',
    primaryKeyLabel: 'Tab',
    attachPrefix: '',
    commands: [
      {
        text: 'git status',
        descriptionKey: 'mobile.harnessDesc.gitStatus',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'git diff',
        descriptionKey: 'mobile.harnessDesc.diff',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'git log --oneline -n 10',
        descriptionKey: 'mobile.harnessDesc.gitLog',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'git branch -a',
        descriptionKey: 'mobile.harnessDesc.gitBranch',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'git pull',
        descriptionKey: 'mobile.harnessDesc.gitPull',
        category: 'shell',
        canSendDirect: false,
      },
      {
        text: 'go test ./...',
        descriptionKey: 'mobile.harnessDesc.goTest',
        category: 'shell',
        canSendDirect: false,
      },
      {
        text: 'npm test',
        descriptionKey: 'mobile.harnessDesc.npmTest',
        category: 'shell',
        canSendDirect: false,
      },
      {
        text: 'npm run build',
        descriptionKey: 'mobile.harnessDesc.npmBuild',
        category: 'shell',
        canSendDirect: false,
      },
      {
        text: 'make quality',
        descriptionKey: 'mobile.harnessDesc.makeQuality',
        category: 'shell',
        canSendDirect: false,
      },
      {
        text: 'ls -la',
        descriptionKey: 'mobile.harnessDesc.ls',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'pwd',
        descriptionKey: 'mobile.harnessDesc.pwd',
        category: 'shell',
        canSendDirect: true,
      },
      {
        text: 'clear',
        descriptionKey: 'mobile.harnessDesc.clearScreen',
        category: 'shell',
        canSendDirect: true,
      },
    ],
    shortcuts: [
      { id: 'sh-tab', label: 'Tab', key: 'tab', descriptionKey: 'mobile.harnessDesc.keyTab' },
      { id: 'sh-up', label: '↑', key: 'up', descriptionKey: 'mobile.harnessDesc.keyPrevCmd' },
      { id: 'sh-down', label: '↓', key: 'down', descriptionKey: 'mobile.harnessDesc.keyNextCmd' },
      {
        id: 'sh-ctrl-c',
        label: '^C',
        key: 'interrupt',
        descriptionKey: 'mobile.harnessDesc.keyInterrupt',
      },
      {
        id: 'sh-ctrl-r',
        label: '^R',
        key: 'reverseSearch',
        descriptionKey: 'mobile.harnessDesc.keySearchHistory',
      },
      {
        id: 'sh-ctrl-l',
        label: '^L',
        key: 'clearScreen',
        descriptionKey: 'mobile.harnessDesc.clearScreen',
      },
      { id: 'sh-ctrl-d', label: '^D', key: 'eof', descriptionKey: 'mobile.harnessDesc.keyEof' },
      {
        id: 'sh-ctrl-a',
        label: '^A',
        sequence: '\x01',
        descriptionKey: 'mobile.harnessDesc.keyLineStart',
      },
      {
        id: 'sh-ctrl-e',
        label: '^E',
        sequence: '\x05',
        descriptionKey: 'mobile.harnessDesc.keyLineEnd',
      },
      {
        id: 'sh-ctrl-u',
        label: '^U',
        key: 'killLine',
        descriptionKey: 'mobile.harnessDesc.keyKillLine',
      },
      {
        id: 'sh-ctrl-w',
        label: '^W',
        key: 'killWord',
        descriptionKey: 'mobile.harnessDesc.keyKillWord',
      },
      {
        id: 'sh-alt-lt',
        label: 'Alt + <',
        key: 'altLt',
        descriptionKey: 'mobile.harnessDesc.keyAltLt',
      },
    ],
  },
];

const PROFILE_BY_ID = new Map<string, HarnessProfile>(
  SUPPORTED_HARNESS_PROFILES.map((profile) => [profile.id, profile]),
);

const HARNESS_ALIASES: Record<string, HarnessId> = {
  'codex-cli': 'codex',
  'openai-codex': 'codex',
  'claude-code': 'claude',
  antigravity: 'agy',
  'gemini-cli': 'gemini',
  'cursor-agent': 'cursor',
  bash: 'shell',
  zsh: 'shell',
  sh: 'shell',
};

/** Returns the matching harness profile, or null for unknown/non-CLI providers. */
export function findHarnessProfile(provider?: string): HarnessProfile | null {
  if (!provider) return null;
  const base = provider.trim().toLowerCase().split(':')[0];
  if (!base) return null;
  return PROFILE_BY_ID.get(base) ?? PROFILE_BY_ID.get(HARNESS_ALIASES[base] ?? '') ?? null;
}

/** Always returns a valid profile, falling back to Shell for unrecognized providers. */
export function resolveHarnessProfile(provider?: string): HarnessProfile {
  return (
    findHarnessProfile(provider) ??
    SUPPORTED_HARNESS_PROFILES[SUPPORTED_HARNESS_PROFILES.length - 1]
  );
}
