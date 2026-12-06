/** one thing the person did, with what takes it back and what does it again */
export interface UndoEntry {
  label: string;
  undo: () => void;
  redo: () => void;
}

export const UndoMaxEntries = 50;

/**
 * What a person has done on the storyboard that they can take back: their own moves, archives and edits of a story.
 * It is kept in the page only, so it starts empty when the board is opened.
 */
export class UndoStack {
  private done: UndoEntry[] = $state([]);
  private undone: UndoEntry[] = $state([]);

  get canUndo() {
    return this.done.length > 0;
  }

  get canRedo() {
    return this.undone.length > 0;
  }

  get undoLabel() {
    return this.done[this.done.length - 1]?.label ?? '';
  }

  get redoLabel() {
    return this.undone[this.undone.length - 1]?.label ?? '';
  }

  /** notes something that was just done, which leaves nothing to redo */
  push(entry: UndoEntry) {
    this.done = [...this.done, entry].slice(-UndoMaxEntries);
    this.undone = [];
  }

  undo(): boolean {
    const entry = this.done[this.done.length - 1];
    if (!entry) {
      return false;
    }
    this.done = this.done.slice(0, -1);
    this.undone = [...this.undone, entry];
    entry.undo();

    return true;
  }

  redo(): boolean {
    const entry = this.undone[this.undone.length - 1];
    if (!entry) {
      return false;
    }
    this.undone = this.undone.slice(0, -1);
    this.done = [...this.done, entry];
    entry.redo();

    return true;
  }

  clear() {
    this.done = [];
    this.undone = [];
  }
}
