<script lang="ts">
  import { untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { wikiPagePath } from '../wiki/wikiPath';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiItemPage } from '../../types/wiki';

  interface Props {
    retroId: string;
    /** what the page starts out titled, which the person can change */
    retroName: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    closeModal: () => void;
  }

  let { retroId, retroName, xfetch, notifications, closeModal }: Props = $props();

  let title = $state(untrack(() => retroName.slice(0, 255)));
  let publishing = $state(false);
  let published = $state<WikiItemPage | null>(null);
  let error = $state('');

  function publish(event: Event) {
    event.preventDefault();
    if (publishing || title.trim() === '') {
      return;
    }
    publishing = true;
    error = '';
    xfetch(`/api/retros/${retroId}/wiki-page`, {
      body: { title, actionItemsLabel: $LL.actionItems(), attachmentsLabel: $LL.sessionAttachments() },
    })
      .then(res => res.json())
      .then(result => {
        published = result.data;
        notifications.success($LL.retroPublishedWiki());
      })
      .catch(err => {
        error = err?.[1]?.status === 403 ? $LL.retroPublishWikiForbidden() : $LL.wikiSaveError();
      })
      .finally(() => {
        publishing = false;
      });
  }
</script>

<Modal {closeModal} ariaLabel={$LL.retroPublishWiki()}>
  <form class="space-y-3 dark:text-gray-300" data-testid="retro-publish-wiki" onsubmit={publish}>
    <h3 class="pe-8 text-xl font-semibold dark:text-white">{$LL.retroPublishWiki()}</h3>

    {#if published}
      <p>
        <a
          href={wikiPagePath(published, published.id)}
          class="font-bold text-blue-700 dark:text-sky-400 underline"
          data-testid="retro-published-wiki-link">{published.title}</a
        >
      </p>
      <div class="flex justify-end">
        <SolidButton onClick={closeModal}>{$LL.close()}</SolidButton>
      </div>
    {:else}
      <TextInput aria-label={$LL.retroPublishPageTitle()} bind:value={title} maxlength={255} />
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.retroPublishWikiNotice()}</p>

      {#if error !== ''}
        <p class="text-sm font-semibold text-red-700 dark:text-red-300" role="alert">{error}</p>
      {/if}

      <div class="flex flex-wrap justify-end gap-2">
        <HollowButton color="blue" onClick={closeModal}>{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={title.trim() === '' || publishing} testid="retro-publish-wiki-submit">
          {$LL.retroPublishSubmit()}
        </SolidButton>
      </div>
    {/if}
  </form>
</Modal>
