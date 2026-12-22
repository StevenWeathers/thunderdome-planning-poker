<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DependencyChart from '../../components/dependency/DependencyChart.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { DependencyGraph, DependencyNode, DependencyScopeKind } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const scopeKinds: DependencyScopeKind[] = ['project', 'release', 'sprint', 'item'];

  // the address says what is drawn, so a graph can be shared and linked to from an item
  function scopeFromAddress(): { kind: DependencyScopeKind; id: string } {
    const query = new URLSearchParams(window.location.search);
    const kind = query.get('scope') as DependencyScopeKind;
    if (!scopeKinds.includes(kind) || kind === 'project') {
      return { kind: 'project', id: '' };
    }

    return { kind, id: query.get(`${kind}Id`) ?? '' };
  }

  const initial = scopeFromAddress();

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  let scopeKind = $state<DependencyScopeKind>(initial.kind);
  let scopeId = $state(initial.id);
  let graph = $state<DependencyGraph | null>(null);
  let ready = $state(false);

  let assigneeId = $state('');
  let label = $state('');
  let type = $state('');
  let hideDone = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  function writeScopeToAddress() {
    const query = new URLSearchParams();
    if (scopeKind !== 'project') {
      query.set('scope', scopeKind);
      query.set(`${scopeKind}Id`, scopeId);
    }
    const search = query.toString();
    window.history.replaceState(window.history.state, '', `${window.location.pathname}${search ? `?${search}` : ''}`);
  }

  function getGraph() {
    const current = ++request;
    if (scopeKind !== 'project' && !scopeId) {
      graph = null;
      return Promise.resolve();
    }
    const query = new URLSearchParams({ scope: scopeKind });
    if (scopeKind !== 'project') {
      query.set(`${scopeKind}Id`, scopeId);
    }

    return xfetch(`${projectPrefix}/dependency-graph?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          graph = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.dependencyError());
      });
  }

  function changeScope(kind: DependencyScopeKind) {
    scopeKind = kind;
    scopeId = kind === 'release' ? (releases[0]?.id ?? '') : kind === 'sprint' ? (sprints[0]?.id ?? '') : '';
    writeScopeToAddress();
    void getGraph();
  }

  function changeScopeId() {
    writeScopeToAddress();
    void getGraph();
  }

  function showProject() {
    changeScope('project');
  }

  const scopeNames = $derived<Record<DependencyScopeKind, string>>({
    project: $LL.dependencyScopeProject(),
    release: $LL.workItemRelease(),
    sprint: $PL.workItemSprint(),
    item: $LL.dependencyScopeItem(),
  });
  // a single item is only reached from the item, so it is offered while it is the one drawn
  const offeredScopes = $derived(scopeKinds.filter(kind => kind !== 'item' || scopeKind === 'item'));

  const nodes = $derived(graph?.nodes ?? []);
  const named = $derived(nodes.filter(node => !node.restricted));
  const assignees = $derived(
    [...new Map(named.flatMap(node => node.assignees).map(person => [person.id, person])).values()].sort((a, b) =>
      a.name.localeCompare(b.name),
    ),
  );
  const labels = $derived([...new Set(named.flatMap(node => node.labels))].sort((a, b) => a.localeCompare(b)));
  const types = $derived([...new Set(named.map(node => node.type))].sort((a, b) => a.localeCompare(b)));
  const filtering = $derived(assigneeId !== '' || label !== '' || type !== '');

  // what is held back can't be told apart, so it goes while a filter is on
  const shown = $derived(
    nodes.filter(node => {
      if (hideDone && node.done) {
        return false;
      }
      if (!filtering) {
        return true;
      }

      return (
        !node.restricted &&
        (assigneeId === '' || node.assignees.some(person => person.id === assigneeId)) &&
        (label === '' || node.labels.includes(label)) &&
        (type === '' || node.type === type)
      );
    }),
  );
  const shownIds = $derived(new Set(shown.map(node => node.id)));
  const shownEdges = $derived((graph?.edges ?? []).filter(edge => shownIds.has(edge.from) && shownIds.has(edge.to)));

  const byId = $derived(new Map(nodes.map(node => [node.id, node])));
  const blockedCount = $derived(nodes.filter(node => node.blockedBy.length > 0).length);
  const topBlockers = $derived(
    [...nodes]
      .filter(node => node.blocksCount > 0)
      .sort((a, b) => b.blocksCount - a.blocksCount || a.itemKey.localeCompare(b.itemKey))
      .slice(0, 5),
  );
  const path = $derived((graph?.criticalPath ?? []).map(id => byId.get(id)).filter(Boolean) as DependencyNode[]);
  const cycles = $derived(
    (graph?.cycles ?? []).map(cycle => cycle.map(id => byId.get(id)).filter(Boolean) as DependencyNode[]),
  );
  const itemScoped = $derived(scopeKind === 'item' ? byId.get(scopeId) : undefined);

  const link = (node: DependencyNode) =>
    node.restricted ? undefined : `${appRoutes.projects}/${node.projectId}/items/${node.id}`;

  // a dialog over this page can change what blocks what
  onItemsChanged(() => {
    if (ready) {
      void getGraph();
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, releases, sprints } = context);

        return getGraph();
      })
      .then(() => {
        ready = true;
      })
      .catch(function () {
        notifications.danger($LL.dependencyError());
      });
  });
</script>

{#snippet keyLink(node: DependencyNode)}
  {#if link(node)}
    <a
      data-nav-link
      class="font-mono text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
      href={link(node)}
      title={node.title}>{node.itemKey}</a
    >
  {:else}
    <span class="font-mono text-gray-500 dark:text-gray-400" title={$LL.dependencyRestricted()}>{node.itemKey}</span>
  {/if}
{/snippet}

<svelte:head>
  <title>{$LL.dependencies()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="dependencies"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.dependencies()}</span>
      </h1>
    </div>

    {#if ready}
      <div class="mb-4 flex flex-wrap items-end gap-3" data-testid="dependency-controls">
        <div class="min-w-40">
          <SelectInput
            value={scopeKind}
            aria-label={$LL.dependencyScope()}
            data-testid="dependency-scope"
            onchange={event => changeScope((event.currentTarget as HTMLSelectElement).value as DependencyScopeKind)}
          >
            {#each offeredScopes as kind (kind)}
              <option value={kind}>{scopeNames[kind]}</option>
            {/each}
          </SelectInput>
        </div>
        {#if scopeKind === 'release'}
          <div class="min-w-48">
            <SelectInput
              bind:value={scopeId}
              aria-label={$LL.workItemRelease()}
              data-testid="dependency-release"
              onchange={changeScopeId}
            >
              {#each releases as release (release.id)}
                <option value={release.id}>{release.name}</option>
              {/each}
            </SelectInput>
          </div>
        {:else if scopeKind === 'sprint'}
          <div class="min-w-48">
            <SelectInput
              bind:value={scopeId}
              aria-label={$PL.workItemSprint()}
              data-testid="dependency-sprint"
              onchange={changeScopeId}
            >
              {#each sprints as sprint (sprint.id)}
                <option value={sprint.id}>{sprint.name}</option>
              {/each}
            </SelectInput>
          </div>
        {:else if scopeKind === 'item'}
          <p class="flex items-center gap-2 py-2" data-testid="dependency-item-scope">
            {#if itemScoped}{$LL.dependencyItemScope({ key: itemScoped.itemKey })}{/if}
            <button
              type="button"
              class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
              onclick={showProject}>{$LL.dependencyShowProject()}</button
            >
          </p>
        {/if}
        <div class="min-w-40">
          <SelectInput bind:value={assigneeId} aria-label={$LL.workItemAssignees()} data-testid="dependency-assignee">
            <option value="">{$LL.workItemAssignees()}</option>
            {#each assignees as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </SelectInput>
        </div>
        <div class="min-w-40">
          <SelectInput bind:value={label} aria-label={$LL.workItemLabels()} data-testid="dependency-label">
            <option value="">{$LL.workItemLabels()}</option>
            {#each labels as entry (entry)}
              <option value={entry}>{entry}</option>
            {/each}
          </SelectInput>
        </div>
        <div class="min-w-40">
          <SelectInput bind:value={type} aria-label={$LL.workItemType()} data-testid="dependency-type">
            <option value="">{$LL.workItemType()}</option>
            {#each types as entry (entry)}
              <option value={entry}>{entry}</option>
            {/each}
          </SelectInput>
        </div>
        <label class="flex cursor-pointer items-center gap-2 py-2">
          <input type="checkbox" class="h-4 w-4" bind:checked={hideDone} data-testid="dependency-hide-done" />
          {$LL.dependencyHideDone()}
        </label>
      </div>

      {#if !graph || graph.nodes.length === 0}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="dependency-none">
          {$LL.dependencyNone()}
        </p>
      {:else}
        {#if graph.truncated}
          <p class="mb-3 rounded bg-amber-100 px-3 py-2 text-amber-900 dark:bg-amber-900 dark:text-amber-100">
            {$LL.dependencyTruncated()}
          </p>
        {/if}

        <div class="mb-4 grid gap-4 md:grid-cols-3">
          <section
            class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-900"
            aria-labelledby="dependency-critical"
            data-testid="dependency-critical-path"
          >
            <h2 id="dependency-critical" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.dependencyCriticalPath()}
            </h2>
            {#if path.length > 0}
              <ol class="flex flex-wrap items-center gap-x-2 gap-y-1">
                {#each path as node, index (node.id)}
                  <li class="flex items-center gap-2">
                    {@render keyLink(node)}
                    {#if index < path.length - 1}<span aria-hidden="true">→</span>{/if}
                  </li>
                {/each}
              </ol>
              <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
                {$LL.dependencyCriticalPathSummary({ count: path.length, hours: graph.criticalPathHours })}
                {#if graph.criticalPathUnestimated > 0}
                  · {$LL.dependencyUnestimated({ count: graph.criticalPathUnestimated })}
                {/if}
              </p>
            {:else}
              <p class="text-gray-600 dark:text-gray-400">{$LL.dependencyCriticalPathNone()}</p>
            {/if}
          </section>

          <section
            class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-900"
            aria-labelledby="dependency-blockers"
            data-testid="dependency-top-blockers"
          >
            <h2 id="dependency-blockers" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.dependencyTopBlockers()}
            </h2>
            {#if topBlockers.length > 0}
              <ul class="space-y-1">
                {#each topBlockers as node (node.id)}
                  <li class="flex items-baseline gap-2">
                    {@render keyLink(node)}
                    <span class="text-sm text-gray-600 dark:text-gray-400">
                      {$LL.dependencyBlocksCount({ count: node.blocksCount })}
                    </span>
                  </li>
                {/each}
              </ul>
            {:else}
              <p class="text-gray-600 dark:text-gray-400">{$LL.dependencyNoBlockers()}</p>
            {/if}
            <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
              {$LL.dependencyBlockedCount({ count: blockedCount })}
            </p>
          </section>

          <section
            class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-900"
            aria-labelledby="dependency-cycles"
            data-testid="dependency-cycles"
          >
            <h2 id="dependency-cycles" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.dependencyCycles()}
            </h2>
            {#if cycles.length > 0}
              <ul class="space-y-1">
                {#each cycles as cycle, index (index)}
                  <li class="flex flex-wrap items-center gap-x-2">
                    {#each cycle as node (node.id)}
                      {@render keyLink(node)}
                    {/each}
                  </li>
                {/each}
              </ul>
              <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">{$LL.dependencyCycleHint()}</p>
            {:else}
              <p class="text-gray-600 dark:text-gray-400">{$LL.dependencyNoCycles()}</p>
            {/if}
          </section>
        </div>

        <ul
          class="mb-2 flex flex-wrap gap-x-4 gap-y-1 text-sm text-gray-600 dark:text-gray-400"
          aria-label={$LL.dependencyLegend()}
        >
          <li class="flex items-center gap-1">
            <span class="inline-block h-0.5 w-5 bg-red-400" aria-hidden="true"></span>
            {$LL.dependencyLegendBlocking()}
          </li>
          <li class="flex items-center gap-1">
            <span class="inline-block h-1 w-5 bg-amber-500" aria-hidden="true"></span>
            {$LL.dependencyCriticalPath()}
          </li>
          <li class="flex items-center gap-1">
            <span class="inline-block h-0.5 w-5 border-t-2 border-dashed border-purple-500" aria-hidden="true"></span>
            {$LL.dependencyCycles()}
          </li>
        </ul>

        {#if shown.length > 0}
          <DependencyChart nodes={shown} edges={shownEdges} />
        {:else}
          <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.workItemsNoneMatch()}</p>
        {/if}
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
