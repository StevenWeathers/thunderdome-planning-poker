import type { CatalogLifecycle, CatalogLinkKind } from '../../types/catalog';

/** the badge color of a lifecycle */
export function lifecycleColor(lifecycle: CatalogLifecycle): 'blue' | 'green' | 'red' {
  return lifecycle === 'production' ? 'green' : lifecycle === 'deprecated' ? 'red' : 'blue';
}

/** the problem the API reported, as the key of the message that says it */
export function catalogErrorKey(code: string): 'serviceExists' | 'serviceInvalid' | 'serviceSubscription' | null {
  if (code === 'CATALOG_SERVICE_EXISTS') return 'serviceExists';
  if (code === 'CATALOG_SERVICE_INVALID') return 'serviceInvalid';
  if (code.endsWith('_SUBSCRIPTION_REQUIRED')) return 'serviceSubscription';

  return null;
}

const lifecycleKeys = {
  experimental: 'serviceLifecycleExperimental',
  production: 'serviceLifecycleProduction',
  deprecated: 'serviceLifecycleDeprecated',
} as const;

const linkKindKeys = {
  repository: 'serviceLinkRepository',
  dashboard: 'serviceLinkDashboard',
  on_call: 'serviceLinkOnCall',
  documentation: 'serviceLinkDocumentation',
  other: 'serviceLinkOther',
} as const;

/** the key of the name of a lifecycle */
export const lifecycleKey = (lifecycle: CatalogLifecycle) => lifecycleKeys[lifecycle] ?? lifecycleKeys.experimental;

/** the key of the name of a kind of link */
export const linkKindKey = (kind: CatalogLinkKind) => linkKindKeys[kind] ?? linkKindKeys.other;
