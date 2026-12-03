import { writable } from 'svelte/store';

/** something the person on the current page can do from the keyboard or the command palette */
export interface PageAction {
  id: string;
  label: string;
  /** a single key that runs it, when nothing is being typed or open */
  key?: string;
  run: () => void;
}

export const pageActions = writable<PageAction[]>([]);
export const showShortcutHelp = writable(false);

/** offers an action until the returned function is called */
export function registerAction(action: PageAction): () => void {
  pageActions.update(actions => [...actions.filter(entry => entry.id !== action.id), action]);

  return () => pageActions.update(actions => actions.filter(entry => entry !== action));
}

/** whether keys are going into a field, which they belong to */
export function isTyping(target: EventTarget | null): boolean {
  const element = target as HTMLElement | null;

  return Boolean(element?.isContentEditable) || ['INPUT', 'TEXTAREA', 'SELECT'].includes(element?.tagName ?? '');
}

/** whether another dialog has the person's attention */
export const dialogOpen = () => document.querySelector('[role="dialog"], [role="alertdialog"]') !== null;

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}
