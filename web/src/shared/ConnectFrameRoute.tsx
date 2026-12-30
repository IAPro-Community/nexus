import { useEffect } from 'react';
import { useLocation } from 'react-router-dom';
import { tellConnect } from './connectFrame';

/** Lets Connect reopen the same screen after the computer gets a new address. */
export const ConnectFrameRoute = () => {
  const { pathname, search } = useLocation();
  useEffect(() => {
    tellConnect({ type: 'remoteconnect:route', route: `${pathname}${search}` });
  }, [pathname, search]);
  return null;
};
