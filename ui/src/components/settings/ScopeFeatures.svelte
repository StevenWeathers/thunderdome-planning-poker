<script lang="ts">
  import { onMount } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import {
    instanceHasFeature,
    rememberScopeFeatures,
    scopeFeatures,
    toScopeFeatureSettings,
    type ScopeFeature,
    type ScopeFeatureSettings,
  } from './featureVisibility.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // the API path of the organization, department or team
    apiPrefix: string;
    isAdmin?: boolean;
  }

  let { xfetch, notifications, apiPrefix, isAdmin = false }: Props = $props();

  let hidden = $state<ScopeFeature[]>([]);
  let inherited = $state<ScopeFeature[]>([]);
  let loaded = $state(false);

  // the features the instance has, since those it doesn't have can't be shown by a setting
  const offered = scopeFeatures.filter(instanceHasFeature);

  const labels = $derived<Record<ScopeFeature, string>>({
    poker: $LL.scopeFeaturesPoker(),
    retro: $LL.retros(),
    sprintReview: $LL.sprintReviews(),
    storyboard: $LL.storyboards(),
    checkin: $LL.checkins(),
    healthCheck: $LL.healthChecks(),
    workingAgreement: $LL.workingAgreement(),
    directory: $LL.directory(),
    availability: $LL.availability(),
    roadmaps: $LL.roadmaps(),
    services: $LL.services(),
    initiatives: $LL.initiatives(),
    objectives: $LL.objectives(),
    wiki: $LL.wiki(),
    projects: $LL.projects(),
    shoutouts: $LL.shoutouts(),
    privateFeedback: $LL.privateFeedback(),
    reviews: $LL.reviews(),
    companyValues: $LL.companyValues(),
    goals: $LL.goals(),
    oneOnOnes: $LL.oneOnOnes(),
    competencies: $LL.competencies(),
    growth: $LL.growth(),
    sketchboards: $LL.sketchboards(),
    risks: $LL.risks(),
    diagrams: $LL.diagrams(),
  });

  function toggle(feature: ScopeFeature, visible: boolean) {
    hidden = visible ? hidden.filter(entry => entry !== feature) : [...hidden, feature];
  }

  function apply(settings: ScopeFeatureSettings) {
    settings = toScopeFeatureSettings(settings);
    hidden = settings.hidden;
    inherited = settings.inherited;
  }

  function save(event: Event) {
    event.preventDefault();

    xfetch(`${apiPrefix}/features`, { method: 'PUT', body: { hidden } })
      .then(res => res.json())
      .then(result => {
        apply(result.data);
        rememberScopeFeatures(apiPrefix, result.data);
        notifications.success($LL.scopeFeaturesSaveSuccess());
      })
      .catch(() => {
        notifications.danger($LL.scopeFeaturesSaveError());
      });
  }

  onMount(() => {
    xfetch(`${apiPrefix}/features`)
      .then(res => res.json())
      .then(result => {
        apply(result.data);
        rememberScopeFeatures(apiPrefix, result.data);
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.scopeFeaturesGetError());
      });
  });
</script>

{#if isAdmin}
  <form class="mb-8 max-w-3xl" onsubmit={save} data-testid="scope-features">
    <h2 class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scopeFeaturesTitle()}</h2>
    <p class="mb-4 text-gray-600 dark:text-gray-300">{$LL.scopeFeaturesDescription()}</p>

    <ul class="mb-4 grid gap-2 sm:grid-cols-2">
      {#each offered as feature (feature)}
        {@const locked = inherited.includes(feature)}
        <li>
          <label class="flex items-center gap-3 dark:text-gray-200 {locked ? 'opacity-60' : 'cursor-pointer'}">
            <input
              type="checkbox"
              class="h-5 w-5 rounded border-gray-300 text-indigo-600 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500"
              checked={!locked && !hidden.includes(feature)}
              disabled={!loaded || locked}
              onchange={event => toggle(feature, event.currentTarget.checked)}
              data-testid="scope-feature-{feature}"
            />
            <span>{labels[feature]}</span>
            {#if locked}
              <span class="text-sm italic text-gray-500 dark:text-gray-400">{$LL.scopeFeaturesHiddenByParent()}</span>
            {/if}
          </label>
          {#if feature === 'shoutouts'}
            <p class="ms-8 text-sm text-gray-500 dark:text-gray-400">{$LL.scopeFeaturesShoutoutsHint()}</p>
          {:else if feature === 'privateFeedback'}
            <p class="ms-8 text-sm text-gray-500 dark:text-gray-400">{$LL.scopeFeaturesPrivateFeedbackHint()}</p>
          {/if}
        </li>
      {/each}
    </ul>

    <SolidButton type="submit" disabled={!loaded} testid="scope-features-save">{$LL.save()}</SolidButton>
  </form>
{/if}
