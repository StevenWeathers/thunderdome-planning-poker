<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { pageOptionLabel, pageOptions } from './pageOptions';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiLabel, WikiPageSummary, WikiQuestionInput } from '../../types/wiki';


  // Asks a question, or changes one that was asked. The text is written in the rich text editor, which is only
  // downloaded when a question is being written.
  interface Props {
    initial?: Partial<WikiQuestionInput>;
    pages: WikiPageSummary[] | null;
    labels: WikiLabel[];
    people?: { id: string; name: string }[];
    uploadImage?: (file: File) => Promise<string>;
    submitLabel: string;
    /** saves the question, rejecting when it couldn't so that what was written stays */
    onSubmit: (input: WikiQuestionInput) => Promise<unknown>;
    onCancel: () => void;
  }

  let { initial = {}, pages, labels, people = [], uploadImage, submitLabel, onSubmit, onCancel }: Props = $props();

  const editorModule = import('../forms/RichTextEditor.svelte');

  const start = untrack(() => initial);
  let title = $state(start.title ?? '');
  let bodyHtml = $state(start.bodyHtml ?? '');
  let pageId = $state(start.pageId ?? '');
  let labelIds = $state<string[]>(start.labelIds ?? []);
  let saving = $state(false);
  let uploading = $state(false);

  const options = $derived(pageOptions(pages));

  function toggle(id: string, on: boolean) {
    labelIds = on ? [...labelIds, id] : labelIds.filter(other => other !== id);
  }

  function submit(event: Event) {
    event.preventDefault();
    saving = true;
    onSubmit({ title: title.trim(), bodyHtml, pageId, labelIds }).finally(() => (saving = false));
  }

  const labelClass = 'mb-1 block font-semibold text-gray-700 dark:text-gray-400';
</script>

<form class="space-y-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800" onsubmit={submit} data-testid="wiki-question-form">
  <div>
    <label class={labelClass} for="wikiQuestionTitle">{$LL.wikiQuestionTitle()}</label>
    <TextInput
      id="wikiQuestionTitle"
      bind:value={title}
      maxlength="200"
      placeholder={$LL.wikiQuestionTitlePlaceholder()}
      autocomplete="off"
      required
      data-testid="wiki-question-title"
    />
  </div>

  <div>
    <span class={labelClass} id="wikiQuestionBodyLabel">{$LL.wikiQuestionDetails()}</span>
    {#await editorModule}
      <div class="min-h-40"></div>
    {:then { default: RichTextEditor }}
      <RichTextEditor
        content={start.bodyHtml ?? ''}
        label={$LL.wikiQuestionDetails()}
        onChange={(value: string) => (bodyHtml = value)}
        {uploadImage}
        {people}
        onBusy={(busy: boolean) => (uploading = busy)}
      />
    {/await}
  </div>

  <div class="grid gap-4 md:grid-cols-2">
    <div>
      <label class={labelClass} for="wikiQuestionPage">{$LL.wikiQuestionPage()}</label>
      <SelectInput id="wikiQuestionPage" bind:value={pageId} data-testid="wiki-question-page">
        <option value="">{$LL.wikiQuestionNoPage()}</option>
        {#each options as option (option.id)}
          <option value={option.id}>{pageOptionLabel(option)}</option>
        {/each}
      </SelectInput>
    </div>
    {#if labels.length}
      <fieldset>
        <legend class={labelClass}>{$LL.wikiQuestionLabels()}</legend>
        <div class="flex flex-wrap gap-x-4 gap-y-2">
          {#each labels as label (label.id)}
            <label class="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={labelIds.includes(label.id)}
                onchange={(event: Event) => toggle(label.id, (event.currentTarget as HTMLInputElement).checked)}
                data-testid="wiki-question-label"
              />
              <span>{label.name}</span>
            </label>
          {/each}
        </div>
      </fieldset>
    {/if}
  </div>

  <div class="flex justify-end gap-2">
    <HollowButton onClick={onCancel} testid="wiki-question-cancel">{$LL.cancel()}</HollowButton>
    <SolidButton type="submit" disabled={saving || uploading || !title.trim()} testid="wiki-question-submit">
      {submitLabel}
    </SolidButton>
  </div>
</form>
