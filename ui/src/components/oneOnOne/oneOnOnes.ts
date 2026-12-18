import type { OneOnOneFrequency, OneOnOneTalkingPoint } from '../../types/oneOnOne';

export const frequencies: OneOnOneFrequency[] = ['', 'weekly', 'biweekly', 'monthly'];

export const frequencyKeys = {
  '': 'oneOnOneOnce',
  weekly: 'oneOnOneWeekly',
  biweekly: 'oneOnOneBiweekly',
  monthly: 'oneOnOneMonthly',
} as const;

export const pointKeys: Record<OneOnOneTalkingPoint['type'], 'goal' | 'growthAction' | 'shoutout' | 'privateFeedback'> =
  {
    goal: 'goal',
    growth: 'growthAction',
    shoutout: 'shoutout',
    feedback: 'privateFeedback',
  };

/** today as YYYY-MM-DD where the person is */
export function today(): string {
  const now = new Date();

  return new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
}
