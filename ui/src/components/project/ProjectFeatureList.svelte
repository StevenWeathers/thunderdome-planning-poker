<script lang="ts">
  import { offeredFeatures } from './projectFeatures';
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
  };

  // sprints are planned from the backlog, so can't be without it
  const needsBacklog = (feature: ProjectFeature) => feature === 'sprints' && off.includes('backlog');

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
          checked={!off.includes(feature) && !needsBacklog(feature)}
          disabled={needsBacklog(feature)}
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
