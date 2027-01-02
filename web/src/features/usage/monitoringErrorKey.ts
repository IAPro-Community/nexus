import { NexusRequestError } from '../../api';

export const monitoringErrorKey = (error: unknown): string => {
  if (!(error instanceof NexusRequestError)) {
    return error instanceof TypeError
      ? 'usage.monitoring.networkFailure'
      : 'usage.monitoring.genericFailure';
  }

  switch (error.code?.toLowerCase()) {
    case 'monitoring_policy_conflict':
    case 'profile_busy':
      return 'usage.monitoring.conflict';
    case 'admission_unavailable':
      return 'usage.monitoring.unavailable';
    case 'profile_not_found':
      return 'usage.monitoring.profileNotFound';
    case 'authentication_required':
    case 'controller_required':
      return 'usage.monitoring.forbidden';
  }

  switch (error.status) {
    case 401:
    case 403:
      return 'usage.monitoring.forbidden';
    case 404:
      return 'usage.monitoring.profileNotFound';
    case 409:
      return 'usage.monitoring.conflict';
    case 503:
      return 'usage.monitoring.unavailable';
    default:
      return 'usage.monitoring.genericFailure';
  }
};
