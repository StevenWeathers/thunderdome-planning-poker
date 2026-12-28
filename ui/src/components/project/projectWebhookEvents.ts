/** the events a webhook can choose, in the order the server lists them */
export const webhookEvents = [
  'item.created',
  'item.updated',
  'item.status_changed',
  'item.deleted',
  'item.commented',
  'item.approval_requested',
  'item.approval_decided',
  'sprint.started',
  'sprint.completed',
  'release.released',
  'release.notes_published',
  'test.run_created',
  'test.run_closed',
  'test.result_recorded',
  'wiki.page_created',
  'wiki.page_updated',
  'wiki.page_moved',
  'wiki.page_deleted',
  'wiki.page_restored',
  'wiki.approval_requested',
  'wiki.approval_decided',
] as const;

export type WebhookEvent = (typeof webhookEvents)[number];

/** the events the webhooks of a team, department or organization can choose, which are those of its wiki */
export const wikiWebhookEvents = webhookEvents.filter(event => event.startsWith('wiki.'));

/** the events the webhooks of an organization can choose, which are about its people */
export const organizationWebhookEvents = [
  'member.roles_changed',
  'member.reporting_line_changed',
  'member.joined',
  'member.left',
  'member.disabled',
  'member.enabled',
] as const;
