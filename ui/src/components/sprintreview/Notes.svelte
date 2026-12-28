<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import RichText from '../workitem/RichText.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { LinkFinder } from '../forms/linkTargets';

  interface Props {
    /** HTML the server has sanitized */
    notes: string;
    editable: boolean;
    people?: { id: string; name: string }[];
    findLinks?: LinkFinder;
    /** returns false when it could not be sent, so what was typed is kept */
    onSave: (html: string) => boolean;
    onClose: () => void;
  }

  let { notes, editable, people = [], findLinks, onSave, onClose }: Props = $props();

  // loaded when first needed, so that reading notes doesn't download the editor
  const editorModule = import('../forms/RichTextEditor.svelte');

  // what was there on opening: saving by another facilitator doesn't replace what is being typed
  const initial = untrack(() => notes);
  let html = $state(initial);
  let uploading = $state(false);

  function save() {
    if (onSave(html)) {
      onClose();
    }
  }
</script>

<Modal closeModal={onClose} widthClasses="md:w-5/6 lg:w-3/4 xl:w-1/2" ariaLabel={$LL.sprintReviewNotes()}>
  <div class="space-y-3 pt-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-bold dark:text-white">{$LL.sprintReviewNotes()}</h2>
    {#if editable}
      {#await editorModule}
        <div class="min-h-40"></div>
      {:then { default: RichTextEditor }}
        <RichTextEditor
          content={initial}
          label={$LL.sprintReviewNotes()}
          autofocus={true}
          onChange={(value: string) => (html = value)}
          {people}
          {findLinks}
          onBusy={(busy: boolean) => (uploading = busy)}
        />
      {/await}
      <div class="flex justify-end gap-2">
        <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
        <SolidButton onClick={save} disabled={uploading}>{$LL.save()}</SolidButton>
      </div>
    {:else if notes}
      <RichText html={notes} testid="sprint-review-notes" />
    {:else}
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.sprintReviewNoNotes()}</p>
    {/if}
  </div>
</Modal>
