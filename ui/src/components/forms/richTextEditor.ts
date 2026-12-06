// Lexical's $ functions live here because Svelte reserves the prefix in components
import {
  $createParagraphNode,
  $createTextNode,
  $getNodeByKey,
  $getRoot,
  $isRootNode,
  $getSelection,
  $insertNodes,
  $isElementNode,
  $isParagraphNode,
  $isRangeSelection,
  $isTextNode,
  FORMAT_TEXT_COMMAND,
  INDENT_CONTENT_COMMAND,
  OUTDENT_CONTENT_COMMAND,
  REDO_COMMAND,
  UNDO_COMMAND,
  COMMAND_PRIORITY_HIGH,
  COMMAND_PRIORITY_LOW,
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
import { buildEditorFromExtensions } from '@lexical/extension';
import {
  $createHeadingNode,
  $createQuoteNode,
  $isHeadingNode,
  HeadingNode,
  $isQuoteNode,
  DRAG_DROP_PASTE,
  RichTextExtension,
} from '@lexical/rich-text';
import { $createImageNode, ImageImportRule, ImageNode } from './imageNode';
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
  HEADING,
  LINK,
  MULTILINE_ELEMENT_TRANSFORMERS,
  TEXT_FORMAT_TRANSFORMERS,
  HIGHLIGHT,
  registerMarkdownShortcuts,
  type ElementTransformer,
  type Transformer,
} from '@lexical/markdown';
import { $isLinkNode, LinkExtension, TOGGLE_LINK_COMMAND } from '@lexical/link';
import { $createCodeNode, $isCodeNode, CodeExtension } from '@lexical/code-core';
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
export type BlockType = 'paragraph' | 'h2' | 'h3' | 'quote' | 'code';
export type TableChange = 'insertRow' | 'insertColumn' | 'deleteRow' | 'deleteColumn' | 'deleteTable';

