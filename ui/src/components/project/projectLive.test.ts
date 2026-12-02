import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { watchProject } from './projectLive';

const sockets: { url: string; options: any; close: ReturnType<typeof vi.fn> }[] = [];

vi.mock('../../lib/sockette', () => ({
  default: class {
    close = vi.fn();
    constructor(url: string, options: any) {
      sockets.push({ url, options, close: this.close });
    }
  },
}));

const message = (userId: string, value: object) => ({
  data: JSON.stringify({ type: 'changed', userId, value: JSON.stringify(value) }),
});

beforeEach(() => {
  sockets.length = 0;
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('watching a project', () => {
  it('connects to the project and tells of what others changed', () => {
    const onChange = vi.fn();
    watchProject('p1', 'me', onChange);

    expect(sockets[0].url).toContain('/api/projects/p1/live');
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    expect(onChange).not.toHaveBeenCalled();

    vi.advanceTimersByTime(300);
    expect(onChange).toHaveBeenCalledExactlyOnceWith({ section: 'items', itemId: 'item-1' });
  });

  it('leaves out what you changed yourself', () => {
    const onChange = vi.fn();
    watchProject('p1', 'me', onChange);

    sockets[0].options.onmessage(message('me', { section: 'items' }));
    vi.advanceTimersByTime(300);

    expect(onChange).not.toHaveBeenCalled();
  });

  it('reads once for changes that come together, naming the item only when it is the one', () => {
    const onChange = vi.fn();
    watchProject('p1', 'me', onChange);

    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-2' }));
    vi.advanceTimersByTime(300);

    expect(onChange).toHaveBeenCalledExactlyOnceWith({ section: 'items' });
  });

  it('reads again once the connection is back, as changes may have been missed', () => {
    const onChange = vi.fn();
    watchProject('p1', 'me', onChange);

    sockets[0].options.onopen();
    vi.advanceTimersByTime(300);
    expect(onChange).not.toHaveBeenCalled();

    sockets[0].options.onopen();
    vi.advanceTimersByTime(300);
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it('ignores what it does not understand', () => {
    const onChange = vi.fn();
    watchProject('p1', 'me', onChange);

    sockets[0].options.onmessage({ data: 'not json' });
    sockets[0].options.onmessage({ data: JSON.stringify({ type: 'init', userId: 'other' }) });
    vi.advanceTimersByTime(300);

    expect(onChange).not.toHaveBeenCalled();
  });

  it('gives up when not allowed, and stops when asked', () => {
    const stop = watchProject('p1', 'me', vi.fn());

    sockets[0].options.onclose({ code: 4005 });
    expect(sockets[0].close).toHaveBeenCalledTimes(1);

    stop();
    expect(sockets[0].close).toHaveBeenCalledTimes(2);
  });
});
