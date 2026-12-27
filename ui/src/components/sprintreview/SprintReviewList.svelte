<script lang="ts">
  import { untrack } from 'svelte';

  import Pagination from '../global/Pagination.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SprintReview } from '../../types/sprintreview';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the list's API path, of a user, a team or a project */
    path: string;
    /** whether reviews can be deleted from the list, as a team's admins can */
    canDelete?: boolean;
  }

  let { xfetch, notifications, path, canDelete = false }: Props = $props();

  let deleteId = $state('');

  function deleteReview() {
    xfetch(`/api/sprint-reviews/${deleteId}`, { method: 'DELETE' })
      .then(() => getReviews())
      .catch(() => notifications.danger($LL.sprintReviewEventError()));
    deleteId = '';
  }

  const limit = 10;
  let reviews = $state<SprintReview[]>([]);
  let count = $state(0);
  let page = $state(1);
  let loaded = $state(false);

  function getReviews() {
    const separator = path.includes('?') ? '&' : '?';
    xfetch(`${path}${separator}limit=${limit}&offset=${(page - 1) * limit}`)
      .then(res => res.json())
      .then(result => {
        reviews = result.data ?? [];
        count = result.meta.count;
        loaded = true;
      })
      .catch(() => {
        loaded = true;
        notifications.danger($LL.sprintReviewGetError());
      });
  }

  $effect(() => {
    // read again for another team or project
    void path;
    untrack(() => {
      page = 1;
      getReviews();
    });
  });
</script>

{#if reviews.length}
  <ul class="space-y-2" data-testid="sprint-review-list">
    {#each reviews as review (review.id)}
      <li class="flex flex-wrap items-center gap-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800">
        <div class="min-w-0 flex-1">
          <a
            href="{appRoutes.sprintReview}/{review.id}"
            class="break-words text-lg font-semibold text-blue-600 hover:underline dark:text-sky-400"
          >
            {review.name}
          </a>
          <div class="text-sm text-gray-600 dark:text-gray-400">
            {[review.teamName, review.sprintName].filter(Boolean).join(' · ')}
          </div>
        </div>
        {#if review.completedAt}
          <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.done()}</span>
        {/if}
        {#if canDelete}
          <button
            type="button"
            class="text-sm text-red-600 hover:underline dark:text-red-400"
            aria-label="{$LL.sprintReviewDelete()} {review.name}"
            onclick={() => (deleteId = review.id)}
          >
            {$LL.delete()}
          </button>
        {/if}
      </li>
    {/each}
  </ul>
  {#if count > limit}
    <div class="mt-4 flex justify-center">
      <Pagination
        bind:current={page}
        num_items={count}
        per_page={limit}
        on:navigate={(event: CustomEvent<number>) => {
          page = event.detail;
          getReviews();
        }}
      />
    </div>
  {/if}
{:else if loaded}
  <p class="my-6 text-center text-gray-600 dark:text-gray-400">{$LL.sprintReviewNone()}</p>
{/if}

{#if deleteId}
  <DeleteConfirmation
    toggleDelete={() => (deleteId = '')}
    handleDelete={deleteReview}
    confirmText={$LL.sprintReviewDeleteConfirm()}
    confirmBtnText={$LL.sprintReviewDelete()}
  />
{/if}
