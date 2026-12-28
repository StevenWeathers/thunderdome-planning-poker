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
    sprintReviews: () => $LL.sprintReviews(),
    storyboards: () => $LL.storyboards(),
    wiki: () => $LL.wiki(),
    traceability: () => $LL.traceability(),
    incidents: () => $LL.incidents(),
    services: () => $LL.services(),
    feedback: () => $LL.feedback(),
    dependencies: () => $LL.dependencies(),
    diagrams: () => $LL.diagrams(),
    sketchboards: () => $LL.sketchboards(),
    risks: () => $LL.risks(),
    cycles: () => $LL.projectFeatureCyclesUnderSprints(),
    cooldown: () => $LL.projectFeatureCooldown(),
    pitches: () => $LL.projectFeaturePitches(),
    hillCharts: () => $LL.projectFeatureHillCharts(),
    tests: () => $LL.tests(),
  };

  // some can't be on without another, such as cooldown without sprints
  const needsParent = (feature: ProjectFeature) => {
    const parent = featureParents[feature];

    return !!parent && !featureEnabled(off, parent);
  };

  // cycles change how sprints behave, so unticking sprints mustn't look like a way to keep only cycles
  const cyclesOn = $derived(featureEnabled(off, 'cycles'));
  const locked = (feature: ProjectFeature) => feature === 'sprints' && cyclesOn;

  function toggle(feature: ProjectFeature, on: boolean) {
    off = on ? off.filter(other => other !== feature) : [...off, feature];
  }
</script>

{#snippet checkbox(feature: ProjectFeature)}
  <label class="flex cursor-pointer items-center gap-2">
    <input
      type="checkbox"
      class="h-4 w-4 disabled:cursor-not-allowed disabled:opacity-50"
      id={`${idPrefix}-${feature}`}
      checked={!off.includes(feature) && !needsParent(feature)}
      disabled={needsParent(feature) || locked(feature)}
      aria-describedby={locked(feature) ? `${idPrefix}-sprints-locked` : undefined}
      onchange={event => toggle(feature, event.currentTarget.checked)}
    />
    {labels[feature]()}
  </label>
{/snippet}

<ul class="grid grid-cols-1 gap-2 sm:grid-cols-2">
  {#each offeredFeatures().filter(feature => feature !== 'cycles') as feature (feature)}
    <li>
      {@render checkbox(feature)}
      {#if feature === 'sprints'}
        <div class="ms-6 mt-2">
          {@render checkbox('cycles')}
          {#if cyclesOn}
            <p id={`${idPrefix}-sprints-locked`} class="text-sm text-gray-600 dark:text-gray-400">
              {$LL.projectFeatureSprintsLockedHint()}
            </p>
          {/if}
        </div>
      {/if}
    </li>
  {/each}
</ul>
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
