<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FeedbackPost } from '../../types/feedback';
  import type { Release } from '../../types/release';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    post: FeedbackPost;
    onLink: (link: { itemId?: string; releaseId?: string }) => void;
    closeModal: () => void;
  }

  let { xfetch, notifications, projectPrefix, post, onLink, closeModal }: Props = $props();

  let query = $state('');
  let items = $state<WorkItem[]>([]);
  let releases = $state<Release[]>([]);
  let releaseId = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  function search(term: string) {
    const current = ++request;
    xfetch(`${projectPrefix}/items?${new URLSearchParams({ search: term, limit: '10' })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          items = result.data;
        }
      })
      .catch(() => notifications.danger($LL.feedbackLinkError()));
  }

  function handleInput() {
    clearTimeout(timer);
    timer = setTimeout(() => search(query.trim()), 200);
  }

  onMount(() => {
    search('');
    xfetch(`${projectPrefix}/releases`)
      .then(res => res.json())
      .then(result => {
        releases = result.data;
      })
      .catch(() => notifications.danger($LL.feedbackLinkError()));

    return () => clearTimeout(timer);
  });
</script>

<Modal {closeModal} ariaLabel={$LL.feedbackLinkTitle()}>
  <h2 class="mb-1 font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.feedbackLinkTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300" dir="auto">{post.title}</p>
  <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackLinkHelp()}</p>

  <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="feedback-link-search">
    {$LL.feedbackLinkItem()}
  </label>
  <TextInput
    id="feedback-link-search"
    type="search"
    bind:value={query}
    oninput={handleInput}
    data-testid="feedback-link-search"
  />
  <ul class="mb-4 mt-2 max-h-48 divide-y divide-gray-200 overflow-y-auto rounded border border-gray-300 dark:divide-gray-700 dark:border-gray-600">
    {#each items as item (item.id)}
      <li>
        <button
          type="button"
          class="block w-full px-3 py-2 text-start hover:bg-gray-100 dark:hover:bg-gray-700"
          data-testid="feedback-link-item"
          onclick={() => onLink({ itemId: item.id })}
        >
          <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
          {item.title}
        </button>
      </li>
    {/each}
  </ul>

  {#if releases.length}
    <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="feedback-link-release">
      {$LL.feedbackLinkRelease()}
    </label>
    <div class="mb-4 flex items-center gap-2">
      <div class="flex-1">
        <SelectInput id="feedback-link-release" bind:value={releaseId} data-testid="feedback-link-release">
          <option value="">—</option>
          {#each releases as release (release.id)}
            <option value={release.id}>{release.name}</option>
          {/each}
        </SelectInput>
      </div>
      <SolidButton disabled={!releaseId} testid="feedback-link-release-save" onClick={() => onLink({ releaseId })}>
        {$LL.feedbackLink()}
      </SolidButton>
    </div>
  {/if}

  <div class="flex justify-end gap-3">
    {#if post.link}
      <HollowButton color="red" testid="feedback-unlink" onClick={() => onLink({})}>{$LL.feedbackUnlink()}</HollowButton>
    {/if}
    <HollowButton onClick={closeModal}>{$LL.cancel()}</HollowButton>
  </div>
</Modal>
