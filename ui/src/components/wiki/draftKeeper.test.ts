import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createDraftKeeper, differs, readDraft, type WikiDraft } from './drafts';

const content = (bodyHtml: string) => ({ format: 'rich' as const, bodyHtml, markdown: '' });
const draft = (title: string): WikiDraft => ({
  title,
  content: content('<p>a</p>'),
  version: 1,
  parentId: null,
  savedAt: 1,
});

describe('differs', () => {
  it('compares title and content', () => {
    const saved = { title: 'A', content: content('x') };
    expect(differs({ title: 'A', content: content('x') }, saved)).toBe(false);
    expect(differs({ title: 'B', content: content('x') }, saved)).toBe(true);
    expect(differs({ title: 'A', content: content('y') }, saved)).toBe(true);
    expect(differs({ title: 'A', content: { ...content('x'), format: 'markdown' } }, saved)).toBe(true);
  });
});

describe('createDraftKeeper', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    localStorage.clear();
  });
  afterEach(() => vi.useRealTimers());

  it('keeps the draft after the pause', () => {
    const changed = vi.fn();
    const keeper = createDraftKeeper(changed, 500);
    keeper.schedule('k', draft('one'));
    vi.advanceTimersByTime(499);
    expect(readDraft('k')).toBeNull();
    vi.advanceTimersByTime(1);
    expect(readDraft('k')?.title).toBe('one');
    expect(changed).toHaveBeenCalledTimes(1);
  });

  it('keeps only the latest typed', () => {
    const keeper = createDraftKeeper(() => {}, 500);
    keeper.schedule('k', draft('one'));
    vi.advanceTimersByTime(300);
    keeper.schedule('k', draft('two'));
    vi.advanceTimersByTime(300);
    expect(readDraft('k')).toBeNull();
    vi.advanceTimersByTime(200);
    expect(readDraft('k')?.title).toBe('two');
  });

  it('flushes what waits at once, and only once', () => {
    const changed = vi.fn();
    const keeper = createDraftKeeper(changed, 500);
    keeper.schedule('k', draft('one'));
    keeper.flush();
    keeper.flush();
    vi.advanceTimersByTime(1000);
    expect(readDraft('k')?.title).toBe('one');
    expect(changed).toHaveBeenCalledTimes(1);
  });

  it('forgets the draft and what waits to become it', () => {
    const changed = vi.fn();
    const keeper = createDraftKeeper(changed, 500);
    keeper.schedule('k', draft('one'));
    vi.advanceTimersByTime(500);
    keeper.schedule('k', draft('two'));
    keeper.forget('k');
    vi.advanceTimersByTime(1000);
    expect(readDraft('k')).toBeNull();
    expect(changed).toHaveBeenCalledTimes(2);
  });

  it('pauses the wait, leaving the draft to flush', () => {
    const keeper = createDraftKeeper(() => {}, 500);
    keeper.schedule('k', draft('one'));
    keeper.pause();
    vi.advanceTimersByTime(1000);
    expect(readDraft('k')).toBeNull();
    keeper.flush();
    expect(readDraft('k')?.title).toBe('one');
  });
});
