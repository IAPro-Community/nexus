/**
 * Splits the file references a note starts with (`@path` or `@path:12`) from
 * what was written. Paths may have spaces, so only known files count.
 */
export function splitMarks(comment: string, paths: string[]) {
  const longestFirst = [...paths].sort((a, b) => b.length - a.length);
  const marks: { path: string; mark: string }[] = [];
  let text = comment;
  for (;;) {
    const path = longestFirst.find(
      (known) =>
        text.startsWith(`@${known}`) && /^(:\d+)?(\s|$)/.test(text.slice(known.length + 1)),
    );
    if (!path) return { marks, text };
    const mark = `@${path}${/^:\d+/.exec(text.slice(path.length + 1))?.[0] ?? ''}`;
    marks.push({ path, mark });
    text = text.slice(mark.length).trimStart();
  }
}
