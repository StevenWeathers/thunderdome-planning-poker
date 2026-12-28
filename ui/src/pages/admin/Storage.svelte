<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowDown, ArrowUp } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { formatFileSize } from '../../components/workitem/fileSize';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import Badge from '../../components/global/Badge.svelte';
  import HeadCol from '../../components/table/HeadCol.svelte';
  import RowCol from '../../components/table/RowCol.svelte';
  import TableRow from '../../components/table/TableRow.svelte';
  import Table from '../../components/table/Table.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import { storageKinds } from '../../types/storage';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type {
    StorageKind,
    StorageLimitUse,
    StorageOwner,
    StorageOwnerType,
    StorageTotals,
  } from '../../types/storage';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const { OrganizationsEnabled } = AppConfig;
  const pageLimit = 25;
  // what the server flags, from this much of a limit up: see thunderdome.StorageNearLimitPercent
  const nearLimitPercent = 80;
  const linkClass = 'text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';

  let totals = $state<StorageTotals | null>(null);

  let ownerType = $state<StorageOwnerType>(OrganizationsEnabled ? 'organization' : 'team');
  let sort = $state<StorageKind | 'total' | 'name'>('total');
  let order = $state<'asc' | 'desc'>('desc');
  let owners = $state<StorageOwner[]>([]);
  let ownerCount = $state(0);
  let ownersPage = $state(1);
  let ownersRequest = 0;

  let limits = $state<StorageLimitUse[]>([]);
  let limitCount = $state(0);
  let limitsPage = $state(1);

  let kindLabels: Record<StorageKind, string> = $derived({
    project_image: $LL.storageKindProjectImage(),
    wiki_image: $LL.storageKindWikiImage(),
    wiki_file: $LL.storageKindWikiFile(),
    item_attachment: $LL.storageKindItemAttachment(),
    story_attachment: $LL.storageKindStoryAttachment(),
    risk_attachment: $LL.storageKindRiskAttachment(),
    test_attachment: $LL.storageKindTestAttachment(),
    poker_image: $LL.storageKindPokerImage(),
    entity_logo: $LL.storageKindEntityLogo(),
    user_avatar: $LL.storageKindUserAvatar(),
  });

  let ownerTypes = $derived(
    [
      { type: 'organization' as const, label: $LL.adminPageOrganizations() },
      { type: 'team' as const, label: $LL.adminPageTeams() },
      { type: 'user' as const, label: $LL.adminPageUsers() },
    ].filter(t => OrganizationsEnabled || t.type !== 'organization'),
  );

  let columns = $derived([
    { key: 'name' as const, label: $LL.name() },
    { key: 'total' as const, label: $LL.storageTotal() },
    ...storageKinds.map(kind => ({ key: kind, label: kindLabels[kind] })),
  ]);

  const size = (bytes: number) => formatFileSize(bytes, $locale);

  const ownerLinks: Record<StorageOwnerType, string> = {
    organization: appRoutes.adminOrganizations,
    team: appRoutes.adminTeams,
    user: appRoutes.adminUsers,
  };

  function limitLink(use: StorageLimitUse): string {
    switch (use.type) {
      case 'project':
        return `${appRoutes.projects}/${use.id}`;
      case 'department':
        return `${appRoutes.adminOrganizations}/${use.organizationId}/department/${use.id}`;
      default:
        return `${ownerLinks[use.type]}/${use.id}`;
    }
  }

  const failed = () => notifications.danger($LL.storageError());

  function getTotals() {
    xfetch('/api/admin/storage')
      .then(res => res.json())
      .then(result => {
        totals = result.data;
      })
      .catch(failed);
  }

  function getOwners() {
    // only the answer to the latest request is shown, as they can arrive out of order
    const request = ++ownersRequest;
    const offset = (ownersPage - 1) * pageLimit;
    xfetch(`/api/admin/storage/owners?type=${ownerType}&sort=${sort}&order=${order}&limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request !== ownersRequest) return;
        owners = result.data;
        ownerCount = result.meta.count;
      })
      .catch(failed);
  }

  function getLimits() {
    xfetch(`/api/admin/storage/limits?limit=${pageLimit}&offset=${(limitsPage - 1) * pageLimit}`)
      .then(res => res.json())
      .then(result => {
        limits = result.data;
        limitCount = result.meta.count;
      })
      .catch(failed);
  }

  function showOwners(type: StorageOwnerType) {
    ownerType = type;
    ownersPage = 1;
    owners = [];
    ownerCount = 0;
    getOwners();
  }

  function sortBy(key: typeof sort) {
    if (sort === key) {
      order = order === 'asc' ? 'desc' : 'asc';
    } else {
      sort = key;
      order = key === 'name' ? 'asc' : 'desc';
    }
    ownersPage = 1;
    getOwners();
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

    getTotals();
    getOwners();
    getLimits();
  });
</script>

<svelte:head>
  <title>{$LL.adminPageStorage()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="storage">
  <div class="space-y-6">
    <TableContainer>
      <TableNav title={$LL.storageByKind()} createBtnEnabled={false} />
      <Table>
        {#snippet header()}
          <tr>
            <HeadCol>{$LL.storageKind()}</HeadCol>
            <HeadCol>{$LL.storageSize()}</HeadCol>
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            {#if totals}
              {#each storageKinds as kind, i}
                <TableRow itemIndex={i}>
                  <RowCol>{kindLabels[kind]}</RowCol>
                  <RowCol><span dir="ltr" data-testid="storage-kind-{kind}">{size(totals.byKind[kind])}</span></RowCol>
                </TableRow>
              {/each}
              <TableRow itemIndex={storageKinds.length}>
                <RowCol class="font-bold">{$LL.storageTotal()}</RowCol>
                <RowCol class="font-bold">
                  <span dir="ltr" data-testid="storage-total">{size(totals.totalBytes)}</span>
                </RowCol>
              </TableRow>
            {/if}
          </tbody>
        {/snippet}
      </Table>
    </TableContainer>

    <TableContainer>
      <TableNav title={$LL.storageLargestOwners()} createBtnEnabled={false}>
        <div class="flex gap-2" role="group" aria-label={$LL.storageLargestOwners()}>
          {#each ownerTypes as t}
            <button
              type="button"
              class="rounded-lg border px-3 py-1.5 text-sm font-medium {ownerType === t.type
                ? 'border-blue-700 bg-blue-700 text-white dark:border-blue-600 dark:bg-blue-600'
                : 'border-gray-300 text-gray-700 hover:bg-gray-100 dark:border-gray-600 dark:text-gray-300 dark:hover:bg-gray-700'}"
              aria-pressed={ownerType === t.type}
              onclick={() => showOwners(t.type)}>{t.label}</button
            >
          {/each}
        </div>
      </TableNav>
      <Table>
        {#snippet header()}
          <tr>
            {#each columns as column}
              <th scope="col" class="p-4" aria-sort={sort === column.key ? `${order}ending` : undefined}>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 uppercase hover:underline"
                  aria-label={$LL.storageSortBy({ column: column.label })}
                  onclick={() => sortBy(column.key)}
                >
                  {column.label}
                  {#if sort === column.key}
                    {#if order === 'asc'}
                      <ArrowUp class="h-3 w-3" aria-hidden="true" />
                    {:else}
                      <ArrowDown class="h-3 w-3" aria-hidden="true" />
                    {/if}
                  {/if}
                </button>
              </th>
            {/each}
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            {#each owners as owner, i (owner.id)}
              <TableRow itemIndex={i}>
                <RowCol>
                  <a href="{ownerLinks[ownerType]}/{owner.id}" class={linkClass}>{owner.name}</a>
                </RowCol>
                <RowCol class="font-bold"><span dir="ltr">{size(owner.totalBytes)}</span></RowCol>
                {#each storageKinds as kind}
                  <RowCol><span dir="ltr">{size(owner.byKind[kind])}</span></RowCol>
                {/each}
              </TableRow>
            {/each}
          </tbody>
        {/snippet}
      </Table>
      {#if ownerCount === 0}
        <p class="p-4 text-gray-500 dark:text-gray-400">{$LL.storageEmpty()}</p>
      {/if}
      <TableFooter bind:current={ownersPage} num_items={ownerCount} per_page={pageLimit} on:navigate={getOwners} />
    </TableContainer>

    <TableContainer>
      <TableNav title={$LL.storageLimitUse()} createBtnEnabled={false} />
      <p class="px-4 pb-4 text-sm text-gray-500 dark:text-gray-400">
        {$LL.storageLimitUseHelp({ percent: nearLimitPercent })}
      </p>
      <Table>
        {#snippet header()}
          <tr>
            <HeadCol>{$LL.name()}</HeadCol>
            <HeadCol>{$LL.type()}</HeadCol>
            <HeadCol>{$LL.storageKind()}</HeadCol>
            <HeadCol>{$LL.storageUsed()}</HeadCol>
            <HeadCol>{$LL.storageLimit()}</HeadCol>
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            {#each limits as use, i (`${use.id}-${use.measure}`)}
              <TableRow itemIndex={i}>
                <RowCol><a href={limitLink(use)} class={linkClass}>{use.name}</a></RowCol>
                <RowCol>{$LL[use.type]()}</RowCol>
                <RowCol>
                  {use.measure === 'images' ? $LL.storageLimitImages() : $LL.storageLimitAttachments()}
                </RowCol>
                <RowCol>
                  <span class="inline-flex items-center gap-2" data-testid="storage-limit-{use.id}-{use.measure}">
                    <span dir="ltr">{size(use.usedBytes)} ({use.percent}%)</span>
                    {#if use.nearLimit}
                      <Badge label={$LL.storageNearLimit()} color="red" />
                    {/if}
                  </span>
                </RowCol>
                <RowCol><span dir="ltr">{size(use.limitBytes)}</span></RowCol>
              </TableRow>
            {/each}
          </tbody>
        {/snippet}
      </Table>
      {#if limitCount === 0}
        <p class="p-4 text-gray-500 dark:text-gray-400">{$LL.storageEmpty()}</p>
      {/if}
      <TableFooter bind:current={limitsPage} num_items={limitCount} per_page={pageLimit} on:navigate={getLimits} />
    </TableContainer>
  </div>
</AdminPageLayout>
