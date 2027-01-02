import { useEffect, useState } from 'react';
import { getDesktopAuthToken } from '../../api';
import { fetchFile } from './outputsApi';

/** A source for `<img>` and friends; the token never goes into the address. */
export function useAsset(url: string | null) {
  const [src, setSrc] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setSrc(null);
    setFailed(false);
    if (!url) return undefined;
    if (!getDesktopAuthToken()) {
      setSrc(url);
      return undefined;
    }
    const controller = new AbortController();
    let objectURL = '';
    fetchFile(url, { signal: controller.signal })
      .then((blob) => {
        if (controller.signal.aborted) return;
        objectURL = URL.createObjectURL(blob);
        setSrc(objectURL);
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => {
      controller.abort();
      if (objectURL) URL.revokeObjectURL(objectURL);
    };
  }, [url]);

  return { src, failed, onError: () => setFailed(true) };
}
