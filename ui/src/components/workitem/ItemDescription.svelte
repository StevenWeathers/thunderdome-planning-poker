<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { linkFinder } from '../forms/linkTargets';
  import HollowButton from '../global/HollowButton.svelte';
  import RichText from './RichText.svelte';
  import { projectImageUploader } from './uploadImage';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    /** HTML the server has sanitized */
    html: string;
    /** who can be mentioned */
    people: { id: string; name: string }[];
    projectPrefix: string;
    readOnly?: boolean;
    /** saves the HTML, answering whether it could */
    onSave: (html: string) => Promise<boolean>;
    /** whether there is typing that isn't saved */
    onDirty: (dirty: boolean) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** tells apart the other rich text an item can have, such as that of a pitch */
    name?: string;
    /** what the text is called, when not the description */
    title?: string;
  }

  let {
    html,
    people,
    projectPrefix,
    readOnly = false,
    onSave,
    onDirty,
    xfetch,
    notifications,
    name = 'description',
    title,
  }: Props = $props();

  const heading = $derived(title ?? $LL.description());
  const editorId = $derived(`item${name.charAt(0).toUpperCase()}${name.slice(1)}`);

  const uploadImage = projectImageUploader(
    untrack(() => xfetch),
    untrack(() => notifications),
    untrack(() => projectPrefix),
  );

  let editing = $state(false);
  let initial = $state('');
  let draft = $state('');
  let saving = $state(false);
  let uploading = $state(false);
  // loaded when first needed, so that reading items doesn't download the editor
  let editor = $state<Promise<typeof import('../forms/RichTextEditor.svelte')> | null>(null);

  $effect(() => {
    const dirty = editing && draft !== initial;
    untrack(() => onDirty(dirty));
  });
  onDestroy(() => onDirty(false));

  function edit() {
    initial = html;
    draft = html;
    editor = import('../forms/RichTextEditor.svelte');
    editing = true;
  }

  // clicking the text edits it, but its links, pictures and a selection being made stay usable
  function handleClick(event: MouseEvent) {
    if ((event.target as Element).closest('a, img') || window.getSelection()?.toString()) {
      return;
    }
    edit();
  }

  async function save() {
    saving = true;
    if (await onSave(draft)) {
      editing = false;
    }
    saving = false;
  }
</script>

<section aria-labelledby="item-{name}-heading">
  <div class="mb-1 flex items-center gap-3">
    <h2 id="item-{name}-heading" class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
      {heading}
    </h2>
    {#if !readOnly && !editing && html}
      <button
        type="button"
        class="text-sm text-blue-600 hover:underline dark:text-sky-400"
        aria-label={title ? $LL.pitchEditText({ name: title }) : $LL.workItemEditDescription()}
        data-testid="item-{name}-edit"
        onclick={edit}
      >
        {$LL.edit()}
      </button>
    {/if}
  </div>

  {#if editing && editor}
    <div class="space-y-2">
      {#await editor}
        <div class="min-h-40"></div>
      {:then { default: RichTextEditor }}
        <RichTextEditor
          people={people.filter(person => person.id !== $user.id)}
          content={initial}
          label={heading}
          id={editorId}
          autofocus={true}
          onChange={(value: string) => (draft = value)}
          {uploadImage}
          findLinks={linkFinder(xfetch)}
          onBusy={(busy: boolean) => (uploading = busy)}
        />
      {/await}
      <div class="flex justify-end gap-2">
        <HollowButton onClick={() => (editing = false)} testid="item-{name}-cancel">{$LL.cancel()}</HollowButton>
        <SolidButton onClick={save} disabled={saving || uploading} testid="item-{name}-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </div>
  {:else if html}
    <!-- the Edit button above does the same from the keyboard -->
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div
      class={readOnly
        ? ''
        : '-mx-2 cursor-text rounded border border-transparent px-2 hover:border-gray-300 dark:hover:border-gray-600'}
      onclick={readOnly ? undefined : handleClick}
    >
      <RichText {html} testid="item-{name}" />
    </div>
  {:else if readOnly}
    <p class="text-gray-500 dark:text-gray-400">{$LL.workItemNone()}</p>
  {:else}
    <button
      type="button"
      class="w-full rounded-lg border border-dashed border-gray-300 px-4 py-3 text-start text-gray-500 hover:border-gray-400 dark:border-gray-600 dark:text-gray-400"
      data-testid="item-{name}-edit"
      onclick={edit}
    >
      {title ? $LL.pitchAddText({ name: title }) : $LL.workItemAddDescription()}
    </button>
  {/if}
</section>
