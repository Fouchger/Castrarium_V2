// Sonarr's "unsaved changes" prompt (frontend/src/Settings/
// PendingChangesModal.js, GPL-3.0): leaving a form with edits asks first,
// both for in-app navigation and for closing or reloading the tab.
import { useEffect } from 'react';
import { useBlocker } from 'react-router-dom';

export default function useUnsavedChanges(dirty: boolean) {
  const blocker = useBlocker(({ currentLocation, nextLocation }) => dirty && currentLocation.pathname !== nextLocation.pathname);

  useEffect(() => {
    if (blocker.state !== 'blocked') return;
    if (window.confirm('You have unsaved changes. Leave this page and discard them?')) blocker.proceed();
    else blocker.reset();
  }, [blocker]);

  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [dirty]);
}
