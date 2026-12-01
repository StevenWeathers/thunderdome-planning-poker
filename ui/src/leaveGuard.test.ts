import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { guardLeaving, installLeaveGuard } from './leaveGuard';
import { user } from './stores';

describe('leave guard', () => {
  const start = window.location.pathname + window.location.search;
  let uninstall: () => void;
  let release: () => void;
  let proceed: (() => void) | null;
  const arrived = vi.fn();

  const path = () => window.location.pathname;
  const unload = () => {
    const event = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(event);
    return event.defaultPrevented;
  };

  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    // listening as the router does
    uninstall = installLeaveGuard(() => window.addEventListener('popstate', arrived));
    window.history.pushState(null, '', '/list');
    window.history.pushState(null, '', '/item');
    arrived.mockClear();
    proceed = null;
    release = guardLeaving({
      holds: to => to?.pathname !== '/item',
      ask: next => (proceed = next),
    });
  });

  afterEach(() => {
    window.removeEventListener('popstate', arrived);
    release();
    window.history.replaceState(null, '', start);
    uninstall();
    arrived.mockClear();
    user.delete();
  });

  it('holds back a new address until agreed to', () => {
    window.history.pushState(null, '', '/elsewhere');
    expect(path()).toBe('/item');

    proceed!();
    expect(path()).toBe('/elsewhere');
  });

  it('stays on back without telling anyone, and goes once agreed to', async () => {
    window.history.back();
    await vi.waitFor(() => expect(proceed).not.toBeNull());
    expect(path()).toBe('/item');
    expect(arrived).not.toHaveBeenCalled();

    proceed!();
    await vi.waitFor(() => expect(arrived).toHaveBeenCalledOnce());
    expect(path()).toBe('/list');
  });

  it('asks about forward too', async () => {
    release();
    window.history.back();
    await vi.waitFor(() => expect(path()).toBe('/list'));
    release = guardLeaving({ holds: () => true, ask: next => (proceed = next) });

    window.history.forward();
    await vi.waitFor(() => expect(proceed).not.toBeNull());
    expect(path()).toBe('/list');

    proceed!();
    await vi.waitFor(() => expect(path()).toBe('/item'));
  });

  it('warns before the page is unloaded', () => {
    expect(unload()).toBe(true);
    release();
    expect(unload()).toBe(false);
  });

  it('lets someone signed out go', () => {
    user.delete();
    window.history.pushState(null, '', '/login');

    expect(path()).toBe('/login');
    expect(proceed).toBeNull();
  });
});
