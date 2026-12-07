import { getContext, setContext } from 'svelte';

export const showAuthorsKey = Symbol('showAuthors');

/** tells everything below whether cards name who wrote them, which an anonymous retro doesn't */
export function provideShowAuthors(showAuthors: () => boolean) {
  setContext(showAuthorsKey, showAuthors);
}

/** reports whether cards name their author, false unless something above says otherwise */
export function useShowAuthors(): () => boolean {
  return getContext<(() => boolean) | undefined>(showAuthorsKey) ?? (() => false);
}
