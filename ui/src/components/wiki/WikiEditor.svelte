<script lang="ts">
  import { untrack } from 'svelte';
  import MarkdownEditor from './MarkdownEditor.svelte';
  import RichText from '../workitem/RichText.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { UploadedFile, WikiContent, WikiFormat } from '../../types/wiki';

  // the body of a page being written, as rich text or Markdown, which can be switched between
  interface Props {
    /** the body to start with, later changes are not read */
    content: WikiContent;
    /** the API of whose wiki it is */
    apiPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    uploadImage?: (file: File) => Promise<string>;
    uploadFile?: (file: File) => Promise<UploadedFile>;
    /** who can be mentioned by typing @ in rich text */
    people?: { id: string; name: string }[];
    /** the pages that can be linked to by typing [[ in rich text */
    pageLinks?: { id: string; title: string; url: string }[];
    onBusy?: (busy: boolean) => void;
    /** what saving the page would send */
    onChange: (content: WikiContent) => void;
  }

  let { content, apiPrefix, xfetch, notifications, uploadImage, uploadFile, people = [], pageLinks = [], onBusy = () => {}, onChange }: Props = $props();

  const initial = untrack(() => content);
  let mode = $state<WikiFormat>(initial.format);
  let html = $state(initial.bodyHtml);
  let source = $state(initial.markdown);
  // what was switched away from, which is given back as it was when nothing has been changed since
  let origin = $state<{ format: WikiFormat; html: string; source: string } | null>(null);
  // the editors read their content only as they start
  let generation = $state(0);
  let busy = $state(false);
  let switching = $state(false);
  let ask = $state<{ lost: string[]; proceed: () => void } | null>(null);
  // the preview of rich text, null while it isn't showing
  let shown = $state<string | null>(null);

  // loaded when first needed, so that writing Markdown doesn't download the editor
  let editor = $state<Promise<typeof import('../forms/RichTextEditor.svelte')> | null>(null);
  $effect(() => {
    if (mode === 'rich') {
      untrack(() => (editor ??= import('../forms/RichTextEditor.svelte')));
    }
  });

  const untouched = () =>
    origin !== null && origin.format !== mode && (mode === 'rich' ? html === origin.html : source === origin.source);

  // switching alone doesn't change how a page is written, writing in the other mode does
  const value = $derived.by((): WikiContent => {
    const back = untouched() ? origin : null;
    const format = back?.format ?? mode;

    return format === 'markdown'
      ? { format, bodyHtml: '', markdown: back?.source ?? source }
      : { format, bodyHtml: back?.html ?? html, markdown: '' };
  });

  $effect(() => {
    const next = value;
    untrack(() => onChange(next));
  });

  function setBusy(next: boolean) {
    busy = next;
    onBusy(next);
  }

  const post = (path: string, body: Record<string, string>) =>
    xfetch(`${apiPrefix}/wiki/${path}`, { body }).then(res => res.json().then((result: any) => result.data));

  const render = (text: string): Promise<string> =>
    post('preview', { format: 'markdown', markdown: text }).then(result => result.bodyHtml);

  const lostNames = $derived<Record<string, string>>({
    footnotes: $LL.wikiLostFootnotes(),
    html: $LL.wikiLostHtml(),
    lists: $LL.wikiLostLists(),
    alignment: $LL.wikiLostAlignment(),
    indent: $LL.wikiLostIndent(),
  });

  function show(next: WikiFormat) {
    mode = next;
    shown = null;
    generation += 1;
  }

  // switches, once the person has agreed to anything that would be lost
  function confirmLoss(lost: string[], proceed: () => void) {
    if (lost.length) {
      ask = { lost, proceed };
    } else {
      proceed();
    }
  }

  async function switchTo(next: WikiFormat) {
    if (next === mode || busy || switching) {
      return;
    }
    // back to what was switched from, with nothing changed since
    if (origin?.format === next && untouched()) {
      html = origin.html;
      source = origin.source;
      origin = null;
      show(next);
      return;
    }
    if ((mode === 'rich' ? html : source).trim() === '') {
      html = source = '';
      origin = null;
      show(next);
      return;
    }

    switching = true;
    try {
      if (next === 'markdown') {
        const from = html;
        const result = await post('convert', { bodyHtml: from });
        // what was typed while it was converted would be lost
        if (html !== from) {
          switching = false;
          return;
        }
        confirmLoss(result.lost, () => {
          source = result.markdown;
          origin = { format: 'rich', html: from, source: result.markdown };
          show(next);
        });
      } else {
        const from = source;
        const result = await post('preview', { format: 'markdown', markdown: from });
        if (source !== from) {
          switching = false;
          return;
        }
        confirmLoss(result.lost, () => {
          html = result.bodyHtml;
          origin = { format: 'markdown', html: result.bodyHtml, source: from };
          show(next);
        });
      }
    } catch {
      notifications.danger($LL.wikiConvertError());
    }
    switching = false;
  }

  function togglePreview() {
    if (shown !== null) {
      shown = null;
      return;
    }
    post('preview', { format: 'rich', bodyHtml: html })
      .then(result => (shown = result.bodyHtml))
      .catch(() => notifications.danger($LL.wikiPreviewError()));
  }

  const modes = $derived<{ id: WikiFormat; label: string }[]>([
    { id: 'rich', label: $LL.wikiModeRich() },
    { id: 'markdown', label: $LL.wikiModeMarkdown() },
  ]);
