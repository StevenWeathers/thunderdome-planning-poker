import { getContext, setContext } from 'svelte';

export type Mentionable = { id: string; name: string };

const key = Symbol('retroMentionable');

/** tells everything below who can be mentioned in the retro's comments: all who joined it and its team */
export function provideMentionable(mentionable: () => Mentionable[]) {
  setContext(key, mentionable);
}

/** the people who can be mentioned, or undefined where nothing above says so and they must be asked for */
export function useMentionable(): (() => Mentionable[]) | undefined {
  return getContext<(() => Mentionable[]) | undefined>(key);
}
