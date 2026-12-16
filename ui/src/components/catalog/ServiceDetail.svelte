<script lang="ts">
  import { onMount } from 'svelte';
  import { ExternalLink, Pencil } from '@lucide/svelte';
  import Badge from '../global/Badge.svelte';
  import ServiceForm from './ServiceForm.svelte';
  import ServiceRelated from './ServiceRelated.svelte';
  import DependencyGraph from './DependencyGraph.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { lifecycleColor, lifecycleKey, linkKindKey } from './catalogLabels';
  import type { CatalogTeam } from './catalogScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogService, CatalogServiceDetail, CatalogServiceRef } from '../../types/catalog';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the services */
    apiPrefix: string;
    /** the page path of the owner's services */
    route: string;
    serviceId: string;
    teams: CatalogTeam[];
    /** may change the service and what it is linked to */
    canManage: boolean;
    onLoaded?: (service: CatalogServiceDetail) => void;
  }

  let { xfetch, notifications, apiPrefix, route, serviceId, teams, canManage, onLoaded }: Props = $props();

  let service = $state<CatalogServiceDetail | null>(null);
  let services = $state<CatalogService[]>([]);
  let editing = $state(false);

  const servicePrefix = $derived(`${apiPrefix}/services/${serviceId}`);

  function load() {
    xfetch(servicePrefix)
      .then(res => res.json())
      .then(result => {
        service = result.data;
        onLoaded?.(result.data);
      })
      .catch(() => notifications.danger($LL.serviceError()));
  }

  function openEdit() {
    xfetch(`${apiPrefix}/services`)
      .then(res => res.json())
      .then(result => {
        services = result.data;
        editing = true;
      })
      .catch(() => notifications.danger($LL.servicesError()));
  }

  const hrefOf = (id: string) => `${route}/${id}`;

  onMount(load);
</script>

<div class="space-y-6 text-gray-800 dark:text-gray-200">
  {#if service}
    <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="service-summary">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <Badge
            label={$LL[lifecycleKey(service.lifecycle)]()}
            color={lifecycleColor(service.lifecycle)}
            class="!px-2 !py-0.5 text-xs"
            testId="service-lifecycle"
          />
          {#if service.tier}
            <Badge label={$LL.serviceTierValue({ tier: service.tier })} class="!px-2 !py-0.5 text-xs" />
          {/if}
          <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="service-owner">
            {$LL.serviceOwnerTeam()}: {service.ownerTeamName || $LL.serviceNoOwner()}
          </span>
        </div>
        {#if canManage}
          <button
            type="button"
            class="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
            onclick={openEdit}
            data-testid="service-edit"
          >
            <Pencil class="h-4 w-4" />
            {$LL.edit()}
          </button>
        {/if}
      </div>
      {#if service.description}
        <p class="mt-3 whitespace-pre-line break-words">{service.description}</p>
      {/if}
      {#if service.labels.length}
        <p class="mt-3 flex flex-wrap gap-1">
          {#each service.labels as label (label)}
            <Badge {label} color="indigo" class="!px-2 !py-0.5 text-xs" />
          {/each}
        </p>
      {/if}
      {#if service.links.length}
        <ul class="mt-3 flex flex-wrap gap-x-5 gap-y-1" data-testid="service-links">
          {#each service.links as link (link.url + link.name)}
            <li>
              <a
                class="inline-flex items-center gap-1 text-blue-600 hover:underline dark:text-sky-400"
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
              >
                <ExternalLink class="h-4 w-4" />
                <span class="text-gray-500 dark:text-gray-400">{$LL[linkKindKey(link.kind)]()}</span>
                {link.name}
              </a>
            </li>
          {/each}
        </ul>
      {/if}
    </section>

    <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="service-dependencies">
      <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.serviceGraph()}</h2>
      {#if service.dependsOn.length === 0 && service.usedBy.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.serviceDependenciesNone()}</p>
      {:else}
        <DependencyGraph name={service.name} dependsOn={service.dependsOn} usedBy={service.usedBy} {hrefOf} />
        <div class="mt-3 grid gap-4 md:grid-cols-2">
          {#each [{ title: $LL.serviceDependsOn(), refs: service.dependsOn, id: 'depends-on' }, { title: $LL.serviceUsedBy(), refs: service.usedBy, id: 'used-by' }] as group (group.id)}
            <div data-testid="service-{group.id}">
              <h3 class="font-semibold">{group.title}</h3>
              <ul class="list-disc ps-5">
                {#each group.refs as ref (ref.id)}
                  {@render refItem(ref)}
                {:else}
                  <li class="list-none text-sm text-gray-600 dark:text-gray-400">{$LL.serviceDependenciesNone()}</li>
                {/each}
              </ul>
            </div>
          {/each}
        </div>
      {/if}
    </section>

    <section class="grid gap-6 rounded-lg bg-white p-4 shadow md:grid-cols-2 dark:bg-gray-800">
      <ServiceRelated
        {xfetch}
        {notifications}
        {servicePrefix}
        kind="projects"
        heading={$LL.projects()}
        related={service.projects}
        {canManage}
        changed={load}
      />
      <ServiceRelated
        {xfetch}
        {notifications}
        {servicePrefix}
        kind="wiki-pages"
        heading={$LL.serviceRunbooks()}
        related={service.wikiPages}
        runbooks={service.runbooks}
        {canManage}
        changed={load}
      />
      <ServiceRelated
        {xfetch}
        {notifications}
        {servicePrefix}
        kind="items"
        heading={$LL.workItems()}
        related={service.items}
        {canManage}
        changed={load}
      />
      <ServiceRelated
        {xfetch}
        {notifications}
        {servicePrefix}
        kind="releases"
        heading={$LL.releases()}
        related={service.releases}
        {canManage}
        changed={load}
      />
    </section>
  {/if}

  {#if editing && service}
    <ServiceForm
      {service}
      {apiPrefix}
      {teams}
      {services}
      toggleClose={() => (editing = false)}
      handleSaved={() => {
        editing = false;
        load();
      }}
      {xfetch}
      {notifications}
    />
  {/if}
</div>

{#snippet refItem(ref: CatalogServiceRef)}
  <li>
    <a class="text-blue-600 hover:underline dark:text-sky-400" href={hrefOf(ref.id)}>{ref.name}</a>
  </li>
{/snippet}
