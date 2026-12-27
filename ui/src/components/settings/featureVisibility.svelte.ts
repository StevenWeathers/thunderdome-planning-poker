import { SvelteMap } from 'svelte/reactivity';

import apiclient from '../../apiclient';
import { AppConfig } from '../../config';

import type { ApiClient } from '../../types/apiclient';

/** a feature an organization, department or team can hide */
export type ScopeFeature =
  | 'poker'
  | 'retro'
  | 'sprintReview'
  | 'storyboard'
  | 'checkin'
  | 'healthCheck'
  | 'workingAgreement'
  | 'directory'
  | 'availability'
  | 'roadmaps'
  | 'services'
  | 'initiatives'
  | 'objectives'
  | 'wiki'
  | 'projects'
  | 'shoutouts'
  | 'privateFeedback'
  | 'reviews'
  | 'companyValues'
  | 'goals'
  | 'oneOnOnes'
  | 'competencies'
  | 'growth'
  | 'sketchboards'
  | 'diagrams'
  | 'risks';

export type ScopeFeatureSettings = {
  /** hidden by this level itself */
  hidden: ScopeFeature[];
  /** hidden by the organization or department above, which this level can't show again */
  inherited: ScopeFeature[];
};

export const scopeFeatures: ScopeFeature[] = [
  'poker',
  'retro',
  'sprintReview',
  'storyboard',
  'checkin',
  'healthCheck',
  'workingAgreement',
  'directory',
  'availability',
  'roadmaps',
  'services',
  'initiatives',
  'objectives',
  'wiki',
  'projects',
  'shoutouts',
  'privateFeedback',
  'reviews',
  'companyValues',
  'goals',
  'oneOnOnes',
  'competencies',
  'growth',
  'sketchboards',
  'diagrams',
  'risks',
];

type Owner = { organizationId?: string; departmentId?: string; teamId?: string };

/** the API path of a team, department or organization, whichever the ids name first */
export function scopeApiPrefix({ organizationId, departmentId, teamId }: Owner): string {
  const org = organizationId ? `/api/organizations/${organizationId}` : '/api';
  const department = organizationId && departmentId ? `${org}/departments/${departmentId}` : org;
  if (teamId) {
    return organizationId ? `${department}/teams/${teamId}` : `/api/teams/${teamId}`;
  }

  return department;
}

/** whether the instance has the feature at all, which no setting can override */
export function instanceHasFeature(feature: ScopeFeature): boolean {
  const flags: Partial<Record<ScopeFeature, boolean | undefined>> = {
    poker: AppConfig.FeaturePoker,
    retro: AppConfig.FeatureRetro,
    sprintReview: AppConfig.FeatureSprintReview,
    storyboard: AppConfig.FeatureStoryboard,
    healthCheck: AppConfig.FeatureHealthCheck,
    // the work item features share the projects flag
    availability: AppConfig.FeatureProject,
    roadmaps: AppConfig.FeatureProject,
    services: AppConfig.FeatureProject,
    initiatives: AppConfig.FeatureProject,
    objectives: AppConfig.FeatureProject,
    projects: AppConfig.FeatureProject,
    wiki: !!AppConfig.FeatureWiki,
    sketchboards: !!AppConfig.FeatureSketchboard,
    diagrams: !!AppConfig.FeatureDiagram,
    risks: !!AppConfig.FeatureRisks,
  };

  // the features without a flag are always there
  return feature in flags ? !!flags[feature] : true;
}

// what each owner was last known to hide, so links don't come and go while a page loads, and what is saved shows
// at once in the navigation
const known = new SvelteMap<string, ScopeFeatureSettings>();
const loading = new Map<string, Promise<void>>();

// the pages that use this are all under pages that take care of an expired sign in, so it isn't handled again
const defaultFetch: ApiClient = apiclient(() => {});

/** the settings from a response, leaving everything visible when it isn't one */
export function toScopeFeatureSettings(data: Partial<ScopeFeatureSettings> | undefined): ScopeFeatureSettings {
  return {
    hidden: Array.isArray(data?.hidden) ? data.hidden : [],
    inherited: Array.isArray(data?.inherited) ? data.inherited : [],
  };
}

/** keeps what an owner hides, as saved */
export function rememberScopeFeatures(prefix: string, settings: ScopeFeatureSettings) {
  known.set(prefix, toScopeFeatureSettings(settings));
}

/** gets what the owner at the API prefix hides, once at a time */
export function loadScopeFeatures(prefix: string, xfetch: ApiClient = defaultFetch): Promise<void> {
  const pending = loading.get(prefix);
  if (pending) {
    return pending;
  }

  const request = xfetch(`${prefix}/features`)
    .then(res => res.json())
    .then(result => {
      known.set(prefix, toScopeFeatureSettings(result.data));
    })
    .catch(() => {
      // everything stays visible when it can't be told
    })
    .finally(() => {
      loading.delete(prefix);
    });
  loading.set(prefix, request);

  return request;
}

/** whether a setting of the owner or one above hides the feature, whatever the instance has */
export function scopeFeatureHidden(prefix: string, feature: ScopeFeature): boolean {
  const settings = known.get(prefix);

  return !!settings && (settings.hidden.includes(feature) || settings.inherited.includes(feature));
}

/** whether the feature shows for the owner, true until it is known to be hidden */
export function scopeFeatureVisible(prefix: string, feature: ScopeFeature): boolean {
  return instanceHasFeature(feature) && !scopeFeatureHidden(prefix, feature);
}

/**
 * loads what the owner hides, and tells whether a feature shows. Its `hidden` tells whether a setting hides it, which
 * is what a page of the feature says, as a page of a feature the instance doesn't have is not offered at all.
 */
export function useScopeFeatures(getPrefix: () => string) {
  $effect(() => {
    void loadScopeFeatures(getPrefix());
  });

  return Object.assign((feature: ScopeFeature) => scopeFeatureVisible(getPrefix(), feature), {
    hidden: (feature: ScopeFeature) => scopeFeatureHidden(getPrefix(), feature),
  });
}
