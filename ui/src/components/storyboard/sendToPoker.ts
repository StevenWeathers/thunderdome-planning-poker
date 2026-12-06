import { getContext, setContext } from 'svelte';

/** opens the dialog for sending stories to a Poker Planning game, with a name for what they are from */
export type SendToPoker = (label: string, storyIds: string[]) => void;

const key = Symbol('storyboardSendToPoker');

/** gives the components below what sends stories to a game, or nothing where that isn't on offer */
export function provideSendToPoker(send: () => SendToPoker | null) {
  setContext(key, send);
}

/** what sends stories to a game, null for those who can't or where games are turned off */
export function useSendToPoker(): () => SendToPoker | null {
  return getContext<(() => SendToPoker | null) | undefined>(key) ?? (() => null);
}
