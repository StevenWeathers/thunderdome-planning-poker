<script lang="ts">
  import { untrack } from 'svelte';
  import EstimationScalesList from '../estimationscale/EstimationScalesList.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import RetroTemplatesList from '../retrotemplate/RetroTemplatesList.svelte';
  import PokerSettings from '../poker/PokerSettings.svelte';
  import RetroSettings from '../retro/RetroSettings.svelte';
  import ItemSettings from '../workitem/ItemSettings.svelte';
  import ProjectTemplateSettings from '../project/ProjectTemplateSettings.svelte';
  import CustomFieldSettings from '../workitem/CustomFieldSettings.svelte';
  import RetroTagsList from '../retrotag/RetroTagsList.svelte';
  import PersonaTemplatesList from '../personatemplate/PersonaTemplatesList.svelte';
  import StoryboardTemplatesList from '../storyboardtemplate/StoryboardTemplatesList.svelte';
  import HealthCheckTemplatesList from '../healthcheck/HealthCheckTemplatesList.svelte';
  import ColorLegendTemplatesList from '../colorlegendtemplate/ColorLegendTemplatesList.svelte';

  import LL from '../../i18n/i18n-svelte';
  import { AppConfig } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  type Group = 'poker' | 'retro' | 'storyboard' | 'work-items' | 'health-check';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    scope: 'team' | 'department' | 'organization';
    isAdmin?: boolean;
    // whether the owner's subscription unlocks the settings, ignored where subscriptions are off
    subscribed?: boolean;
    apiPrefix: string;
    // the prefix of the poker and retro defaults, which a team keeps apart from its parents'
    settingsPrefix?: string;
    organizationId?: string;
    departmentId?: string;
    teamId?: string;
  }

  let {
    xfetch,
    notifications,
    scope,
    isAdmin = false,
    subscribed = false,
    apiPrefix,
    settingsPrefix = apiPrefix,
    organizationId,
    departmentId,
    teamId,
  }: Props = $props();

  const owner = $derived(scope === 'team' ? 'Team' : 'Organization');
  const open = $derived(!AppConfig.SubscriptionsEnabled || subscribed);
  // a team outside an organization defines its own custom fields, one of an organization uses the organization's
  const standaloneTeam = $derived(scope === 'team' && !organizationId && !departmentId);

  // a department only has settings for work items
  const groups = $derived.by(() => {
    const own = scope !== 'department';
    const all: { id: Group; label: string; enabled: boolean }[] = [
      { id: 'poker', label: $LL.settingsPoker(), enabled: own && AppConfig.FeaturePoker },
      { id: 'retro', label: $LL.retros(), enabled: own && AppConfig.FeatureRetro },
      { id: 'storyboard', label: $LL.storyboards(), enabled: own && AppConfig.FeatureStoryboard },
      { id: 'work-items', label: $LL.workItems(), enabled: AppConfig.FeatureProject },
      { id: 'health-check', label: $LL.healthChecks(), enabled: own && AppConfig.FeatureHealthCheck },
    ];

    return all.filter(group => group.enabled);
  });

  // the chosen group is kept in the address, so a link opens it and a reload stays on it
  function groupFromAddress() {
    try {
      return new URLSearchParams(window.location.search).get('settings') ?? '';
    } catch {
      return '';
    }
  }

  let chosen = $state(groupFromAddress());
  const group = $derived(groups.find(entry => entry.id === chosen)?.id ?? groups[0]?.id);

  function choose(id: Group) {
    chosen = id;
    try {
      const url = new URL(window.location.href);
      url.searchParams.set('settings', id);
      window.history.replaceState(window.history.state, '', url);
    } catch {
      // the group is still shown without an address to keep it in
    }
  }

  const scalesPageLimit = 20;
  let estimationScales = $state([]);
  let scaleCount = $state(0);
  let scalesPage = $state(1);

  const changeScalesPage = (evt: CustomEvent) => {
    scalesPage = evt.detail;
    getEstimationScales();
  };

  function getEstimationScales() {
    const offset = (scalesPage - 1) * scalesPageLimit;
    xfetch(`${apiPrefix}/estimation-scales?limit=${scalesPageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        estimationScales = result.data;
        scaleCount = result.meta?.count ?? 0;
      })
      .catch(function () {
        notifications.danger('Failed to get estimation scales');
      });
  }

  const retroTemplatePageLimit = 20;
  let retroTemplates = $state([]);
  let retroTemplateCount = 0;
  let retroTemplatesPage = $state(1);

  const changeRetroTemplatesPage = (evt: CustomEvent) => {
    retroTemplatesPage = evt.detail;
    getRetroTemplates();
  };

  function getRetroTemplates() {
    const offset = (retroTemplatesPage - 1) * retroTemplatePageLimit;
    xfetch(`${apiPrefix}/retro-templates?limit=${retroTemplatePageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        retroTemplates = result.data;
      })
      .catch(function () {
        notifications.danger('Failed to get retro templates');
      });
  }

  let colorLegendTemplates = $state([]);

  function getColorLegendTemplates() {
    xfetch(`${apiPrefix}/color-legend-templates`)
      .then(res => res.json())
      .then(function (result) {
        colorLegendTemplates = result.data;
      })
      .catch(function () {
        notifications.danger('Failed to get color legend templates');
      });
  }

  // a group's lists are read when it is first shown
  const loaded = new Set<Group>();
  $effect(() => {
    const showing = group;
    // the parent learns of the subscription after it has loaded
    const unlocked = open;
    untrack(() => {
      if (!showing || !unlocked || loaded.has(showing)) {
        return;
      }
      loaded.add(showing);
      if (showing === 'poker') {
        getEstimationScales();
      } else if (showing === 'retro') {
        getRetroTemplates();
      } else if (showing === 'storyboard') {
        getColorLegendTemplates();
      }
    });
  });
