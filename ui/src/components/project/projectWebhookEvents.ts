/** the events a webhook can choose, in the order the server lists them */
export const webhookEvents = [
  'item.created',
  'item.updated',
  'item.status_changed',
  'item.deleted',
  'item.commented',
  'sprint.started',
  'sprint.completed',
  'release.released',
] as const;

export type WebhookEvent = (typeof webhookEvents)[number];
