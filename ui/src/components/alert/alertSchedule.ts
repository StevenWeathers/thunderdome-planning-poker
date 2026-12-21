import { fromLocalInput, toLocalInput } from '../workitem/incident';

export type AlertStatus = 'scheduled' | 'live' | 'ended' | 'off';

type Scheduled = { active: boolean; startsAt?: string | null; endsAt?: string | null };

/** where an alert is in its schedule, matching when the server shows it */
export function alertStatus({ active, startsAt, endsAt }: Scheduled, now: number = Date.now()): AlertStatus {
  if (!active) {
    return 'off';
  }
  if (endsAt && new Date(endsAt).getTime() <= now) {
    return 'ended';
  }

  return startsAt && new Date(startsAt).getTime() > now ? 'scheduled' : 'live';
}

/** the time to save for an input, keeping the saved one, seconds and all, when the input wasn't changed */
export function scheduleTime(input: string, saved: string | null): string | null {
  return saved && input === toLocalInput(saved) ? saved : fromLocalInput(input) || null;
}

export const timeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;