</script>

<div class="space-y-2">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div
      class="inline-flex rounded-lg border border-gray-300 p-0.5 dark:border-gray-600"
      role="group"
      aria-label={$LL.wikiEditorMode()}
    >
      {#each modes as option}
        <button
          type="button"
          class="rounded-md px-3 py-1 text-sm disabled:opacity-50 {mode === option.id
            ? 'bg-indigo-600 font-semibold text-white'
            : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
          aria-pressed={mode === option.id}
          disabled={mode !== option.id && (busy || switching)}
          data-testid="wiki-mode-{option.id}"
          onclick={() => switchTo(option.id)}
        >
          {option.label}
        </button>
      {/each}
    </div>
    {#if mode === 'rich'}
      <button
        type="button"
        class="rounded px-3 py-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
        aria-pressed={shown !== null}
        data-testid="wiki-preview-toggle"
        onclick={togglePreview}
      >
        {shown === null ? $LL.wikiPreview() : $LL.wikiWrite()}
      </button>
    {/if}
  </div>

  {#key generation}
    {#if mode === 'markdown'}
      <MarkdownEditor
        content={source}
        preview={render}
        {uploadImage}
        {uploadFile}
        onBusy={setBusy}
        onChange={(next: string) => (source = next)}
      />
    {:else}
      <!-- kept while the preview shows, so that nothing typed or its undo history is lost -->
      <div class:hidden={shown !== null}>
        {#await editor}
          <div class="min-h-[50vh]"></div>
        {:then module}
          {#if module}
            <module.default
              content={html}
              label={$LL.wikiPageBody()}
              fullPage={true}
              {uploadImage}
              {uploadFile}
              {people}
              {pageLinks}
              onBusy={setBusy}
              onChange={(next: string) => (html = next)}
            />
          {/if}
        {/await}
      </div>
      {#if shown !== null}
        <section
          class="min-h-[50vh] rounded-lg border border-gray-300 bg-white p-3 dark:border-gray-600 dark:bg-gray-800"
          aria-label={$LL.wikiPreview()}
          data-testid="wiki-preview"
        >
          <RichText html={shown} />
        </section>
      {/if}
    {/if}
  {/key}
</div>

{#if ask}
  <DeleteConfirmation
    toggleDelete={() => (ask = null)}
    handleDelete={() => {
      const proceed = ask!.proceed;
      ask = null;
      proceed();
    }}
    confirmText={$LL.wikiSwitchConfirm({ lost: ask.lost.map(name => lostNames[name] ?? name).join(', ') })}
    confirmBtnText={$LL.wikiSwitch()}
    ariaLabel={$LL.wikiSwitch()}
    permanent={false}
  />
{/if}
