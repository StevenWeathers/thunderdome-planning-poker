<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { ArrowDown, ArrowUp, ClipboardCopy, Crown } from '@lucide/svelte';

  import Sockette from '../../lib/sockette';
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import Modal from '../../components/global/Modal.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import JoinCodeForm from '../../components/global/JoinCodeForm.svelte';
  import FullpageLoader from '../../components/global/FullpageLoader.svelte';
  import BecomeFacilitator from '../../components/BecomeFacilitator.svelte';
  import UserAvatar from '../../components/user/UserAvatar.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import Feedback from '../../components/sprintreview/Feedback.svelte';
  import ItemTimer from '../../components/sprintreview/ItemTimer.svelte';
  import ItemSources from '../../components/sprintreview/ItemSources.svelte';
  import ActionItems from '../../components/sprintreview/ActionItems.svelte';
  import Publish from '../../components/sprintreview/Publish.svelte';
  import FollowUp from '../../components/sprintreview/FollowUp.svelte';
  import { provideIssueLinks } from '../../components/integration/issueLinks';
  import ImportModal from '../../components/poker/ImportModal.svelte';
  import { itemsToAdd, planToItem, type ImportedPlan } from '../../components/sprintreview/addItems';
  import type { ExternalIssue } from '../../types/integration';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import { getWebsocketAddress } from '../../websocketUtil';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    SprintReview,
    SprintReviewFeedback,
    SprintReviewItem,
    SprintReviewItemLink,
    SprintReviewItemStatus,
  } from '../../types/sprintreview';

  interface Props {
    reviewId: string;
    notifications: NotificationService;
    router: any;
    xfetch: ApiClient;
  }

  let { reviewId, notifications, router, xfetch }: Props = $props();

  const issueLinks = provideIssueLinks(
    () => `/api/sprint-reviews/${reviewId}`,
    untrack(() => xfetch),
    untrack(() => notifications),
  );

  const loginOrRegister = AppConfig.AllowGuests ? appRoutes.register : appRoutes.login;

  let review = $state<SprintReview | null>(null);
  let links = $state<SprintReviewItemLink[]>([]);
  let joinCodeRequired = $state(false);
  let reconnecting = $state(false);
  let socketError = $state(false);
  // the item being looked at, which follows the presented one until another is chosen
  let selectedId = $state('');
  let following = $state(true);
  let showDelete = $state(false);
  let showBecomeFacilitator = $state(false);
  let showAddItems = $state(false);
  let showEdit = $state(false);
  let showImport = $state(false);
  let typed = $state('');
  let workItemIds = $state<string[]>([]);
  let notes = $state('');
  let edited = $state({ name: '', joinCode: '', facilitatorCode: '' });
  let details = $state({ presenterId: '', presenterName: '', timeboxMinutes: 0 });

  const items = $derived(review?.items ?? []);
  const selected = $derived(items.find(item => item.id === selectedId) ?? items[0]);
  const completed = $derived(!!review?.completedAt);
  const facilitator = $derived(!!review?.facilitators.includes($user.id));
  const running = $derived(facilitator && !completed);
  const link = $derived(links.find(entry => entry.itemId === selected?.id));

  // the facilitator's fields start over when another item is chosen or what it has is changed
  const detailsKey = $derived(
    selected ? `${selected.id}|${selected.presenterId}|${selected.presenterName}|${selected.timeboxMinutes}` : '',
  );
  $effect(() => {
    void detailsKey;
    untrack(() => {
      details = {
        presenterId: selected?.presenterId ?? '',
        presenterName: selected?.presenterId ? '' : (selected?.presenterName ?? ''),
        timeboxMinutes: selected?.timeboxMinutes ?? 0,
      };
    });
  });

  // which work items the items are is only read when the items change
  const itemKey = $derived(items.map(item => item.id).join(','));
  $effect(() => {
    void itemKey;
    if (review) {
      untrack(getLinks);
    }
  });

  function getLinks() {
    Promise.resolve(xfetch(`/api/sprint-reviews/${reviewId}/item-links`))
      .then((res: Response) => res.json())
      .then(result => (links = result.data ?? []))
      .catch(() => {
        // the review reads the same without its links
      });
  }

  function select(item: SprintReviewItem) {
    selectedId = item.id;
    following = item.id === review?.currentItemId;
  }

  function followCurrent() {
    following = true;
    selectedId = review?.currentItemId ?? '';
  }

  function show(next: SprintReview) {
    // the facilitator code is only sent on joining, so what came then is kept
    next.facilitatorCode = next.facilitatorCode ?? review?.facilitatorCode;
    if (!review || review.notes !== next.notes) {
      notes = next.notes;
    }
    review = next;
    if (following && next.currentItemId) {
      selectedId = next.currentItemId;
    }
  }

  function onMessage(evt: MessageEvent) {
    const event = JSON.parse(evt.data);

    switch (event.type) {
      case 'init':
        joinCodeRequired = false;
        show(JSON.parse(event.value));
        // read once the person is in, as they are refused before
        issueLinks.load();
        issueLinks.loadWorkItems();
        break;
      case 'review_updated':
        show(JSON.parse(event.value));
        break;
      case 'issue_links_changed':
        issueLinks.refresh();
        break;
      case 'session_work_items_changed':
        issueLinks.refreshWorkItems();
        break;
      case 'user_joined':
      case 'user_left':
        if (review) {
          review.users = JSON.parse(event.value) ?? [];
        }
        break;
      case 'facilitators_updated':
        if (review) {
          review.facilitators = JSON.parse(event.value) ?? [];
        }
        break;
      case 'join_code_required':
        joinCodeRequired = true;
        break;
      case 'join_code_incorrect':
        notifications.danger($LL.incorrectPassCode());
        break;
      case 'event_error': {
        const { code } = JSON.parse(event.value);
        notifications.danger(
          code === 'ONLY_FACILITATOR' ? $LL.removeOnlyFacilitatorError() : $LL.sprintReviewEventError(),
        );
        break;
      }
      case 'conceded':
        notifications.warning($LL.sprintReviewDeleted());
        router.route(appRoutes.sprintReviews);
        break;
    }
  }

  let ws: Sockette;

  function send(type: string, value: object | string = ''): boolean {
    try {
      ws.send(JSON.stringify({ type, value: typeof value === 'string' ? value : JSON.stringify(value) }));
    } catch {
      notifications.danger($LL.sprintReviewNotConnected());
      return false;
    }

    return true;
  }

  onMount(() => {
    if (!$user.id) {
      router.route(`${loginOrRegister}/sprint-review/${reviewId}`);
      return;
    }
    ws = new Sockette(`${getWebsocketAddress()}/api/sprint-review/${reviewId}`, {
      timeout: 2e3,
      maxAttempts: 15,
      onmessage: onMessage,
      onerror: () => (socketError = true),
      onclose: (e: CloseEvent) => {
        if (e.code === 4001) {
          user.delete();
          router.route(`${loginOrRegister}/sprint-review/${reviewId}`);
        } else if (e.code === 4003) {
          notifications.danger($LL.sprintReviewDuplicateSession());
          router.route(appRoutes.sprintReviews);
        } else if (e.code === 4004 || e.code === 4002) {
          router.route(appRoutes.sprintReviews);
        } else {
          reconnecting = true;
        }
      },
      onopen: () => {
        socketError = false;
        reconnecting = false;
      },
      onmaximum: () => {
        reconnecting = false;
        socketError = true;
      },
    });
  });

  onDestroy(() => ws?.close());

  function move(index: number, by: number) {
    const ids = items.map(item => item.id);
    [ids[index], ids[index + by]] = [ids[index + by], ids[index]];
    send('item_order', { itemIds: ids });
  }

  function saveDetails(event: Event) {
    event.preventDefault();
    send('item_details', {
      itemId: selected.id,
      presenterId: details.presenterId,
      presenterName: details.presenterId ? '' : details.presenterName,
      timeboxMinutes: Number(details.timeboxMinutes) || 0,
    });
  }

  function addItems(event: Event) {
    event.preventDefault();
    if (send('item_add', itemsToAdd(typed, workItemIds))) {
      showAddItems = false;
      typed = '';
      workItemIds = [];
    }
  }

  // a file gives its rows one by one, which are added together once all are read
  let rows: ReturnType<typeof planToItem>[] = [];
  function importRow(plan: ImportedPlan) {
    rows.push(planToItem(plan));
    if (rows.length === 1) {
      queueMicrotask(() => {
        const items = rows;
        rows = [];
        xfetch(`/api/sprint-reviews/${reviewId}/items`, { body: { items } }).catch(() =>
          notifications.danger($LL.sprintReviewImportError()),
        );
      });
    }
  }

  // the server takes this many issues at a time
  const importBatch = 100;
  async function importIssues(connectionId: string, issues: ExternalIssue[]) {
    for (let i = 0; i < issues.length; i += importBatch) {
      const issueKeys = issues.slice(i, i + importBatch).map(issue => issue.key);
      await xfetch(`/api/sprint-reviews/${reviewId}/imports`, { body: { connectionId, issueKeys } });
    }
  }

  function openEdit() {
    edited = {
      name: review?.name ?? '',
      joinCode: review?.joinCode ?? '',
      facilitatorCode: review?.facilitatorCode ?? '',
    };
    showEdit = true;
  }

  function saveEdit(event: Event) {
    event.preventDefault();
    if (send('edit_review', edited)) {
      if (review) {
        review.facilitatorCode = edited.facilitatorCode;
      }
      showEdit = false;
    }
  }

  function copyLink() {
    navigator.clipboard.writeText(window.location.href);
  }

  const statusLabel = (status: SprintReviewItemStatus) =>
    status === 'shown'
      ? $LL.sprintReviewShown()
      : status === 'skipped'
        ? $LL.sprintReviewSkipped()
        : $LL.sprintReviewPending();

  const panelClass = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const textareaClass =
    'w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-200';
