<script lang="ts">
  import { featureEnabled, featureParents, offeredFeatures } from './projectFeatures';
  import LL from '../../i18n/i18n-svelte';

  import type { ProjectFeature } from '../../types/project';

  interface Props {
    /** the features turned off, which can include some the instance doesn't have so they are kept as they were */
    off: ProjectFeature[];
    idPrefix?: string;
  }

  let { off = $bindable(), idPrefix = 'feature' }: Props = $props();

  const labels: Record<ProjectFeature, () => string> = {
    board: () => $LL.workItemBoard(),
    backlog: () => $LL.backlog(),
    sprints: () => $LL.projectFeatureSprints(),
    releases: () => $LL.releases(),
    timeline: () => $LL.timeline(),
    roadmaps: () => $LL.roadmaps(),
    reports: () => $LL.reports(),
    timeTracking: () => $LL.projectFeatureTimeTracking(),
    poker: () => $LL.battles(),
    retros: () => $LL.retros(),
    storyboards: () => $LL.storyboards(),
    wiki: () => $LL.wiki(),
    traceability: () => $LL.traceability(),
    incidents: () => $LL.incidents(),
    services: () => $LL.services(),
    feedback: () => $LL.feedback(),
    dependencies: () => $LL.dependencies(),
    cycles: () => $LL.projectFeatureCycles(),
    cooldown: () => $LL.projectFeatureCooldown(),
    pitches: () => $LL.projectFeaturePitches(),
    hillCharts: () => $LL.projectFeatureHillCharts(),
  };

  // some can't be on without another, such as sprints without the backlog
  const needsParent = (feature: ProjectFeature) => {
    const parent = featureParents[feature];

    return !!parent && !featureEnabled(off, parent);
  };

  function toggle(feature: ProjectFeature, on: boolean) {
    off = on ? off.filter(other => other !== feature) : [...off, feature];
  }
</script>

<ul class="grid grid-cols-1 gap-2 sm:grid-cols-2">
  {#each offeredFeatures() as feature (feature)}
    <li>
      <label class="flex cursor-pointer items-center gap-2">
        <input
          type="checkbox"
          class="h-4 w-4"
          id={`${idPrefix}-${feature}`}
          checked={!off.includes(feature) && !needsParent(feature)}
          disabled={needsParent(feature)}
          onchange={event => toggle(feature, event.currentTarget.checked)}
        />
        {labels[feature]()}
      </label>
    </li>
  {/each}
</ul>
{#if off.includes('backlog')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeaturesSprintsHint()}</p>
{/if}
{#if !off.includes('cycles')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeatureCyclesHint()}</p>
{/if}
{#if !off.includes('cooldown')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeatureCooldownHint()}</p>
{/if}
{#if !off.includes('pitches')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeaturePitchesHint()}</p>
{/if}
{#if !off.includes('hillCharts')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeatureHillChartsHint()}</p>
{/if}
{#if off.includes('reports')}
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectFeaturesReportsHint()}</p>
{/if}
