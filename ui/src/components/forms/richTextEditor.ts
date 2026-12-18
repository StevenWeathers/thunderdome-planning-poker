// Lexical's $ functions live here because Svelte reserves the prefix in components
import {
  $createLineBreakNode,
  $createParagraphNode,
  $createTextNode,
  $getNearestNodeFromDOMNode,
  $getNodeByKey,
  $getRoot,
  $isRootNode,
  $getSelection,
  $insertNodes,
  $setSelection,
  $isElementNode,
  $isParagraphNode,
  $isRangeSelection,
  $isRootOrShadowRoot,
  SKIP_DOM_SELECTION_TAG,
  $isTextNode,
  FORMAT_TEXT_COMMAND,
  INDENT_CONTENT_COMMAND,
  OUTDENT_CONTENT_COMMAND,
  REDO_COMMAND,
  UNDO_COMMAND,
  COMMAND_PRIORITY_HIGH,
  COMMAND_PRIORITY_LOW,
  PASTE_COMMAND,
  KEY_ARROW_DOWN_COMMAND,
  KEY_ARROW_UP_COMMAND,
  KEY_ENTER_COMMAND,
  KEY_ESCAPE_COMMAND,
  KEY_TAB_COMMAND,
  configExtension,
  defineExtension,
  type LexicalNode,
  type TextNode,
} from 'lexical';
import {
  $createHorizontalRuleNode,
  buildEditorFromExtensions,
  HorizontalRuleExtension,
  HorizontalRuleNode,
  INSERT_HORIZONTAL_RULE_COMMAND,
} from '@lexical/extension';
import {
  $createHeadingNode,
  $createQuoteNode,
  $isHeadingNode,
  HeadingNode,
  $isQuoteNode,
  DRAG_DROP_PASTE,
  RichTextExtension,
} from '@lexical/rich-text';
import { $createCalloutNode, $isCalloutNode, CalloutImportRule, CalloutNode, type CalloutKind } from './calloutNode';
import { inlineAt } from '../wiki/wikiBlocks';
import {
  $createDetailsNode,
  $createSummaryNode,
  $isDetailsNode,
  $isSummaryNode,
  DetailsImportRule,
  DetailsNode,
  SummaryImportRule,
  SummaryNode,
} from './detailsNode';
import { $createImageNode, $isImageNode, ImageImportRule, ImageNode, type ImageLook } from './imageNode';
import { QuillBlockImportRule, QuillListImportRule } from './quillImport';
import { $createMentionNode, $isMentionNode, MentionImportRule, MentionNode } from './mentionNode';
import { HistoryExtension } from '@lexical/history';
import {
  $createListNode,
  $isListItemNode,
  $isListNode,
  CheckListExtension,
  INSERT_CHECK_LIST_COMMAND,
  INSERT_ORDERED_LIST_COMMAND,
  INSERT_UNORDERED_LIST_COMMAND,
  ListExtension,
  REMOVE_LIST_COMMAND,
} from '@lexical/list';
import {
  CHECK_LIST,
  ELEMENT_TRANSFORMERS,
  LINK,
  MULTILINE_ELEMENT_TRANSFORMERS,
  TEXT_FORMAT_TRANSFORMERS,
  HIGHLIGHT,
  registerMarkdownShortcuts,
  type ElementTransformer,
  type Transformer,
} from '@lexical/markdown';
import { $createLinkNode, $isLinkNode, LinkExtension, TOGGLE_LINK_COMMAND } from '@lexical/link';
import { $createCodeNode, $isCodeNode, CodeExtension } from '@lexical/code-core';
import { CodePrismExtension, normalizeCodeLanguage, PrismTokenizer } from '@lexical/code-prism';
import './codeHighlight';
import { DRAWN_LANGUAGES } from './drawnLanguages';
import { ClipboardDOMImportExtension } from '@lexical/clipboard';
import {
  $deleteTableColumnAtSelection,
  $deleteTableRowAtSelection,
  $findTableNode,
  $isTableSelection,
  $insertTableColumnAtSelection,
  $insertTableRowAtSelection,
  INSERT_TABLE_COMMAND,
  TableExtension,
} from '@lexical/table';
import {
  $generateHtmlFromNodes,
  $generateNodesFromDOMViaExtension,
  DOMImportExtension,
  defineImportRule,
  sel,
} from '@lexical/html';
import { $getSelectionStyleValueForProperty, $patchStyleText, $setBlocksType } from '@lexical/selection';

export type TextStyle = 'bold' | 'italic' | 'underline' | 'strikethrough' | 'subscript' | 'superscript';
export type ListType = 'bullet' | 'number' | 'check';
export type HeadingType = 'h1' | 'h2' | 'h3' | 'h4' | 'h5' | 'h6';
export type BlockType = 'paragraph' | HeadingType | 'quote' | `callout-${CalloutKind}` | 'code';
export type TableChange = 'insertRow' | 'insertColumn' | 'deleteRow' | 'deleteColumn' | 'deleteTable';

