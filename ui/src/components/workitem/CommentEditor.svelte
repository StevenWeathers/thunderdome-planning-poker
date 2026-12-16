<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { LinkFinder } from '../forms/linkTargets';

  interface Props {
    /** the comment being edited, empty for a new one */
    content?: string;
    /** the accessible name of the text box */
    label: string;
    submitLabel: string;
    /** saves the HTML, rejecting when it couldn't so that it isn't lost */
    onSubmit: (html: string) => Promise<unknown>;
    onCancel: () => void;
    uploadImage?: (file: File) => Promise<string>;
    /** who can be mentioned */
    people?: { id: string; name: string }[];
    /** finds the work items, retros, storyboards and poker games to link to */
    findLinks?: LinkFinder;
    /** whether there is typing that isn't saved */
    onDirty?: (dirty: boolean) => void;
  }

  let { content = '', label, submitLabel, onSubmit, onCancel, uploadImage, people = [], findLinks, onDirty }: Props = $props();

  // loaded when first needed, so that reading comments doesn't download the editor
  const editorModule = import('../forms/RichTextEditor.svelte');

  const initial = untrack(() => content);
  let html = $state(initial);
  let saving = $state(false);
  let uploading = $state(false);

  $effect(() => {
    const dirty = html !== initial;
    untrack(() => onDirty?.(dirty));
  });
  onDestroy(() => onDirty?.(false));

  function submit() {
    saving = true;
    onSubmit(html).finally(() => (saving = false));
  }
</script>

<div class="space-y-2" data-testid="comment-editor">
  {#await editorModule}
    <div class="min-h-40"></div>
  {:then { default: RichTextEditor }}
    <RichTextEditor
      content={initial}
      {label}
      autofocus={true}
      onChange={(value: string) => (html = value)}
      {uploadImage}
      {people}
      {findLinks}
      onBusy={(busy: boolean) => (uploading = busy)}
    />
  {/await}
  <div class="flex justify-end gap-2">
    <HollowButton onClick={onCancel} testid="comment-cancel">{$LL.cancel()}</HollowButton>
    <SolidButton onClick={submit} disabled={saving || uploading || html === ''} testid="comment-submit">
      {submitLabel}
    </SolidButton>
  </div>
</div>
