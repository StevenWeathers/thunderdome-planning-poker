import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { StoryboardStoryStatus } from '../../types/storyboard';

// whole class names, so that they are in the stylesheet
export const colorSwatch: Record<string, string> = {
  gray: 'bg-gray-400',
  red: 'bg-red-400',
  orange: 'bg-orange-400',
  yellow: 'bg-yellow-400',
  green: 'bg-green-400',
  teal: 'bg-teal-400',
  blue: 'bg-blue-400',
  indigo: 'bg-indigo-400',
  purple: 'bg-purple-400',
  pink: 'bg-pink-400',
};

export const storyStatusLabel = (status: StoryboardStoryStatus, LL: TranslationFunctions) =>
  status === 'todo'
    ? LL.workItemStatusToDo()
    : status === 'in_progress'
      ? LL.workItemStatusInProgress()
      : LL.workItemStatusDone();
