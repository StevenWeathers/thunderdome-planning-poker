<script module lang="ts">
  import apiclient from '../../apiclient';
  import { appRoutes } from '../../config';
  import { scopeApiPrefix } from '../settings/featureVisibility.svelte';

  import type { NavScope } from './navigation';

  export interface ScopeLink {
    id: string;
    name: string;
    href: string;
  }

  interface ScopeInfo {
    name: string;
    parents: { name: string; href: string }[];
  }

  // the pages that use this sit under pages that take care of an expired sign in, so it isn't handled again
  const xfetch = apiclient(() => {});

  // names don't change as the user moves between the pages of a scope, so each is asked for once
  const names = new Map<string, Promise<any>>();

  function get(url: string): Promise<any> {
    let pending = names.get(url);
    if (!pending) {
      pending = xfetch(url)
        .then(res => res.json())
        .catch(() => {
          names.delete(url);

          return undefined;
        });
      names.set(url, pending);
    }

    return pending;
  }

  /** forgets what was asked for, for the tests */
  export function resetScopeNames() {
    names.clear();
  }

  const teamBase = ({ organizationId, departmentId }: { organizationId?: string; departmentId?: string }) =>
    departmentId
      ? `${appRoutes.organization}/${organizationId}/department/${departmentId}/team`
      : organizationId
        ? `${appRoutes.organization}/${organizationId}/team`
        : appRoutes.team;

  /** the names of the scope and of those above it */
  export async function loadScopeInfo(scope: NavScope): Promise<ScopeInfo | undefined> {
    switch (scope.type) {
      case 'organization': {
        const result = await get(`/api/organizations/${scope.organizationId}`);

        return result?.data?.organization && { name: result.data.organization.name, parents: [] };
      }
      case 'department': {
        const { organizationId, departmentId } = scope;
        const result = await get(scopeApiPrefix({ organizationId, departmentId }));
        const { department, organization } = result?.data ?? {};
        if (!department) {
          return undefined;
        }
        const parents = organization
          ? [{ name: organization.name, href: `${appRoutes.organization}/${organizationId}` }]
          : [];

        return { name: department.name, parents };
      }
      case 'team': {
        const { organizationId, departmentId, teamId } = scope;
        const [team, organization, department] = await Promise.all([
          get(scopeApiPrefix({ organizationId, departmentId, teamId })),
          organizationId ? get(`/api/organizations/${organizationId}`) : undefined,
          organizationId && departmentId ? get(`/api/organizations/${organizationId}/departments/${departmentId}`) : undefined,
        ]);
        if (!team?.data?.team) {
          return undefined;
        }
        const parents = [];
        if (organization?.data?.organization) {
          parents.push({
            name: organization.data.organization.name,
            href: `${appRoutes.organization}/${organizationId}`,
          });
        }
        if (department?.data?.department) {
          parents.push({
            name: department.data.department.name,
            href: `${appRoutes.organization}/${organizationId}/department/${departmentId}`,
          });
        }

        return { name: team.data.team.name, parents };
      }
      case 'project': {
        const result = await get(`/api/projects/${scope.projectId}`);
        if (!result?.data) {
          return undefined;
        }
        const { organization, department, team } = result.meta ?? {};
        const parents = [];
        if (organization?.canView) {
          parents.push({ name: organization.name, href: `${appRoutes.organization}/${organization.id}` });
        }
        if (department?.canView && organization) {
          parents.push({
            name: department.name,
            href: `${appRoutes.organization}/${organization.id}/department/${department.id}`,
          });
        }
        if (team?.canView) {
          parents.push({
            name: team.name,
            href: `${teamBase({ organizationId: organization?.id, departmentId: department?.id })}/${team.id}`,
          });
        }

        return { name: result.data.name, parents };
      }
      default:
        return undefined;
    }
  }

  /** what the user can switch to from the scope, as many as are offered at once */
  export async function loadScopeSiblings(scope: NavScope, userId: string): Promise<ScopeLink[]> {
    let url = '';
    let href = (id: string) => '';
    if (scope.type === 'organization') {
      url = `/api/users/${userId}/organizations`;
      href = id => `${appRoutes.organization}/${id}`;
    } else if (scope.type === 'department') {
      const { organizationId } = scope;
      url = `/api/organizations/${organizationId}/departments`;
      href = id => `${appRoutes.organization}/${organizationId}/department/${id}`;
    } else if (scope.type === 'project') {
      url = `/api/users/${userId}/projects?limit=100`;
      href = id => `${appRoutes.projects}/${id}`;
    } else if (scope.type === 'team') {
      const { organizationId, departmentId } = scope;
      url = departmentId
        ? `/api/organizations/${organizationId}/departments/${departmentId}/teams`
        : organizationId
          ? `/api/organizations/${organizationId}/teams`
          : `/api/users/${userId}/teams`;
      href = id => `${teamBase({ organizationId, departmentId })}/${id}`;
    } else {
      return [];
    }

    const result = await get(url);
    const list: { id: string; name: string }[] = Array.isArray(result?.data) ? result.data : [];

    return list.map(item => ({ id: item.id, name: item.name, href: href(item.id) }));
  }
</script>

