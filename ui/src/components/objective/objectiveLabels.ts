import type { KeyResultSource, ObjectiveStatus } from '../../types/objective';

const statusKeys = {
  on_track: 'objectiveStatusOnTrack',
  at_risk: 'objectiveStatusAtRisk',
  off_track: 'objectiveStatusOffTrack',
} as const;

const sourceKeys = {
  manual: 'keyResultSourceManual',
  items: 'keyResultSourceItems',
  epics: 'keyResultSourceEpics',
  releases: 'keyResultSourceReleases',
  initiatives: 'keyResultSourceInitiatives',
} as const;

/** the key of the name of a confidence status */
export const statusKey = (status: ObjectiveStatus) => statusKeys[status] ?? statusKeys.on_track;

/** the key of the name of how a key result is measured */
export const sourceKey = (source: KeyResultSource) => sourceKeys[source] ?? sourceKeys.manual;

/** the badge color of a confidence status */
export function statusColor(status: ObjectiveStatus): 'green' | 'yellow' | 'red' {
  return status === 'on_track' ? 'green' : status === 'at_risk' ? 'yellow' : 'red';
}

/** the color of the bar that shows progress, matching the status */
export function statusBar(status: ObjectiveStatus): string {
  return status === 'on_track' ? 'bg-green-500' : status === 'at_risk' ? 'bg-yellow-500' : 'bg-red-500';
}

/** the problem the API reported, as the key of the message that says it */
export function objectiveErrorKey(
  code: string,
): 'objectiveInvalid' | 'objectiveSubscription' | 'objectiveForbidden' | 'objectiveKeyResultsFull' | null {
  if (code === 'OBJECTIVE_INVALID') return 'objectiveInvalid';
  if (code === 'OBJECTIVE_FORBIDDEN') return 'objectiveForbidden';
  if (code === 'OBJECTIVE_KEY_RESULTS_FULL') return 'objectiveKeyResultsFull';
  if (code.endsWith('_SUBSCRIPTION_REQUIRED')) return 'objectiveSubscription';

  return null;
}
