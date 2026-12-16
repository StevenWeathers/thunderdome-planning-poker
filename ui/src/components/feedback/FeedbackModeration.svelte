<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Check, Link2, Lock, LockOpen, Merge, Plus, Trash2 } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import Modal from '../global/Modal.svelte';
  import FeedbackLinkModal from './FeedbackLinkModal.svelte';
  import ItemForm from '../workitem/ItemForm.svelte';
  import FeedbackStatusBadge from './FeedbackStatusBadge.svelte';
  import { appRoutes } from '../../config';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { feedbackStatuses } from '../../types/feedback';
  import { postItemDescription } from './feedback';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FeedbackCategory, FeedbackPost, FeedbackState } from '../../types/feedback';
  import type { ItemAssignee, ItemLookups } from '../../types/workitem';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    projectPrefix: string;
    categories: FeedbackCategory[];
    /** what the work item form offers */
    lookups: ItemLookups;
    users: ItemAssignee[];
    releases?: Release[];
    sprints?: Sprint[];
  }

  let { xfetch, notifications, projectId, projectPrefix, categories, lookups, users, releases = [], sprints = [] }: Props =
    $props();

  let posts = $state<FeedbackPost[]>([]);
  let activeState = $state<'pending' | 'open' | 'closed'>('pending');
  let search = $state('');
  let loaded = $state(false);
  let linking = $state<FeedbackPost | null>(null);
  let creating = $state<FeedbackPost | null>(null);
  let merging = $state<FeedbackPost | null>(null);
  let mergeInto = $state('');
  let deleting = $state<FeedbackPost | null>(null);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older response must not replace a newer one
  let request = 0;

  const dateText = (iso: string) => new Intl.DateTimeFormat($locale, { dateStyle: 'medium' }).format(new Date(iso));
  const stateNames = $derived<Record<'pending' | 'open' | 'closed', string>>({
    pending: $LL.feedbackStatePending(),
    open: $LL.feedbackStateOpen(),
    closed: $LL.feedbackStateClosed(),
  });
  const statusName = (key: string) =>
    ({
      under_review: $LL.feedbackStatusUnderReview(),
      planned: $LL.feedbackStatusPlanned(),
      in_progress: $LL.feedbackStatusInProgress(),
      shipped: $LL.feedbackStatusShipped(),
      declined: $LL.feedbackStatusDeclined(),
    })[key] ?? key;

  function load() {
    const current = ++request;
    xfetch(`${projectPrefix}/feedback/posts?${new URLSearchParams({ state: activeState, search: search.trim() })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          posts = result.data;
          loaded = true;
        }
      })
      .catch(() => notifications.danger($LL.feedbackLoadError()));
  }

  function handleSearch() {
    clearTimeout(timer);
    timer = setTimeout(load, 250);
  }

  function setState(next: 'pending' | 'open' | 'closed') {
    activeState = next;
    load();
  }

  function replace(updated: FeedbackPost) {
    // a post that is no longer in the state being looked at leaves the list
    posts =
      updated.state === activeState ? posts.map(post => (post.id === updated.id ? updated : post)) : posts.filter(post => post.id !== updated.id);
  }

  function patch(post: FeedbackPost, body: { state?: FeedbackState; status?: string; categoryId?: string }) {
    xfetch(`${projectPrefix}/feedback/posts/${post.id}`, { method: 'PUT', body })
      .then(res => res.json())
      .then(result => replace(result.data))
      .catch(() => notifications.danger($LL.feedbackPostError()));
  }

  function link(post: FeedbackPost, body: { itemId?: string; releaseId?: string }) {
    xfetch(`${projectPrefix}/feedback/posts/${post.id}/link`, { method: 'PUT', body })
      .then(res => res.json())
      .then(result => {
        replace(result.data);
        linking = null;
      })
      .catch(() => notifications.danger($LL.feedbackLinkError()));
  }

  // the item and the post tied to it come back together
  function created(response: { post: FeedbackPost }) {
    replace(response.post);
    creating = null;
  }

  function merge() {
    const post = merging;
    if (!post || !mergeInto) {
      return;
    }

    xfetch(`${projectPrefix}/feedback/posts/${post.id}/merge`, { method: 'POST', body: { intoId: mergeInto } })
      .then(() => {
        posts = posts.filter(other => other.id !== post.id);
        merging = null;
        mergeInto = '';
        load();
      })
      .catch(() => notifications.danger($LL.feedbackMergeError()));
  }

  function remove() {
    const post = deleting;
    if (!post) {
      return;
    }

    xfetch(`${projectPrefix}/feedback/posts/${post.id}`, { method: 'DELETE' })
      .then(() => {
        posts = posts.filter(other => other.id !== post.id);
        deleting = null;
      })
      .catch(() => notifications.danger($LL.feedbackPostError()));
  }

  function openMerge(post: FeedbackPost) {
    merging = post;
    mergeInto = '';
    // what it can be merged into is every other post that is shown
    xfetch(`${projectPrefix}/feedback/posts?state=open`)
      .then(res => res.json())
      .then(result => {
        mergeTargets = (result.data as FeedbackPost[]).filter(other => other.id !== post.id);
      })
      .catch(() => notifications.danger($LL.feedbackLoadError()));
  }

  let mergeTargets = $state<FeedbackPost[]>([]);

  onMount(load);
  onDestroy(() => clearTimeout(timer));

  const tabClass = (active: boolean) =>
    `rounded-full px-4 py-1 text-sm font-semibold ${
      active
        ? 'bg-blue-600 text-white dark:bg-sky-600'
        : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-700 dark:text-gray-200 dark:hover:bg-gray-600'
    }`;
  const iconButton = 'inline-flex items-center gap-1 text-sm text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
</script>

<section class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="feedback-moderation">
  <h2 id="feedback-moderation" class="mb-3 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
    {$LL.feedbackPosts()}
  </h2>

  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="flex flex-wrap gap-2" role="group" aria-label={$LL.feedbackPosts()}>
      {#each ['pending', 'open', 'closed'] as key (key)}
        <button
          type="button"
          class={tabClass(activeState === key)}
          aria-pressed={activeState === key}
          data-testid="feedback-tab-{key}"
          onclick={() => setState(key as 'pending' | 'open' | 'closed')}
        >
          {stateNames[key as 'pending' | 'open' | 'closed']}
        </button>
      {/each}
    </div>
    <div class="w-full md:w-64">
      <TextInput
        type="search"
        bind:value={search}
        placeholder={$LL.search()}
        aria-label={$LL.feedbackSearchLabel()}
        oninput={handleSearch}
      />
    </div>
  </div>

  {#if loaded && !posts.length}
    <p class="py-4 text-center text-gray-600 dark:text-gray-400" data-testid="feedback-moderation-empty">
      {$LL.feedbackNoPostsHere()}
    </p>
  {/if}

  <ul class="divide-y divide-gray-200 dark:divide-gray-700">
    {#each posts as post (post.id)}
      <li class="py-4" data-testid="feedback-admin-post">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <h3 class="break-words text-lg font-semibold dark:text-white" dir="auto">{post.title}</h3>
              <FeedbackStatusBadge status={post.status} />
              <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackVotesCount({ count: post.voteCount })}</span>
            </div>
            {#if post.body}
              <p class="mt-1 whitespace-pre-line break-words text-gray-700 dark:text-gray-300" dir="auto">{post.body}</p>
            {/if}
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              {$LL.feedbackBy({ name: post.authorName || $LL.feedbackAnonymous() })}
              {#if post.authorEmail}· <span dir="ltr">{post.authorEmail}</span>{/if}
              · {dateText(post.createdAt)}
              {#if post.categoryName}· {post.categoryName}{/if}
              · {$LL.feedbackFollowers({ count: post.subscribers })}
            </p>
            {#if post.link}
              <p class="mt-1 text-sm">
                {#if post.link.itemId}
                  <a
                    class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                    href="{appRoutes.projects}/{projectId}/items/{post.link.itemId}"
                    data-testid="feedback-linked-item"
                  >
                    <span class="font-mono" dir="ltr">{post.link.itemKey}</span>
                    {post.link.itemTitle}
                  </a>
                {:else}
                  <span data-testid="feedback-linked-release">{$LL.feedbackLinkedRelease({ name: post.link.releaseName ?? '' })}</span>
                {/if}
              </p>
            {/if}
          </div>

          <div class="flex flex-wrap items-center gap-3">
            {#if post.state === 'pending'}
              <SolidButton testid="feedback-approve" onClick={() => patch(post, { state: 'open' })}>
                <Check class="inline h-4 w-4" aria-hidden="true" />
                {$LL.feedbackApprove()}
              </SolidButton>
            {:else if post.state === 'open'}
              <button type="button" class={iconButton} data-testid="feedback-close" onclick={() => patch(post, { state: 'closed' })}>
                <Lock class="h-4 w-4" aria-hidden="true" />
                {$LL.close()}
              </button>
            {:else}
              <button type="button" class={iconButton} data-testid="feedback-reopen" onclick={() => patch(post, { state: 'open' })}>
                <LockOpen class="h-4 w-4" aria-hidden="true" />
                {$LL.feedbackReopen()}
              </button>
            {/if}
            {#if !post.link}
              <button type="button" class={iconButton} data-testid="feedback-create-item" onclick={() => (creating = post)}>
                <Plus class="h-4 w-4" aria-hidden="true" />
                {$LL.feedbackCreateWorkItem()}
              </button>
            {/if}
            <button type="button" class={iconButton} data-testid="feedback-link-open" onclick={() => (linking = post)}>
              <Link2 class="h-4 w-4" aria-hidden="true" />
              {post.link ? $LL.feedbackChangeLink() : $LL.feedbackLink()}
            </button>
            <button type="button" class={iconButton} data-testid="feedback-merge" onclick={() => openMerge(post)}>
              <Merge class="h-4 w-4" aria-hidden="true" />
              {$LL.feedbackMerge()}
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-1 text-sm text-red-600 hover:text-red-800 dark:text-red-400"
              data-testid="feedback-delete"
              onclick={() => (deleting = post)}
            >
              <Trash2 class="h-4 w-4" aria-hidden="true" />
              {$LL.delete()}
            </button>
          </div>
        </div>

        <div class="mt-3 grid gap-3 md:grid-cols-2">
          <div>
            <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="feedback-status-{post.id}">
              {$LL.feedbackStatusLabel()}
            </label>
            <SelectInput
              id="feedback-status-{post.id}"
              value={post.status}
              disabled={post.link !== null}
              data-testid="feedback-status-select"
              onchange={(event: Event) => patch(post, { status: (event.target as HTMLSelectElement).value })}
            >
              {#each feedbackStatuses as key (key)}
                <option value={key}>{statusName(key)}</option>
              {/each}
            </SelectInput>
            {#if post.link}
              <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackStatusFollowsWork()}</p>
            {/if}
          </div>
          {#if categories.length}
            <div>
              <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="feedback-cat-{post.id}">
                {$LL.feedbackCategory()}
              </label>
              <SelectInput
                id="feedback-cat-{post.id}"
                value={post.categoryId}
                onchange={(event: Event) => patch(post, { categoryId: (event.target as HTMLSelectElement).value })}
              >
                <option value="">{$LL.feedbackNoCategory()}</option>
                {#each categories as category (category.id)}
                  <option value={category.id}>{category.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
</section>

{#if linking}
  <FeedbackLinkModal
    {xfetch}
    {notifications}
    {projectPrefix}
    post={linking}
    onLink={body => link(linking as FeedbackPost, body)}
    closeModal={() => (linking = null)}
  />
{/if}

{#if merging}
  <Modal closeModal={() => (merging = null)} ariaLabel={$LL.feedbackMerge()}>
    <h2 class="mb-1 font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.feedbackMerge()}</h2>
    <p class="mb-4 text-gray-700 dark:text-gray-300" dir="auto">{merging.title}</p>
    <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackMergeHelp()}</p>
    <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="feedback-merge-into">
      {$LL.feedbackMergeInto()}
    </label>
    <SelectInput id="feedback-merge-into" bind:value={mergeInto} data-testid="feedback-merge-into">
      <option value="">—</option>
      {#each mergeTargets as target (target.id)}
        <option value={target.id}>{target.title}</option>
      {/each}
    </SelectInput>
    <div class="mt-4 flex justify-end gap-3">
      <HollowButton onClick={() => (merging = null)}>{$LL.cancel()}</HollowButton>
      <SolidButton disabled={!mergeInto} testid="feedback-merge-confirm" onClick={merge}>{$LL.feedbackMerge()}</SolidButton>
    </div>
  </Modal>
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={remove}
    confirmText={$LL.feedbackDeleteConfirm({ title: deleting.title })}
    confirmBtnText={$LL.delete()}
  />
{/if}

{#if creating}
  <ItemForm
    {lookups}
    {users}
    {releases}
    {sprints}
    {projectPrefix}
    {xfetch}
    {notifications}
    initialTitle={creating.title}
    initialDescription={postItemDescription(creating, {
      category: $LL.feedbackCategory(),
      submittedBy: $LL.feedbackSubmittedBy({ name: creating.authorName }),
    })}
    submitPath="/feedback/posts/{creating.id}/work-item"
    itemOf={data => data.item}
    toggleClose={() => (creating = null)}
    handleSaved={(_item, response) => created(response)}
  />
{/if}
