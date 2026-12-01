import { getContext, setContext } from 'svelte';

const key = Symbol('viewOnly');

/** marks everything below as shown to someone who may only look, the server refuses their changes */
export function provideViewOnly(viewOnly: () => boolean) {
  setContext(key, viewOnly);
}

/** reports whether the user may only look, false unless something above says otherwise */
export function useViewOnly(): () => boolean {
  return getContext<(() => boolean) | undefined>(key) ?? (() => false);
}
