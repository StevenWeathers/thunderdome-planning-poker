import { getContext, setContext } from 'svelte';

import { AppConfig } from '../../config';
import type { ProjectFeature } from '../../types/project';

export type FeatureCheck = (feature: ProjectFeature) => boolean;

/** the features that can't be on without another, as the API turns them off together */
export const featureParents: Partial<Record<ProjectFeature, ProjectFeature>> = {
  cycles: 'sprints',
  cooldown: 'sprints',
  pitches: 'sprints',
  hillCharts: 'sprints',
  traceability: 'reports',
  incidents: 'reports',
};

/** the features that are off unless a project asks for them */
export const optInFeatures: ProjectFeature[] = ['cycles', 'cooldown', 'pitches', 'hillCharts', 'tests'];

/** whether the project has the feature on, going by those it has turned off */
export const featureEnabled = (disabled: ProjectFeature[] | undefined, feature: ProjectFeature): boolean => {
  const parent = featureParents[feature];

  return !disabled?.includes(feature) && (!parent || featureEnabled(disabled, parent));
};

/** the features a project can turn off, leaving out those the instance doesn't have */
export function offeredFeatures(): ProjectFeature[] {
  const instance: Partial<Record<ProjectFeature, boolean>> = {
    poker: AppConfig.FeaturePoker,
    retros: AppConfig.FeatureRetro,
    sprintReviews: AppConfig.FeatureSprintReview,
    storyboards: AppConfig.FeatureStoryboard,
    // off unless the instance says it has one
    wiki: !!AppConfig.FeatureWiki,
    feedback: AppConfig.FeatureFeedbackPortal,
    risks: AppConfig.FeatureRisks,
  };
  const all: ProjectFeature[] = [
    'board',
    'backlog',
    'sprints',
    'releases',
    'timeline',
    'roadmaps',
    'reports',
    'timeTracking',
    'poker',
    'retros',
    'sprintReviews',
    'storyboards',
    'wiki',
    'traceability',
    'incidents',
    'services',
    'feedback',
    'dependencies',
    'diagrams',
    'sketchboards',
    'risks',
    'cycles',
    'cooldown',
    'pitches',
    'hillCharts',
    'tests',
  ];

  return all.filter(feature => instance[feature] !== false);
}

// the work item fields that belong to a feature
const fieldFeatures: Record<string, ProjectFeature> = {
  sprint: 'sprints',
  release: 'releases',
  estimate: 'timeTracking',
};

/** whether a work item field, such as a table column, is of a feature that is on or of none */
export const fieldEnabled = (field: string, enabled: FeatureCheck) =>
  !fieldFeatures[field] || enabled(fieldFeatures[field]);

const key = Symbol('projectFeatures');

/** tells everything below which of the project's features are on */
export function provideProjectFeatures(enabled: FeatureCheck) {
  setContext(key, enabled);
}

/** reports whether a feature is on, which it is unless something above says otherwise */
export function useProjectFeatures(): FeatureCheck {
  return getContext<FeatureCheck | undefined>(key) ?? (() => true);
}
