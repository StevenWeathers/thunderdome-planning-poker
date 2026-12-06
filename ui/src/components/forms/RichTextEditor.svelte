<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import {
    Bold,
    ImagePlus,
    IndentDecrease,
    IndentIncrease,
    Italic,
    Link,
    List,
    ListChecks,
    ListOrdered,
    Redo2,
    Strikethrough,
    Subscript,
    Superscript,
    Table,
    Underline,
    Undo2,
  } from '@lucide/svelte';
  import { HIGHLIGHT_COLORS,
    LINK_PATTERN,
    TEXT_COLORS, createRichTextEditor, type BlockType, type ListType, type MentionKey, type RichTextState, type TextStyle } from './richTextEditor';
  import { itemColorName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the HTML to start with, later changes are not read */
    content?: string;
    /** the accessible name of the text box */
    label: string;
    id?: string;
    onChange?: (html: string) => void;
    /** stores an image and returns its address, images can only be added when given */
    uploadImage?: (file: File) => Promise<string>;
    /** tells whether uploads are still running, saving before they finish would lose them */
    onBusy?: (busy: boolean) => void;
    /** moves the cursor into the editor once it appears */
    autofocus?: boolean;
    /** drops the border and rounded corners, for an editor that fills the card around it */
    flush?: boolean;
    /** who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
  }

  let { content = '', label, id = undefined, onChange = () => {}, uploadImage, onBusy = () => {}, autofocus = false, flush = false, people = [] }: Props = $props();

  const listId = $props.id();
  // what follows the @ at the cursor, null when there is none
  let mention = $state<string | null>(null);
  let dismissed = $state(false);
  let active = $state(0);
  const suggestions = $derived.by(() => {
    if (mention === null || dismissed) {
      return [];
    }
    const query = mention.toLocaleLowerCase();

    return people.filter(person => person.name.toLocaleLowerCase().includes(query)).slice(0, 8);
  });

  function handleMention(query: string | null) {
    if (query !== mention) {
      active = 0;
    }
    // dismissing lasts until the @ is left
    if (query === null) {
      dismissed = false;
    }
    mention = query;
  }

  function choose(person: { id: string; name: string }) {
    editor?.insertMention(person.id, person.name);
  }

  function handleMentionKey(key: MentionKey): boolean {
    if (suggestions.length === 0) {
      return false;
    }
    if (key === 'Escape') {
      dismissed = true;
    } else if (key === 'ArrowDown' || key === 'ArrowUp') {
      active = (active + (key === 'ArrowDown' ? 1 : suggestions.length - 1)) % suggestions.length;
    } else {
      choose(suggestions[active]);
    }

    return true;
  }

  let root: HTMLDivElement;
  let editor: ReturnType<typeof createRichTextEditor> | undefined;
  let current = $state<RichTextState>({
    blockType: 'paragraph',
    formats: {},
    inLink: false,
    inTable: false,
    colors: { color: '', 'background-color': '' },
    empty: untrack(() => content === ''),
  });
  let linkUrl = $state<string | null>(null);

  const format = (style: TextStyle) => editor?.format(style);

  function toggleList(type: ListType) {
    if (current.blockType === type) {
      editor?.removeList();
    } else {
      editor?.insertList(type);
    }
  }

  function toggleLink() {
    if (current.inLink) {
      editor?.setLink(null);
    } else {
      linkUrl = linkUrl === null ? 'https://' : null;
    }
  }

  function applyLink() {
    const url = linkUrl?.trim() ?? '';
    if (!LINK_PATTERN.test(url) || url.endsWith('://')) {
      return;
    }
    editor?.setLink(url);
    linkUrl = null;
    editor?.focus();
  }

  // the editor sits inside a form and a modal, which must not act on these keys
  function handleLinkKey(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      applyLink();
    } else if (event.key === 'Escape') {
      event.preventDefault();
      linkUrl = null;
      editor?.focus();
    }
  }

  let showImage = $state(false);
  let imageAlt = $state('');
  let uploads = $state(0);

  async function addImages(files: File[], alt = '') {
    if (!uploadImage) {
      return;
    }
    uploads += files.length;
    onBusy(true);
    for (const file of files) {
      try {
        // the file name stands in when no description was given
        editor?.insertImage(await uploadImage(file), alt || file.name.replace(/\.[^.]+$/, ''));
      } catch {
        // whoever uploads reports why it failed
      }
      uploads -= 1;
    }
    onBusy(uploads > 0);
  }

  function chooseImage(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])];
    input.value = '';
    if (files.length) {
      showImage = false;
      addImages(files, imageAlt.trim());
      imageAlt = '';
    }
  }

  // Enter would submit the form around the editor, and Escape would close its modal
  function handleImageKey(event: KeyboardEvent) {
    if (event.key === 'Enter' && (event.target as HTMLInputElement).type !== 'file') {
      event.preventDefault();
    } else if (event.key === 'Escape') {
      event.preventDefault();
      showImage = false;
      editor?.focus();
    }
  }

  const focusOnMount = (node: HTMLInputElement) => node.focus();

  onMount(() => {
    editor = createRichTextEditor(root, {
      content: untrack(() => content),
      onChange: html => onChange(html),
      onState: state => (current = state),
      onImageFiles: uploadImage ? files => addImages(files) : undefined,
      onMention: handleMention,
      onMentionKey: handleMentionKey,
    });

    if (untrack(() => autofocus)) {
      editor.focus();
    }

    return () => editor?.destroy();
  });

  const toggles = $derived([
    { name: 'bold', label: $LL.richTextBold(), icon: Bold, pressed: current.formats.bold, click: () => format('bold') },
    { name: 'italic', label: $LL.richTextItalic(), icon: Italic, pressed: current.formats.italic, click: () => format('italic') },
    {
      name: 'underline',
      label: $LL.richTextUnderline(),
      icon: Underline,
      pressed: current.formats.underline,
      click: () => format('underline'),
    },
    {
      name: 'strikethrough',
      label: $LL.richTextStrikethrough(),
      icon: Strikethrough,
      pressed: current.formats.strikethrough,
      click: () => format('strikethrough'),
    },
    {
      name: 'subscript',
      label: $LL.richTextSubscript(),
      icon: Subscript,
      pressed: current.formats.subscript,
      click: () => format('subscript'),
    },
    {
      name: 'superscript',
      label: $LL.richTextSuperscript(),
      icon: Superscript,
      pressed: current.formats.superscript,
      click: () => format('superscript'),
    },
    {
      name: 'bullet',
      label: $LL.richTextBulletList(),
      icon: List,
      pressed: current.blockType === 'bullet',
      click: () => toggleList('bullet'),
    },
    {
      name: 'number',
      label: $LL.richTextNumberedList(),
      icon: ListOrdered,
      pressed: current.blockType === 'number',
      click: () => toggleList('number'),
    },
    {
      name: 'check',
      label: $LL.richTextChecklist(),
      icon: ListChecks,
      pressed: current.blockType === 'check',
      click: () => toggleList('check'),
    },
    { name: 'link', label: $LL.richTextLink(), icon: Link, pressed: current.inLink, click: toggleLink },
  ]);

  const indents = $derived([
    { name: 'outdent', label: $LL.richTextOutdent(), icon: IndentDecrease, click: () => editor?.outdent() },
    { name: 'indent', label: $LL.richTextIndent(), icon: IndentIncrease, click: () => editor?.indent() },
  ]);

  const colorPickers = $derived([
    { property: 'color' as const, label: $LL.richTextColor(), none: $LL.richTextColorDefault(), options: TEXT_COLORS },
    {
      property: 'background-color' as const,
      label: $LL.richTextHighlight(),
      none: $LL.richTextHighlightNone(),
      options: HIGHLIGHT_COLORS,
    },
  ]);

  const tableActions = $derived([
    { change: 'insertRow' as const, label: $LL.richTextInsertRow() },
    { change: 'insertColumn' as const, label: $LL.richTextInsertColumn() },
    { change: 'deleteRow' as const, label: $LL.richTextDeleteRow() },
    { change: 'deleteColumn' as const, label: $LL.richTextDeleteColumn() },
    { change: 'deleteTable' as const, label: $LL.richTextDeleteTable() },
  ]);

  const buttonClass =
    'rounded p-1.5 hover:bg-gray-200 dark:hover:bg-gray-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500';
</script>

<div
  class="bg-white text-gray-900 focus-within:ring-2 focus-within:ring-purple-500 dark:bg-gray-900 dark:text-gray-100 {flush
    ? 'focus-within:ring-inset'
    : 'rounded-lg border border-gray-300 dark:border-gray-600'}"
>
  <div
    class="flex flex-wrap items-center gap-1 border-b border-gray-300 p-1 dark:border-gray-600"
    role="toolbar"
    aria-label={$LL.richTextToolbar()}
  >
    <button
      type="button"
      class={buttonClass}
      aria-label={$LL.richTextUndo()}
      title={$LL.richTextUndo()}
      onclick={() => editor?.undo()}
    >
      <Undo2 class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
    </button>
    <button
      type="button"
      class={buttonClass}
      aria-label={$LL.richTextRedo()}
      title={$LL.richTextRedo()}
      onclick={() => editor?.redo()}
    >
      <Redo2 class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
    </button>

    <select
      class="rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm dark:border-gray-600 dark:bg-gray-900"
      aria-label={$LL.richTextStyle()}
      value={current.blockType}
      onchange={event => editor?.setBlock(event.currentTarget.value as BlockType)}
    >
      <option value="paragraph">{$LL.richTextParagraph()}</option>
      <option value="h2">{$LL.richTextHeading()}</option>
      <option value="h3">{$LL.richTextSubheading()}</option>
      <option value="quote">{$LL.richTextQuote()}</option>
      <option value="code">{$LL.richTextCode()}</option>
    </select>

    {#each toggles as toggle (toggle.name)}
      {@const Icon = toggle.icon}
      <button
        type="button"
        class="{buttonClass} {toggle.pressed ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
        aria-label={toggle.label}
        aria-pressed={toggle.pressed ? 'true' : 'false'}
        title={toggle.label}
        onclick={toggle.click}
      >
        <Icon class="h-4 w-4" aria-hidden="true" />
      </button>
    {/each}

    {#each indents as action (action.name)}
      {@const Icon = action.icon}
      <button type="button" class={buttonClass} aria-label={action.label} title={action.label} onclick={action.click}>
        <Icon class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
      </button>
    {/each}

    {#each colorPickers as picker (picker.property)}
      <select
        class="rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm dark:border-gray-600 dark:bg-gray-900"
        aria-label={picker.label}
        value={current.colors[picker.property]}
        onchange={event => editor?.setColor(picker.property, event.currentTarget.value)}
      >
        <option value="">{picker.none}</option>
        {#each Object.entries(picker.options) as [name, value] (name)}
          <option {value}>{itemColorName(name, $LL)}</option>
        {/each}
      </select>
    {/each}

    <!-- a table can't hold another one -->
    <button
      type="button"
      class="{buttonClass} disabled:cursor-not-allowed disabled:opacity-40"
      aria-label={$LL.richTextInsertTable()}
      title={$LL.richTextInsertTable()}
      disabled={current.inTable}
      onclick={() => editor?.insertTable()}
    >
      <Table class="h-4 w-4" aria-hidden="true" />
    </button>

    {#if uploadImage}
      <button
        type="button"
        class={buttonClass}
        aria-label={$LL.richTextInsertImage()}
        title={$LL.richTextInsertImage()}
        aria-expanded={showImage}
        onclick={() => (showImage = !showImage)}
      >
        <ImagePlus class="h-4 w-4" aria-hidden="true" />
      </button>
    {/if}

    {#if showImage}
      <div class="flex w-full flex-wrap items-center gap-2 p-1 text-sm">
        <input
          type="text"
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-900"
          aria-label={$LL.richTextImageDescription()}
          placeholder={$LL.richTextImageDescription()}
          maxlength={200}
          bind:value={imageAlt}
          onkeydown={handleImageKey}
          use:focusOnMount
        />
        <input
          type="file"
          accept="image/png,image/jpeg,image/gif,image/webp"
          aria-label={$LL.richTextImageFile()}
          onchange={chooseImage}
          onkeydown={handleImageKey}
        />
      </div>
    {/if}

    {#if uploads > 0}
      <div class="w-full px-2 text-sm text-gray-500 dark:text-gray-400" role="status">
        {$LL.richTextImageUploading()}
      </div>
    {/if}

    {#if current.inTable}
      <div class="flex w-full flex-wrap gap-1">
        {#each tableActions as action (action.change)}
          <button type="button" class="{buttonClass} text-sm" onclick={() => editor?.changeTable(action.change)}>
            {action.label}
          </button>
        {/each}
      </div>
    {/if}

    {#if linkUrl !== null}
      <div class="flex w-full items-center gap-2 p-1">
        <input
          type="url"
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-2 py-1 text-sm dark:border-gray-600 dark:bg-gray-900"
          dir="ltr"
          aria-label={$LL.richTextLinkAddress()}
          bind:value={linkUrl}
          onkeydown={handleLinkKey}
          use:focusOnMount
        />
        <button type="button" class="{buttonClass} text-sm font-semibold" onclick={applyLink}>
          {$LL.richTextLinkApply()}
        </button>
      </div>
    {/if}
  </div>

  <div class="relative">
    {#if current.empty}
      <div class="pointer-events-none absolute start-3 top-2 text-gray-400" aria-hidden="true">{label}</div>
    {/if}
    <div
      bind:this={root}
      {id}
      class="rich-text max-h-96 min-h-32 overflow-y-auto break-words px-3 py-2 focus:outline-none"
      contenteditable="true"
      role="textbox"
      tabindex="0"
      aria-label={label}
      aria-multiline="true"
      aria-controls={suggestions.length ? listId : undefined}
      aria-activedescendant={suggestions.length ? `${listId}-${suggestions[active]?.id}` : undefined}
    ></div>
  </div>

  {#if suggestions.length}
    <ul
      id={listId}
      role="listbox"
      aria-label={$LL.richTextMention()}
      class="max-h-48 overflow-y-auto border-t border-gray-300 dark:border-gray-600"
    >
      {#each suggestions as person, index (person.id)}
        <!-- the keyboard works through the editor above, which keeps the focus -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <li
          id="{listId}-{person.id}"
          role="option"
          aria-selected={index === active}
          class="cursor-pointer px-3 py-1.5 {index === active ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
          onmousedown={event => event.preventDefault()}
          onmouseenter={() => (active = index)}
          onclick={() => choose(person)}
        >
          {person.name}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  /* Tailwind resets the styles of what is typed */
  .rich-text :global(h2) {
    font-size: 1.5rem;
    font-weight: 600;
  }
  .rich-text :global(h3) {
    font-size: 1.25rem;
    font-weight: 600;
  }
  .rich-text :global(ul) {
    list-style: disc;
    padding-inline-start: 1.5rem;
  }
  .rich-text :global(ol) {
    list-style: decimal;
    padding-inline-start: 1.5rem;
  }
  .rich-text :global(blockquote) {
    border-inline-start: 4px solid #9ca3af;
    padding-inline-start: 0.75rem;
  }
  .rich-text :global(code[data-language]),
  .rich-text :global(> code) {
    display: block;
    white-space: pre-wrap;
    font-family: ui-monospace, monospace;
    background: rgb(107 114 128 / 0.15);
    padding: 0.5rem;
    border-radius: 0.25rem;
  }
  .rich-text :global(table) {
    border-collapse: collapse;
    width: 100%;
  }
  .rich-text :global(th),
  .rich-text :global(td) {
    border: 1px solid #9ca3af;
    padding: 0.25rem 0.5rem;
    text-align: start;
    vertical-align: top;
    min-width: 4rem;
  }
  .rich-text :global(th) {
    background: rgb(107 114 128 / 0.15);
  }
  .rich-text :global(img) {
    max-width: 100%;
    height: auto;
  }
  .rich-text :global([data-mention]) {
    font-weight: 600;
    color: #4f46e5;
  }
  :global(.dark) .rich-text :global([data-mention]) {
    color: #a5b4fc;
  }
  .rich-text :global(a) {
    color: #2563eb;
    text-decoration: underline;
  }
</style>
