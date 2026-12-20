import type { TeamCheckin } from '../../types/team';

// a check-in is blocked when something is written under blockers, or work items are named under them
export const isBlocked = (checkin: Pick<TeamCheckin, 'blockers' | 'workItems'>): boolean =>
  checkin.blockers !== '' || (checkin.workItems ?? []).some(entry => entry.field === 'blockers');

export const needsDiscussion = (checkin: Pick<TeamCheckin, 'blockers' | 'discuss' | 'workItems'>): boolean =>
  checkin.discuss !== '' || isBlocked(checkin);
