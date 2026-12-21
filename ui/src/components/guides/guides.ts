// The agile guides there are, which the index and the related guides list. Their text is English only, so it stays out
// of the translation files. Each guide's content is loaded with its page, never with the index.
import { appRoutes } from '../../config';
import type { ModuleLoader } from '../../pageLoader';

export interface Guide {
  slug: string;
  title: string;
  summary: string;
  load: ModuleLoader;
}

export const guides: Guide[] = [
  {
    slug: 'story-mapping',
    title: 'Story Mapping',
    summary:
      'Lay your product out along the journey your users take, find what is missing, and slice releases that are useful on their own.',
    load: () => import('../../pages/guides/StoryMappingGuide.svelte'),
  },
];

export const guidePath = (slug: string) => `${appRoutes.guides}/${slug}`;
