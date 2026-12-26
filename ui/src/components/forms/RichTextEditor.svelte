<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import { blockChoices, isParagraphDialog, paragraphPrefix, parseInline, type BlockChoice, type BlockDialog } from '../wiki/wikiBlocks';
  import WikiBlockDialog from '../wiki/WikiBlockDialog.svelte';
  import {
    Bold,
    ImagePlus, Paperclip,
    IndentDecrease,
    IndentIncrease,
    Italic,
    Link,
    List,
    ListChecks,
    ListCollapse,
    ListOrdered,
    Minus,
    Redo2,
    Strikethrough,
    Subscript,
    Superscript,
    SquarePlay,
    Table,
    TableProperties,
    Underline,
    Undo2,
  } from '@lucide/svelte';
  import BlockHandle from './BlockHandle.svelte';
  import {
    HIGHLIGHT_COLORS,
    LINK_PATTERN,
    TEXT_COLORS,
    createRichTextEditor,
    type Collaboration,
    type BlockType,
    type ListType,
    type MentionKey,
    type RichTextState,
    type TextStyle,
  } from './richTextEditor';
  import { CODE_LANGUAGES } from './codeHighlight';
  import DrawnPreview from './DrawnPreview.svelte';
  import { DIAGRAM_LANGUAGE, DIAGRAM_STARTER, MATH_LANGUAGE, MATH_STARTER } from './drawnLanguages';
  import './richContent.css';
  import { itemColorName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import type { WikiDiagram } from '../../types/diagram';
  import { linkTargetPath, linkTargetText, type LinkFinder, type LinkTarget } from './linkTargets';
  import { embeddableLink } from '../wiki/embeds';

  interface Props {
    /** others writing the same page */
    collab?: Collaboration;
    /** the HTML to start with, later changes are not read */
    content?: string;
    /** the accessible name of the text box */
    label: string;
    id?: string;
    onChange?: (html: string) => void;
    /** stores an image and returns its address, images can only be added when given */
    uploadImage?: (file: File) => Promise<string>;
    /** stores a file and says how to link to it, files can only be added when given */
    uploadFile?: (file: File) => Promise<{ url: string; name: string }>;
    /** tells whether uploads are still running, saving before they finish would lose them */
    onBusy?: (busy: boolean) => void;
    /** moves the cursor into the editor once it appears */
    autofocus?: boolean;
    /** offers text formatting only: no checklists, code, tables, dividers, colors or / commands */
    formattingOnly?: boolean;
    /** drops the border and rounded corners, for an editor that fills the card around it */
    flush?: boolean;
    /** who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
    /** what can be linked to by typing [[ */
    pageLinks?: { id: string; title: string; url: string; linkOnly?: boolean }[];
    /** finds what else can be linked to, by typing [[ or # for a work item */
    findLinks?: LinkFinder;
    /** grows with what is written instead of scrolling within itself, keeping the toolbar in view */
    fullPage?: boolean;
    /**
     * Offers a table of work items to be built from choices. It is given the text of the table at the cursor, none when
     * there isn't one, and what to call with the text the table is to have.
     */
    onWorkItems?: (existing: string | null, apply: (text: string) => void) => void;
    /** Offers content of other services to be embedded, and what to call with the link to embed. A link pasted into an empty paragraph is embedded too. */
    onEmbed?: (apply: (link: string) => void) => void;
    /** the names of the wiki's labels, which a report of pages can be for */
    labelNames?: string[];
    /** reads the diagrams a page can show, they are only offered when given */
    findDiagrams?: () => Promise<WikiDiagram[]>;
    findSketchboards?: () => Promise<import('../../types/sketchboard').WikiSketchboard[]>;
  }

  let { content = '', label, id = undefined, onChange = () => {}, uploadImage, uploadFile, onBusy = () => {}, autofocus = false, flush = false, people = [], pageLinks = [], fullPage = false, collab, onWorkItems, onEmbed, labelNames = [], findLinks, findDiagrams, findSketchboards, formattingOnly = false }: Props = $props();

  function chooseWorkItems() {
    onWorkItems?.(editor?.workItemsText() ?? null, text => editor?.setWorkItems(text));
  }

  function chooseEmbed() {
    onEmbed?.(link => editor?.setCodeBlock('embed', link));
  }

  // a date or status is made in a dialog, which changes the one the cursor is in when there is one
  let blockDialog = $state<{ kind: BlockDialog; existing: string | null } | null>(null);
  const blocks = $derived(blockChoices($LL).filter(choice => (choice.dialog !== 'diagram' || findDiagrams) && (choice.dialog !== 'sketchboard' || findSketchboards)));

  function chooseBlock(choice: BlockChoice) {
    const lines = choice.lines?.();
    if (lines) {
      editor?.insertBlockLines(lines);
      return;
    }
    if (isParagraphDialog(choice.dialog!)) {
      blockDialog = {
        kind: choice.dialog!,
        existing: editor?.paragraphBlockText(paragraphPrefix(choice.dialog!)) ?? null,
      };
      return;
    }
    const existing = editor?.inlineBlockText() ?? null;
    blockDialog = {
      kind: choice.dialog!,
      existing: existing && parseInline(existing)?.kind === choice.dialog ? existing : null,
    };
  }

  const listId = $props.id();
  // what follows the @ or / at the cursor, null when there is none
  let mention = $state<string | null>(null);
  let command = $state<string | null>(null);
  let pageQuery = $state<string | null>(null);
  let itemQuery = $state<string | null>(null);
  // what the server found to link to for the page or work item being typed, only the answer asked for last is kept
  let found = $state.raw<LinkTarget[]>([]);
  let searched = 0;
  let dismissed = $state(false);
  let active = $state(0);

  type Suggestion = { id: string; label: string; choose: () => void };

  const headings = ['h1', 'h2', 'h3', 'h4', 'h5', 'h6'] as const;

  const callouts = $derived(
    (
      [
        ['note', $LL.richTextCalloutNote()],
        ['tip', $LL.richTextCalloutTip()],
        ['important', $LL.richTextCalloutImportant()],
        ['warning', $LL.richTextCalloutWarning()],
        ['caution', $LL.richTextCalloutCaution()],
      ] as const
    ).map(([kind, label]) => ({ kind, type: `callout-${kind}` as const, label })),
  );

  // what typing / offers, found by their name or the short word beside it
  const commands = $derived<(Suggestion & { keyword: string })[]>([
    { id: 'paragraph', keyword: 'text', label: $LL.richTextParagraph(), choose: () => editor?.setBlock('paragraph') },
    ...headings.map((tag, index) => ({
      id: tag,
      keyword: tag,
      label: $LL.richTextHeadingLevel({ level: index + 1 }),
      choose: () => editor?.setBlock(tag),
    })),
    { id: 'bullet', keyword: 'ul', label: $LL.richTextBulletList(), choose: () => editor?.insertList('bullet') },
    { id: 'number', keyword: 'ol', label: $LL.richTextNumberedList(), choose: () => editor?.insertList('number') },
    { id: 'check', keyword: 'todo', label: $LL.richTextChecklist(), choose: () => editor?.insertList('check') },
    { id: 'quote', keyword: 'quote', label: $LL.richTextQuote(), choose: () => editor?.setBlock('quote') },
    ...(fullPage
      ? callouts.map(({ kind, type, label }) => ({
          id: type,
          keyword: kind,
          label,
          choose: () => editor?.setBlock(type),
        }))
      : []),
    ...(fullPage && !current.inTable
      ? [{ id: 'toggle', keyword: 'toggle', label: $LL.richTextInsertToggle(), choose: () => editor?.insertToggle() }]
      : []),
    { id: 'code', keyword: 'code', label: $LL.richTextCode(), choose: () => editor?.setBlock('code') },
    // a table can't hold a block of code
    ...(current.inTable
      ? []
      : [
          {
            id: 'diagram',
            keyword: 'diagram',
            label: $LL.richTextInsertDiagram(),
            choose: () => editor?.setCodeBlock(DIAGRAM_LANGUAGE, DIAGRAM_STARTER),
          },
          {
            id: 'math',
            keyword: 'math',
            label: $LL.richTextInsertMath(),
            choose: () => editor?.setCodeBlock(MATH_LANGUAGE, MATH_STARTER),
          },
        ]),
    ...(fullPage && onWorkItems && !current.inTable
      ? [
          {
            id: 'work-items',
            keyword: 'items',
            label: $LL.richTextInsertWorkItems(),
            choose: chooseWorkItems,
          },
        ]
      : []),
    ...(fullPage && onEmbed && !current.inTable
      ? [{ id: 'embed', keyword: 'embed', label: $LL.wikiEmbedInsert(), choose: chooseEmbed }]
      : []),
    // a page's own blocks, kept out of a table and of the small editors
    ...(fullPage && !current.inTable
      ? blocks.map(choice => ({
          id: choice.id,
          keyword: choice.keyword,
          label: choice.label,
          choose: () => chooseBlock(choice),
        }))
      : []),
    { id: 'divider', keyword: 'hr', label: $LL.richTextInsertDivider(), choose: () => editor?.insertDivider() },
    // a table can't hold another one
    ...(current.inTable
      ? []
      : [{ id: 'table', keyword: 'table', label: $LL.richTextInsertTable(), choose: () => editor?.insertTable() }]),
    ...(uploadImage
      ? [{ id: 'image', keyword: 'img', label: $LL.richTextInsertImage(), choose: () => (showImage = true) }]
      : []),
    ...(uploadFile
      ? [{ id: 'file', keyword: 'file', label: $LL.richTextAttachFile(), choose: () => filePicker?.click() }]
      : []),
  ]);

  const suggestions = $derived.by((): Suggestion[] => {
    if (dismissed) {
      return [];
    }
    if (itemQuery !== null) {
      return found.map(target => targetSuggestion(target, 'item'));
    }
    if (pageQuery !== null) {
      const query = pageQuery.toLocaleLowerCase();

      return [
        ...pageLinks
          .filter(link => link.title.toLocaleLowerCase().includes(query))
          .slice(0, 8)
          .map(link => ({
            id: link.id,
            label: link.title,
            choose: () => editor?.insertPageLink(link.url, link.title),
          })),
        ...found.map(target => targetSuggestion(target, 'page')),
      ];
    }
    if (mention !== null) {
      const query = mention.toLocaleLowerCase();

      return people
        .filter(person => person.name.toLocaleLowerCase().includes(query))
        .slice(0, 8)
        .map(person => ({
          id: person.id,
          label: person.name,
          choose: () => editor?.insertMention(person.id, person.name),
        }));
    }
    if (command === null) {
      return [];
    }
    const query = command.toLocaleLowerCase();

    return commands
      .filter(
        item => item.keyword.startsWith(query) || item.label.toLocaleLowerCase().replaceAll(' ', '').includes(query),
      )
      .map(item => ({
        ...item,
        choose: () => {
          editor?.removeCommand();
          item.choose();
        },
      }));
  });

  const kindNames = $derived({
    item: $LL.linkKindItem(),
    retro: $LL.linkKindRetro(),
    storyboard: $LL.linkKindStoryboard(),
    game: $LL.linkKindGame(),
  });

  function targetSuggestion(target: LinkTarget, trigger: 'page' | 'item'): Suggestion {
    return {
      id: `${target.kind}-${target.id}`,
      label: `${kindNames[target.kind]} · ${linkTargetText(target)}`,
      choose: () => editor?.insertPageLink(linkTargetPath(target), linkTargetText(target), trigger),
    };
  }

  // asks for the work items, retros, storyboards and games to link to once there is something to look for, which
  // waits for the typing to pause. A # only looks for work items.
  $effect(() => {
    const query = itemQuery ?? pageQuery;
    const kind = itemQuery !== null ? 'item' : undefined;
    if (!findLinks || query === null || query.trim().length < (kind ? 1 : 2)) {
      found = [];
      return;
    }
    const request = ++searched;
    const timer = setTimeout(() => {
      findLinks(query.trim(), kind)
        .then(targets => {
          if (request === searched) {
            found = targets.slice(0, 8);
          }
        })
        // without them the pages are still offered
        .catch(() => (found = []));
    }, 200);

    return () => clearTimeout(timer);
  });

  function track(query: string | null, previous: string | null) {
    if (query !== previous) {
      active = 0;
      // dismissing lasts until the @ or / is left
      if (query === null) {
        dismissed = false;
      }
    }

    return query;
  }

  // the page editor is taller than the screen, so there the suggestions open under the cursor instead of below it all
  let container: HTMLDivElement;
  let list = $state<HTMLUListElement>();
  let listAt = $state({ top: 0, left: 0 });

  $effect(() => {
    // moves with what is typed
    void mention;
    void command;
    void pageQuery;
    void itemQuery;
    void found;
    const selection = window.getSelection();
    if (!fullPage || !list || !selection?.rangeCount) {
      return;
    }
    const cursor = selection.getRangeAt(0).getBoundingClientRect();
    const box = container.getBoundingClientRect();
    listAt = {
      top: cursor.bottom - box.top + 4,
      left: Math.max(0, Math.min(cursor.left - box.left, box.width - list.offsetWidth)),
    };
    const shown = list;
    tick().then(() => shown.scrollIntoView({ block: 'nearest' }));
  });

  function handleSuggestionKey(key: MentionKey): boolean {
    if (suggestions.length === 0) {
      return false;
    }
    if (key === 'Escape') {
      dismissed = true;
    } else if (key === 'ArrowDown' || key === 'ArrowUp') {
      active = (active + (key === 'ArrowDown' ? 1 : suggestions.length - 1)) % suggestions.length;
      document.getElementById(`${listId}-${suggestions[active].id}`)?.scrollIntoView({ block: 'nearest' });
    } else {
      suggestions[active].choose();
    }

    return true;
  }

  let root = $state<HTMLDivElement>()!;
  let editor: ReturnType<typeof createRichTextEditor> | undefined;
  let cursors = $state<HTMLElement>();
  let current = $state<RichTextState>({
    blockType: 'paragraph',
    codeLanguage: '',
    codeText: '',
    formats: {},
    inLink: false,
    inTable: false,
    selected: false,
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
    onBusy(uploads + fileUploads > 0);
  }

  let filePicker = $state<HTMLInputElement>();
  let fileUploads = $state(0);

  async function addFiles(files: File[]) {
    if (!uploadFile || !files.length) {
      return;
    }
    fileUploads += files.length;
    onBusy(true);
    for (const file of files) {
      try {
        const stored = await uploadFile(file);
        editor?.insertFile(stored.url, stored.name);
      } catch {
        // whoever uploads reports why it failed
      }
      fileUploads -= 1;
    }
    onBusy(uploads + fileUploads > 0);
  }

  // images go into the text where they can, anything else is linked to
  function takeFiles(files: File[]) {
    const images = uploadImage ? files.filter(file => file.type.startsWith('image/')) : [];
    const others = uploadFile ? files.filter(file => !images.includes(file)) : [];
    if (images.length) {
      addImages(images);
    }
    addFiles(others);

    return images.length + others.length > 0;
  }

  function chooseFiles(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])];
    input.value = '';
    addFiles(files);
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

  // the image whose size and caption are being set
  let picked = $state<{ key: string; width: string; caption: string } | null>(null);
  const IMAGE_WIDTHS = ['25%', '50%', '75%', '100%'];

  function pickImage(event: MouseEvent) {
    picked = fullPage ? (editor?.imageAt(event.target as Element) ?? null) : null;
  }

  function changeImage(change: Partial<{ width: string; caption: string }>) {
    if (picked) {
      picked = { ...picked, ...change };
      editor?.setImage(picked.key, { width: picked.width, caption: picked.caption });
    }
  }

  // Enter would submit the form around the editor, and Escape would close its modal
  function handleCaptionKey(event: KeyboardEvent) {
    if (event.key === 'Enter' || event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      picked = null;
      editor?.focus();
    }
  }

  function handleBlockKey(event: KeyboardEvent) {
    if (fullPage && event.altKey && event.shiftKey && (event.key === 'ArrowUp' || event.key === 'ArrowDown')) {
      event.preventDefault();
      event.stopPropagation();
      editor?.nudgeBlock(event.key === 'ArrowUp' ? -1 : 1);
    }
  }

  const focusOnMount = (node: HTMLInputElement) => node.focus();

  // a link in what is being written is to be edited, following it would leave the page
  function keepLinksShut(event: MouseEvent) {
    if ((event.target as HTMLElement).closest('a')) {
      event.preventDefault();
    }
  }

  onMount(() => {
    editor = createRichTextEditor(root, {
      content: untrack(() => content),
      collab: untrack(() => collab),
      formattingOnly: untrack(() => formattingOnly),
      cursors,
      onChange: html => onChange(html),
      onState: state => (current = state),
      onFiles: takeFiles,
      onPasteLink: link => !!onEmbed && !current.inTable && embeddableLink(link) !== null,
      onMention: query => (mention = track(query, mention)),
      onCommand: query => (command = track(formattingOnly ? null : query, command)),
      onPageLink: query => (pageQuery = track(query, pageQuery)),
      onItemLink: query => (itemQuery = track(query, itemQuery)),
      onMentionKey: handleSuggestionKey,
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

  // over what is selected in the page editor, whose own toolbar can be a long way from it
  const selectionTools = $derived(
    toggles.filter(toggle => ['bold', 'italic', 'underline', 'strikethrough', 'link'].includes(toggle.name)),
  );
  let toolbar: HTMLDivElement;
  let bar = $state<HTMLDivElement>();
  let barAt = $state({ top: 0, left: 0 });
  // the bar waits for a selection being dragged out to be finished, so as not to get in its way
  let selecting = $state(false);
  let focused = $state(false);
  // code takes no formatting
  const showBar = $derived(
    fullPage && focused && !selecting && current.selected && current.blockType !== 'code' && linkUrl === null,
  );

  $effect(() => {
    // moves with the selection
    void current;
    const selection = window.getSelection();
    if (!bar || !selection?.rangeCount) {
      return;
    }
    const range = selection.getRangeAt(0).getBoundingClientRect();
    const box = container.getBoundingClientRect();
    const gap = 6;
    // below the selection where above it would be behind the toolbar
    const fits = range.top - bar.offsetHeight - gap > toolbar.getBoundingClientRect().bottom;
    barAt = {
      top: (fits ? range.top - bar.offsetHeight - gap : range.bottom + gap) - box.top,
      left: Math.max(0, Math.min(range.left + range.width / 2 - bar.offsetWidth / 2 - box.left, box.width - bar.offsetWidth)),
    };
  });

  function handleFocusOut(event: FocusEvent) {
    focused = container.contains(event.relatedTarget as Node | null);
  }

  const buttonClass =
    'rounded p-1.5 hover:bg-gray-200 dark:hover:bg-gray-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500';
</script>

<svelte:window onpointerup={() => (selecting = false)} onpointercancel={() => (selecting = false)} />

<div
  bind:this={container}
  onfocusin={() => (focused = true)}
  onfocusout={handleFocusOut}
  class="relative bg-white text-gray-900 focus-within:ring-2 focus-within:ring-purple-500 dark:bg-gray-900 dark:text-gray-100 {flush
    ? 'focus-within:ring-inset'
    : 'rounded-lg border border-gray-300 dark:border-gray-600'}"
>
  <div
    bind:this={toolbar}
    class="flex flex-wrap items-center gap-1 border-b border-gray-300 p-1 dark:border-gray-600 {fullPage
      ? 'sticky top-0 z-10 rounded-t-lg bg-white dark:bg-gray-900'
      : ''}"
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
      {#each headings as tag, index (tag)}
        <option value={tag}>{$LL.richTextHeadingLevel({ level: index + 1 })}</option>
      {/each}
      <option value="quote">{$LL.richTextQuote()}</option>
      <!-- offered for wiki pages, and named wherever one has been pasted -->
      {#if fullPage || current.blockType.startsWith('callout-')}
        {#each callouts as callout (callout.type)}
          <option value={callout.type}>{callout.label}</option>
        {/each}
      {/if}
      {#if !formattingOnly}
        <option value="code">{$LL.richTextCode()}</option>
      {/if}
    </select>

    {#each toggles.filter(toggle => !formattingOnly || toggle.name !== 'check') as toggle (toggle.name)}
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

    {#each formattingOnly ? [] : colorPickers as picker (picker.property)}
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
    {#if !formattingOnly}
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
    <button
      type="button"
      class={buttonClass}
      aria-label={$LL.richTextInsertDivider()}
      title={$LL.richTextInsertDivider()}
      onclick={() => editor?.insertDivider()}
    >
      <Minus class="h-4 w-4" aria-hidden="true" />
    </button>
    {/if}

    {#if fullPage}
      <button
        type="button"
        class="{buttonClass} disabled:cursor-not-allowed disabled:opacity-40"
        aria-label={$LL.richTextInsertToggle()}
        title={$LL.richTextInsertToggle()}
        disabled={current.inTable}
        onclick={() => editor?.insertToggle()}
      >
        <ListCollapse class="h-4 w-4" aria-hidden="true" />
      </button>
      <select
        class="rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm disabled:cursor-not-allowed disabled:opacity-40 dark:border-gray-600 dark:bg-gray-900"
        aria-label={$LL.wikiBlockInsert()}
        disabled={current.inTable}
        value=""
        data-testid="rich-text-insert-block"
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
        {@const editing = current.blockType === 'code' && current.codeLanguage === 'work-items'}
        <button
          type="button"
          class="{buttonClass} disabled:cursor-not-allowed disabled:opacity-40 {editing
            ? 'bg-indigo-100 dark:bg-indigo-900'
            : ''}"
          aria-label={editing ? $LL.wikiItemsEdit() : $LL.richTextInsertWorkItems()}
          title={editing ? $LL.wikiItemsEdit() : $LL.richTextInsertWorkItems()}
          disabled={current.inTable}
          data-testid="rich-text-insert-work-items"
          onclick={chooseWorkItems}
        >
          <TableProperties class="h-4 w-4" aria-hidden="true" />
        </button>
      {/if}
      {#if onEmbed}
        <button
          type="button"
          class="{buttonClass} disabled:cursor-not-allowed disabled:opacity-40"
          aria-label={$LL.wikiEmbedInsert()}
          title={$LL.wikiEmbedInsert()}
          disabled={current.inTable}
          data-testid="rich-text-insert-embed"
          onclick={chooseEmbed}
        >
          <SquarePlay class="h-4 w-4" aria-hidden="true" />
        </button>
      {/if}
    {/if}

    {#if current.blockType === 'code'}
      <select
        class="rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm dark:border-gray-600 dark:bg-gray-900"
        aria-label={$LL.richTextCodeLanguage()}
        value={current.codeLanguage}
        onchange={event => editor?.setCodeLanguage(event.currentTarget.value)}
      >
        <option value="">{$LL.richTextPlainText()}</option>
        {#each Object.entries(CODE_LANGUAGES) as [value, name] (value)}
          <option {value}>{name}</option>
        {/each}
        <!-- one written as Markdown can name any language -->
        {#if current.codeLanguage && !CODE_LANGUAGES[current.codeLanguage]}
          <option value={current.codeLanguage}>{current.codeLanguage}</option>
        {/if}
      </select>
    {/if}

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

    {#if uploadFile}
      <button
        type="button"
        class={buttonClass}
        aria-label={$LL.richTextAttachFile()}
        title={$LL.richTextAttachFile()}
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
        onchange={chooseFiles}
      />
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

    {#if fileUploads > 0}
      <div class="w-full px-2 text-sm text-gray-500 dark:text-gray-400" role="status">
        {$LL.richTextFileUploading()}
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

    {#if picked}
      <div class="flex w-full flex-wrap items-center gap-2 p-1" role="group" aria-label={$LL.richTextImage()}>
        <select
          class="rounded border border-gray-300 bg-white py-1 pe-8 ps-2 text-sm dark:border-gray-600 dark:bg-gray-900"
          aria-label={$LL.richTextImageWidth()}
          value={picked.width}
          onchange={event => changeImage({ width: event.currentTarget.value })}
        >
          <option value="">{$LL.richTextImageWidthOriginal()}</option>
          {#each IMAGE_WIDTHS as width (width)}
            <option value={width}>{width}</option>
          {/each}
          <!-- one sized some other way keeps it until another is chosen -->
          {#if picked.width && !IMAGE_WIDTHS.includes(picked.width)}
            <option value={picked.width}>{picked.width}</option>
          {/if}
        </select>
        <input
          type="text"
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-2 py-1 text-sm dark:border-gray-600 dark:bg-gray-900"
          aria-label={$LL.richTextImageCaption()}
          placeholder={$LL.richTextImageCaption()}
          value={picked.caption}
          oninput={event => changeImage({ caption: event.currentTarget.value })}
          onkeydown={handleCaptionKey}
        />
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

  <!-- the gutter for the block grip is out here, as Lexical rewrites the editor's own style -->
  <div class="relative" style="position: relative; padding-inline-start: {fullPage ? '1.75rem' : '0'}">
    {#if current.empty}
      <div class="pointer-events-none absolute {fullPage ? 'start-8' : 'start-3'} top-2 text-gray-400" aria-hidden="true">{label}</div>
    {/if}
    <div
      bind:this={root}
      onclickcapture={keepLinksShut}
      onkeydowncapture={handleBlockKey}
      onclick={pickImage}
      onkeydown={() => (picked = null)}
      onpointerdown={() => (selecting = true)}
      {id}
      class="rich-text break-words py-2 pe-3 focus:outline-none {fullPage
        ? 'min-h-[50vh] ps-1'
        : 'max-h-96 min-h-32 overflow-y-auto ps-3'}"
      contenteditable="true"
      role="textbox"
      tabindex="0"
      aria-label={label}
      aria-multiline="true"
      aria-controls={suggestions.length ? listId : undefined}
      aria-activedescendant={suggestions.length ? `${listId}-${suggestions[active]?.id}` : undefined}
    ></div>
    {#if collab}
      <!-- others' cursors, which Lexical places from here -->
      <div bind:this={cursors} aria-hidden="true"></div>
    {/if}
    {#if fullPage}
      <BlockHandle {root} onMove={(from, to) => editor?.moveBlock(from, to)} />
    {/if}
  </div>

  {#if current.codeText}
    <DrawnPreview language={current.codeLanguage} source={current.codeText} />
  {/if}

  {#if showBar}
    <div
      bind:this={bar}
      class="z-[5] flex gap-1 rounded-lg border border-gray-300 bg-white p-1 shadow-lg dark:border-gray-600 dark:bg-gray-800"
      style="position: absolute; width: max-content; top: {barAt.top}px; left: {barAt.left}px"
      role="toolbar"
      aria-label={$LL.richTextSelectionToolbar()}
    >
      {#each selectionTools as toggle (toggle.name)}
        {@const Icon = toggle.icon}
        <!-- pressing one must leave the selection as it is. The keyboard has the toolbar above and the usual keys -->
        <button
          type="button"
          tabindex="-1"
          class="{buttonClass} {toggle.pressed ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
          aria-label={toggle.label}
          aria-pressed={toggle.pressed ? 'true' : 'false'}
          title={toggle.label}
          onmousedown={event => event.preventDefault()}
          onclick={toggle.click}
        >
          <Icon class="h-4 w-4" aria-hidden="true" />
        </button>
      {/each}
    </div>
  {/if}

  {#if blockDialog}
    <WikiBlockDialog
      kind={blockDialog.kind}
      existing={blockDialog.existing}
      labels={labelNames}
      pages={pageLinks.filter(link => !link.linkOnly)}
      {findDiagrams}
      {findSketchboards}
      onApply={text => {
        if (isParagraphDialog(blockDialog!.kind)) {
          editor?.setParagraphBlock(paragraphPrefix(blockDialog!.kind), text);
        } else {
          editor?.setInlineBlock(text);
        }
        blockDialog = null;
      }}
      onClose={() => {
        blockDialog = null;
        editor?.focus();
      }}
    />
  {/if}
  {#if suggestions.length}
    <ul
      bind:this={list}
      id={listId}
      role="listbox"
      aria-label={pageQuery !== null || itemQuery !== null
        ? $LL.richTextPageLink()
        : mention !== null
          ? $LL.richTextMention()
          : $LL.richTextCommands()}
      class="max-h-48 overflow-y-auto border-gray-300 dark:border-gray-600 {fullPage
        ? 'absolute z-20 w-64 max-w-full rounded-lg border bg-white shadow-lg dark:bg-gray-900'
        : 'border-t'}"
      style={fullPage ? `top: ${listAt.top}px; left: ${listAt.left}px` : undefined}
    >
      {#each suggestions as suggestion, index (suggestion.id)}
        <!-- the keyboard works through the editor above, which keeps the focus -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <li
          id="{listId}-{suggestion.id}"
          role="option"
          aria-selected={index === active}
          class="cursor-pointer px-3 py-1.5 {index === active ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
          onmousedown={event => event.preventDefault()}
          onmouseenter={() => (active = index)}
          onclick={suggestion.choose}
        >
          {suggestion.label}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  /* Tailwind resets the styles of what is typed */
  .rich-text :global(:is(h1, h2, h3, h4, h5, h6)) {
    font-weight: 600;
  }
  .rich-text :global(h1) {
    font-size: 1.875rem;
  }
  .rich-text :global(h2) {
    font-size: 1.5rem;
  }
  .rich-text :global(h3) {
    font-size: 1.25rem;
  }
  .rich-text :global(h4) {
    font-size: 1.125rem;
  }
  .rich-text :global(h6) {
    color: #6b7280;
  }
  .rich-text :global(ul) {
    list-style: disc;
    padding-inline-start: 1.5rem;
  }
  .rich-text :global(ol) {
    list-style: decimal;
    padding-inline-start: 1.5rem;
  }
  .rich-text :global(blockquote:not([data-callout])) {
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
  /* an empty cell would collapse while it is being typed in */
  .rich-text :global(th),
  .rich-text :global(td) {
    min-width: 4rem;
  }
  .rich-text :global(a) {
    color: #2563eb;
    text-decoration: underline;
  }
</style>
