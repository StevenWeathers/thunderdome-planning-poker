<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Badge from '../global/Badge.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ServiceForm from './ServiceForm.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { lifecycleColor, lifecycleKey, linkKindKey } from './catalogLabels';
  import { catalogLifecycles, catalogQuery, catalogTiers, type CatalogTeam } from './catalogScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogFilter, CatalogService } from '../../types/catalog';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the services */
    apiPrefix: string;
    /** the page path of the owner's services, a service's page is under it */
    route: string;
    /** the teams that can own a service */
    teams: CatalogTeam[];
    /** may create, change and delete services */
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, route, teams, canManage }: Props = $props();

  const noFilter: CatalogFilter = { q: '', ownerTeamId: '', tier: '', lifecycle: '', label: '', unowned: false };

  let filter = $state<CatalogFilter>({ ...noFilter });
  let services = $state<CatalogService[]>([]);
  // every service of the owner, to depend on, whatever the filter lets through
  let everyService = $state<CatalogService[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<CatalogService | null>(null);
  let editingDetail = $state<any>(null);
  let deleting = $state<CatalogService | null>(null);

  const filtered = $derived(JSON.stringify(filter) !== JSON.stringify(noFilter));

  function load() {
    xfetch(`${apiPrefix}/services${catalogQuery(filter)}`)
      .then(res => res.json())
      .then(result => {
        services = result.data;
        ready = true;
        if (!filtered) {
          everyService = result.data;
        }
      })
      .catch(() => notifications.danger($LL.servicesError()));
  }

  function loadEvery() {
    if (!canManage) return;
    xfetch(`${apiPrefix}/services`)
      .then(res => res.json())
      .then(result => (everyService = result.data))
      .catch(() => {});
  }

  function edit(service: CatalogService) {
    xfetch(`${apiPrefix}/services/${service.id}`)
      .then(res => res.json())
      .then(result => {
        editingDetail = result.data;
        editing = service;
      })
      .catch(() => notifications.danger($LL.serviceError()));
  }

  function handleDelete() {
    const service = deleting;
    deleting = null;
    if (!service) return;

    xfetch(`${apiPrefix}/services/${service.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.serviceDeleted());
        load();
        loadEvery();
      })
      .catch(() => notifications.danger($LL.serviceDeleteError()));
  }

  function saved() {
    showCreate = false;
    editing = null;
    editingDetail = null;
    load();
    loadEvery();
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  // the filters apply as they are set, the text a moment after the last key
  function changed() {
    clearTimeout(timer);
    timer = setTimeout(load, 250);
  }

  onMount(() => {
    load();
    loadEvery();

    return () => clearTimeout(timer);
  });

  const inputClass =
    'rounded border border-gray-300 bg-white px-3 py-2 text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
</script>

<div class="text-gray-800 dark:text-gray-200">
  <div class="mb-4 flex flex-wrap items-end justify-between gap-3">
    <form class="flex flex-wrap items-end gap-3" onsubmit={event => event.preventDefault()} role="search">
      <input
        class={inputClass}
        type="search"
        bind:value={filter.q}
        oninput={changed}
        placeholder={$LL.serviceSearch()}
        aria-label={$LL.serviceSearch()}
        data-testid="services-search"
      />
      <SelectInput
        bind:value={filter.ownerTeamId}
        onchange={changed}
        aria-label={$LL.serviceOwnerTeam()}
        data-testid="services-filter-team"
        disabled={filter.unowned}
      >
        <option value="">{$LL.serviceAnyTeam()}</option>
        {#each teams as team (team.id)}
          <option value={team.id}>{team.name}</option>
        {/each}
      </SelectInput>
      <SelectInput
        bind:value={filter.tier}
        onchange={changed}
        aria-label={$LL.serviceTier()}
        data-testid="services-filter-tier"
      >
        <option value="">{$LL.serviceAnyTier()}</option>
        {#each catalogTiers as tier (tier)}
          <option value={String(tier)}>{$LL.serviceTierValue({ tier })}</option>
        {/each}
      </SelectInput>
      <SelectInput
        bind:value={filter.lifecycle}
        onchange={changed}
        aria-label={$LL.serviceLifecycle()}
        data-testid="services-filter-lifecycle"
      >
        <option value="">{$LL.serviceAnyLifecycle()}</option>
        {#each catalogLifecycles as lifecycle (lifecycle)}
          <option value={lifecycle}>{$LL[lifecycleKey(lifecycle)]()}</option>
        {/each}
      </SelectInput>
      <input
        class={inputClass}
        bind:value={filter.label}
        oninput={changed}
        placeholder={$LL.serviceLabel()}
        aria-label={$LL.serviceLabel()}
        maxlength="30"
        data-testid="services-filter-label"
      />
      <label class="flex items-center gap-2 py-2">
        <input
          type="checkbox"
          bind:checked={filter.unowned}
          onchange={() => {
            filter.ownerTeamId = '';
            changed();
          }}
          data-testid="services-filter-unowned"
        />
        {$LL.serviceUnowned()}
      </label>
    </form>
    {#if canManage}
      <SolidButton onClick={() => (showCreate = true)} testid="service-create">{$LL.serviceCreate()}</SolidButton>
    {/if}
  </div>

  {#if ready && services.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="services-none">
      {filtered ? $LL.servicesNoMatch() : $LL.servicesNone()}
    </p>
  {:else}
    <ul class="space-y-3">
      {#each services as service (service.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="service-row">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <a
              class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href="{route}/{service.id}"
            >
              {service.name}
            </a>
            <span class="flex flex-wrap items-center gap-2 text-sm text-gray-600 dark:text-gray-400">
              <Badge
                label={$LL[lifecycleKey(service.lifecycle)]()}
                color={lifecycleColor(service.lifecycle)}
                class="!px-2 !py-0.5 text-xs"
              />
              {#if service.tier}
                <Badge label={$LL.serviceTierValue({ tier: service.tier })} class="!px-2 !py-0.5 text-xs" />
              {/if}
              <span data-testid="service-owner">{service.ownerTeamName || $LL.serviceNoOwner()}</span>
              {#if canManage}
                <button
                  type="button"
                  class="hover:text-gray-900 dark:hover:text-white"
                  aria-label="{$LL.edit()} {service.name}"
                  onclick={() => edit(service)}
                  data-testid="service-edit"
                >
                  <Pencil class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class="hover:text-red-600"
                  aria-label="{$LL.delete()} {service.name}"
                  onclick={() => (deleting = service)}
                  data-testid="service-delete"
                >
                  <Trash2 class="h-4 w-4" />
                </button>
              {/if}
            </span>
          </div>
          {#if service.description}
            <p class="mt-1 whitespace-pre-line break-words text-sm text-gray-600 dark:text-gray-400">
              {service.description}
            </p>
          {/if}
          {#if service.labels.length}
            <p class="mt-2 flex flex-wrap gap-1">
              {#each service.labels as label (label)}
                <Badge {label} color="indigo" class="!px-2 !py-0.5 text-xs" />
              {/each}
            </p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if showCreate || (editing && editingDetail)}
    <ServiceForm
      service={editingDetail}
      {apiPrefix}
      {teams}
      services={everyService}
      toggleClose={() => {
        showCreate = false;
        editing = null;
        editingDetail = null;
      }}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if deleting}
    <DeleteConfirmation
      toggleDelete={() => (deleting = null)}
      {handleDelete}
      confirmText={$LL.serviceDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</div>
