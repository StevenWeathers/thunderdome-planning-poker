export type OneOnOneFrequency = '' | 'weekly' | 'biweekly' | 'monthly';

/** canWrite is false for someone who only looks on */
export type OneOnOneOrganization = { id: string; name: string; canWrite: boolean };

/** linked people report one to the other, and need not agree first */
export type OneOnOnePerson = { id: string; name: string; linked: boolean };

export type OneOnOne = {
  id: string;
  organizationId: string;
  organizationName: string;
  /** both empty once their account is deleted */
  otherId: string;
  otherName: string;
  frequency: OneOnOneFrequency;
  requested: boolean;
  requestedByMe: boolean;
  /** false for one that has ended, which can still be read */
  canWrite: boolean;
  /** YYYY-MM-DD, empty when no meeting is planned */
  nextDate: string;
  /** YYYY-MM-DD, empty until a meeting has been held */
  lastDate: string;
  openTopics: number;
  openActions: number;
};

export type OneOnOneTalkingPoint = { type: 'goal' | 'growth' | 'shoutout' | 'feedback'; id: string; title: string };

export type OneOnOneItem = {
  id: string;
  kind: 'topic' | 'action';
  content: string;
  authorId: string;
  assigneeId: string;
  done: boolean;
  refType: '' | OneOnOneTalkingPoint['type'];
  /** empty where the reader can't open what was brought */
  refTitle: string;
};

export type OneOnOneMeeting = {
  id: string;
  date: string;
  closed: boolean;
  /** only the person reading can see it */
  note: string;
  items: OneOnOneItem[];
};

export type OneOnOneDetail = OneOnOne & { meetings: OneOnOneMeeting[] };
