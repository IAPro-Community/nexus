/**
 * Puts a copy button on each block of code of a rendered answer. The markup is
 * a sanitised string, so the buttons are added to it after it is on screen.
 */
export function addCodeCopyButtons(
  body: HTMLElement,
  options: { idle: string; done: string; className: string; blockClassName: string },
) {
  for (const pre of body.querySelectorAll('pre')) {
    if (pre.parentElement?.dataset.codeBlock !== undefined) continue;
    const block = document.createElement('div');
    block.dataset.codeBlock = '';
    block.className = options.blockClassName;
    const button = document.createElement('button');
    button.type = 'button';
    button.dataset.copyCode = '';
    button.className = options.className;
    button.textContent = options.idle;
    button.onclick = () => {
      // Without the last line break: pasted in a terminal it would run at once.
      const code = (pre.textContent ?? '').replace(/\n$/, '');
      void navigator.clipboard.writeText(code).then(() => {
        button.textContent = options.done;
        window.setTimeout(() => {
          button.textContent = options.idle;
        }, 1600);
      });
    };
    pre.replaceWith(block);
    block.append(button, pre);
  }
}
