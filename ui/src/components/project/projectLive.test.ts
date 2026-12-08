import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import { watchProject } from './projectLive';
import { itemDrags, startItemDrag } from '../workitem/itemDrags';

const sockets: { url: string; options: any; close: ReturnType<typeof vi.fn>; json: ReturnType<typeof vi.fn> }[] = [];

vi.mock('../../lib/sockette', () => ({
  default: class {
    close = vi.fn();
    json = vi.fn();
    constructor(url: string, options: any) {
      sockets.push({ url, options, close: this.close, json: this.json });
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

describe('who is dragging', () => {
  it('shows who picked up an item, and drops them when they leave', () => {
    const stop = watchProject('p1', vi.fn());
    const drag = (userId: string, dragging: boolean) => ({
      data: JSON.stringify({
        type: 'item_dragging',
        userId,
        value: JSON.stringify({ itemId: 'i1', dragging, name: 'Ana' }),
      }),
    });

    sockets[0].options.onmessage(drag('ana', true));
    expect(get(itemDrags)).toEqual({ i1: { userId: 'ana', name: 'Ana' } });

    sockets[0].options.onmessage({ data: JSON.stringify({ type: 'user_left', userId: 'ana', value: '' }) });
    expect(get(itemDrags)).toEqual({});

    sockets[0].options.onmessage(drag('ana', true));
    sockets[0].options.onclose({ code: 1006 });
    expect(get(itemDrags)).toEqual({});
    stop();
  });

  it('lets others know of the own drag through the socket, until it is closed', () => {
    const stop = watchProject('p1', vi.fn());
    const { json } = sockets[0];

    startItemDrag('i1');
    expect(json).toHaveBeenCalledWith({
      type: 'dragging_item',
      value: JSON.stringify({ itemId: 'i1', dragging: true }),
    });

    stop();
    expect(json).toHaveBeenLastCalledWith({
      type: 'dragging_item',
      value: JSON.stringify({ itemId: 'i1', dragging: false }),
    });
  });
});

describe('watching a project', () => {
  it('connects to the project and tells of what others changed', () => {
    const onChange = vi.fn();
    watchProject('p1', onChange);

    expect(sockets[0].url).toContain('/api/projects/p1/live');
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    expect(onChange).not.toHaveBeenCalled();

    vi.advanceTimersByTime(300);
    expect(onChange).toHaveBeenCalledExactlyOnceWith({ section: 'items', itemId: 'item-1' });
  });

  it('includes your own changes, which another tab of yours needs', () => {
    const onChange = vi.fn();
    watchProject('p1', onChange);

    sockets[0].options.onmessage(message('me', { section: 'items' }));
    vi.advanceTimersByTime(300);

    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it('reads once for changes that come together, naming the item only when it is the one', () => {
    const onChange = vi.fn();
    watchProject('p1', onChange);

    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-1' }));
    sockets[0].options.onmessage(message('other', { section: 'items', itemId: 'item-2' }));
    vi.advanceTimersByTime(300);

    expect(onChange).toHaveBeenCalledExactlyOnceWith({ section: 'items' });
  });

  it('reads again once the connection is back, as changes may have been missed', () => {
    const onChange = vi.fn();
    watchProject('p1', onChange);

    sockets[0].options.onopen();
    vi.advanceTimersByTime(300);
    expect(onChange).not.toHaveBeenCalled();

    sockets[0].options.onopen();
    vi.advanceTimersByTime(300);
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it('ignores what it does not understand', () => {
    const onChange = vi.fn();
    watchProject('p1', onChange);

    sockets[0].options.onmessage({ data: 'not json' });
    sockets[0].options.onmessage({ data: JSON.stringify({ type: 'init', userId: 'other' }) });
    vi.advanceTimersByTime(300);

    expect(onChange).not.toHaveBeenCalled();
  });

  it('gives up when not allowed, and stops when asked', () => {
    const stop = watchProject('p1', vi.fn());

    sockets[0].options.onclose({ code: 4005 });
    expect(sockets[0].close).toHaveBeenCalledTimes(1);

    stop();
    expect(sockets[0].close).toHaveBeenCalledTimes(2);
  });
});
