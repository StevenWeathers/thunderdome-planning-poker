<script lang="ts">
  import { onMount } from 'svelte';
  import { Download, Upload, Users, X } from '@lucide/svelte';

  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import OrgReportingForm from './OrgReportingForm.svelte';
  import OrgReportingImport from './OrgReportingImport.svelte';
  import OrgReportingSuggestions from './OrgReportingSuggestions.svelte';
  import { countBelow } from './reportsBelow';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { AppConfig, PathPrefix } from '../../config';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type {
    OrganizationReportingLink,
    OrganizationRole,
    OrganizationStructureLogEntry,
    OrganizationUserRole,
  } from '../../types/team';
  import type { ScimSyncedFields } from '../../types/scim';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    canManage?: boolean;
    /** shows only the lines under a department's roles */
    departmentId?: string;
  }

  let { xfetch, notifications, apiPrefix, canManage = false, departmentId = '' }: Props = $props();

  let members = $state<{ id: string; name: string; disabled?: boolean }[]>([]);
  let links = $state<OrganizationReportingLink[]>([]);
  let memberRoles = $state<OrganizationUserRole[]>([]);
  let roles = $state<OrganizationRole[]>([]);
  let log = $state<OrganizationStructureLogEntry[]>([]);
  let search = $state('');
  let unassignedOnly = $state(false);
  let selected = $state<string[]>([]);
  let assigning = $state<string[]>([]);
  let limited = $state(false);
  let importing = $state(false);
  let suggesting = $state(false);
  // the primary lead the organization's identity provider keeps of each member it manages
  let managedLeads = $state<Record<string, string>>({});

  const toolClasses =
    'inline-flex items-center gap-1 rounded-lg border border-gray-300 px-3 py-2 text-sm text-gray-700 hover:border-indigo-500 dark:border-gray-600 dark:text-gray-300';

  const linksOf = (userId: string, kind: string) => links.filter(l => l.userId === userId && l.roleKind === kind);
  const below = $derived(countBelow(links));
  const shown = $derived(
    members.filter(
      m =>
        // where the chart is limited, others' places in it are unknown rather than unassigned
        (!limited || canManage || links.some(l => l.userId === m.id || l.leadId === m.id)) &&
        m.name.toLowerCase().includes(search.trim().toLowerCase()) &&
        (!unassignedOnly || linksOf(m.id, 'reporting').length === 0),
    ),
  );

  const actionLabels = $derived<Record<string, string>>({
    ROLE_ADDED: $LL.orgLogRoleAdded(),
    ROLE_CHANGED: $LL.orgLogRoleChanged(),
    ROLE_REMOVED: $LL.orgLogRoleRemoved(),
    ROLES_REORDERED: $LL.orgLogRolesReordered(),
    MEMBER_ROLES_CHANGED: $LL.orgLogMemberRolesChanged(),
    MEMBER_DISABLED: $LL.orgLogMemberDisabled(),
    MEMBER_ENABLED: $LL.orgLogMemberEnabled(),
    LINK_ADDED: $LL.orgLogLinkAdded(),
    LINK_ENDED: $LL.orgLogLinkEnded(),
    LINK_PRIMARY: $LL.orgLogLinkPrimary(),
    REVIEW_HISTORY_GRANTED: $LL.orgLogHistoryGranted(),
    REVIEW_HISTORY_REVOKED: $LL.orgLogHistoryRevoked(),
    STRUCTURE_ENABLED: $LL.orgLogStructureEnabled(),
    STRUCTURE_DISABLED: $LL.orgLogStructureDisabled(),
  });

  const formatDate = (value: string) => new Date(value).toLocaleDateString($locale, { dateStyle: 'medium' });

  const get = (path: string) =>
    xfetch(`${apiPrefix}${path}`)
      .then(res => res.json())
      .then(result => result.data);

  function load() {
    Promise.all([get('/users?limit=1000&offset=0'), get('/reporting-links'), get('/user-roles'), get('/roles')])
      .then(([users, reporting, held, all]) => {
        members = users;
        links = reporting;
        memberRoles = departmentId ? held.filter((r: OrganizationUserRole) => r.departmentId === departmentId) : held;
        roles = all;
      })
      .catch(() => notifications.danger($LL.orgReportingGetError()));

    // the setting and the log belong to the organization's page
    if (departmentId) return;

    if (canManage && AppConfig.OrgSSOEnabled) {
      get('/scim/synced-fields')
        .then((fields: ScimSyncedFields[]) => {
          managedLeads = Object.fromEntries(fields.filter(f => f.leadId).map(f => [f.userId, f.leadId]));
        })
        // the server refuses the change all the same
        .catch(() => {});
    }

    get('/structure')
      .then(settings => (limited = !!settings?.treeAdminsOnly))
      .catch(() => notifications.danger($LL.orgReportingGetError()));

    get('/structure-log')
      .then(entries => (log = entries))
      .catch(() => notifications.danger($LL.orgReportingGetError()));
  }

  function change(link: OrganizationReportingLink, method: 'PUT' | 'DELETE') {
    const path = `${apiPrefix}/reporting-links/${link.id}${method === 'PUT' ? '/primary' : ''}`;

    xfetch(path, { method })
      .then(load)
      .catch(async error => {
        const code = await apiErrorCode(error);
        const managed = code === 'SCIM_MANAGED_FIELD';
        const outside = code === 'ORGANIZATION_PRIMARY_OUTSIDE_DEPARTMENT';
        notifications.danger(
          managed
            ? $LL.scimManagedField()
            : outside
              ? $LL.orgReportingPrimaryOutside()
              : $LL.orgReportingSaveError(),
        );
      });
  }

  /** lets a lead read reviews from before their line, or stops it */
  function setHistory(link: OrganizationReportingLink) {
    xfetch(`${apiPrefix}/reporting-links/${link.id}/review-history`, {
      method: link.reviewHistory ? 'DELETE' : 'PUT',
    })
      .then(load)
      .catch(() => notifications.danger($LL.orgReportingSaveError()));
  }

  onMount(load);
