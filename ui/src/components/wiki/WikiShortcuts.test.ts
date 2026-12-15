import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { get } from 'svelte/store';
import { afterEach, describe, expect, it, vi } from 'vitest';
import WikiShortcuts from './WikiShortcuts.svelte';
import { pageActions, setSingleKeys, showShortcutHelp } from '../work/shortcuts';

afterEach(() => {
  setSingleKeys(true);
  showShortcutHelp.set(false);
});

function setup(props: Record<string, unknown> = {}) {
  const calls = {
    onEdit: vi.fn(),
    onAddSubpage: vi.fn(),
    onSave: vi.fn(),
    onNext: vi.fn(),
    onPrevious: vi.fn(),
    onComment: vi.fn(),
    onWatch: vi.fn(),
  };
  render(WikiShortcuts, {
    hasPage: true,
    canWrite: true,
    writing: false,
    canSave: true,
    watching: false,
    ...calls,
    ...props,
  } as any);
  // the page the keys belong to
  const root = document.createElement('div');
  root.setAttribute('data-wiki', '');
  document.body.append(root);

  return { calls, root };
}

const listed = () => get(pageActions).map(action => action.id);

describe('wiki keyboard shortcuts', () => {
  it('runs each key of a writer on a page', async () => {
    const { calls, root } = setup();

    await userEvent.keyboard('e');
    await userEvent.keyboard('n');
    await userEvent.keyboard('j');
    await userEvent.keyboard('k');
    await userEvent.keyboard('m');
    await userEvent.keyboard('w');

    expect(calls.onEdit).toHaveBeenCalledOnce();
    expect(calls.onAddSubpage).toHaveBeenCalledOnce();
    expect(calls.onNext).toHaveBeenCalledOnce();
    expect(calls.onPrevious).toHaveBeenCalledOnce();
    expect(calls.onComment).toHaveBeenCalledOnce();
    expect(calls.onWatch).toHaveBeenCalledOnce();
    root.remove();
  });

  it('opens the list of shortcuts with ?', async () => {
    const { root } = setup({ canWrite: false, hasPage: false });

    await userEvent.keyboard('?');

    expect(get(showShortcutHelp)).toBe(true);
    root.remove();
  });

  it('offers a viewer only what a viewer can do', async () => {
    const { calls, root } = setup({ canWrite: false });

    await userEvent.keyboard('e');
    await userEvent.keyboard('n');
    await userEvent.keyboard('m');
    await userEvent.keyboard('w');

    expect(listed()).not.toContain('wiki-edit');
    expect(listed()).not.toContain('wiki-add-subpage');
    expect(listed()).not.toContain('wiki-comment');
    expect(listed()).toContain('wiki-watch');
    expect(calls.onEdit).not.toHaveBeenCalled();
    expect(calls.onWatch).toHaveBeenCalledOnce();
    root.remove();
  });

  it('leaves out what needs a page when none is open, and watching before it is known', async () => {
    const { root } = setup({ hasPage: false, watching: null });

    expect(listed()).toEqual(expect.arrayContaining(['wiki-next', 'wiki-previous', 'wiki-help']));
    expect(listed()).not.toContain('wiki-edit');
    expect(listed()).not.toContain('wiki-watch');
    root.remove();
  });

  it('names what w does by whether the page is watched', async () => {
    const { root } = setup({ watching: true });

    expect(get(pageActions).find(action => action.id === 'wiki-watch')?.label).toBe('Stop watching page');
    root.remove();
  });

  it('saves with Ctrl+Enter or Command+Enter while writing, and only when it can be saved', async () => {
    const { calls, root } = setup({ writing: true });

    await userEvent.keyboard('{Control>}{Enter}{/Control}');
    await userEvent.keyboard('{Meta>}{Enter}{/Meta}');
    await userEvent.keyboard('e');

    expect(calls.onSave).toHaveBeenCalledTimes(2);
    expect(calls.onEdit).not.toHaveBeenCalled();
    root.remove();
  });

  it('does not save what cannot be saved yet', async () => {
    const { calls, root } = setup({ writing: true, canSave: false });

    await userEvent.keyboard('{Control>}{Enter}{/Control}');

    expect(calls.onSave).not.toHaveBeenCalled();
    root.remove();
  });

  it('leaves Ctrl+Enter alone when no page is being written', async () => {
    const { calls, root } = setup();

    await userEvent.keyboard('{Control>}{Enter}{/Control}');

    expect(calls.onSave).not.toHaveBeenCalled();
    root.remove();
  });

  it('does not run keys typed into a field', async () => {
    const { calls, root } = setup();
    const field = document.createElement('input');
    document.body.append(field);
    field.focus();

    await userEvent.keyboard('ejnmw');

    expect(calls.onEdit).not.toHaveBeenCalled();
    expect(calls.onNext).not.toHaveBeenCalled();
    field.remove();
    root.remove();
  });

  it('runs no single key when they are turned off in the profile, but still saves', async () => {
    setSingleKeys(false);
    const { calls, root } = setup({ writing: true });

    await userEvent.keyboard('j');
    await userEvent.keyboard('{Control>}{Enter}{/Control}');

    expect(calls.onNext).not.toHaveBeenCalled();
    expect(calls.onSave).toHaveBeenCalledOnce();
    root.remove();
  });

  it('runs the keys of a layout that types another alphabet by where the key is', () => {
    const { calls, root } = setup();

    // Cyrillic: the key that is E on a US keyboard types е
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'у', code: 'KeyE', bubbles: true, cancelable: true }));

    expect(calls.onEdit).toHaveBeenCalledOnce();
    root.remove();
  });

  it('stops listing and answering once the wiki is left', async () => {
    const view = render(WikiShortcuts, {
      hasPage: true,
      canWrite: true,
      writing: false,
      canSave: true,
      watching: false,
      onEdit: vi.fn(),
      onAddSubpage: vi.fn(),
      onSave: vi.fn(),
      onNext: vi.fn(),
      onPrevious: vi.fn(),
      onComment: vi.fn(),
      onWatch: vi.fn(),
    } as any);
    view.unmount();

    expect(listed()).not.toContain('wiki-edit');
  });
});
