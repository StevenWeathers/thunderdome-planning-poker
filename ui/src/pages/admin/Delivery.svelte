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
  import TableFooter from '../../components/table/TableFooter.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableRow from '../../components/table/TableRow.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { DeliveryItem, DeliveryOverview, DeliveryQueue } from '../../types/delivery';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const pageLimit = 25;

  let overview: DeliveryOverview | null = $state(null);
  let activeQueue: DeliveryQueue = $state('invite');
  let items: DeliveryItem[] = $state([]);
  let itemCount = $state(0);
  let itemsPage = $state(1);
  let loaded = $state(false);
  let discarding: DeliveryItem | null = $state(null);
  // only the answer to the last request is shown, as tabs can be changed while one is under way
  let listRequest = 0;

  const queueNames = $derived<Record<DeliveryQueue, string>>({
    invite: $LL.deliveryQueueInvite(),
    email: $LL.deliveryQueueEmail(),
    notification: $LL.deliveryQueueNotification(),
    feedback: $LL.deliveryQueueFeedback(),
  });

  function getOverview() {
    return xfetch('/api/admin/delivery')
      .then(res => res.json())
      .then(function (result) {
        overview = result.data;
      })
      .catch(function () {
        notifications.danger($LL.deliveryGetError());
      });
  }

  function getItems(): Promise<void> {
    const request = ++listRequest;
    const offset = (itemsPage - 1) * pageLimit;

    return xfetch(`/api/admin/delivery/${activeQueue}?limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        if (request !== listRequest) return;
        itemCount = result.meta.count || 0;
        // the last of a page was retried or discarded
        if (result.data.length === 0 && itemsPage > 1) {
          itemsPage -= 1;
          return getItems();
        }
        items = result.data;
        loaded = true;
      })
      .catch(function () {
        if (request !== listRequest) return;
        loaded = true;
        notifications.danger($LL.deliveryGetError());
      });
  }

  function chooseQueue(queue: DeliveryQueue) {
    activeQueue = queue;
    itemsPage = 1;
    itemCount = 0;
    items = [];
    loaded = false;
    getItems();
  }

  function change(path: string, method: string, success: string, failure: string) {
    const refresh = () => Promise.all([getOverview(), getItems()]);

    return xfetch(path, { method })
      .then(res => res.json())
      .then(function () {
        notifications.success(success);
        refresh();
      })
      .catch(function (error: [unknown, Response?]) {
        if (error?.[1]?.status === 404) {
          notifications.danger($LL.deliveryGone());
          refresh();
          return;
        }
        notifications.danger(failure);
      });
  }

  function retry(item: DeliveryItem) {
    change(
      `/api/admin/delivery/${activeQueue}/${item.id}/retry`,
      'POST',
      $LL.deliveryRetrySuccess(),
      $LL.deliveryRetryError(),
    );
  }

  function discard() {
    change(
      `/api/admin/delivery/${activeQueue}/${discarding?.id}`,
      'DELETE',
      $LL.deliveryDiscardSuccess(),
      $LL.deliveryDiscardError(),
    );
    discarding = null;
  }

  const changePage = (evt: CustomEvent) => {
    itemsPage = evt.detail;
    getItems();
  };

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    getOverview();
    getItems();
  });
</script>

<svelte:head>
  <title>{$LL.deliveryPageTitle()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="delivery">
  {#if overview && !overview.smtpEnabled}
    <p
      role="status"
      class="mb-4 rounded-lg border border-amber-300 bg-amber-50 p-4 text-amber-900 dark:border-amber-700 dark:bg-amber-900/30 dark:text-amber-200"
    >
      {$LL.deliverySmtpOff()}
    </p>
  {/if}

  <TableContainer>
    <TableNav title={$LL.deliveryPageTitle()} createBtnEnabled={false} />

    <div role="tablist" class="flex flex-wrap gap-2 px-4 border-b border-gray-200 dark:border-gray-700">
      {#each overview?.queues ?? [] as { queue, pending, failed } (queue)}
        <button
          type="button"
          role="tab"
          aria-selected={queue === activeQueue}
          class="px-4 py-2 -mb-px border-b-2 text-start {queue === activeQueue
            ? 'border-blue-600 text-blue-700 dark:border-sky-400 dark:text-sky-400'
            : 'border-transparent text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'}"
          onclick={() => chooseQueue(queue)}
        >
          <span class="block font-semibold">{queueNames[queue]}</span>
          <span class="block text-xs">
            {$LL.deliveryCounts({ failed, pending })}
          </span>
        </button>
      {/each}
    </div>

    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.deliveryRecipient()}</HeadCol>
          <HeadCol>{$LL.deliveryType()}</HeadCol>
          <HeadCol>{$LL.deliveryAttempts()}</HeadCol>
          <HeadCol>{$LL.deliveryLastAttempt()}</HeadCol>
          <HeadCol>{$LL.deliveryError()}</HeadCol>
          <HeadCol>{$LL.deliveryCreated()}</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#if !loaded}
            <TableRow>
              <RowCol colspan={7} class="text-center">{$LL.deliveryLoading()}</RowCol>
            </TableRow>
          {:else if items.length === 0}
            <TableRow>
              <RowCol colspan={7} class="text-center">{$LL.deliveryEmpty()}</RowCol>
            </TableRow>
          {:else}
            {#each items as item, i (item.id)}
              <TableRow itemIndex={i}>
                <RowCol>
                  {item.recipient}
                  <span
                    class="block text-xs {item.failed
                      ? 'text-red-600 dark:text-red-400'
                      : 'text-gray-500 dark:text-gray-400'}"
                  >
                    {item.failed ? $LL.deliveryStatusFailed() : $LL.deliveryStatusPending()}
                  </span>
                </RowCol>
                <RowCol><code class="text-xs">{item.type}</code></RowCol>
                <RowCol>{item.attempts}</RowCol>
                <RowCol>
                  {item.lastAttemptDate ? new Date(item.lastAttemptDate).toLocaleString() : ''}
                </RowCol>
                <RowCol>
                  <div class="min-w-[14rem] whitespace-normal break-words" dir="auto">{item.error}</div>
                </RowCol>
                <RowCol>{new Date(item.createdDate).toLocaleString()}</RowCol>
                <RowCol type="action">
                  <div class="flex justify-end gap-2">
                    <HollowButton
                      color="blue"
                      onClick={() => retry(item)}
                      options={{ 'aria-label': $LL.deliveryRetryFor({ recipient: item.recipient }) }}
                    >
                      {$LL.deliveryRetry()}
                    </HollowButton>
                    <HollowButton
                      color="red"
                      onClick={() => (discarding = item)}
                      options={{ 'aria-label': $LL.deliveryDiscardFor({ recipient: item.recipient }) }}
                    >
                      {$LL.deliveryDiscard()}
                    </HollowButton>
                  </div>
                </RowCol>
              </TableRow>
            {/each}
          {/if}
        </tbody>
      {/snippet}
    </Table>
    <!-- the footer keeps its old page buttons when the count drops to none, so it is left out then -->
    {#if itemCount > 0}
      <TableFooter bind:current={itemsPage} num_items={itemCount} per_page={pageLimit} on:navigate={changePage} />
    {/if}
  </TableContainer>

  {#if discarding}
    <DeleteConfirmation
      toggleDelete={() => (discarding = null)}
      handleDelete={discard}
      confirmText={$LL.deliveryDiscardConfirm({ recipient: discarding.recipient })}
      confirmBtnText={$LL.deliveryDiscard()}
      ariaLabel={$LL.deliveryDiscard()}
    />
  {/if}
</AdminPageLayout>
