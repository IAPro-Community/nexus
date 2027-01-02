/** HTTP status of a failed request, or 0 when the server did not answer. */
export const requestStatus = (error: unknown): number => {
  const status = (error as { status?: unknown } | null)?.status;
  return typeof status === 'number' ? status : 0;
};
