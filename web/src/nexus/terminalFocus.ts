/**
 * A reconnect or a change of controller happens on its own. It may give the
 * terminal the keyboard only when the person is not typing somewhere else.
 */
export function mayTakeFocus(container: Element | null): boolean {
  const focused = document.activeElement;
  if (!focused || focused === document.body) return true;
  return Boolean((container?.closest('[data-terminal-role]') ?? container)?.contains(focused));
}
