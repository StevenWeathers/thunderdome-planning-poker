import { getContext, setContext } from 'svelte';

const key = Symbol('storyboardSharedBoard');

/**
 * marks everything below as a storyboard read by its view only link: it has nothing about people, comments, notes,
 * attachments or story links, so the board's parts leave out what they would offer for those
 */
export function provideSharedBoard() {
  setContext(key, true);
}

export function useSharedBoard(): boolean {
  return getContext<boolean | undefined>(key) === true;
}
