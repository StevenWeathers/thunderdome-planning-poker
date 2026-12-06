import { describe, expect, it, vi } from 'vitest';

import { UndoMaxEntries, UndoStack } from './undo.svelte';

const entry = (label: string) => ({ label, undo: vi.fn(), redo: vi.fn() });

describe('UndoStack', () => {
  it('has nothing to undo or redo at first', () => {
    const stack = new UndoStack();

    expect(stack.canUndo).toBe(false);
    expect(stack.canRedo).toBe(false);
    expect(stack.undo()).toBe(false);
    expect(stack.redo()).toBe(false);
  });

  it('takes back the latest first and does it again', () => {
    const stack = new UndoStack();
    const first = entry('first');
    const second = entry('second');
    stack.push(first);
    stack.push(second);
    expect(stack.undoLabel).toBe('second');

    expect(stack.undo()).toBe(true);
    expect(second.undo).toHaveBeenCalledTimes(1);
    expect(first.undo).not.toHaveBeenCalled();
    expect(stack.undoLabel).toBe('first');
    expect(stack.redoLabel).toBe('second');

    expect(stack.redo()).toBe(true);
    expect(second.redo).toHaveBeenCalledTimes(1);
    expect(stack.canRedo).toBe(false);
    expect(stack.undoLabel).toBe('second');
  });

  it('forgets what could be redone when something new is done', () => {
    const stack = new UndoStack();
    stack.push(entry('first'));
    stack.undo();
    expect(stack.canRedo).toBe(true);

    stack.push(entry('other'));

    expect(stack.canRedo).toBe(false);
  });

  it('keeps only the latest entries', () => {
    const stack = new UndoStack();
    const entries = Array.from({ length: UndoMaxEntries + 5 }, (_, i) => entry(`entry ${i}`));
    entries.forEach(item => stack.push(item));

    for (let i = 0; i < UndoMaxEntries; i++) {
      stack.undo();
    }

    expect(stack.canUndo).toBe(false);
    expect(entries[0].undo).not.toHaveBeenCalled();
    expect(entries[entries.length - 1].undo).toHaveBeenCalled();
  });

  it('clears both ways', () => {
    const stack = new UndoStack();
    stack.push(entry('first'));
    stack.push(entry('second'));
    stack.undo();

    stack.clear();

    expect(stack.canUndo).toBe(false);
    expect(stack.canRedo).toBe(false);
  });
});
