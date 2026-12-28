<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { ArrowDown, ArrowUp, ClipboardCopy, Crown, LogOut, NotebookPen, Pencil, Trash } from '@lucide/svelte';

  import Sockette from '../../lib/sockette';
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import Modal from '../../components/global/Modal.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import JoinCodeForm from '../../components/global/JoinCodeForm.svelte';
  import FullpageLoader from '../../components/global/FullpageLoader.svelte';
  import BecomeFacilitator from '../../components/BecomeFacilitator.svelte';
  import ActionsMenu from '../../components/global/ActionsMenu.svelte';
  import ParticipantsMenu from '../../components/global/ParticipantsMenu.svelte';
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
  import Notes from '../../components/sprintreview/Notes.svelte';
  import { linkFinder } from '../../components/forms/linkTargets';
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

  // what stands for the feedback on the whole review, which comes after the items
  const OVERALL = 'overall';

  const loginOrRegister = AppConfig.AllowGuests ? appRoutes.register : appRoutes.login;

  let review = $state<SprintReview | null>(null);
  let links = $state<SprintReviewItemLink[]>([]);
  let joinCodeRequired = $state(false);
  let reconnecting = $state(false);
  let socketError = $state(false);
  // the item being looked at, which follows the presented one until another is chosen
  let selectedId = $state('');
  let following = $state(true);
  // whether everyone was brought to the feedback on the whole review
  let overallPresented = $state(false);
  // what this person last chose to present, which moves them even while they are writing
  let asked: string | undefined;
  let feedbackColumn = $state<HTMLElement>();
  let showDelete = $state(false);
  let showBecomeFacilitator = $state(false);
  let showAddItems = $state(false);
  let showEdit = $state(false);
  let showImport = $state(false);
  let typed = $state('');
  let workItemIds = $state<string[]>([]);
  let showNotes = $state(false);
  let people = $state<{ id: string; name: string }[]>([]);
  let edited = $state({ name: '', joinCode: '', facilitatorCode: '' });
  let details = $state({ presenterId: '', presenterName: '', timeboxMinutes: 0 });

  const items = $derived(review?.items ?? []);
  const overall = $derived(selectedId === OVERALL || items.length === 0);
  const selected = $derived(overall ? undefined : (items.find(item => item.id === selectedId) ?? items[0]));
  // feedback that has been looked at stays in the page, hidden, so that what is being typed is still there on return,
  // as when the facilitator moves everyone on
  const shownFeedback = $derived(selected?.id ?? OVERALL);
  const visited = new SvelteSet<string>();
  $effect(() => {
    if (review) {
      visited.add(shownFeedback);
    }
  });
  const feedbackPanels = $derived(
    [...items.map(item => item.id), OVERALL].filter(id => id === shownFeedback || visited.has(id)),
  );
  // guests can't look for anything to link to
  const findLinks = $derived($user.rank === 'GUEST' ? undefined : linkFinder(xfetch));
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

  // who can be mentioned changes as people join
  const joined = $derived(review && !joinCodeRequired ? review.users.map(person => person.id).join(',') : '');
  $effect(() => {
    if (joined) {
      untrack(getMentionable);
    }
  });

  function getMentionable() {
    Promise.resolve(xfetch(`/api/sprint-reviews/${reviewId}/mentionable`))
      .then((res: Response) => res.json())
      .then(result => (people = result.data ?? []))
      .catch(() => {
        // feedback can be written without mentioning anyone
      });
  }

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

  function selectOverall() {
    selectedId = OVERALL;
    following = !review?.currentItemId;
  }

  function present(itemId: string) {
    following = true;
    asked = itemId;
    send('current_item', { itemId });
  }

  // done with the presented item: moves on to the next still to be shown, going back to any passed over, then to the
  // whole review's feedback, which also ends its time box
  function finish(item: SprintReviewItem, status: 'shown' | 'skipped') {
    const at = items.indexOf(item);
    const next = [...items.slice(at + 1), ...items.slice(0, at)].find(other => other.status === 'pending');
    if (send('item_status', { itemId: item.id, status })) {
      present(next?.id ?? '');
    }
  }

  function followCurrent() {
    following = true;
    selectedId = review?.currentItemId ?? '';
  }

  // whether a comment is being written in the feedback on screen: a box with the cursor in it, or with something in it
  function writing(): boolean {
    const editors = feedbackColumn?.querySelectorAll('[data-feedback]:not([hidden]) [data-testid="comment-editor"]');

    return [...(editors ?? [])].some(editor => {
      const box = editor.querySelector('[contenteditable]');
      return editor.contains(document.activeElement) || !!box?.textContent?.trim() || !!box?.querySelector('img');
    });
  }

  function show(next: SprintReview) {
    // the facilitator code is only sent on joining, so what came then is kept
    next.facilitatorCode = next.facilitatorCode ?? review?.facilitatorCode;
    const presented = review?.currentItemId;
    // no longer presenting, rather than the presented item having been removed
    const toOverall =
      !next.currentItemId &&
      (next.items.some(item => item.id === presented) ||
        (next.items.length > 0 && next.items.every(item => item.status !== 'pending')));
    if (next.currentItemId) {
      overallPresented = false;
    } else if (toOverall) {
      overallPresented = true;
    }
    const target = next.currentItemId || (toOverall ? OVERALL : '');
    const onScreen = shownFeedback;
    const moved = !!review && (next.currentItemId !== presented || target === OVERALL) && target !== onScreen;
    const chosen = asked === next.currentItemId;
    if (next.currentItemId !== presented) {
      asked = undefined;
    }
    review = next;
    if (!following || !target) {
      return;
    }
    // someone writing stays where they are, and goes to what is presented when they are ready
    const stillThere = onScreen === OVERALL || next.items.some(item => item.id === onScreen);
    if (moved && !chosen && !next.completedAt && stillThere && writing()) {
      following = false;
      selectedId = onScreen;
      return;
    }
    selectedId = target;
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
    // a notification's link says what it is about
    const opens = new URLSearchParams(window.location.search).get('item');
    if (opens === 'notes') {
      showNotes = true;
    } else if (opens) {
      selectedId = opens;
      following = false;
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

  // what isn't needed all the time, behind the header's menu
  const menuActions = $derived.by(() => {
    const danger = 'text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-gray-700';
    const actions = [];
    if (running) {
      actions.push({ label: $LL.sprintReviewEdit(), icon: Pencil, onclick: openEdit, testId: 'sprint-review-edit' });
    }
    if (facilitator) {
      actions.push({
        label: $LL.sprintReviewDelete(),
        icon: Trash,
        onclick: () => (showDelete = true),
        className: danger,
        testId: 'sprint-review-delete',
      });
      return actions;
    }
    if (!completed) {
      actions.push({
        label: $LL.becomeFacilitator(),
        icon: Crown,
        onclick: () => (showBecomeFacilitator = true),
        testId: 'sprint-review-become-facilitator',
      });
    }
    actions.push({
      label: $LL.sprintReviewLeave(),
      icon: LogOut,
      onclick: () => send('abandon_review'),
      className: danger,
      testId: 'sprint-review-leave',
    });
    return actions;
  });

  const presentingOverall = $derived(overallPresented && !completed && !review?.currentItemId);

  const presentingClass = 'ring-2 ring-inset ring-green-600 dark:ring-green-500';
  const panelClass = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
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
      <HollowButton onClick={() => (showNotes = true)} color="blue" testid="sprint-review-notes-open">
        <NotebookPen class="me-1 inline h-4 w-4" />{$LL.sprintReviewNotes()}
      </HollowButton>
      {#if running}
        <SolidButton onClick={() => send('complete_review')}>{$LL.sprintReviewComplete()}</SolidButton>
      {/if}
      {#if facilitator && completed}
        <SolidButton onClick={() => send('reopen_review')}>{$LL.sprintReviewReopen()}</SolidButton>
      {/if}
      <ActionsMenu
        actions={menuActions}
        ariaLabel={$LL.wikiMore()}
        testId="sprint-review-more"
        iconSize="medium"
        minWidthClass="min-w-48"
      />
      <ParticipantsMenu
        users={review.users}
        facilitators={review.facilitators}
        canManage={facilitator}
        onAddFacilitator={userId => send('add_facilitator', { userId })}
        onRemoveFacilitator={userId => send('remove_facilitator', { userId })}
      />
    </header>

    {#if completed}
      <p class="mb-1 {muted}" role="status">{$LL.sprintReviewCompleted()}</p>
      <!-- the menu only has who is here now, the summary keeps everyone who came -->
      <p class="mb-4 {muted}" data-testid="sprint-review-attendees">
        <span class="font-bold">{$LL.sprintReviewAttendees()}:</span>
        {review.users.map(person => person.name).join(', ')}
      </p>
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
                  : ''} {item.id === review.currentItemId ? presentingClass : ''}"
                aria-current={item.id === selected?.id}
                onclick={() => select(item)}
              >
                <span class="block break-words">
                  {#if item.itemKey}<span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>{/if}
                  {item.title}
                </span>
                {#if item.id === review.currentItemId}
                  {@render presentingBadge()}
                {:else}
                  <span class="block {muted}">{statusLabel(item.status)}</span>
                {/if}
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
          <li class="border-t border-gray-200 pt-1 dark:border-gray-700">
            <button
              type="button"
              class="w-full rounded p-2 text-start text-gray-800 dark:text-gray-200 {overall
                ? 'bg-blue-100 dark:bg-gray-700'
                : ''} {presentingOverall ? presentingClass : ''}"
              aria-current={overall}
              onclick={selectOverall}
            >
              <span class="block">{$LL.sprintReviewGeneralFeedback()}</span>
              {#if presentingOverall}
                {@render presentingBadge()}
              {/if}
            </button>
          </li>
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

      <div bind:this={feedbackColumn} class="space-y-4 {review.actions.length > 0 ? 'lg:col-span-2' : 'lg:col-span-3'}">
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
                  <SolidButton onClick={() => present(selected.id)}>{$LL.sprintReviewPresent()}</SolidButton>
                {:else}
                  <SolidButton onClick={() => finish(selected, 'shown')}>{$LL.sprintReviewMarkPresented()}</SolidButton>
                {/if}
                {#each ['shown', 'skipped', 'pending'] as const as status (status)}
                  {@const presented = selected.id === review.currentItemId}
                  <!-- the presented item is marked shown with the button above, and can be skipped even if it was before -->
                  {#if presented && status === 'skipped'}
                    <HollowButton color="blue" onClick={() => finish(selected, 'skipped')}>
                      {statusLabel(status)}
                    </HollowButton>
                  {:else if selected.status !== status && !(presented && status === 'shown')}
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

        {/if}

        {#each feedbackPanels as id (id)}
          <div class="{panelClass} space-y-3" hidden={id !== shownFeedback} data-feedback>
            {#if id === OVERALL && review.currentItemId}
              <div class="flex flex-wrap gap-2">
                <HollowButton color="blue" onClick={followCurrent}>{$LL.sprintReviewBackToCurrent()}</HollowButton>
                {#if running}
                  <SolidButton onClick={() => present('')}>{$LL.sprintReviewPresentOverall()}</SolidButton>
                {/if}
              </div>
            {/if}
            <Feedback
              title={id === OVERALL ? $LL.sprintReviewGeneralFeedback() : $LL.sprintReviewFeedback()}
              itemId={id === OVERALL ? '' : id}
              feedback={review.feedback}
              users={review.users}
              {people}
              {findLinks}
              {facilitator}
              readOnly={completed}
              {send}
              {followUp}
            />
          </div>
        {/each}
      </div>

      {#if review.actions.length > 0}
        <div class="lg:col-span-1">
          <div class={panelClass}>
            <ActionItems {review} {facilitator} {xfetch} {notifications} />
          </div>
        </div>
      {/if}
    </div>
  </PageLayout>
{/if}

{#snippet presentingBadge()}
  <span
    class="mt-1 inline-flex items-center gap-1.5 rounded-full bg-green-700 px-2 py-0.5 text-xs font-bold text-white"
  >
    <span class="h-2 w-2 rounded-full bg-white motion-safe:animate-pulse" aria-hidden="true"></span>
    {$LL.sprintReviewPresenting()}
  </span>
{/snippet}

{#snippet followUp(entry: SprintReviewFeedback)}
  {#if review}
    <FollowUp {review} {entry} {facilitator} {xfetch} {notifications} />
  {/if}
{/snippet}

{#if showNotes && review && !joinCodeRequired}
  <Notes
    notes={review.notes}
    editable={running}
    {people}
    {findLinks}
    onSave={html => send('notes_update', { notes: html })}
    onClose={() => (showNotes = false)}
  />
{/if}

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
