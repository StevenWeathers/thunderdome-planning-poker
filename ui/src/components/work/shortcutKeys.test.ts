import { afterEach, describe, expect, it, vi } from 'vitest';
import { keyLabels, keySequences, reachable, runShortcut, setSingleKeys, shortcutKey } from './shortcuts';

const press = (key: string, init: KeyboardEventInit = {}) =>
  new KeyboardEvent('keydown', { key, cancelable: true, ...init });

afterEach(() => {
  setSingleKeys(true);
  document.body.replaceChildren();
});

describe('matching keys', () => {
  it('names a key by what it types, falling back to its place for other alphabets', () => {
    expect(shortcutKey(press('C', { shiftKey: true }))).toBe('c');
    // AZERTY types its letters where they are
    expect(shortcutKey(press('a', { code: 'KeyQ' }))).toBe('a');
    expect(shortcutKey(press('с', { code: 'KeyC' }))).toBe('c');
    expect(shortcutKey(press('؟', { code: 'Slash', shiftKey: true }))).toBe('?');
    expect(shortcutKey(press('х', { code: 'BracketLeft' }))).toBe('[');
    expect(shortcutKey(press('Escape'))).toBe('Escape');
    expect(keyLabels('g i')).toEqual(['G', 'I']);
  });

  it('turns off only the keys that type a character', () => {
    const run = vi.fn();
    const actions = [
      { id: 'a', label: 'A', key: 'c', run },
      { id: 'b', label: 'B', key: 'Escape', run },
    ];
    setSingleKeys(false);

    expect(runShortcut(press('c'), actions)).toBe(false);
    expect(runShortcut(press('Escape'), actions)).toBe(true);
    expect(run).toHaveBeenCalledOnce();
  });

  it('runs the keys of a dialog only while it is on top', () => {
    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    const inside = dialog.appendChild(document.createElement('p'));
    document.body.append(dialog);

    expect(reachable()).toBe(false);
    expect(reachable(() => inside)).toBe(true);

    const above = document.createElement('div');
    above.setAttribute('role', 'dialog');
    document.body.append(above);
    expect(reachable(() => inside)).toBe(false);
  });
});

describe('two keys in a row', () => {
  it('runs the action, keeping the second key from anything else', () => {
    const run = vi.fn();
    const handle = keySequences();
    const actions = [{ id: 'a', label: 'A', key: 'g i', run }];

    const first = press('g');
    handle(first, actions);
    handle(press('Shift'), actions);
    const second = press('i');
    handle(second, actions);

    expect(first.defaultPrevented).toBe(true);
    expect(second.defaultPrevented).toBe(true);
    expect(run).toHaveBeenCalledOnce();

    const alone = press('i');
    handle(alone, actions);
    expect(alone.defaultPrevented).toBe(false);
  });

  it('gives up when the second key is too late', () => {
    vi.useFakeTimers();
    const run = vi.fn();
    const handle = keySequences();
    const actions = [{ id: 'a', label: 'A', key: 'g i', run }];

    handle(press('g'), actions);
    vi.advanceTimersByTime(2000);
    handle(press('i'), actions);

    expect(run).not.toHaveBeenCalled();
    vi.useRealTimers();
  });
});

describe('shortcuts with Shift', () => {
  it('runs the Shift action only with Shift held, and runs once a held key where asked', () => {
    const plain = vi.fn();
    const shifted = vi.fn();
    const actions = [
      { id: 'vote', key: 'v', label: 'Vote', once: true, run: plain },
      { id: 'unvote', key: 'Shift+v', label: 'Unvote', run: shifted },
    ];
    const press = (init: KeyboardEventInit) =>
      runShortcut(new KeyboardEvent('keydown', { cancelable: true, ...init }), actions);

    press({ key: 'v' });
    press({ key: 'v', repeat: true });
    press({ key: 'V', shiftKey: true });

    expect(plain).toHaveBeenCalledTimes(1);
    expect(shifted).toHaveBeenCalledTimes(1);
    expect(keyLabels('Shift+v')).toEqual(['Shift', 'V']);
  });
});
