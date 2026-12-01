// Asks before navigation loses what was typed: history changes made by the app, the browser's back and forward buttons,
// and reloading or closing the page.
import { get } from 'svelte/store';
import { user } from './stores';

export interface LeaveGuard {
  /** whether going to the address would lose something; null when the whole page is going away */
  holds: (to: URL | null) => boolean;
  /** asks the person, calling proceed if they give up what they typed */
  ask: (proceed: () => void) => void;
}

const guards = new Set<LeaveGuard>();

export function guardLeaving(guard: LeaveGuard): () => void {
  guards.add(guard);

  return () => {
    guards.delete(guard);
  };
}

// someone signed out is sent away regardless
function holding(to: URL | null, answered?: Set<LeaveGuard>) {
  if (!get(user)?.id) {
    return undefined;
  }

  return [...guards].reverse().find(guard => !answered?.has(guard) && guard.holds(to));
}

/** asks each guard in the way in turn, newest first */
function askToLeave(to: URL, proceed: () => void, answered = new Set<LeaveGuard>()) {
  const guard = holding(to, answered);
  if (!guard) {
    proceed();
    return;
  }
  guard.ask(() => askToLeave(to, proceed, answered.add(guard)));
}

/**
 * Starts watching navigation, until the returned function is called. The router has to start listening through `listen`:
 * browsers run the window's listeners in the order they were added, so back and forward are watched from before it, and
 * its changes to the history are wrapped after it, so that what is held back never reaches it.
 */
export function installLeaveGuard(listen: () => void = () => {}) {
  // the browser's own, to number entries without telling anyone
  const nativeReplaceState = window.history.replaceState;
  // each entry is numbered, to know how far back or forward the browser went
  let position: number = window.history.state?.position ?? 0;
  const numbered = (state: unknown, at: number) => ({
    ...(typeof state === 'object' ? state : null),
    position: at,
  });
  const renumber = (state: unknown) => nativeReplaceState.call(window.history, numbered(state, position), '');
  renumber(window.history.state);

  // set while undoing a back or forward, to ask once the address is what it was
  let afterReturn: (() => void) | null = null;
  // set while repeating a back or forward the person agreed to
  let allowed = false;

  function handlePopState(event: PopStateEvent) {
    const next: number | undefined = event.state?.position;
    // only a new entry made by following a fragment link has no number
    if (next === undefined) {
      position += 1;
      renumber(event.state);
      return;
    }

    if (afterReturn) {
      event.stopImmediatePropagation();
      const ask = afterReturn;
      afterReturn = null;
      position = next;
      ask();
      return;
    }

    const delta = next - position;
    const to = new URL(window.location.href);
    if (allowed || delta === 0 || !holding(to)) {
      allowed = false;
      position = next;
      return;
    }

    // the browser has already moved, so go back to where it was before asking
    event.stopImmediatePropagation();
    afterReturn = () =>
      askToLeave(to, () => {
        allowed = true;
        window.history.go(delta);
      });
    window.history.go(-delta);
  }

  function handleBeforeUnload(event: BeforeUnloadEvent) {
    if (holding(null)) {
      event.preventDefault();
      event.returnValue = true;
    }
  }

  window.addEventListener('popstate', handlePopState);
  window.addEventListener('beforeunload', handleBeforeUnload);

  listen();

  const { pushState, replaceState } = window.history;

  function wrap(change: History['pushState'], step: number): History['pushState'] {
    return (state, unused, url) => {
      const go = () => {
        change.call(window.history, numbered(state, position + step), unused, url);
        position += step;
      };
      const to = new URL(url ?? window.location.href, window.location.href);
      if (to.href === window.location.href) {
        go();
      } else {
        askToLeave(to, go);
      }
    };
  }

  window.history.pushState = wrap(pushState, 1);
  window.history.replaceState = wrap(replaceState, 0);

  return () => {
    window.history.pushState = pushState;
    window.history.replaceState = replaceState;
    window.removeEventListener('popstate', handlePopState);
    window.removeEventListener('beforeunload', handleBeforeUnload);
  };
}
