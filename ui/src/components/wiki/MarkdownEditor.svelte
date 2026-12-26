<script lang="ts">
  import { untrack } from 'svelte';
  import { ImagePlus, Paperclip, SquarePlay, TableProperties } from '@lucide/svelte';
  import RichText from '../workitem/RichText.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { WikiDiagram } from '../../types/diagram';
  import { blockChoices, inlineAt, isParagraphDialog, paragraphPrefix, parseInline, type BlockChoice, type BlockDialog } from './wikiBlocks';
  import WikiBlockDialog from './WikiBlockDialog.svelte';
  import { embedFence } from './embeds';

  // a page written as Markdown: its source, and what it will show once saved, which the server renders
  interface Props {
    /** the source to start with, later changes are not read */
    content?: string;
    onChange: (source: string) => void;
    /** gets the HTML the source shows once saved */
    preview: (source: string) => Promise<string>;
    /** stores an image and returns its address, images can only be added when given */
    uploadImage?: (file: File) => Promise<string>;
    /** stores a file and says how to link to it, files can only be added when given */
    uploadFile?: (file: File) => Promise<{ url: string; name: string }>;
    /** tells whether uploads are still running, saving before they finish would lose them */
    onBusy?: (busy: boolean) => void;
    /** builds a table of work items from choices: given the text of the one at the cursor, if any, and what to call with the text it is to have */
    onWorkItems?: (existing: string | null, apply: (text: string) => void) => void;
    /** offers content of other services to be embedded: what to call with the link to embed */
    onEmbed?: (apply: (link: string) => void) => void;
    /** the other pages, which one can be included */
    pageLinks?: { id: string; title: string; url: string; linkOnly?: boolean }[];
    /** the names of the wiki's labels, which a report of pages can be for */
    labelNames?: string[];
    findDiagrams?: () => Promise<WikiDiagram[]>;
    findSketchboards?: () => Promise<import('../../types/sketchboard').WikiSketchboard[]>;
  }

  let { content = '', onChange, preview, uploadImage, uploadFile, onBusy = () => {}, onWorkItems, onEmbed, pageLinks = [], labelNames = [], findDiagrams, findSketchboards }: Props = $props();

  type View = 'write' | 'preview' | 'split';

  let source = $state(untrack(() => content));
  let view = $state<View>('write');
  let rendered = $state('');
  let failed = $state(false);
  let uploads = 0;
  let field = $state<HTMLTextAreaElement>();
  let picker = $state<HTMLInputElement>();
  let filePicker = $state<HTMLInputElement>();

  const views = $derived<{ id: View; label: string }[]>([
    { id: 'write', label: $LL.wikiWrite() },
    { id: 'preview', label: $LL.wikiPreview() },
    { id: 'split', label: $LL.wikiSplit() },
  ]);

  function change(next: string) {
    source = next;
    onChange(next);
  }

  // beside the source the preview follows what is typed, after a pause
  let asked = 0;
  $effect(() => {
    if (view === 'write') {
      return;
    }
    const text = source;
    const request = ++asked;
    const timer = setTimeout(
      () => {
        preview(text)
          .then(html => {
            // an earlier answer may arrive after a later one
            if (request === asked) {
              rendered = html;
              failed = false;
            }
          })
          .catch(() => (failed = request === asked));
      },
      view === 'split' ? 500 : 0,
    );

    return () => clearTimeout(timer);
  });

  // brackets would end a link's text early
  const plain = (name: string) => name.replace(/[[\]\\]/g, '');

  async function image(file: File) {
    const address = await uploadImage!(file);

    return `![${plain(file.name.replace(/\.[^.]+$/, ''))}](${address})`;
  }

  async function link(file: File) {
    const stored = await uploadFile!(file);

    return `[${plain(stored.name)}](${stored.url})`;
  }

  // uploads each and writes what shows it
  async function add(files: File[], upload: (file: File) => Promise<string>) {
    if (!files.length) {
      return;
    }
    uploads += files.length;
    onBusy(true);
    for (const file of files) {
      try {
        insert(await upload(file));
      } catch {
        // whoever uploads reports why it failed
      }
      uploads -= 1;
    }
    onBusy(uploads > 0);
  }

  // puts text where the cursor is, or at the end when the source isn't showing
  function insert(text: string) {
    const start = field?.selectionStart ?? source.length;
    const end = field?.selectionEnd ?? source.length;
    // links and images added one after another are kept apart
    const added = source[start - 1] === ')' ? ` ${text}` : text;
    change(source.slice(0, start) + added + source.slice(end));
    requestAnimationFrame(() => field?.setSelectionRange(start + added.length, start + added.length));
  }

  // a date or status is made in a dialog, which changes the one the cursor is in when there is one
  let blockDialog = $state<{
    kind: BlockDialog;
    existing: { start: number; end: number; token: string } | null;
  } | null>(null);
  const blocks = $derived(blockChoices($LL).filter(choice => (choice.dialog !== 'diagram' || findDiagrams) && (choice.dialog !== 'sketchboard' || findSketchboards)));

  function chooseBlock(choice: BlockChoice) {
    const lines = choice.lines?.();
    if (lines) {
      insertBlock(lines.join('\n'), true);
      return;
    }
    const at = field?.selectionStart ?? source.length;
    // a line of the source is searched, as a block doesn't span them
    const lineStart = source.lastIndexOf('\n', at - 1) + 1;
    const lineEnd = source.indexOf('\n', at) < 0 ? source.length : source.indexOf('\n', at);
    const line = source.slice(lineStart, lineEnd);
    if (isParagraphDialog(choice.dialog!)) {
      const trimmed = line.trim();
      const prefix = paragraphPrefix(choice.dialog!);
      blockDialog = {
        kind: choice.dialog!,
        existing:
          trimmed.startsWith(prefix) && trimmed.endsWith('}}')
            ? { start: lineStart, end: lineEnd, token: trimmed }
            : null,
      };
      return;
    }
    const found = inlineAt(line, at - lineStart);
    const existing = found && parseInline(found.token)?.kind === choice.dialog ? found : null;
    blockDialog = {
      kind: choice.dialog!,
      existing: existing ? { ...existing, start: existing.start + lineStart, end: existing.end + lineStart } : null,
    };
  }

  function applyBlock(text: string) {
    const existing = blockDialog?.existing;
    const alone = !!blockDialog && isParagraphDialog(blockDialog.kind);
    blockDialog = null;
    if (existing) {
      change(source.slice(0, existing.start) + text + source.slice(existing.end));
      return;
    }
    insertBlock(text, alone);
  }

  // a block that stands alone is kept apart from the lines around it, as Markdown makes a paragraph of each
  function insertBlock(text: string, alone: boolean) {
    if (!alone) {
      insert(text);
      return;
    }
    const at = field?.selectionStart ?? source.length;
    const before = at === 0 ? '' : source.slice(0, at).endsWith('\n\n') ? '' : source.slice(0, at).endsWith('\n') ? '\n' : '\n\n';
    insert(`${before}${text.split('\n').filter(Boolean).join('\n\n')}\n\n`);
  }

  // the fenced block of a table of work items that the cursor is in, from its opening line to the end of its closing one
  function workItemsBlock(at: number): { start: number; end: number; text: string } | null {
    const block = /^```work-items[ \t]*\n([\s\S]*?)^```[ \t]*(?:\n|$)/gm;
    for (const found of source.matchAll(block)) {
      if (at >= found.index && at <= found.index + found[0].length) {
        return { start: found.index, end: found.index + found[0].length, text: found[1].replace(/\n$/, '') };
      }
    }

    return null;
  }

  // a table of work items is built from choices, and goes into the text as a fenced block on a line of its own
  function chooseWorkItems() {
    const at = field?.selectionStart ?? source.length;
    const existing = workItemsBlock(at);
    onWorkItems?.(existing?.text ?? null, text => {
      const fence = `\`\`\`work-items\n${text}\n\`\`\`\n`;
      if (existing) {
        change(source.slice(0, existing.start) + fence + source.slice(existing.end));
        return;
      }
      insert(`${at > 0 && source[at - 1] !== '\n' ? '\n' : ''}${fence}`);
    });
  }

  // an embed is the link in a fenced block on a line of its own
  function chooseEmbed() {
    const at = field?.selectionStart ?? source.length;
    onEmbed?.(link => insert(`${at > 0 && source[at - 1] !== '\n' ? '\n' : ''}${embedFence(link)}`));
  }

  // images go into the text where they can, anything else is linked to
  function addFiles(files: File[]) {
    const images = uploadImage ? files.filter(file => file.type.startsWith('image/')) : [];
    add(images, image);
    if (uploadFile) {
      add(
        files.filter(file => !images.includes(file)),
        link,
      );
    }
  }

  // files pasted or dropped are uploaded. Any that can't be are turned down, which the browser would otherwise open in
  // place of the page.
  function take(event: Event, transfer: DataTransfer | null) {
    const files = [...(transfer?.files ?? [])];
    if (!files.length) {
      return;
    }
    event.preventDefault();
    addFiles(files);
  }

  function over(event: DragEvent) {
    if (event.dataTransfer?.types.includes('Files')) {
      event.preventDefault();
    }
  }

  function choose(event: Event, take: (files: File[]) => void) {
    const input = event.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])];
    input.value = '';
    take(files);
  }
