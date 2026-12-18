<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { ChevronRight, LocateFixed, Search } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { loadOrgProfiles, orgProfilesEnabled } from '../organization/orgProfiles.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DirectoryEntry, OrganizationTreeBranch, OrganizationTreeNode } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the team, department or organization API path of the directory */
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  const orgPrefix = $derived(apiPrefix.match(/^\/api\/organizations\/[^/]+/)?.[0] ?? '');
  const hasProfiles = $derived(orgPrefix !== '' && orgProfilesEnabled(orgPrefix));
  const profileRoute = (userId: string) => `${appRoutes.organization}/${orgPrefix.split('/').pop()}/people/${userId}`;

  const TOP = '';
  const UNASSIGNED = 'unassigned';

  let branches = $state<Record<string, OrganizationTreeBranch>>({});
  const open = new SvelteSet<string>();
  let search = $state('');
  let matches = $state<DirectoryEntry[]>([]);
  let found = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;

  function failed() {
    notifications.danger($LL.directoryGetError());
  }

  // gets the next page of a branch, adding it to what is already loaded
  async function load(parent: string) {
    const offset = branches[parent]?.nodes.length ?? 0;
    const params = new URLSearchParams();
    if (parent) params.set('parent', parent);
    if (offset) params.set('offset', `${offset}`);
    const query = params.toString();

    const res = await xfetch(`${apiPrefix}/directory/tree${query ? `?${query}` : ''}`);
    const page: OrganizationTreeBranch = (await res.json()).data;
    const loaded = branches[parent]?.nodes ?? [];
    branches[parent] = {
      ...page,
      unassignedTotal: parent === TOP && offset ? branches[TOP].unassignedTotal : page.unassignedTotal,
      nodes: [...loaded, ...page.nodes],
    };
  }

  async function toggle(id: string) {
    if (open.has(id)) {
      open.delete(id);
      return;
    }
    open.add(id);
    if (!branches[id]) {
      await load(id).catch(() => {
        open.delete(id);
        failed();
      });
    }
  }

  // loads pages of a branch until the person is in it
  async function reveal(parent: string, id: string) {
    if (!branches[parent]) await load(parent);
    while (!branches[parent].nodes.some(n => n.id === id && !n.secondary)) {
      if (branches[parent].nodes.length >= branches[parent].total) return false;
      await load(parent);
    }
    return true;
  }

  // opens the way down to a person and moves to them
  async function show(id: string) {
    matches = [];
    try {
      const res = await xfetch(`${apiPrefix}/directory/tree/path?userId=${id}`);
      const path: string[] = (await res.json()).data;
      if (path.length === 0) {
        notifications.danger($LL.orgChartNotShown());
        return;
      }
      let parent = TOP;
      for (const step of path) {
        if (!(await reveal(parent, step))) {
          // at the top, people without a link are listed apart
          open.add(UNASSIGNED);
          if (parent !== TOP || !(await reveal(UNASSIGNED, step))) return;
        }
        if (step !== id) {
          open.add(step);
        }
        parent = step;
      }
      found = id;
      await tick();
      const node = document.getElementById(`org-node-${id}`);
      node?.scrollIntoView({ block: 'center' });
      node?.focus();
    } catch {
      failed();
    }
  }

  function onSearchInput() {
    clearTimeout(timer);
    timer = setTimeout(() => {
      const term = search.trim();
      if (!term) {
        matches = [];
        return;
      }
      xfetch(`${apiPrefix}/directory?search=${encodeURIComponent(term)}`)
        .then(res => res.json())
        .then(result => {
          if (term === search.trim()) matches = result.data.slice(0, 10);
        })
        .catch(failed);
    }, 250);
  }

  onMount(() => {
    load(TOP).catch(failed);
    if (orgPrefix) void loadOrgProfiles(orgPrefix, xfetch);

    return () => clearTimeout(timer);
  });
</script>

