import { getContext, setContext } from 'svelte';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

/** what a story shown anywhere in a game needs to list its links */
export interface StoryLinks {
  basePath: (storyId: string) => string;
  readonly canManage: boolean;
  readonly version: number;
  xfetch: ApiClient;
  notifications: NotificationService;
}

const key = Symbol('story-links');

export const provideStoryLinks = (value: StoryLinks | undefined) => setContext(key, value);

export const useStoryLinks = () => getContext<StoryLinks | undefined>(key);
