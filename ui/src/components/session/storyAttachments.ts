import { getContext, setContext } from 'svelte';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

/** what a story shown anywhere in a game needs to list its attachments */
export interface StoryAttachments {
  basePath: (storyId: string) => string;
  readonly canManage: boolean;
  readonly version: number;
  xfetch: ApiClient;
  notifications: NotificationService;
}

const key = Symbol('story-attachments');

export const provideStoryAttachments = (value: StoryAttachments | undefined) => setContext(key, value);

export const useStoryAttachments = () => getContext<StoryAttachments | undefined>(key);
