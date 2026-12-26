export function agentStatusTone(status: string): 'success' | 'danger' | 'warning' | 'default' {
  switch (status) {
    case 'WORKING':
      return 'success';
    case 'FAILED':
    case 'STALE':
      return 'danger';
    case 'RECOVERABLE':
    case 'WAITING':
    case 'APPROVAL':
    case 'RATE_LIMITED':
      return 'warning';
    default:
      return 'default';
  }
}