/** what the toolbar and placeholder reflect */
export type RichTextState = {
  blockType: BlockType | ListType;
  /** the language of the code block at the cursor, empty for plain text or outside one */
  codeLanguage: string;
  /** the source of the diagram or equation at the cursor, empty for any other block */
  codeText: string;
  formats: Partial<Record<TextStyle, boolean>>;
  inLink: boolean;
  inTable: boolean;
  /** whether some text is selected */
  selected: boolean;
  /** the selection's colors, empty for none or a mix */
  colors: Record<ColorProperty, string>;
  empty: boolean;
};

export type ColorProperty = 'color' | 'background-color';

const COLOR_PROPERTIES: ColorProperty[] = ['color', 'background-color'];

// written as the browser reports them, so a saved color is recognized again. The text colors are readable on light
// and dark backgrounds, and the highlights let the text color through.
export const TEXT_COLORS = {
  red: 'rgb(220, 38, 38)',
  orange: 'rgb(234, 88, 12)',
  green: 'rgb(22, 163, 74)',
  blue: 'rgb(59, 130, 246)',
  purple: 'rgb(147, 51, 234)',
} as const;
export const HIGHLIGHT_COLORS = {
  yellow: 'rgba(250, 204, 21, 0.4)',
  green: 'rgba(34, 197, 94, 0.3)',
  blue: 'rgba(59, 130, 246, 0.3)',
  pink: 'rgba(236, 72, 153, 0.3)',
} as const;

// web and mail addresses, and paths within this app. A path starting // or /\ would leave it.
export const LINK_PATTERN = /^(https?:\/\/|mailto:|\/(?![/\\])\S*$)/i;