</script>

{#snippet chip(link: OrganizationReportingLink)}
  <div class="flex flex-wrap items-center gap-2 whitespace-normal" data-testid="org-reporting-link">
    <span title={$LL.orgReportingSince({ date: formatDate(link.startedAt) })}>
      <span class="font-medium text-gray-900 dark:text-gray-200">{link.leadName}</span>
      {#if link.leadDisabled}
        <DisabledBadge />
      {/if}
      <span class="text-gray-500 dark:text-gray-400">({link.roleName})</span>
    </span>
    {#if link.isPrimary}
      <span class="rounded-full bg-indigo-100 px-2 text-xs text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200">
        {$LL.orgReportingPrimary()}
      </span>
    {:else if canManage && link.roleKind === 'reporting' && !managedLeads[link.userId]}
      <button
        type="button"
        class="text-xs text-blue-600 hover:underline dark:text-blue-400"
        onclick={() => change(link, 'PUT')}
      >
        {$LL.orgReportingMakePrimary()}
      </button>
    {/if}
    {#if canManage && !departmentId && (link.reviewHistory || link.leadId !== $user.id)}
      <button
        type="button"
        class="text-xs text-blue-600 hover:underline dark:text-blue-400"
        onclick={() => setHistory(link)}
        aria-label="{link.reviewHistory
          ? $LL.orgReportingHistoryStop()
          : $LL.orgReportingHistoryAllow()}: {link.userName}, {link.leadName}"
        title={$LL.orgReportingHistoryAbout()}
      >
        {link.reviewHistory ? $LL.orgReportingHistoryStop() : $LL.orgReportingHistoryAllow()}
      </button>
    {/if}
    {#if canManage && link.isPrimary && managedLeads[link.userId] === link.leadId}
      <span class="text-xs text-gray-500 dark:text-gray-400" title={$LL.scimManagedField()} data-testid="scim-managed">
        SCIM<span class="sr-only">: {$LL.scimManagedField()}</span>
      </span>
    {:else if canManage}
      <button
        type="button"
        class="text-gray-400 hover:text-red-500"
        onclick={() => change(link, 'DELETE')}
        aria-label="{$LL.orgReportingEnd()}: {link.userName}, {link.leadName}"
        title={$LL.orgReportingEnd()}
      >
        <X class="h-4 w-4" />
      </button>
    {/if}
  </div>
{/snippet}

<div class="w-full">
  <TableContainer>
    <TableNav title={$LL.orgReporting()} createBtnEnabled={false} />
    <p class="px-4 pb-3 text-sm text-gray-500 dark:text-gray-400">{departmentId ? $LL.orgDepartmentReportingHelp() : $LL.orgReportingHelp()}
    </p>
    <div class="flex flex-wrap items-center gap-4 px-4 pb-4">
      <input
        type="search"
        bind:value={search}
        placeholder={$LL.orgReportingSearch()}
        aria-label={$LL.orgReportingSearch()}
        class="rounded-lg border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-700 dark:text-white"
      />
      {#if !departmentId}
        <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={unassignedOnly} class="rounded border-indigo-400" />
          {$LL.orgReportingUnassigned()}
        </label>
      {/if}
      {#if canManage}
        <div class="ms-auto flex flex-wrap items-center gap-2">
          {#if !departmentId}
          <button type="button" class={toolClasses} onclick={() => (suggesting = true)}>
            <Users class="h-4 w-4" />
            {$LL.orgSuggestionsButton()}
          </button>
          <button type="button" class={toolClasses} onclick={() => (importing = true)}>
            <Upload class="h-4 w-4" />
            {$LL.orgImportButton()}
          </button>
          <a class={toolClasses} href="{PathPrefix}{apiPrefix}/reporting-links/export" download>
            <Download class="h-4 w-4" />
            {$LL.orgExportButton()}
          </a>
          {/if}
          <SolidButton
            onClick={() => (assigning = [...selected])}
            disabled={selected.length === 0}
            testid="org-reporting-assign"
          >
            {$LL.orgReportingSetLead()}
          </SolidButton>
        </div>
      {/if}
    </div>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.name()}</HeadCol>
          <HeadCol>{$LL.orgReportingReportsTo()}</HeadCol>
          <HeadCol>{$LL.orgReportingSupportedBy()}</HeadCol>
          <HeadCol>{$LL.orgReportingDirect()}</HeadCol>
          <HeadCol>{$LL.orgReportingBelow()}</HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each shown as member, i (member.id)}
            <TableRow itemIndex={i}>
              <RowCol>
                <label class="flex items-center gap-3 font-medium text-gray-900 dark:text-gray-200">
                  {#if canManage}
                    <input type="checkbox" value={member.id} bind:group={selected} class="rounded border-indigo-400" />
                  {/if}
                  {member.name}
                  {#if member.disabled}
                    <DisabledBadge />
                  {/if}
                </label>
              </RowCol>
              <RowCol>
                {#each linksOf(member.id, 'reporting') as link (link.id)}
                  {@render chip(link)}
                {:else}
                  <span class="text-gray-400">{departmentId ? '—' : $LL.orgReportingUnassigned()}</span>
                {/each}
              </RowCol>
              <RowCol>
                {#each linksOf(member.id, 'support') as link (link.id)}
                  {@render chip(link)}
                {/each}
              </RowCol>
              <RowCol>{links.filter(l => l.leadId === member.id && l.roleKind === 'reporting').length}</RowCol>
              <RowCol><span data-testid="org-reporting-below">{below(member.id)}</span></RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if log.length > 0}
    <section class="mt-8 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800">
      <h2 class="mb-3 text-2xl font-semibold font-rajdhani dark:text-white">{$LL.orgStructureLog()}</h2>
      <ul class="max-h-96 divide-y divide-gray-200 overflow-y-auto text-sm dark:divide-gray-700">
        {#each log as entry (entry.id)}
          <li class="flex flex-wrap gap-x-3 py-2 text-gray-700 dark:text-gray-300" data-testid="org-log-entry">
            <span class="text-gray-500 dark:text-gray-400">{formatDate(entry.createdAt)}</span>
            <span class="font-medium">{actionLabels[entry.action] ?? entry.action}</span>
            <span>
              {entry.userName}{#if entry.leadName}&nbsp;→ {entry.leadName}{/if}
              {#if entry.roleName}({entry.roleName}){/if}
            </span>
            {#if entry.actorName}
              <span class="ms-auto text-gray-500 dark:text-gray-400">{entry.actorName}</span>
            {/if}
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  {#if importing}
    <OrgReportingImport
      {xfetch}
      {notifications}
      {apiPrefix}
      toggleClose={() => (importing = false)}
      handleImported={() => {
        importing = false;
        load();
      }}
    />
  {/if}

  {#if suggesting}
    <OrgReportingSuggestions
      {xfetch}
      {notifications}
      {apiPrefix}
      {memberRoles}
      {roles}
      toggleClose={() => (suggesting = false)}
      handleSaved={load}
    />
  {/if}

  {#if assigning.length > 0}
    <OrgReportingForm
      {xfetch}
      {notifications}
      {apiPrefix}
      {members}
      {memberRoles}
      {roles}
      userIds={assigning}
      toggleClose={() => (assigning = [])}
      handleSaved={() => {
        assigning = [];
        selected = [];
        load();
      }}
    />
  {/if}
</div>
