<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import Table from '../../../components/table/Table.svelte';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import AdminListEmpty from '../../../components/admin/AdminListEmpty.svelte';
  import { adminList } from '../../../components/admin/adminList.svelte';
  import Checkbox from '../../../components/forms/Checkbox.svelte';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { Team } from '../../../types/team';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const teamsPageLimit = 100;

  let allScopes = $state(false);

  const list = adminList<Team>({
    xfetch: (url, options) => xfetch(url, options),
    endpoint: '/api/admin/teams',
    limit: teamsPageLimit,
    filters: () => ({ scope: allScopes ? 'all' : '' }),
    readFilters: params => {
      allScopes = params.get('scope') === 'all';
    },
    onSearchTooShort: () => notifications.danger($LL.searchLengthError()),
    onError: () => notifications.danger($LL.getTeamsError()),
  });

  /** where a team is managed, under what it belongs to */
  function teamPath(team: Team): string {
    if (!team.organization_id) {
      return `${appRoutes.adminTeams}/${team.id}`;
    }
    const organization = `${appRoutes.adminOrganizations}/${team.organization_id}`;
    const parent = team.department_id ? `${organization}/department/${team.department_id}` : organization;

    return `${parent}/team/${team.id}`;
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    return list.start();
  });
</script>

<svelte:head>
  <title>{$LL.teams()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="teams">
  <TableContainer>
    <TableNav
      title={$LL.teams()}
      createBtnEnabled={false}
      searchEnabled={true}
      searchPlaceholder={$LL.name()}
      searchValue={list.search}
      searchHandler={list.submitSearch}
    >
      {#if AppConfig.OrganizationsEnabled}
        <Checkbox
          id="teams-all-scopes"
          label={$LL.adminTeamsAllScopes()}
          bind:checked={
            () => allScopes,
            checked => {
              allScopes = !!checked;
              list.showPage(1);
            }
          }
        />
      {/if}
    </TableNav>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
          {#if allScopes}
            <HeadCol>
              {$LL.organization()}
            </HeadCol>
            <HeadCol>
              {$LL.department()}
            </HeadCol>
          {/if}
          <HeadCol>
            {$LL.dateCreated()}
          </HeadCol>
          <HeadCol>
            {$LL.dateUpdated()}
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each list.items as team, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <a href={teamPath(team)} class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  >{team.name}</a
                >
              </RowCol>
              {#if allScopes}
                <RowCol>{team.organizationName}</RowCol>
                <RowCol>{team.departmentName}</RowCol>
              {/if}
              <RowCol>
                {new Date(team.createdDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(team.updatedDate).toLocaleString()}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    {#if list.loaded && list.items.length === 0}
      <AdminListEmpty message={$LL.adminNoTeamsFound()} filtered={list.search !== ''} onClear={list.clear} />
    {:else}
      <TableFooter bind:current={list.page}
        num_items={list.count}
        per_page={teamsPageLimit}
        on:navigate={e => list.showPage(e.detail)} />
    {/if}
  </TableContainer>
</AdminPageLayout>