/** what the toolbar and placeholder reflect */
export type RichTextState = {
  /** other is a block the toolbar can't make, such as a larger heading */
  blockType: BlockType | ListType | 'other';
  formats: Partial<Record<TextStyle, boolean>>;
  inLink: boolean;
  inTable: boolean;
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

export const LINK_PATTERN = /^(https?:\/\/|mailto:)/i;

// an @ starting a word, and what has been typed of a name after it
const MENTION_PATTERN = /(^|[\s(])@([^@\n]{0,30})$/;

export type MentionKey = 'ArrowDown' | 'ArrowUp' | 'Enter' | 'Tab' | 'Escape';

interface Options {
  content: string;
  /** receives the HTML after each change, empty when nothing is written */
  onChange: (html: string) => void;
  onState: (state: RichTextState) => void;
  /** receives image files pasted or dropped into the editor */
  onImageFiles?: (files: File[]) => void;
  /** receives what follows an @ at the cursor, null when there is none */
  onMention?: (query: string | null) => void;
  /** offered the keys that move through suggestions, returns whether it used one */
  onMentionKey?: (key: MentionKey) => boolean;
}

function $mentionAtCursor() {
  const selection = $getSelection();
  if (!$isRangeSelection(selection) || !selection.isCollapsed() || selection.anchor.type !== 'text') {
    return null;
  }
  const node = selection.anchor.getNode();
  if (!$isTextNode(node) || $isMentionNode(node)) {
    return null;
  }
  const end = selection.anchor.offset;
  const match = MENTION_PATTERN.exec(node.getTextContent().slice(0, end));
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

// the editor only offers two heading sizes, so # and ## make the larger one
const HEADING_SHORTCUT: ElementTransformer = {
  dependencies: [HeadingNode],
  export: () => null,
  regExp: /^(#{1,3})\s/,
  replace: (parent, children, match) => {
    const heading = $createHeadingNode(match[1].length === 3 ? 'h3' : 'h2');
    heading.append(...children);
    parent.replace(heading);
    heading.select(0, 0);
  },
  type: 'element',
};

// typing Markdown formats the text, which is never read back as Markdown. The checklist goes first so that
// '- [ ] ' is not taken for a bullet, and highlight is left out as the sanitizer would drop its element.
const MARKDOWN_SHORTCUTS: Transformer[] = [
  HEADING_SHORTCUT,
  CHECK_LIST,
  ...ELEMENT_TRANSFORMERS.filter(transformer => transformer !== HEADING),
  ...MULTILINE_ELEMENT_TRANSFORMERS,
  ...TEXT_FORMAT_TRANSFORMERS.filter(transformer => transformer !== HIGHLIGHT),
  LINK,
];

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
}

function $isEmpty() {
  const root = $getRoot();

  const first = root.getFirstChild();

  // an image has no text, so the paragraph's children are what count
  return root.getChildrenSize() <= 1 && $isParagraphNode(first) && first.getChildrenSize() === 0;
}

function $readSelection(): Omit<RichTextState, 'empty'> {
  const state: Omit<RichTextState, 'empty'> = {
    blockType: 'paragraph',
    formats: {},
    inLink: false,
    inTable: false,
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
    const tag = heading.getTag();
    state.blockType = tag === 'h2' || tag === 'h3' ? tag : 'other';
  } else if (lineage.some($isQuoteNode)) {
    state.blockType = 'quote';
  } else if (lineage.some($isCodeNode)) {
    state.blockType = 'code';
  }

  return state;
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

/** attaches a Lexical editor to the element, returning what the toolbar needs */
export function createRichTextEditor(
  root: HTMLElement,
  { content, onChange, onState, onImageFiles, onMention, onMentionKey }: Options,
) {
  const editor = buildEditorFromExtensions(
    defineExtension({
      name: 'thunderdome/rich-text',
      namespace: 'thunderdome',
      nodes: () => [ImageNode, MentionNode],
      // underline and strikethrough only show in the editor through classes
      theme: {
        text: {
          underline: 'underline',
          strikethrough: 'line-through',
          underlineStrikethrough: '[text-decoration:underline_line-through]',
        },
        // shows which cells are selected
        tableCellSelected: 'bg-indigo-200 dark:bg-indigo-800',
      },
      dependencies: [
        RichTextExtension,
        HistoryExtension,
        ListExtension,
        CheckListExtension,
        CodeExtension,
        // cell colors are dropped by the server
        configExtension(TableExtension, { hasCellBackgroundColor: false }),
        configExtension(LinkExtension, { validateUrl: (url: string) => LINK_PATTERN.test(url) }),
        ClipboardDOMImportExtension,
        configExtension(DOMImportExtension, {
          rules: [MentionImportRule, KeepColorsRule, ImageImportRule, QuillBlockImportRule, QuillListImportRule],
        }),
      ],
      $initialEditorState: () => $importContent(content),
    }),
  );
  editor.setRootElement(root);

  const unregister = editor.registerUpdateListener(({ editorState, dirtyElements, dirtyLeaves }) => {
    editorState.read(
      () => {
        const empty = $isEmpty();
        onState({ ...$readSelection(), empty });
        onMention?.($mentionAtCursor()?.query ?? null);
        // moving the cursor alone changes nothing
        if (dirtyElements.size > 0 || dirtyLeaves.size > 0) {
          onChange(empty ? '' : $generateHtmlFromNodes(editor, null));
        }
      },
      { editor },
    );
    // a node transform would rewrite every saved entry as it opens, so only what was just typed is looked at
    if (dirtyLeaves.size > 0) {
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

  const unregisterShortcuts = registerMarkdownShortcuts(editor, MARKDOWN_SHORTCUTS);

  const unregisterFiles = editor.registerCommand(
    DRAG_DROP_PASTE,
    files => {
      const images = files.filter(file => file.type.startsWith('image/'));
      if (!onImageFiles || images.length === 0) {
        return false;
      }
      onImageFiles(images);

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
    h2: () => $createHeadingNode('h2'),
    h3: () => $createHeadingNode('h3'),
    quote: () => $createQuoteNode(),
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
        const found = $mentionAtCursor();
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
    /** places an image at the cursor, or at the end when the editor never had it */
    insertImage(src: string, alt: string) {
      editor.update(() => {
        if (!$getSelection()) {
          $getRoot().selectEnd();
        }
        $insertNodes([$createImageNode(src, alt)]);
      });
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
        if ($isRangeSelection(selection)) {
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
      unregister();
      unregisterShortcuts();
      unregisterFiles();
      unregisterKeys.forEach(remove => remove());
      editor.dispose();
    },
  };
}
