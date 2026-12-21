import type { ItemAssignee } from './workitem';

/** what time that isn't on a work item is logged against, such as a standup */
export type TimeCategory = {
  id: string;
  name: string;
  color: string;
  sortOrder: number;
  /** archived categories keep their time but take no more */
  archived: boolean;
  /** how many entries are logged against it */
  entryCount: number;
};

/** time someone spent on a project that isn't on a work item */
export type TimeEntry = {
  id: string;
  projectId: string;
  /** null when their account is gone */
  author: ItemAssignee | null;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  sprintId: string | null;
  minutes: number;
  /** when the time began, a UTC moment */
  startedAt: string;
  /** plain text, line breaks kept */
  description: string;
  createdAt: string;
};

/** a meeting a project holds again and again, such as a standup */
export type ProjectCeremony = {
  id: string;
  projectId: string;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  title: string;
  durationMinutes: number;
  /** HH:MM on a 24 hour clock, in timeZone */
  startTime: string;
  /** an IANA zone such as America/New_York */
  timeZone: string;
  /** 0 for Sunday to 6 for Saturday */
  weekdays: number[];
  /** 1 for every week, 2 for every other week */
  intervalWeeks: number;
  /** YYYY-MM-DD */
  startDate: string;
  /** YYYY-MM-DD, empty when it has none */
  endDate: string;
  active: boolean;
  allMembers: boolean;
  attendees: ItemAssignee[];
  /** days called off, YYYY-MM-DD */
  cancelledDates: string[];
  createdAt: string;
};

/** one time a ceremony is held */
export type CeremonyOccurrence = {
  ceremonyId: string;
  /** YYYY-MM-DD in the ceremony's time zone */
  date: string;
  startsAt: string;
  endsAt: string;
  cancelled: boolean;
};

/** an occurrence of a ceremony a person is asked to confirm or skip */
export type PendingCeremonyOccurrence = {
  ceremonyId: string;
  title: string;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  durationMinutes: number;
  /** YYYY-MM-DD in the ceremony's time zone */
  date: string;
  startsAt: string;
  endsAt: string;
};

export type TimeSuggestionSource = 'POKER' | 'RETRO' | 'STORYBOARD';

/** time a person may have spent on a game, retro or storyboard, logged only when they confirm it */
export type TimeSuggestion = {
  sourceType: TimeSuggestionSource;
  sourceId: string;
  name: string;
  /** the category that fits it, empty when none does */
  categoryId: string;
  /** null when it can't be worked out, and the person has to say */
  minutes: number | null;
  startedAt: string;
  endedAt: string;
  /** the scheduled ceremony it was held in, empty when it was not in one */
  ceremonyId: string;
  ceremonyTitle: string;
  occurrenceDate: string;
};
