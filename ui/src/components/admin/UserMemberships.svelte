<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import Table from '../table/Table.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { AdminUserMembership, AdminUserMemberships } from '../../types/user';

  interface Props {
    userId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { userId, xfetch, notifications }: Props = $props();

  let memberships: AdminUserMemberships | null = $state(null);

  const organizationPath = (id: string) => `${appRoutes.adminOrganizations}/${id}`;

  function teamPath(team: AdminUserMembership) {
    if (!team.organizationId) {
      return `${appRoutes.adminTeams}/${team.id}`;
    }
    const department = team.departmentId ? `/department/${team.departmentId}` : '';
    return `${organizationPath(team.organizationId)}${department}/team/${team.id}`;
  }

  let sections = $derived(
    [
      {
        key: 'organizations',
        title: $LL.organizations(),
        empty: $LL.adminUserNoOrganizations(),
        enabled: AppConfig.OrganizationsEnabled,
        href: (m: AdminUserMembership) => organizationPath(m.id),
      },
      {
        key: 'departments',
        title: $LL.departments(),
        empty: $LL.adminUserNoDepartments(),
        enabled: AppConfig.OrganizationsEnabled,
        href: (m: AdminUserMembership) => `${organizationPath(m.organizationId)}/department/${m.id}`,
      },
      {
        key: 'teams',
        title: $LL.teams(),
        empty: $LL.adminUserNoTeams(),
        enabled: true,
        href: teamPath,
      },
      {
        key: 'projects',
        title: $LL.projects(),
        empty: $LL.adminUserNoProjects(),
        enabled: AppConfig.FeatureProject,
        // there is no admin page of a project
        href: undefined,
      },
    ].filter(section => section.enabled),
  );

  const parents = (m: AdminUserMembership) =>
    [m.organizationName, m.departmentName, m.teamName].filter(Boolean).join(' / ');

  onMount(() => {
    xfetch(`/api/admin/users/${userId}/memberships`)
      .then(res => res.json())
      .then(result => {
        memberships = result.data;
      })
      .catch(() => {
        notifications.danger($LL.adminUserMembershipsError());
      });
  });
</script>

{#if memberships}
  {#each sections as section (section.key)}
    {@const list = memberships[section.key as keyof AdminUserMemberships]}
    <div class="mb-6 lg:mb-8" data-testid="admin-user-{section.key}">
      <TableContainer>
        <TableNav title={section.title} createBtnEnabled={false} />
        {#if list.length === 0}
          <p class="px-4 pb-4 text-gray-500 dark:text-gray-400">{section.empty}</p>
        {:else}
          <Table>
            {#snippet header()}
              <tr>
                <HeadCol>{$LL.name()}</HeadCol>
                <HeadCol>{$LL.role()}</HeadCol>
                {#if section.key !== 'organizations'}
                  <HeadCol>{$LL.adminUserBelongsTo()}</HeadCol>
                {/if}
                <HeadCol>{$LL.supportTicketStatus()}</HeadCol>
              </tr>
            {/snippet}
            {#snippet body({ class: className })}
              <tbody class={className}>
                {#each list as membership, i (membership.id)}
                  <TableRow itemIndex={i}>
                    <RowCol>
                      {#if section.href}
                        <a
                          href={section.href(membership)}
                          class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                          >{membership.name}</a
                        >
                      {:else}
                        {membership.name}
                      {/if}
                    </RowCol>
                    <RowCol>{membership.role}</RowCol>
                    {#if section.key !== 'organizations'}
                      <RowCol>{parents(membership)}</RowCol>
                    {/if}
                    <RowCol>
                      {#if membership.disabled}
                        <span class="text-red-600 dark:text-red-400">{$LL.memberDisabled()}</span>
                      {:else}
                        {$LL.adminUserMembershipActive()}
                      {/if}
                    </RowCol>
                  </TableRow>
                {/each}
              </tbody>
            {/snippet}
          </Table>
        {/if}
      </TableContainer>
    </div>
  {/each}
{/if}