</script>

<svelte:head>
  <title>{$LL.sprintReview()} {review?.name ?? ''} | {$LL.appName()}</title>
</svelte:head>

{#if review && !joinCodeRequired && !socketError}
  <PageLayout>
    <header class="mb-4 flex flex-wrap items-center gap-3">
      <div class="min-w-0 flex-1">
        <h1 class="break-words font-rajdhani text-3xl font-semibold uppercase dark:text-white">{review.name}</h1>
        <p class={muted}>{[review.teamName, review.sprintName].filter(Boolean).join(' · ')}</p>
      </div>
      <HollowButton onClick={copyLink} color="blue">
        <ClipboardCopy class="me-1 inline h-4 w-4" />{$LL.sprintReviewCopyLink()}
      </HollowButton>
      {#if running}
        <HollowButton onClick={openEdit} color="blue">{$LL.sprintReviewEdit()}</HollowButton>
        <SolidButton onClick={() => send('complete_review')}>{$LL.sprintReviewComplete()}</SolidButton>
      {/if}
      {#if facilitator && completed}
        <SolidButton onClick={() => send('reopen_review')}>{$LL.sprintReviewReopen()}</SolidButton>
      {/if}
      {#if facilitator}
        <HollowButton color="red" onClick={() => (showDelete = true)}>{$LL.sprintReviewDelete()}</HollowButton>
      {:else}
        {#if !completed}
          <HollowButton color="blue" onClick={() => (showBecomeFacilitator = true)}>
            {$LL.becomeFacilitator()}
          </HollowButton>
        {/if}
        <HollowButton color="red" onClick={() => send('abandon_review')}>{$LL.sprintReviewLeave()}</HollowButton>
      {/if}
    </header>

    {#if completed}
      <p class="mb-4 {muted}" role="status">{$LL.sprintReviewCompleted()}</p>
      {#if facilitator}
        <Publish {review} {xfetch} {notifications} />
      {/if}
    {/if}

    <div class="grid gap-4 lg:grid-cols-4">
      <nav class="{panelClass} lg:col-span-1" aria-label={$LL.sprintReviewItems()}>
        <h2 class="mb-2 text-xl font-bold dark:text-white">{$LL.sprintReviewItems()}</h2>
        <ol class="space-y-1">
          {#each items as item, index (item.id)}
            <li class="flex items-start gap-1">
              <button
                type="button"
                class="min-w-0 flex-1 rounded p-2 text-start text-gray-800 dark:text-gray-200 {item.id === selected?.id
                  ? 'bg-blue-100 dark:bg-gray-700'
                  : ''}"
                aria-current={item.id === selected?.id}
                onclick={() => select(item)}
              >
                <span class="block break-words">
                  {#if item.itemKey}<span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>{/if}
                  {item.title}
                </span>
                <span class="block {muted}">
                  {item.id === review.currentItemId ? $LL.sprintReviewPresenting() : statusLabel(item.status)}
                </span>
              </button>
              {#if running}
                <span class="flex flex-col text-gray-600 dark:text-gray-400">
                  <button
                    type="button"
                    disabled={index === 0}
                    class="disabled:opacity-30"
                    aria-label="{$LL.sprintReviewMoveUp()} {item.title}"
                    onclick={() => move(index, -1)}><ArrowUp class="h-4 w-4" /></button
                  >
                  <button
                    type="button"
                    disabled={index === items.length - 1}
                    class="disabled:opacity-30"
                    aria-label="{$LL.sprintReviewMoveDown()} {item.title}"
                    onclick={() => move(index, 1)}><ArrowDown class="h-4 w-4" /></button
                  >
                </span>
              {/if}
            </li>
          {:else}
            <li class={muted}>{$LL.sprintReviewNoItems()}</li>
          {/each}
        </ol>
        {#if running}
          <div class="mt-3 flex flex-wrap gap-2">
            <HollowButton color="blue" onClick={() => (showAddItems = true)}>{$LL.sprintReviewAddItems()}</HollowButton>
            {#if $user.rank !== 'GUEST'}
              <HollowButton color="blue" onClick={() => (showImport = true)}>{$LL.sprintReviewImport()}</HollowButton>
            {/if}
            {#if review.sprintId}
              <HollowButton color="blue" onClick={() => send('item_add', { sprint: true })}>
                {$LL.sprintReviewAddSprintItems()}
              </HollowButton>
            {/if}
          </div>
        {/if}
      </nav>

      <div class="space-y-4 lg:col-span-2">
        {#if selected}
          <div class="{panelClass} space-y-3">
            <div class="flex flex-wrap items-start gap-3">
              <h2 class="min-w-0 flex-1 break-words text-2xl font-bold dark:text-white">
                {#if selected.itemKey}<span class="me-2 font-mono text-lg" dir="ltr">{selected.itemKey}</span>{/if}
                {selected.title}
              </h2>
              {#if selected.id === review.currentItemId && selected.timeboxMinutes && review.currentItemStartedAt}
                <ItemTimer startedAt={review.currentItemStartedAt} minutes={selected.timeboxMinutes} />
              {/if}
            </div>
            <p class={muted}>
              {[selected.type, statusLabel(selected.status)].filter(Boolean).join(' · ')}
              {#if selected.presenterName}
                · {$LL.sprintReviewPresenter()}: {selected.presenterName}
              {/if}
            </p>
            {#if link}
              <a
                class="text-blue-600 hover:underline dark:text-sky-400"
                href="{appRoutes.projects}/{link.projectId}/items/{link.projectItemId}"
              >
                {$LL.sprintReviewOpenWorkItem()}
              </a>
            {/if}
            {#if selected.link}
              <a
                class="block text-blue-600 hover:underline dark:text-sky-400"
                href={selected.link}
                target="_blank"
                rel="noopener noreferrer"
              >
                {$LL.sprintReviewOpenSource()}
              </a>
            {/if}
            {#if selected.description}
              <RichText html={selected.description} class="text-gray-800 dark:text-gray-200" />
            {/if}

            {#if review.currentItemId && selected.id !== review.currentItemId}
              <HollowButton color="blue" onClick={followCurrent}>{$LL.sprintReviewBackToCurrent()}</HollowButton>
            {/if}

            {#if running}
              <div class="flex flex-wrap gap-2 border-t border-gray-200 pt-3 dark:border-gray-700">
                {#if selected.id !== review.currentItemId}
                  <SolidButton
                    onClick={() => {
                      following = true;
                      send('current_item', { itemId: selected.id });
                    }}>{$LL.sprintReviewPresent()}</SolidButton
                  >
                {/if}
                {#each ['shown', 'skipped', 'pending'] as const as status (status)}
                  {#if selected.status !== status}
                    <HollowButton color="blue" onClick={() => send('item_status', { itemId: selected.id, status })}>
                      {statusLabel(status)}
                    </HollowButton>
                  {/if}
                {/each}
                <HollowButton color="red" onClick={() => send('item_remove', { itemId: selected.id })}>
                  {$LL.sprintReviewRemoveItem()}
                </HollowButton>
              </div>
              <form onsubmit={saveDetails} class="grid gap-2 sm:grid-cols-2">
                <div>
                  <label class={labelClass} for="presenter">{$LL.sprintReviewPresenter()}</label>
                  <SelectInput bind:value={details.presenterId} id="presenter" name="presenter">
                    <option value="">{$LL.sprintReviewPresenterTyped()}</option>
                    {#each review.users as person (person.id)}
                      <option value={person.id}>{person.name}</option>
                    {/each}
                  </SelectInput>
                </div>
                <div>
                  <label class={labelClass} for="presenterName">{$LL.sprintReviewPresenterName()}</label>
                  <TextInput
                    id="presenterName"
                    bind:value={details.presenterName}
                    maxlength="100"
                    disabled={details.presenterId !== ''}
                  />
                </div>
                <div>
                  <label class={labelClass} for="timebox">{$LL.sprintReviewTimebox()}</label>
                  <TextInput id="timebox" type="number" min="0" max="120" bind:value={details.timeboxMinutes} />
                </div>
                <div class="text-right sm:col-span-2">
                  <SolidButton type="submit">{$LL.save()}</SolidButton>
                </div>
              </form>
            {/if}
          </div>

          <div class={panelClass}>
            {#key selected.id}
              <Feedback
                title={$LL.sprintReviewFeedback()}
                itemId={selected.id}
                feedback={review.feedback}
                userId={$user.id}
                {facilitator}
                readOnly={completed}
                {send}
                {followUp}
              />
            {/key}
          </div>
        {/if}
      </div>

      <div class="space-y-4 lg:col-span-1">
        <div class={panelClass}>
          <Feedback
            title={$LL.sprintReviewGeneralFeedback()}
            itemId=""
            feedback={review.feedback}
            userId={$user.id}
            {facilitator}
            readOnly={completed}
            {send}
            {followUp}
          />
        </div>

        {#if review.actions.length > 0}
          <div class={panelClass}>
            <ActionItems {review} {facilitator} {xfetch} {notifications} />
          </div>
        {/if}

        <div class={panelClass}>
          <h2 class="mb-2 text-lg font-bold dark:text-white">{$LL.sprintReviewNotes()}</h2>
          {#if running}
            <textarea class={textareaClass} rows="4" bind:value={notes} aria-label={$LL.sprintReviewNotes()}></textarea>
            <div class="mt-2 flex justify-end">
              <SolidButton onClick={() => send('notes_update', { notes })}>{$LL.save()}</SolidButton>
            </div>
          {:else}
            <p class="whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{review.notes}</p>
          {/if}
        </div>

        <div class={panelClass}>
          <h2 class="mb-2 text-lg font-bold dark:text-white">{$LL.sprintReviewAttendees()}</h2>
          <ul class="space-y-2">
            {#each review.users as person (person.id)}
              {@const leads = review.facilitators.includes(person.id)}
              <li class="flex items-center gap-2 text-gray-800 dark:text-gray-200 {person.active ? '' : 'opacity-60'}">
                <UserAvatar
                  warriorId={person.id}
                  avatar={person.avatar}
                  gravatarHash={person.gravatarHash}
                  pictureUrl={person.pictureUrl}
                  userName={person.name}
                  width={24}
                />
                <span class="min-w-0 flex-1 break-words">{person.name}</span>
                {#if facilitator}
                  <button
                    type="button"
                    class={leads ? 'text-yellow-500' : 'text-gray-400'}
                    aria-pressed={leads}
                    aria-label="{$LL.sprintReviewFacilitator()} {person.name}"
                    onclick={() => send(leads ? 'remove_facilitator' : 'add_facilitator', { userId: person.id })}
                  >
                    <Crown class="h-4 w-4" />
                  </button>
                {:else if leads}
                  <span title={$LL.sprintReviewFacilitator()} class="text-yellow-500"><Crown class="h-4 w-4" /></span>
                {/if}
              </li>
            {/each}
          </ul>
        </div>
      </div>
    </div>
  </PageLayout>
{/if}

{#snippet followUp(entry: SprintReviewFeedback)}
  {#if review}
    <FollowUp {review} {entry} {facilitator} {xfetch} {notifications} />
  {/if}
{/snippet}

{#if showAddItems}
  <Modal closeModal={() => (showAddItems = false)} ariaLabel={$LL.sprintReviewAddItems()}>
    <form onsubmit={addItems} class="space-y-3 pt-8">
      <ItemSources
        {xfetch}
        {notifications}
        bind:typed
        bind:selected={workItemIds}
        workItems={AppConfig.FeatureProject && $user.rank !== 'GUEST'}
      />
      <div class="text-right">
        <SolidButton type="submit">{$LL.sprintReviewAddItems()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if showImport}
  <ImportModal
    {notifications}
    {xfetch}
    toggleImport={() => (showImport = false)}
    handlePlanAdd={importRow}
    handleIssues={importIssues}
    externalOnly
    heading={$LL.sprintReviewImport()}
    intro={$LL.sprintReviewImportIntro()}
  />
{/if}

{#if showEdit}
  <Modal closeModal={() => (showEdit = false)} ariaLabel={$LL.sprintReviewEdit()}>
    <form onsubmit={saveEdit} class="space-y-3 pt-8">
      <div>
        <label class={labelClass} for="editName">{$LL.sprintReviewName()}</label>
        <TextInput id="editName" bind:value={edited.name} maxlength="256" required />
      </div>
      <div>
        <label class={labelClass} for="editJoinCode">{$LL.joinCodeLabelOptional()}</label>
        <TextInput id="editJoinCode" bind:value={edited.joinCode} />
      </div>
      <div>
        <label class={labelClass} for="editFacilitatorCode">{$LL.facilitatorCodeOptional()}</label>
        <TextInput id="editFacilitatorCode" bind:value={edited.facilitatorCode} />
      </div>
      <div class="text-right">
        <SolidButton type="submit">{$LL.save()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if showDelete}
  <DeleteConfirmation
    toggleDelete={() => (showDelete = false)}
    handleDelete={() => send('delete_review')}
    confirmText={$LL.sprintReviewDeleteConfirm()}
    confirmBtnText={$LL.sprintReviewDelete()}
  />
{/if}

{#if showBecomeFacilitator}
  <BecomeFacilitator
    handleBecomeFacilitator={(code: string) => {
      send('self_facilitator', code);
      showBecomeFacilitator = false;
    }}
    toggleBecomeFacilitator={() => (showBecomeFacilitator = false)}
  />
{/if}

{#if reconnecting}
  <FullpageLoader>{$LL.sprintReviewReconnecting()}</FullpageLoader>
{:else if socketError}
  <FullpageLoader>{$LL.sprintReviewJoinError()}</FullpageLoader>
{:else if joinCodeRequired}
  <JoinCodeForm handleSubmit={(code: string) => send('auth_sprint_review', code)} submitText={$LL.sprintReviewJoin()} />
{:else if !review}
  <FullpageLoader>{$LL.sprintReviewLoading()}</FullpageLoader>
{/if}