// an @ starting a word, and what has been typed of a name after it
const MENTION_PATTERN = /(^|[\s(])@([^@\n]{0,30})$/;

// a / starting a word, and what has been typed of a command after it
const COMMAND_PATTERN = /(^|\s)\/([^\s/]{0,20})$/;

// [[ and what has been typed of a page's title after it
const PAGE_PATTERN = /(^|[^[])\[\[([^[\]\n]{0,60})$/;

// a # starting a word, and what has been typed of a work item's key or title after it
const ITEM_PATTERN = /(^|\s)#([^\s#]{1,40})$/;

export type MentionKey = 'ArrowDown' | 'ArrowUp' | 'Enter' | 'Tab' | 'Escape';

interface Options {
  /** typing Markdown only formats text */
  formattingOnly?: boolean;
  /** others writing the same page, content then only starts their document */
  collab?: Collaboration;
  cursors?: HTMLElement;
  content: string;
  /** receives the HTML after each change, empty when nothing is written */
  onChange: (html: string) => void;
  onState: (state: RichTextState) => void;
  /** offered the files pasted or dropped into the editor, returns whether it took any */
  onFiles?: (files: File[]) => boolean;
  /** offered a link pasted into a paragraph of its own that is empty, returns whether to make it an embed */
  onPasteLink?: (link: string) => boolean;
  /** receives what follows an @ at the cursor, null when there is none */
  onMention?: (query: string | null) => void;
  /** receives what follows a / at the cursor, null when there is none */
  onCommand?: (query: string | null) => void;
  /** receives what follows a [[ at the cursor, null when there is none */
  onPageLink?: (query: string | null) => void;
  /** receives what follows a # at the cursor, null when there is none */
  onItemLink?: (query: string | null) => void;
  /** offered the keys that move through suggestions, returns whether it used one */
  onMentionKey?: (key: MentionKey) => boolean;
}

/** the @ or / being typed at the cursor, never inside code */
function $triggerAtCursor(pattern: RegExp) {
  const selection = $getSelection();
  if (!$isRangeSelection(selection) || !selection.isCollapsed() || selection.anchor.type !== 'text') {
    return null;
  }
  const node = selection.anchor.getNode();
  if (!$isTextNode(node) || $isMentionNode(node) || $isCodeNode(node.getParent()) || node.hasFormat('code')) {
    return null;
  }
  const end = selection.anchor.offset;
  const match = pattern.exec(node.getTextContent().slice(0, end));
  if (!match) {
    return null;
  }

  return { node, start: match.index + match[1].length, end, query: match[2] };
}

const LIST_COMMANDS = {
  bullet: INSERT_UNORDERED_LIST_COMMAND,
  number: INSERT_ORDERED_LIST_COMMAND,
  check: INSERT_CHECK_LIST_COMMAND,
};

const DIVIDER_SHORTCUT: ElementTransformer = {
  dependencies: [HorizontalRuleNode],
  export: () => null,
  regExp: /^(---|\*\*\*|___)\s$/,
  replace: parent => {
    const divider = $createHorizontalRuleNode();
    // there has to be somewhere to carry on typing
    if (parent.getNextSibling()) {
      parent.replace(divider);
    } else {
      parent.insertBefore(divider);
    }
    divider.selectNext();
  },
  type: 'element',
};

// typing Markdown formats the text, which is never read back as Markdown. The checklist goes first so that
// '- [ ] ' is not taken for a bullet, and highlight is left out as the sanitizer would drop its element.
const MARKDOWN_SHORTCUTS: Transformer[] = [
  DIVIDER_SHORTCUT,
  CHECK_LIST,
  ...ELEMENT_TRANSFORMERS,
  ...MULTILINE_ELEMENT_TRANSFORMERS,
  ...TEXT_FORMAT_TRANSFORMERS.filter(transformer => transformer !== HIGHLIGHT),
  LINK,
];

// what is left where only text formatting is offered
const FORMATTING_SHORTCUTS = MARKDOWN_SHORTCUTS.filter(
  transformer =>
    transformer !== DIVIDER_SHORTCUT &&
    transformer !== CHECK_LIST &&
    !(MULTILINE_ELEMENT_TRANSFORMERS as Transformer[]).includes(transformer),
);

// '- ' has already made a bullet by the time '[ ] ' is typed, which the Markdown shortcuts only read at the start of a block
const CHECKBOX_PREFIX = /^\[( |x)?\]\s/i;

function $bulletToCheckItem(node: TextNode) {
  const match = CHECKBOX_PREFIX.exec(node.getTextContent());
  const item = node.getParent();
  if (!match || !$isListItemNode(item) || item.getFirstChild() !== node) {
    return;
  }
  const list = item.getParent();
  if (!$isListNode(list) || list.getListType() !== 'bullet' || !$isRootNode(list.getParent())) {
    return;
  }

  node.spliceText(0, match[0].length, '', true);
  if (item.getPreviousSibling() === null) {
    list.setListType('check');
  } else {
    // the items above stay bullets
    const checks = $createListNode('check');
    checks.append(item, ...item.getNextSiblings());
    list.insertAfter(checks);
  }
  item.setChecked(match[1]?.toLowerCase() === 'x');
}

function $importContent(html: string) {
  if (html === '') {
    $getRoot().append($createParagraphNode());
    return;
  }
  const dom = new DOMParser().parseFromString(html, 'text/html');
  $getRoot().clear().select();
  $insertNodes($generateNodesFromDOMViaExtension(dom));
  // a selection left behind would move the cursor here once the editor appears, from wherever someone is typing
  $setSelection(null);
}

const DividerImportRule = defineImportRule({
  name: 'thunderdome/divider',
  match: sel.tag('hr'),
  $import: () => [$createHorizontalRuleNode()],
});

// Highlighted code is saved as its text alone, a tag around each word would make it many times the size. The view
// of it colors it again from the language.
function plainCode(html: string) {
  if (!html.includes('<pre')) {
    return html;
  }
  const dom = new DOMParser().parseFromString(html, 'text/html');
  dom.querySelectorAll('pre').forEach(block => {
    block.querySelectorAll('br').forEach(line => line.replaceWith('\n'));
    const text = block.textContent ?? '';
    // reading HTML drops a line break that opens a pre
    block.textContent = text.startsWith('\n') ? `\n${text}` : text;
    ['data-highlight-language', 'data-gutter', 'data-theme'].forEach(name => block.removeAttribute(name));
  });

  return dom.body.innerHTML;
}

// Prism's names for the parts of code, which richContent.css colors
const CODE_THEME = Object.fromEntries(
  [
    'atrule',
    'attr',
    'boolean',
    'builtin',
    'cdata',
    'char',
    'class',
    'class-name',
    'comment',
    'constant',
    'deleted',
    'doctype',
    'entity',
    'function',
    'important',
    'inserted',
    'keyword',
    'namespace',
    'number',
    'operator',
    'prolog',
    'property',
    'punctuation',
    'regex',
    'selector',
    'string',
    'symbol',
    'tag',
    'url',
    'variable',
  ].map(name => [name, `token ${name === 'attr' ? 'attr-name' : name}`]),
);

function $isEmpty() {
  const root = $getRoot();

  const first = root.getFirstChild();

  // an image has no text, so the paragraph's children are what count
  return root.getChildrenSize() <= 1 && $isParagraphNode(first) && first.getChildrenSize() === 0;
}

function $readSelection(): Omit<RichTextState, 'empty'> {
  const state: Omit<RichTextState, 'empty'> = {
    blockType: 'paragraph',
    codeLanguage: '',
    codeText: '',
    formats: {},
    inLink: false,
    inTable: false,
    selected: false,
    colors: { color: '', 'background-color': '' },
  };
  const selection = $getSelection();
  // several selected cells are a selection of their own
  if ($isTableSelection(selection)) {
    state.inTable = true;
  }
  if (!$isRangeSelection(selection)) {
    return state;
  }
  state.selected = !selection.isCollapsed() && selection.getTextContent().trim() !== '';
  state.formats = {
    bold: selection.hasFormat('bold'),
    italic: selection.hasFormat('italic'),
    underline: selection.hasFormat('underline'),
    strikethrough: selection.hasFormat('strikethrough'),
    subscript: selection.hasFormat('subscript'),
    superscript: selection.hasFormat('superscript'),
  };
  for (const property of COLOR_PROPERTIES) {
    state.colors[property] = $getSelectionStyleValueForProperty(selection, property, '');
  }

  const anchor = selection.anchor.getNode();
  const lineage = [anchor, ...anchor.getParents()];
  state.inLink = lineage.some($isLinkNode);
  state.inTable = $findTableNode(anchor) !== null;

  // a nested list takes the style of the list closest to the cursor
  const list = lineage.find($isListNode);
  const heading = lineage.find($isHeadingNode);
  if (list) {
    const listType = list.getListType();
    state.blockType = listType === 'number' || listType === 'check' ? listType : 'bullet';
  } else if (heading) {
    state.blockType = heading.getTag();
  } else if (lineage.some($isQuoteNode)) {
    const callout = lineage.find($isCalloutNode);
    state.blockType = callout ? `callout-${callout.getKind()}` : 'quote';
  } else {
    const code = lineage.find($isCodeNode);
    if (code) {
      state.blockType = 'code';
      state.codeLanguage = normalizeCodeLanguage(code.getLanguage() ?? '');
      // what a diagram or an equation is drawn from
      state.codeText = DRAWN_LANGUAGES.includes(state.codeLanguage) ? code.getTextContent() : '';
    }
  }

  return state;
}

/** fills the code block of the language the cursor is in, or puts one with the text where the cursor is */
function $setCodeBlock(language: string, text: string) {
  const selection = $getSelection();
  // with no cursor, as when the page was never clicked in, the block goes at the end
  const anchor = $isRangeSelection(selection) ? selection.anchor.getNode() : null;
  let code = anchor ? [anchor, ...anchor.getParents()].find($isCodeNode) : undefined;
  if (code?.getLanguage() !== language) {
    const made = $createCodeNode(language);
    let block: LexicalNode | null = anchor;
    let parent = block?.getParent() ?? null;
    while (block && parent && !$isRootOrShadowRoot(parent)) {
      block = parent;
      parent = block.getParent();
    }
    if (!block || $isRootOrShadowRoot(block)) {
      $getRoot().append(made);
    } else if ($isParagraphNode(block) && block.getChildrenSize() === 0) {
      block.replace(made);
    } else {
      block.insertAfter(made);
    }
    code = made;
  }
  code.clear();
  text.split('\n').forEach((line, index) => {
    if (index) {
      code.append($createLineBreakNode());
    }
    code.append($createTextNode(line));
  });
  code.select(0, 0);
}

function $inSummary(node: LexicalNode) {
  return $isSummaryNode(node) || node.getParents().some($isSummaryNode);
}

function $addStyle(node: LexicalNode, style: string) {
  if ($isTextNode(node)) {
    // a style set closer to the text comes last, so it wins
    node.setStyle(style + node.getStyle());
  } else if ($isElementNode(node)) {
    node.getChildren().forEach(child => $addStyle(child, style));
  }
}

// Lexical drops inline styles when reading HTML, which would lose the colors on the next save
const KeepColorsRule = defineImportRule({
  name: 'thunderdome/keep-colors',
  match: sel.tag('a', 'b', 'em', 'i', 's', 'span', 'strong', 'sub', 'sup', 'u'),
  $import: (_context, element, $next) => {
    const nodes = $next();
    const style = COLOR_PROPERTIES.map(property => {
      const value = element.style.getPropertyValue(property);
      return value ? `${property}: ${value};` : '';
    }).join('');
    if (style) {
      nodes.forEach(node => $addStyle(node, style));
    }

    return nodes;
  },
});

/** binds an editor to a document that others are writing too */
export interface Collaboration {
  /**
   * attach binds the editor, which starts empty. seed makes an editor aside holding what was saved, and cursors is
   * where others' cursors are drawn. Returns what undoes it.
   */
  attach(
    editor: LexicalEditor,
    seed: () => { editor: LexicalEditor; fill: () => void; html: () => string },
    cursors: HTMLElement | null,
  ): () => void;
}

function buildEditor(initial: (() => void) | null, history: boolean) {
  return buildEditorFromExtensions(
    defineExtension({
      name: 'thunderdome/rich-text',
      namespace: 'thunderdome',
      nodes: () => [ImageNode, MentionNode, CalloutNode, DetailsNode, SummaryNode],
      // underline and strikethrough only show in the editor through classes
      theme: {
        text: {
          underline: 'underline',
          strikethrough: 'line-through',
          underlineStrikethrough: '[text-decoration:underline_line-through]',
        },
        // shows which cells are selected
        tableCellSelected: 'bg-indigo-200 dark:bg-indigo-800',
        hrSelected: 'outline outline-2 outline-indigo-500',
        codeHighlight: CODE_THEME,
      },
      dependencies: [
        RichTextExtension,
        ...(history ? [HistoryExtension] : []),
        ListExtension,
        CheckListExtension,
        CodeExtension,
        // a block that names no language stays plain, one saved before languages could be chosen isn't JavaScript
        configExtension(CodePrismExtension, { tokenizer: { ...PrismTokenizer, defaultLanguage: null } }),
        HorizontalRuleExtension,
        // cell colors are dropped by the server
        configExtension(TableExtension, { hasCellBackgroundColor: false }),
        configExtension(LinkExtension, { validateUrl: (url: string) => LINK_PATTERN.test(url) }),
        ClipboardDOMImportExtension,
        configExtension(DOMImportExtension, {
          rules: [
            MentionImportRule,
            CalloutImportRule,
            DetailsImportRule,
            SummaryImportRule,
            KeepColorsRule,
            ImageImportRule,
            DividerImportRule,
            QuillBlockImportRule,
            QuillListImportRule,
          ],
        }),
      ],
      $initialEditorState: initial,
    }),
  );
}

/** attaches a Lexical editor to the element, returning what the toolbar needs */
export function createRichTextEditor(
  root: HTMLElement,
  {
    content,
    onChange,
    onState,
    onFiles,
    onPasteLink,
    onMention,
    onCommand,
    onPageLink,
    onItemLink,
    onMentionKey,
    collab,
    cursors,
    formattingOnly,
  }: Options,
) {
  // a shared page starts empty, its document fills it, and undoing is only of one's own changes there
  const editor = collab ? buildEditor(null, false) : buildEditor(() => $importContent(content), true);
  editor.setRootElement(root);

  const unregister = editor.registerUpdateListener(({ editorState, dirtyElements, dirtyLeaves, tags }) => {
    editorState.read(
      () => {
        const empty = $isEmpty();
        onState({ ...$readSelection(), empty });
        onMention?.($triggerAtCursor(MENTION_PATTERN)?.query ?? null);
        onCommand?.($triggerAtCursor(COMMAND_PATTERN)?.query ?? null);
        onPageLink?.($triggerAtCursor(PAGE_PATTERN)?.query ?? null);
        onItemLink?.($triggerAtCursor(ITEM_PATTERN)?.query ?? null);
        // moving the cursor alone changes nothing
        if (dirtyElements.size > 0 || dirtyLeaves.size > 0) {
          onChange(empty ? '' : plainCode($generateHtmlFromNodes(editor, null)));
        }
      },
      { editor },
    );
    // a node transform would rewrite every saved entry as it opens, so only what was just typed is looked at
    // what others type is theirs to convert
    if (dirtyLeaves.size > 0 && !tags.has('collaboration') && !tags.has('historic')) {
      editor.update(() => {
        dirtyLeaves.forEach(key => {
          const node = $getNodeByKey(key);
          if ($isTextNode(node)) {
            $bulletToCheckItem(node);
          }
        });
      });
    }
  });

  const unregisterShortcuts = registerMarkdownShortcuts(
    editor,
    formattingOnly ? FORMATTING_SHORTCUTS : MARKDOWN_SHORTCUTS,
  );

  const detach = collab?.attach(
    editor,
    () => {
      const aside = buildEditor(null, false);

      return {
        editor: aside,
        fill: () => aside.update(() => $importContent(content), { discrete: true }),
        // as this editor would give it back
        html: () =>
          aside
            .getEditorState()
            .read(() => ($isEmpty() ? '' : plainCode($generateHtmlFromNodes(aside, null))), { editor: aside }),
      };
    },
    cursors ?? null,
  );

  const unregisterFiles = editor.registerCommand(
    DRAG_DROP_PASTE,
    files => onFiles?.(files) ?? false,
    COMMAND_PRIORITY_LOW,
  );

  // a link of a service that can be embedded, pasted where nothing else is written, is put in as the embed. Anywhere
  // else it is pasted as the link it is.
  const unregisterPasteLink = editor.registerCommand(
    PASTE_COMMAND,
    event => {
      const link = (
        typeof ClipboardEvent !== 'undefined' && event instanceof ClipboardEvent
          ? (event.clipboardData?.getData('text/plain') ?? '')
          : ''
      ).trim();
      const selection = $getSelection();
      if (!link || !onPasteLink || !$isRangeSelection(selection) || !selection.isCollapsed()) {
        return false;
      }
      const block = selection.anchor.getNode().getTopLevelElement();
      if (!$isParagraphNode(block) || block.getTextContentSize() > 0 || !onPasteLink(link)) {
        return false;
      }
      event.preventDefault();
      $setCodeBlock('embed', link);

      return true;
    },
    COMMAND_PRIORITY_LOW,
  );

  const mentionKeys = [
    [KEY_ARROW_DOWN_COMMAND, 'ArrowDown'],
    [KEY_ARROW_UP_COMMAND, 'ArrowUp'],
    [KEY_ENTER_COMMAND, 'Enter'],
    [KEY_TAB_COMMAND, 'Tab'],
    [KEY_ESCAPE_COMMAND, 'Escape'],
  ] as const;
  const unregisterKeys = mentionKeys.map(([command, key]) =>
    editor.registerCommand<KeyboardEvent | null>(
      command,
      event => {
        if (!onMentionKey?.(key)) {
          return false;
        }
        // the form and modal around the editor must not act on it too
        event?.preventDefault();
        event?.stopPropagation();

        return true;
      },
      COMMAND_PRIORITY_HIGH,
    ),
  );

  const blocks = {
    paragraph: () => $createParagraphNode(),
    h1: () => $createHeadingNode('h1'),
    h2: () => $createHeadingNode('h2'),
    h3: () => $createHeadingNode('h3'),
    h4: () => $createHeadingNode('h4'),
    h5: () => $createHeadingNode('h5'),
    h6: () => $createHeadingNode('h6'),
    quote: () => $createQuoteNode(),
    'callout-note': () => $createCalloutNode('note'),
    'callout-tip': () => $createCalloutNode('tip'),
    'callout-important': () => $createCalloutNode('important'),
    'callout-warning': () => $createCalloutNode('warning'),
    'callout-caution': () => $createCalloutNode('caution'),
    code: () => $createCodeNode(),
  };

  const tableChanges: Record<TableChange, () => void> = {
    insertRow: () => $insertTableRowAtSelection(true),
    insertColumn: () => $insertTableColumnAtSelection(true),
    deleteRow: () => $deleteTableRowAtSelection(),
    deleteColumn: () => $deleteTableColumnAtSelection(),
    deleteTable: () => {
      const selection = $getSelection();
      if ($isRangeSelection(selection) || $isTableSelection(selection)) {
        $findTableNode(selection.anchor.getNode())?.remove();
      }
    },
  };

  return {
    /** replaces the @ and what follows it at the cursor with a mention of the person */
    insertMention(userId: string, name: string) {
      editor.update(() => {
        const found = $triggerAtCursor(MENTION_PATTERN);
        if (!found) {
          return;
        }
        const { node, start, end } = found;
        const parts = start === 0 ? node.splitText(end) : node.splitText(start, end);
        const mention = $createMentionNode(userId, `@${name}`);
        parts[start === 0 ? 0 : 1].replace(mention);
        const space = $createTextNode(' ');
        mention.insertAfter(space);
        space.select(1, 1);
      });
      editor.focus();
    },
    /**
     * replaces the [[ (or the # of a work item) and what follows it at the cursor with a link, named by its title
     */
    insertPageLink(url: string, title: string, trigger: 'page' | 'item' = 'page') {
      editor.update(() => {
        const found = $triggerAtCursor(trigger === 'item' ? ITEM_PATTERN : PAGE_PATTERN);
        if (!found) {
          return;
        }
        const { node, start, end } = found;
        const parts = start === 0 ? node.splitText(end) : node.splitText(start, end);
        const link = $createLinkNode(url).append($createTextNode(title));
        parts[start === 0 ? 0 : 1].replace(link);
        const space = $createTextNode(' ');
        link.insertAfter(space);
        space.select(1, 1);
      });
      editor.focus();
    },
    /** places an image at the cursor, or at the end when the editor never had it */
    insertImage(src: string, alt: string) {
      editor.update(() => {
        if (!$getSelection()) {
          $getRoot().selectEnd();
        }
        $insertNodes([$createImageNode(src, alt)]);
      });
    },
    /** puts the block at one place before the block now at another, or at the end */
    moveBlock(from: number, to: number) {
      editor.update(() => {
        const blocks = $getRoot().getChildren();
        const block = blocks[from];
        // either side of itself is where it already is
        if (!block || to === from || to === from + 1) {
          return;
        }
        if (to < blocks.length) {
          blocks[to].insertBefore(block);
        } else {
          $getRoot().append(block);
        }
      });
    },
    /** moves the block the cursor is in past the one above (-1) or below (1) it */
    nudgeBlock(by: -1 | 1) {
      editor.update(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          return;
        }
        const block = selection.anchor.getNode().getTopLevelElement();
        const other = by < 0 ? block?.getPreviousSibling() : block?.getNextSibling();
        if (block && other) {
          if (by < 0) {
            other.insertBefore(block);
          } else {
            other.insertAfter(block);
          }
        }
      });
    },
    /** the image shown by the element, if it is one of this editor's */
    imageAt(element: Element): (ImageLook & { key: string }) | null {
      if (element.tagName !== 'IMG') {
        return null;
      }

      return editor.read(() => {
        const node = $getNearestNodeFromDOMNode(element);

        return $isImageNode(node) ? { key: node.getKey(), ...node.getLook() } : null;
      });
    },
    /** resizes and captions an image, leaving the focus with whoever is typing the caption */
    setImage(key: string, look: ImageLook) {
      editor.update(
        () => {
          const node = $getNodeByKey(key);
          if ($isImageNode(node)) {
            node.setLook(look);
          }
        },
        { tag: SKIP_DOM_SELECTION_TAG },
      );
    },
    /** places a link named after a file at the cursor, or at the end when the editor never had it */
    insertFile(url: string, name: string) {
      editor.update(() => {
        if (!$getSelection()) {
          $getRoot().selectEnd();
        }
        const space = $createTextNode(' ');
        $insertNodes([$createLinkNode(url).append($createTextNode(name)), space]);
        space.select(1, 1);
      });
    },
    /** takes out the / and what follows it, before the command chosen is run */
    removeCommand() {
      editor.update(
        () => {
          const found = $triggerAtCursor(COMMAND_PATTERN);
          found?.node.spliceText(found.start, found.end - found.start, '', true);
        },
        { discrete: true },
      );
    },
    /** puts an empty toggle at the cursor, ready for its title */
    insertToggle() {
      editor.update(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          return;
        }
        let block: LexicalNode = selection.anchor.getNode();
        let parent = block.getParent();
        while (parent && !$isRootOrShadowRoot(parent)) {
          block = parent;
          parent = block.getParent();
        }
        // one started from another's title goes after it
        if ($isSummaryNode(block) && $isDetailsNode(parent)) {
          block = parent;
        }
        const details = $createDetailsNode();
        const title = $createSummaryNode();
        details.append(title, $createParagraphNode());
        if ($isParagraphNode(block) && block.getChildrenSize() === 0) {
          block.replace(details);
        } else {
          block.insertAfter(details);
        }
        title.select();
      });
      editor.focus();
    },
    /** the settings written in the table of work items the cursor is in, none when it isn't in one */
    workItemsText(): string | null {
      return editor.getEditorState().read(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          return null;
        }
        const anchor = selection.anchor.getNode();
        const code = [anchor, ...anchor.getParents()].find($isCodeNode);

        return code?.getLanguage() === 'work-items' ? code.getTextContent() : null;
      });
    },
    /** gives the settings to the table of work items the cursor is in, or puts a table with them at the cursor */
    setWorkItems(text: string) {
      editor.update(() => $setCodeBlock('work-items', text));
      editor.focus();
    },
    /** puts a code block of the language, a diagram or an equation, at the cursor, or fills the one the cursor is in */
    setCodeBlock(language: string, text: string) {
      editor.update(() => $setCodeBlock(language, text));
      editor.focus();
    },
    /** puts the lines in as paragraphs of their own after the block at the cursor, or at the end with no cursor */
    insertBlockLines(lines: string[]) {
      editor.update(() => {
        const selection = $getSelection();
        let block: LexicalNode | null = $isRangeSelection(selection) ? selection.anchor.getNode() : null;
        let parent = block?.getParent() ?? null;
        while (block && parent && !$isRootOrShadowRoot(parent)) {
          block = parent;
          parent = block.getParent();
        }
        const made = lines.map(line => {
          const paragraph = $createParagraphNode();
          if (line) {
            paragraph.append($createTextNode(line));
          }

          return paragraph;
        });
        if (!block || $isRootOrShadowRoot(block)) {
          $getRoot().append(...made);
        } else if ($isParagraphNode(block) && block.getChildrenSize() === 0) {
          block.replace(made[0]);
          made.slice(1).reduce<LexicalNode>((after, next) => after.insertAfter(next) && next, made[0]);
        } else {
          made.reduce<LexicalNode>((after, next) => after.insertAfter(next) && next, block);
        }
        made[made.length - 1].selectEnd();
      });
      editor.focus();
    },
    /** the text of the paragraph the cursor is in when it starts with the prefix, as a report or included page does */
    paragraphBlockText(prefix: string): string | null {
      return editor.getEditorState().read(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          return null;
        }
        const block = selection.anchor.getNode().getTopLevelElement();
        const text = $isParagraphNode(block) ? block.getTextContent().trim() : '';

        return text.startsWith(prefix) && text.endsWith('}}') ? text : null;
      });
    },
    /** gives the text to the paragraph the cursor is in when it starts with the prefix, or puts it in as a paragraph */
    setParagraphBlock(prefix: string, text: string) {
      editor.update(() => {
        const selection = $getSelection();
        const block = $isRangeSelection(selection) ? selection.anchor.getNode().getTopLevelElement() : null;
        if ($isParagraphNode(block) && block.getTextContent().trim().startsWith(prefix)) {
          block.clear().append($createTextNode(text));
          block.selectEnd();
          return;
        }
        const paragraph = $createParagraphNode().append($createTextNode(text));
        if (block && !$isRootOrShadowRoot(block)) {
          if ($isParagraphNode(block) && block.getChildrenSize() === 0) {
            block.replace(paragraph);
          } else {
            block.insertAfter(paragraph);
          }
        } else {
          $getRoot().append(paragraph);
        }
        paragraph.selectEnd();
      });
      editor.focus();
    },
    /** the date or status the cursor is in or beside, as it is written, none when it isn't */
    inlineBlockText(): string | null {
      return editor.getEditorState().read(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection) || !selection.isCollapsed()) {
          return null;
        }
        const anchor = selection.anchor;
        const node = anchor.getNode();

        return $isTextNode(node) ? (inlineAt(node.getTextContent(), anchor.offset)?.token ?? null) : null;
      });
    },
    /** puts the text in at the cursor, in place of the date or status there if there is one */
    setInlineBlock(text: string) {
      editor.update(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          $getRoot().selectEnd();
        }
        const now = $getSelection();
        if ($isRangeSelection(now) && now.isCollapsed() && $isTextNode(now.anchor.getNode())) {
          const node = now.anchor.getNode() as TextNode;
          const found = inlineAt(node.getTextContent(), now.anchor.offset);
          if (found) {
            const value = node.getTextContent();
            node.setTextContent(value.slice(0, found.start) + text + value.slice(found.end));
            node.select(found.start + text.length, found.start + text.length);
            return;
          }
        }
        $insertNodes([$createTextNode(text)]);
      });
      editor.focus();
    },
    insertDivider() {
      editor.dispatchCommand(INSERT_HORIZONTAL_RULE_COMMAND, undefined);
      editor.focus();
    },
    /** sets the language of the code block at the cursor, an empty one is plain text */
    setCodeLanguage(language: string) {
      editor.update(() => {
        const selection = $getSelection();
        if (!$isRangeSelection(selection)) {
          return;
        }
        const anchor = selection.anchor.getNode();
        [anchor, ...anchor.getParents()].find($isCodeNode)?.setLanguage(language || undefined);
      });
      editor.focus();
    },
    insertTable() {
      editor.dispatchCommand(INSERT_TABLE_COMMAND, {
        rows: '3',
        columns: '3',
        includeHeaders: { rows: true, columns: false },
      });
      editor.focus();
    },
    changeTable(change: TableChange) {
      editor.update(tableChanges[change]);
      editor.focus();
    },
    /** colors the selected text, an empty value removes the color */
    setColor(property: ColorProperty, value: string) {
      editor.update(() => {
        const selection = $getSelection();
        if ($isRangeSelection(selection) || $isTableSelection(selection)) {
          $patchStyleText(selection, { [property]: value || null });
        }
      });
      editor.focus();
    },
    undo: () => editor.dispatchCommand(UNDO_COMMAND, undefined),
    redo: () => editor.dispatchCommand(REDO_COMMAND, undefined),
    format: (style: TextStyle) => editor.dispatchCommand(FORMAT_TEXT_COMMAND, style),
    indent: () => editor.dispatchCommand(INDENT_CONTENT_COMMAND, undefined),
    outdent: () => editor.dispatchCommand(OUTDENT_CONTENT_COMMAND, undefined),
    setBlock(type: BlockType) {
      editor.update(() => {
        const selection = $getSelection();
        // a toggle's title stays a title
        if ($isRangeSelection(selection) && !selection.getNodes().some(node => $inSummary(node))) {
          $setBlocksType(selection, blocks[type]);
        }
      });
      editor.focus();
    },
    insertList: (type: ListType) => editor.dispatchCommand(LIST_COMMANDS[type], undefined),
    removeList: () => editor.dispatchCommand(REMOVE_LIST_COMMAND, undefined),
    /** links the selection, or removes its link when the URL is null */
    setLink: (url: string | null) => editor.dispatchCommand(TOGGLE_LINK_COMMAND, url),
    focus: () => editor.focus(),
    destroy() {
      detach?.();
      unregister();
      unregisterShortcuts();
      unregisterFiles();
      unregisterPasteLink();
      unregisterKeys.forEach(remove => remove());
      editor.dispose();
    },
  };
}