</script>

<div data-testid="scope-settings">
  {#if groups.length}
    <nav aria-label={$LL.settingsSections()} class="mb-6 flex flex-wrap gap-2">
      {#each groups as entry (entry.id)}
        <button
          type="button"
          class="rounded-full px-4 py-2 font-semibold transition-colors {entry.id === group
            ? 'bg-indigo-500 text-white'
            : 'bg-gray-200 text-gray-800 hover:bg-gray-300 dark:bg-gray-700 dark:text-gray-200 dark:hover:bg-gray-600'}"
          aria-current={entry.id === group ? 'page' : undefined}
          data-testid="settings-group-{entry.id}"
          onclick={() => choose(entry.id)}
        >
          {entry.label}
        </button>
      {/each}
    </nav>
  {/if}

  {#if group === 'poker'}
    <div>
      {#if open}
        <PokerSettings
          {xfetch}
          {notifications}
          isEntityAdmin={isAdmin}
          apiPrefix={settingsPrefix}
          {organizationId}
          {departmentId}
          {teamId}
        />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Optimize your {owner}'s estimation workflow with customized default Planning Poker settings."
        />
      {/if}
    </div>

    <div class="mt-8">
      {#if open}
        <EstimationScalesList
          {xfetch}
          {notifications}
          isEntityAdmin={isAdmin}
          {apiPrefix}
          {organizationId}
          {departmentId}
          {teamId}
          scales={estimationScales}
          getScales={getEstimationScales}
          {scaleCount}
          {scalesPage}
          {scalesPageLimit}
          changePage={changeScalesPage}
        />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Create custom poker point scales to match your {owner}'s estimation style."
        />
      {/if}
    </div>
  {:else if group === 'retro'}
    <div>
      {#if open}
        <RetroSettings
          {xfetch}
          {notifications}
          isEntityAdmin={isAdmin}
          apiPrefix={settingsPrefix}
          {organizationId}
          {departmentId}
          {teamId}
        />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Enhance your {owner}'s reflection process with customized default Retrospective settings."
        />
      {/if}
    </div>

    <div class="mt-8">
      {#if open}
        <RetroTemplatesList
          {xfetch}
          {notifications}
          isEntityAdmin={isAdmin}
          {apiPrefix}
          {organizationId}
          {departmentId}
          {teamId}
          templates={retroTemplates}
          getTemplates={getRetroTemplates}
          templateCount={retroTemplateCount}
          templatesPage={retroTemplatesPage}
          templatesPageLimit={retroTemplatePageLimit}
          changePage={changeRetroTemplatesPage}
        />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Tailor your {owner}'s reflection process with custom retrospective templates."
        />
      {/if}
    </div>

    <div class="mt-8">
      {#if open}
        <RetroTagsList {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} />
      {:else}
        <FeatureSubscribeBanner salesPitch="Create custom retrospective tags for your {owner}." />
      {/if}
    </div>
  {:else if group === 'storyboard'}
    <div>
      {#if open}
        <ColorLegendTemplatesList
          {xfetch}
          {notifications}
          isEntityAdmin={isAdmin}
          {apiPrefix}
          templates={colorLegendTemplates}
          getTemplates={getColorLegendTemplates}
        />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Create reusable storyboard color legend templates for your {owner}."
        />
      {/if}
    </div>

    <div class="mt-8">
      {#if open}
        <PersonaTemplatesList {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Create reusable story mapping persona templates for your {owner}."
        />
      {/if}
    </div>

    <div class="mt-8">
      {#if open}
        <StoryboardTemplatesList {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} />
      {:else}
        <FeatureSubscribeBanner
          salesPitch="Create reusable storyboard templates for your {owner}."
        />
      {/if}
    </div>
  {:else if group === 'work-items'}
    <div>
      {#if open}
        <ItemSettings {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} />
        {#if scope === 'organization' || standaloneTeam}
          <div class="mt-8">
            <CustomFieldSettings {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} forTeam={standaloneTeam} />
          </div>
        {/if}
      {:else}
        <FeatureSubscribeBanner salesPitch={$LL.workItemSettingsSubscribe()} />
      {/if}
    </div>
    <!-- templates stay usable and removable after a subscription ends -->
    <div class="mt-8">
      <ProjectTemplateSettings {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} canRename={open} />
    </div>
  {:else if group === 'health-check'}
    <div>
      {#if open}
        <HealthCheckTemplatesList {xfetch} {notifications} isEntityAdmin={isAdmin} {apiPrefix} />
      {:else}
        <FeatureSubscribeBanner salesPitch={$LL.healthCheckSubscribePitch()} />
      {/if}
    </div>
  {/if}
</div>