</script>

<div class="rounded-lg border border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800">
  <div class="flex flex-wrap items-center gap-1 border-b border-gray-200 p-1 dark:border-gray-700">
    {#each views as option}
      <button
        type="button"
        class="rounded px-3 py-1 text-sm {view === option.id
          ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
          : 'hover:bg-gray-100 dark:hover:bg-gray-700'}"
        aria-pressed={view === option.id}
        data-testid="wiki-view-{option.id}"
        onclick={() => (view = option.id)}
      >
        {option.label}
      </button>
    {/each}
    <select
      class="ms-auto rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm disabled:opacity-40 dark:border-gray-600 dark:bg-gray-900"
      aria-label={$LL.wikiBlockInsert()}
      disabled={view === 'preview'}
      value=""
      data-testid="wiki-insert-block"
      onchange={event => {
        const choice = blocks.find(found => found.id === event.currentTarget.value);
        event.currentTarget.value = '';
        if (choice) {
          chooseBlock(choice);
        }
      }}
    >
      <option value="">{$LL.wikiBlockInsert()}</option>
      {#each blocks as choice (choice.id)}
        <option value={choice.id}>{choice.label}</option>
      {/each}
    </select>
    {#if onWorkItems}
      <button
        type="button"
        class="rounded p-1.5 hover:bg-gray-100 disabled:opacity-40 dark:hover:bg-gray-700"
        aria-label={$LL.richTextInsertWorkItems()}
        title={$LL.richTextInsertWorkItems()}
        disabled={view === 'preview'}
        data-testid="wiki-insert-work-items"
        onclick={chooseWorkItems}
      >
        <TableProperties class="h-4 w-4" aria-hidden="true" />
      </button>
    {/if}
    {#if onEmbed}
      <button
        type="button"
        class="rounded p-1.5 hover:bg-gray-100 disabled:opacity-40 dark:hover:bg-gray-700"
        aria-label={$LL.wikiEmbedInsert()}
        title={$LL.wikiEmbedInsert()}
        disabled={view === 'preview'}
        data-testid="wiki-insert-embed"
        onclick={chooseEmbed}
      >
        <SquarePlay class="h-4 w-4" aria-hidden="true" />
      </button>
    {/if}
    {#if uploadImage}
      <button
        type="button"
        class="rounded p-1.5 hover:bg-gray-100 disabled:opacity-40 dark:hover:bg-gray-700"
        aria-label={$LL.richTextInsertImage()}
        title={$LL.richTextInsertImage()}
        disabled={view === 'preview'}
        onclick={() => picker?.click()}
      >
        <ImagePlus class="h-4 w-4" aria-hidden="true" />
      </button>
      <input
        bind:this={picker}
        type="file"
        accept="image/*"
        multiple
        class="hidden"
        aria-label={$LL.richTextImageFile()}
        onchange={event => choose(event, files => add(files, image))}
      />
    {/if}
    {#if uploadFile}
      <button
        type="button"
        class="rounded p-1.5 hover:bg-gray-100 disabled:opacity-40 dark:hover:bg-gray-700"
        aria-label={$LL.richTextAttachFile()}
        title={$LL.richTextAttachFile()}
        disabled={view === 'preview'}
        onclick={() => filePicker?.click()}
      >
        <Paperclip class="h-4 w-4" aria-hidden="true" />
      </button>
      <input
        bind:this={filePicker}
        type="file"
        multiple
        class="hidden"
        aria-label={$LL.richTextFile()}
        onchange={event => choose(event, files => add(files, link))}
      />
    {/if}
  </div>
  <div class="grid {view === 'split' ? 'md:grid-cols-2' : ''}">
    {#if view !== 'preview'}
      <textarea
        bind:this={field}
        class="min-h-[50vh] w-full resize-y bg-transparent p-3 font-mono text-sm focus:outline-none focus:ring-2 focus:ring-inset focus:ring-indigo-500"
        dir="auto"
        aria-label={$LL.wikiMarkdownSource()}
        data-testid="wiki-markdown"
        value={source}
        oninput={event => change(event.currentTarget.value)}
        onpaste={event => take(event, event.clipboardData)}
        ondragover={over}
        ondrop={event => take(event, event.dataTransfer)}
      ></textarea>
    {/if}
    {#if view !== 'write'}
      <section
        class="min-h-[50vh] min-w-0 p-3 {view === 'split'
          ? 'border-t border-gray-200 dark:border-gray-700 md:border-s md:border-t-0'
          : ''}"
        aria-label={$LL.wikiPreview()}
        data-testid="wiki-preview"
      >
        {#if failed}
          <p class="text-red-600 dark:text-red-400" role="alert">{$LL.wikiPreviewError()}</p>
        {:else}
          <RichText html={rendered} />
        {/if}
      </section>
    {/if}
  </div>
</div>

{#if blockDialog}
  <WikiBlockDialog
    kind={blockDialog.kind}
    existing={blockDialog.existing?.token ?? null}
    labels={labelNames}
    pages={pageLinks.filter(link => !link.linkOnly)}
    {findDiagrams}
    {findSketchboards}
    onApply={applyBlock}
    onClose={() => (blockDialog = null)}
  />
{/if}
