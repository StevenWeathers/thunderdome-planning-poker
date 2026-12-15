import { writable } from 'svelte/store';

export type DefinitionOverrideRequest = {
  /** what the criteria left unticked are */
  message: string;
  mode: 'warn' | 'block';
  /** answers whether the person goes ahead anyway */
  resolve: (goAhead: boolean) => void;
};

/** the question being asked, which `DefinitionOverrideModal` shows */
export const definitionOverrideRequest = writable<DefinitionOverrideRequest | null>(null);

/** asks the person whether to go ahead past criteria left unticked */
export function askDefinitionOverride(message: string, mode: 'warn' | 'block'): Promise<boolean> {
  return new Promise(resolve => {
    definitionOverrideRequest.update(open => {
      // only one question at a time, the one before it is turned down
      open?.resolve(false);

      return { message, mode, resolve };
    });
  });
}
