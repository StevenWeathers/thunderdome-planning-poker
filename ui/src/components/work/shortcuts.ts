import { get, writable } from 'svelte/store';

/** the heading an action's key is listed under in the shortcut list */
export type ShortcutGroup = 'goto' | 'list' | 'item';

/** something the person on the current page can do from the keyboard or the command palette */
export interface PageAction {
  id: string;
  label: string;
  /**
   * what runs it when nothing is being typed or open: the character a key types in lower case, the same with Shift
   * held such as 'Shift+v', the name of a key that types none such as Escape, or two characters pressed in turn such
   * as 'g i'
   */
  key?: string;
  run: () => void;
  /** run once however long the key is held, for what changes something */
  once?: boolean;
  group?: ShortcutGroup;
  /** left out of the command palette, for what only makes sense from a key */
  hidden?: boolean;
  /** an element of the dialog these keys belong to, which runs them while it is the one on top */
  within?: () => Element | null | undefined;
  /** whether the key is taken right now, always when not given */
  when?: () => boolean;
}

export const pageActions = writable<PageAction[]>([]);
export const showShortcutHelp = writable(false);

// kept in the browser too, so that it holds before the profile has loaded
const disabledKey = 'singleKeyShortcutsDisabled';
const stored = () => {
  try {
    return localStorage.getItem(disabledKey) === 'true';
  } catch {
    return false;
  }
};

/** whether keys that type a character run shortcuts, which people using speech input turn off (WCAG 2.1.4) */
export const singleKeysEnabled = writable(!stored());

export function setSingleKeys(enabled: boolean) {
  try {
    localStorage.setItem(disabledKey, String(!enabled));
  } catch {
    // the profile still has it
  }
  singleKeysEnabled.set(enabled);
}

/** offers an action until the returned function is called */
export function registerAction(action: PageAction): () => void {
  pageActions.update(actions => [...actions.filter(entry => entry.id !== action.id), action]);

  return () => pageActions.update(actions => actions.filter(entry => entry !== action));
}

/** offers several actions until the returned function is called */
export function registerActions(actions: PageAction[]): () => void {
  const removers = actions.map(registerAction);

  return () => removers.forEach(remove => remove());
}

/** whether keys are going into a field, which they belong to */
export function isTyping(target: EventTarget | null): boolean {
  const element = target as HTMLElement | null;
  if (element?.isContentEditable) {
    return true;
  }
  // tick boxes and radio buttons take no characters
  if (element?.tagName === 'INPUT') {
    return !['checkbox', 'radio'].includes((element as HTMLInputElement).type);
  }

  return ['TEXTAREA', 'SELECT'].includes(element?.tagName ?? '');
}

// a popover, such as a gauge's list of who is who, opens under a passing pointer and is not in the way
const openDialogs = () =>
  Array.from(document.querySelectorAll('[role="dialog"]:not([data-popover]), [role="alertdialog"]'));

/** whether another dialog has the person's attention */
export const dialogOpen = () => openDialogs().length > 0;

// the one painted over the rest, the later in the page where two share a layer
const topDialog = (dialogs: Element[]) => {
  const layer = (dialog: Element) => Number(dialog.closest<HTMLElement>('[data-modal-layer]')?.dataset.modalLayer ?? 0);

  return dialogs.reduce((top, dialog) => (layer(dialog) >= layer(top) ? dialog : top));
};

/** whether nothing is open over whatever the given element is part of */
export function reachable(within?: PageAction['within']): boolean {
  const dialogs = openDialogs();
  if (dialogs.length === 0) {
    return true;
  }
  const element = within?.();

  return Boolean(element) && topDialog(dialogs).contains(element!);
}

// the keys of a US keyboard, for layouts that type other alphabets
const codes: Record<string, [string, string]> = {
  Slash: ['/', '?'],
  BracketLeft: ['[', '{'],
  BracketRight: [']', '}'],
};

/**
 * The key pressed, as shortcuts name it: the character typed, in lower case, whatever Latin layout is used. Where the
 * layout types another alphabet, such as Cyrillic or Persian, it is the character of the key in that place on a US
 * keyboard.
 */
export function shortcutKey({ key, code = '', shiftKey }: KeyboardEvent): string {
  if (key.length !== 1) {
    return key;
  }
  if (key <= '~') {
    return key.toLowerCase();
  }
  if (/^Key[A-Z]$/.test(code)) {
    return code.slice(3).toLowerCase();
  }

  return codes[code]?.[shiftKey ? 1 : 0] ?? key.toLowerCase();
}

/** whether a key press is one a shortcut may take: not typed into a field, and without a modifier */
export function isShortcutPress(event: KeyboardEvent): boolean {
  if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) {
    return false;
  }
  if (isTyping(event.target)) {
    return false;
  }
  // the arrows choose among radio buttons
  if (event.key.startsWith('Arrow') && (event.target as HTMLInputElement | null)?.type === 'radio') {
    return false;
  }

  // keys that type no character are left on
  return shortcutKey(event).length > 1 || get(singleKeysEnabled);
}

const available = (action: PageAction) => reachable(action.within) && (action.when?.() ?? true);

/** runs the action the key press is for, answering whether there was one */
export function runShortcut(event: KeyboardEvent, actions: PageAction[]): boolean {
  if (!isShortcutPress(event)) {
    return false;
  }
  const key = shortcutKey(event);
  // Shift makes no difference unless an action asks for it
  const named = (name: string) => actions.find(entry => entry.key === name && available(entry));
  // some layouts, such as French, need Shift for the digits of the number row
  const digit = event.shiftKey ? undefined : /^Digit([0-9])$/.exec(event.code)?.[1];
  const action =
    (event.shiftKey ? named(`Shift+${key}`) : undefined) ?? named(key) ?? (digit ? named(digit) : undefined);
  if (!action) {
    return false;
  }
  event.preventDefault();
  if (!(action.once && event.repeat)) {
    action.run();
  }

  return true;
}

const sequenceMs = 1500;

/**
 * Handles the shortcuts that are two keys in a row. It is to see each key before the page's own handlers, as the
 * second key may mean something else to them.
 */
export function keySequences() {
  let first = '';
  let timer: ReturnType<typeof setTimeout> | undefined;

  const forget = () => {
    clearTimeout(timer);
    first = '';
  };

  return (event: KeyboardEvent, actions: PageAction[]) => {
    // holding Shift on the way to the second key doesn't end the sequence
    if (['Shift', 'CapsLock'].includes(event.key)) {
      return;
    }
    if (!isShortcutPress(event)) {
      forget();
      return;
    }
    const key = shortcutKey(event);
    if (first) {
      const sequence = `${first} ${key}`;
      forget();
      runShortcut(
        event,
        actions.filter(action => action.key === sequence).map(action => ({ ...action, key })),
      );
      return;
    }
    if (actions.some(action => action.key?.startsWith(`${key} `) && available(action))) {
      event.preventDefault();
      first = key;
      timer = setTimeout(forget, sequenceMs);
    }
  };
}

const keyNames: Record<string, string> = {
  Escape: 'Esc',
  ArrowUp: '↑',
  ArrowDown: '↓',
  ArrowLeft: '←',
  ArrowRight: '→',
  Backspace: 'BACKSPACE',
};

/** a shortcut's keys as they are shown, in the order they are pressed */
export const keyLabels = (key: string) =>
  key.split(/ |(?<=Shift|Ctrl)\+/).map(part => keyNames[part] ?? (part.length > 1 ? part : part.toUpperCase()));

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}