<script lang="ts">
  import { ChevronRight, ChevronsUpDown } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';

  interface Props {
    scope: NavScope;
    /** the id of what the user is in, to mark it in the list to switch from */
    currentId?: string;
  }

  let { scope, currentId }: Props = $props();

  let info = $state<ScopeInfo | undefined>();
  let siblings = $state<ScopeLink[] | undefined>();
  let open = $state(false);
  let root: HTMLElement | undefined = $state();
  let toggle: HTMLButtonElement | undefined = $state();

  const scopeKey = $derived(JSON.stringify(scope));
  const canSwitch = $derived(scope.type !== 'admin' && !!$user.id);
  const typeLabel = $derived(
    {
      admin: $LL.navScopeAdmin(),
      organization: $LL.navScopeOrganization(),
      department: $LL.navScopeDepartment(),
      team: $LL.navScopeTeam(),
      project: $LL.navScopeProject(),
    }[scope.type],
  );
  const currentScopeId = $derived(
    currentId ??
      (scope.type === 'organization'
        ? scope.organizationId
        : scope.type === 'department'
          ? scope.departmentId
          : scope.type === 'team'
          ? scope.teamId
          : scope.type === 'project'
            ? scope.projectId
            : ''),
  );

  $effect(() => {
    void scopeKey;
    const current = scope;
    info = undefined;
    siblings = undefined;
    open = false;
    let stale = false;
    loadScopeInfo(current).then(loaded => {
      if (!stale) {
        info = loaded;
      }
    });

    return () => {
      stale = true;
    };
  });

  function toggleList() {
    open = !open;
    if (open && siblings === undefined) {
      const current = scope;
      loadScopeSiblings(current, $user.id).then(list => {
        if (JSON.stringify(scope) === JSON.stringify(current)) {
          siblings = list;
        }
      });
    }
  }

  function closeList(returnFocus = false) {
    open = false;
    if (returnFocus) {
      toggle?.focus();
    }
  }

  function onKeydown(event: KeyboardEvent) {
    if (open && event.key === 'Escape') {
      event.stopPropagation();
      closeList(true);
    }
  }

  function onFocusout(event: FocusEvent) {
    if (open && !root?.contains(event.relatedTarget as Node | null)) {
      open = false;
    }
  }
</script>

<div
  bind:this={root}
  class="relative mx-3 mb-2 rounded-md border border-gray-300 bg-white p-2 dark:border-gray-700 dark:bg-gray-900"
  data-testid="nav-scope"
  role="presentation"
  onkeydown={onKeydown}
  onfocusout={onFocusout}
>
  {#if info?.parents.length}
    <nav aria-label={typeLabel}>
      <ol class="mb-1 flex flex-wrap items-center gap-x-1 text-xs text-gray-600 dark:text-gray-400">
        {#each info.parents as parent (parent.href)}
          <li class="flex min-w-0 items-center">
            <a href={parent.href} class="truncate hover:text-gray-900 hover:underline dark:hover:text-white" title={parent.name}>{parent.name}</a>
            <ChevronRight size={12} class="ms-1 shrink-0 rtl:rotate-180" />
          </li>
        {/each}
      </ol>
    </nav>
  {/if}
  <div class="flex items-center justify-between gap-2">
    <div class="min-w-0">
      <div class="break-words text-sm font-semibold text-gray-900 dark:text-white" data-testid="nav-scope-name">
        {info?.name ?? (scope.type === 'admin' ? typeLabel : '')}
      </div>
      <div class="text-[10px] uppercase tracking-wider text-gray-600 dark:text-gray-400">{typeLabel}</div>
    </div>
    {#if canSwitch}
      <button
        bind:this={toggle}
        type="button"
        class="shrink-0 rounded p-1 text-gray-600 hover:bg-gray-200 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400"
        aria-expanded={open}
        aria-haspopup="true"
        aria-label="{$LL.navSwitch()}: {typeLabel}"
        data-testid="nav-scope-switch"
        onclick={toggleList}
      >
        <ChevronsUpDown size={16} />
      </button>
    {/if}
  </div>
  {#if open}
    <ul
      class="absolute inset-x-0 top-full z-30 mt-1 max-h-64 overflow-y-auto rounded-md border border-gray-300 bg-white py-1 shadow-lg dark:border-gray-700 dark:bg-gray-900"
      data-testid="nav-scope-list"
    >
      {#if siblings === undefined}
        <li class="px-3 py-1 text-xs text-gray-600 dark:text-gray-400" role="status">…</li>
      {:else}
        {#each siblings as sibling (sibling.id)}
          <li>
            <a
              href={sibling.href}
              class="block break-words px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-200 dark:text-gray-200 dark:hover:bg-gray-700 {sibling.id === currentScopeId
                ? 'font-semibold text-gray-900 dark:text-white'
                : ''}"
              aria-current={sibling.id === currentScopeId ? 'true' : undefined}
              onclick={() => closeList()}>{sibling.name}</a
            >
          </li>
        {:else}
          <li class="px-3 py-1 text-xs text-gray-600 dark:text-gray-400">{$LL.navSwitchEmpty()}</li>
        {/each}
      {/if}
    </ul>
  {/if}
</div>
