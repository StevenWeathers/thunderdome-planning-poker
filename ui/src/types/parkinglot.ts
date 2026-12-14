import type { LinkedItem } from './workitem';
import type { TeamUser } from './team';

export type ParkingLotSeverity = 'low' | 'medium' | 'high' | 'critical';
export type ParkingLotStatus = 'open' | 'resolved' | 'dropped';

/** a topic a team's standup parked, to be dealt with after it */
export type ParkingLotItem = {
  id: string;
  teamId: string;
  title: string;
  /** sanitized HTML */
  description: string;
  /** who parked it, empty when their account is gone */
  reporter: TeamUser | null;
  owner: TeamUser | null;
  severity: ParkingLotSeverity;
  status: ParkingLotStatus;
  resolution: string;
  resolvedBy: TeamUser | null;
  resolvedDate: string | null;
  checkinId: string | null;
  /** the day of the check-in it was raised from */
  checkinDate: string | null;
  /** the work item it is linked to, as the person looking may see it */
  workItem: LinkedItem | null;
  daysParked: number;
  createdDate: string;
  updatedDate: string;
};

export type ParkingLotSummary = {
  openCount: number;
  /** empty when none are open */
  highestSeverity: ParkingLotSeverity | '';
};

/** what a person says of an item they park or change */
export type ParkingLotItemInput = {
  title: string;
  description?: string;
  ownerId?: string;
  severity?: ParkingLotSeverity;
  checkinId?: string;
  /** empty for none, and left out to keep the one it has */
  workItemId?: string;
};