{#snippet people(parent: string)}
  {#each branches[parent]?.nodes ?? [] as node (node.id)}
    {@render person(node)}
  {/each}
  {#if branches[parent] && branches[parent].nodes.length < branches[parent].total}
    <li>
      <button
        type="button"
        class="text-sm text-blue-500 hover:underline dark:text-sky-400"
        onclick={() => load(parent).catch(failed)}
      >
        {$LL.orgChartShowMore()}
      </button>
    </li>
  {/if}
{/snippet}

{#snippet person(node: OrganizationTreeNode)}
  {@const expandable = node.reportCount > 0 && !node.secondary}
  {@const expanded = expandable && open.has(node.id)}
  <li data-testid="org-chart-person">
    <div class="flex items-start gap-2">
      {#if expandable}
        <button
          type="button"
          class="mt-3 shrink-0 rounded text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
          aria-expanded={expanded}
          aria-label="{$LL.orgChartReports({ count: node.reportCount })}: {node.name}"
          onclick={() => toggle(node.id)}
        >
          <ChevronRight class="h-5 w-5 {expanded ? 'rotate-90' : 'rtl:rotate-180'}" />
        </button>
      {:else}
        <span class="w-5 shrink-0"></span>
      {/if}
      <div
        id={node.secondary ? undefined : `org-node-${node.id}`}
        tabindex="-1"
        class="min-w-0 grow rounded-lg bg-white p-3 shadow dark:bg-gray-800 sm:max-w-xl {found === node.id
          ? 'ring-2 ring-indigo-500 dark:ring-yellow-400'
          : ''}"
      >
        <div class="flex items-center gap-3">
          <UserAvatar
            warriorId={node.id}
            avatar={node.avatar}
            gravatarHash={node.gravatarHash}
            pictureUrl={node.pictureUrl}
            userName={node.name}
            width={40}
            class="h-10 w-10 shrink-0 rounded-full"
          />
          <div class="min-w-0">
            <div class="font-semibold text-gray-900 dark:text-gray-100">
              {#if hasProfiles}
                <a class="hover:underline" href={profileRoute(node.id)}>{node.name}</a>
              {:else}
                {node.name}
              {/if}
              {#if node.secondary}
                <span
                  class="ms-1 rounded-full bg-gray-100 px-2 text-xs font-normal text-gray-700 dark:bg-gray-700 dark:text-gray-300"
                >
                  {$LL.orgChartSecondary()}
                </span>
              {/if}
            </div>
            {#if node.title || node.roles[0]}
              <div class="text-sm text-gray-600 dark:text-gray-400">{node.title || node.roles[0]}</div>
            {/if}
          </div>
        </div>
        <dl class="mt-2 space-y-0.5 text-sm text-gray-700 dark:text-gray-300">
          {#if node.roles.length > 0}
            <div class="flex flex-wrap gap-x-1">
              <dt class="font-semibold">{$LL.orgRoles()}:</dt>
              <dd>{node.roles.join(', ')}</dd>
            </div>
          {/if}
          {#each [{ kind: 'reporting', label: $LL.orgReportingReportsTo() }, { kind: 'support', label: $LL.orgReportingSupportedBy() }] as group (group.kind)}
            {@const leads = node.leads.filter(l => l.roleKind === group.kind)}
            {#if leads.length > 0}
              <div class="flex flex-wrap gap-x-1">
                <dt class="font-semibold">{group.label}:</dt>
                <dd>{leads.map(l => `${l.name} (${l.roleName})`).join(', ')}</dd>
              </div>
            {/if}
          {/each}
          {#if node.reportCount > 0}
            <div class="text-gray-500 dark:text-gray-400">{$LL.orgChartReports({ count: node.reportCount })}</div>
          {/if}
        </dl>
      </div>
    </div>
    {#if expanded}
      <ul class="ms-2 mt-2 space-y-2 border-s border-gray-300 ps-4 dark:border-gray-600 sm:ms-4 sm:ps-6">
        {@render people(node.id)}
      </ul>
    {/if}
  </li>
{/snippet}

<div data-testid="org-chart">
  <div class="mb-4 flex flex-wrap items-start gap-4">
    <div class="relative grow md:max-w-md">
      <TextInput
        type="search"
        bind:value={search}
        oninput={onSearchInput}
        placeholder={$LL.directorySearchPlaceholder()}
        aria-label={$LL.directorySearchPlaceholder()}
        data-testid="org-chart-search"
        icon={Search}
        maxlength={100}
      />
      {#if matches.length > 0}
        <ul class="absolute z-10 mt-1 w-full rounded-lg bg-white py-1 shadow-lg dark:bg-gray-700">
          {#each matches as match (match.id)}
            <li>
              <button
                type="button"
                class="block w-full px-3 py-1 text-start text-gray-800 hover:bg-gray-100 dark:text-gray-100 dark:hover:bg-gray-600"
                onclick={() => show(match.id)}
              >
                {match.name}
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
    <button
      type="button"
      class="inline-flex items-center gap-1 rounded-lg border border-gray-300 px-3 py-2 text-gray-700 hover:border-indigo-500 dark:border-gray-600 dark:text-gray-300"
      onclick={() => show($user.id)}
      data-testid="org-chart-show-me"
    >
      <LocateFixed class="h-4 w-4" />
      {$LL.orgChartShowMe()}
    </button>
  </div>

  {#if branches[TOP] && branches[TOP].total === 0 && !branches[TOP].unassignedTotal}
    <p class="text-gray-600 dark:text-gray-400">{$LL.directoryNoPeople()}</p>
  {/if}

  <ul class="space-y-2">
    {@render people(TOP)}
  </ul>

  {#if branches[TOP]?.unassignedTotal}
    <div class="mt-6">
      <button
        type="button"
        class="inline-flex items-center gap-2 font-semibold text-gray-700 dark:text-gray-300"
        aria-expanded={open.has(UNASSIGNED)}
        onclick={() => toggle(UNASSIGNED)}
      >
        <ChevronRight class="h-5 w-5 {open.has(UNASSIGNED) ? 'rotate-90' : 'rtl:rotate-180'}" />
        {$LL.orgReportingUnassigned()} ({branches[TOP].unassignedTotal})
      </button>
      {#if open.has(UNASSIGNED)}
        <ul class="mt-2 space-y-2">
          {@render people(UNASSIGNED)}
        </ul>
      {/if}
    </div>
  {/if}
</div>
