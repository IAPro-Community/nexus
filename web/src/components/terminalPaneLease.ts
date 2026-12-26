type TerminalInputOptions = {
  options: { disableStdin?: boolean };
};

export function applyTerminalPaneLease(
  terminal: TerminalInputOptions,
  role: 'CONTROL' | 'VIEW_ONLY',
): boolean {
  const canType = role === 'CONTROL';
  terminal.options.disableStdin = !canType;
  return canType;
}
