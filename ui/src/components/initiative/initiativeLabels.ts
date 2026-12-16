import type { InitiativeStatus } from '../../types/initiative';

const statusKeys = {
  planned: 'initiativeStatusPlanned',
  on_track: 'initiativeStatusOnTrack',
  at_risk: 'initiativeStatusAtRisk',
  off_track: 'initiativeStatusOffTrack',
  done: 'initiativeStatusDone',
} as const;

/** the key of the name of a status */
export const initiativeStatusKey = (status: InitiativeStatus) => statusKeys[status] ?? statusKeys.planned;

/** the badge color of a status */
export function initiativeStatusColor(status: InitiativeStatus): 'gray' | 'green' | 'yellow' | 'red' | 'blue' {
  switch (status) {
    case 'on_track':
      return 'green';
    case 'at_risk':
      return 'yellow';
    case 'off_track':
      return 'red';
    case 'done':
      return 'blue';
    default:
      return 'gray';
  }
}

/** the color of the bar that shows progress, matching the status */
export function initiativeStatusBar(status: InitiativeStatus): string {
  switch (status) {
    case 'on_track':
      return 'bg-green-500';
    case 'at_risk':
      return 'bg-yellow-500';
    case 'off_track':
      return 'bg-red-500';
    case 'done':
      return 'bg-blue-500';
    default:
      return 'bg-gray-400';
  }
}

/** the problem the API reported, as the key of the message that says it */
export function initiativeErrorKey(
  code: string,
):
  | 'initiativeInvalid'
  | 'initiativeSubscription'
  | 'initiativeItemsFull'
  | 'initiativeTeamInvalid'
  | 'initiativeItemInvalid'
  | null {
  if (code === 'INITIATIVE_INVALID') return 'initiativeInvalid';
  if (code === 'INITIATIVE_ITEMS_FULL') return 'initiativeItemsFull';
  if (code === 'INITIATIVE_TEAM_INVALID') return 'initiativeTeamInvalid';
  if (code === 'INITIATIVE_ITEM_INVALID') return 'initiativeItemInvalid';
  if (code.endsWith('_SUBSCRIPTION_REQUIRED')) return 'initiativeSubscription';

  return null;
}
