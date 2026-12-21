<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import Table from '../../../components/table/Table.svelte';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import AdminListEmpty from '../../../components/admin/AdminListEmpty.svelte';
  import { adminList } from '../../../components/admin/adminList.svelte';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { Organization } from '../../../types/organization';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const organizationsPageLimit = 100;

  const list = adminList<Organization>({
    xfetch: (url, options) => xfetch(url, options),
    endpoint: '/api/admin/organizations',
    limit: organizationsPageLimit,
    onSearchTooShort: () => notifications.danger($LL.searchLengthError()),
    onError: () => notifications.danger($LL.getOrganizationsError()),
  });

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
  <title>
    {$LL.organizations()}
    {$LL.admin()} | {$LL.appName()}
  </title>
</svelte:head>

<AdminPageLayout activePage="organizations">
  <TableContainer>
    <TableNav
      title={$LL.organizations()}
      createBtnEnabled={false}
      searchEnabled={true}
      searchPlaceholder={$LL.name()}
      searchValue={list.search}
      searchHandler={list.submitSearch}
    />
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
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
          {#each list.items as org, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <a
                  href="{appRoutes.adminOrganizations}/{org.id}"
                  class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600">{org.name}</a
                >
              </RowCol>
              <RowCol>
                {new Date(org.createdDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(org.updatedDate).toLocaleString()}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    {#if list.loaded && list.items.length === 0}
      <AdminListEmpty message={$LL.adminNoOrganizationsFound()} filtered={list.search !== ''} onClear={list.clear} />
    {:else}
      <TableFooter
        bind:current={list.page}
        num_items={list.count}
        per_page={organizationsPageLimit}
        on:navigate={e => list.showPage(e.detail)}
      />
    {/if}
  </TableContainer>
</AdminPageLayout>
