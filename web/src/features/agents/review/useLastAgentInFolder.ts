import { useEffect, useState } from 'react';
import { api } from '../../../api';
import { asArray } from '../../../lib/safeArray';
import type { RuntimeSession } from '../../../types';
import { lastAgentInFolder } from './reviewModel';

/** Only a suggestion: without it the request box still works, so a failure stays silent. */
export function useLastAgentInFolder(folder: string): string | undefined {
  const [runtimes, setRuntimes] = useState<RuntimeSession[]>([]);
  useEffect(() => {
    let current = true;
    api
      .getRuntimes()
      .then((list) => current && setRuntimes(asArray<RuntimeSession>(list)))
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [folder]);
  return lastAgentInFolder(runtimes, folder);
}
