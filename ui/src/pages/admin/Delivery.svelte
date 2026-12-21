<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import { deliveryQueueNames } from '../../components/admin/names';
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

  const queueNames = $derived(deliveryQueueNames($LL));

  // webhook deliveries and integration jobs are sent to a host, the other queues are of email
  const isEmail = $derived(activeQueue !== 'webhook' && activeQueue !== 'integration');

  const ownerTypeNames = $derived<Record<NonNullable<DeliveryItem['ownerType']>, string>>({
    project: $LL.project(),
    organization: $LL.organization(),
    department: $LL.department(),
    team: $LL.team(),
    game: $LL.battle(),
  });

  function statusName(item: DeliveryItem) {
    if (item.failed) return $LL.deliveryStatusFailed();
    if (item.state === 'running') return $LL.deliveryStatusRunning();
    if (item.state === 'held') return $LL.deliveryStatusHeld();
    return $LL.deliveryStatusPending();
  }

  const formatDate = (date: string) => new Date(date).toLocaleString();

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
        const status = error?.[1]?.status;
        if (status === 404 || status === 409) {
          notifications.danger(status === 404 ? $LL.deliveryGone() : $LL.deliveryRunning());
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
      isEmail ? $LL.deliveryRetrySuccess() : $LL.deliveryRetryQueuedSuccess(),
      isEmail ? $LL.deliveryRetryError() : $LL.deliveryRetryQueuedError(),
    );
  }

  function discard() {
    change(
      `/api/admin/delivery/${activeQueue}/${discarding?.id}`,
      'DELETE',
      isEmail ? $LL.deliveryDiscardSuccess() : $LL.deliveryDiscardQueuedSuccess(),
      isEmail ? $LL.deliveryDiscardError() : $LL.deliveryDiscardQueuedError(),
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

    // the dashboard links to the queue that needs attention
    const queue = new URLSearchParams(window.location.search).get('queue');
    if (queue && Object.hasOwn(queueNames, queue)) activeQueue = queue as DeliveryQueue;

    getOverview();
    getItems();
  });
</script>

<svelte:head>
  <title>{$LL.deliveryPageTitle()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="delivery">
  {#if overview && !overview.smtpEnabled && isEmail}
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
          <HeadCol>{isEmail ? $LL.deliveryRecipient() : $LL.deliveryDestination()}</HeadCol>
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
                  <span dir="auto">{item.recipient}</span>
                  {#if item.provider}
                    <span class="block text-xs text-gray-500 dark:text-gray-400">{item.provider}</span>
                  {/if}
                  {#if item.owner && item.ownerType}
                    <span class="block text-xs text-gray-500 dark:text-gray-400" dir="auto">
                      {ownerTypeNames[item.ownerType]}: {item.owner}
                    </span>
                  {/if}
                  <span
                    class="block text-xs {item.failed
                      ? 'text-red-600 dark:text-red-400'
                      : 'text-gray-500 dark:text-gray-400'}"
                  >
                    {statusName(item)}
                  </span>
                </RowCol>
                <RowCol><code class="text-xs">{item.type}</code></RowCol>
                <RowCol>{item.attempts}</RowCol>
                <RowCol>
                  {item.lastAttemptDate ? formatDate(item.lastAttemptDate) : ''}
                  {#if item.nextAttemptDate}
                    <span class="block text-xs text-gray-500 dark:text-gray-400">
                      {$LL.deliveryNextAttempt({ date: formatDate(item.nextAttemptDate) })}
                    </span>
                  {/if}
                </RowCol>
                <RowCol>
                  <div class="min-w-[14rem] whitespace-normal break-words" dir="auto">
                    <!-- the error of an endpoint that answered is only its status -->
                    {#if item.status && item.error !== `HTTP ${item.status}`}<span class="block text-xs">HTTP {item.status}</span>{/if}
                    {#if item.reason}<code class="block text-xs">{item.reason}</code>{/if}
                    {item.error}
                  </div>
                </RowCol>
                <RowCol>{formatDate(item.createdDate)}</RowCol>
                <RowCol type="action">
                  <!-- a job being run can't be changed until it ends -->
                  {#if item.state !== 'running'}
                    <div class="flex justify-end gap-2">
                      <HollowButton
                        color="blue"
                        onClick={() => retry(item)}
                        options={{
                          'aria-label': isEmail
                            ? $LL.deliveryRetryFor({ recipient: item.recipient })
                            : $LL.deliveryRetryQueuedFor({ type: item.type, destination: item.recipient }),
                        }}
                      >
                        {$LL.deliveryRetry()}
                      </HollowButton>
                      <HollowButton
                        color="red"
                        onClick={() => (discarding = item)}
                        options={{
                          'aria-label': isEmail
                            ? $LL.deliveryDiscardFor({ recipient: item.recipient })
                            : $LL.deliveryDiscardQueuedFor({ type: item.type, destination: item.recipient }),
                        }}
                      >
                        {$LL.deliveryDiscard()}
                      </HollowButton>
                    </div>
                  {/if}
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
      confirmText={isEmail
        ? $LL.deliveryDiscardConfirm({ recipient: discarding.recipient })
        : $LL.deliveryDiscardQueuedConfirm({ type: discarding.type, destination: discarding.recipient })}
      confirmBtnText={$LL.deliveryDiscard()}
      ariaLabel={$LL.deliveryDiscard()}
    />
  {/if}
</AdminPageLayout>
