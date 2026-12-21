<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import HeadCol from '../../components/table/HeadCol.svelte';
  import RowCol from '../../components/table/RowCol.svelte';
  import Table from '../../components/table/Table.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableRow from '../../components/table/TableRow.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { CleanupKind, CleanupPreviews } from '../../types/maintenance';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  let previews: CleanupPreviews | null = $state(null);
  let loaded = $state(false);
  let confirming: CleanupKind | null = $state(null);
  let deleting = $state(false);

  let cleanups = $derived<
    Record<
      CleanupKind,
      {
        name: string;
        help?: string;
        path: string;
        label: string;
        confirm: (count: number) => string;
        success: (count: number) => string;
        failure: string;
      }
    >
  >({
    guests: {
      name: $LL.maintenanceGuests(),
      help: $LL.maintenanceGuestsHelp(),
      path: 'clean-guests',
      label: $LL.maintenanceDeleteGuests(),
      confirm: count => $LL.maintenanceConfirmGuests({ count }),
      success: count => $LL.maintenanceDeletedGuests({ count }),
      failure: $LL.oldGuestsCleanError(),
    },
    games: {
      name: $LL.maintenanceGames(),
      path: 'clean-battles',
      label: $LL.maintenanceDeleteGames(),
      confirm: count => $LL.maintenanceConfirmGames({ count }),
      success: count => $LL.maintenanceDeletedGames({ count }),
      failure: $LL.oldBattleCleanError(),
    },
    retros: {
      name: $LL.maintenanceRetros(),
      path: 'clean-retros',
      label: $LL.maintenanceDeleteRetros(),
      confirm: count => $LL.maintenanceConfirmRetros({ count }),
      success: count => $LL.maintenanceDeletedRetros({ count }),
      failure: $LL.oldRetrosCleanError(),
    },
    storyboards: {
      name: $LL.maintenanceStoryboards(),
      path: 'clean-storyboards',
      label: $LL.maintenanceDeleteStoryboards(),
      confirm: count => $LL.maintenanceConfirmStoryboards({ count }),
      success: count => $LL.maintenanceDeletedStoryboards({ count }),
      failure: $LL.oldStoryboardsCleanError(),
    },
  });

  let rows = $derived(
    (Object.keys(cleanups) as CleanupKind[]).flatMap(kind => {
      const preview = previews?.[kind];
      return preview ? [{ kind, ...cleanups[kind], ...preview }] : [];
    }),
  );

  function getPreviews() {
    return xfetch('/api/maintenance/preview')
      .then(res => res.json())
      .then(function (result) {
        previews = result.data;
        loaded = true;
      })
      .catch(function () {
        // counts from before a delete would be wrong, so none are kept
        previews = null;
        loaded = true;
        notifications.danger($LL.maintenancePreviewError());
      });
  }

  function clean() {
    if (!confirming) return;
    const cleanup = cleanups[confirming];
    confirming = null;
    deleting = true;

    xfetch(`/api/maintenance/${cleanup.path}`, { method: 'DELETE' })
      .then(res => res.json())
      .then(function (result) {
        notifications.success(cleanup.success(result.data.deleted));
      })
      .catch(function () {
        notifications.danger(cleanup.failure);
      })
      .then(getPreviews)
      .finally(() => {
        deleting = false;
      });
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

    getPreviews();
  });
</script>

<svelte:head>
  <title>{$LL.maintenance()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="maintenance">
  <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.maintenanceHelp()}</p>

  <TableContainer>
    <TableNav title={$LL.maintenance()} createBtnEnabled={false} />

    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.maintenanceRemoves()}</HeadCol>
          <HeadCol>{$LL.maintenanceAge()}</HeadCol>
          <HeadCol>{$LL.maintenanceCount()}</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#if !loaded || rows.length === 0}
            <TableRow>
              <RowCol colspan={4} class="text-center">
                {loaded ? $LL.maintenancePreviewFailed() : $LL.maintenanceCounting()}
              </RowCol>
            </TableRow>
          {:else}
            {#each rows as row, i (row.kind)}
              <TableRow itemIndex={i}>
                <RowCol>
                  <span class="font-semibold">{row.name}</span>
                  {#if row.help}
                    <span class="block max-w-md whitespace-normal text-xs text-gray-500 dark:text-gray-400">
                      {row.help}
                    </span>
                  {/if}
                </RowCol>
                <RowCol>
                  {$LL.maintenanceNotActiveFor({ days: row.daysOld })}
                  <span class="block text-xs text-gray-500 dark:text-gray-400">
                    {$LL.maintenanceActiveBefore({ date: new Date(row.cutoff).toLocaleDateString() })}
                  </span>
                </RowCol>
                <RowCol>{row.count.toLocaleString()}</RowCol>
                <RowCol type="action">
                  <HollowButton
                    color="red"
                    disabled={row.count === 0 || deleting}
                    onClick={() => (confirming = row.kind)}
                    options={{ 'aria-label': row.label }}
                  >
                    {$LL.delete()}
                  </HollowButton>
                </RowCol>
              </TableRow>
            {/each}
          {/if}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if confirming}
    <DeleteConfirmation
      toggleDelete={() => (confirming = null)}
      handleDelete={clean}
      confirmText={cleanups[confirming].confirm(previews?.[confirming]?.count ?? 0)}
      confirmBtnText={$LL.delete()}
      ariaLabel={cleanups[confirming].label}
    />
  {/if}
</AdminPageLayout>
