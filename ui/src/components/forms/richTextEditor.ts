// Lexical's $ functions live here because Svelte reserves the prefix in components
import {
  $createParagraphNode,
  $getRoot,
  $getSelection,
  $insertNodes,
  $isRangeSelection,
  FORMAT_TEXT_COMMAND,
  REDO_COMMAND,
  UNDO_COMMAND,
  configExtension,
  defineExtension,
} from 'lexical';
import { buildEditorFromExtensions } from '@lexical/extension';
import {
  $createHeadingNode,
  $createQuoteNode,
  $isHeadingNode,
  $isQuoteNode,
  RichTextExtension,
} from '@lexical/rich-text';
import { HistoryExtension } from '@lexical/history';
import {
  $isListNode,
  INSERT_ORDERED_LIST_COMMAND,
  INSERT_UNORDERED_LIST_COMMAND,
  ListExtension,
  REMOVE_LIST_COMMAND,
} from '@lexical/list';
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
import { $generateHtmlFromNodes, $generateNodesFromDOMViaExtension } from '@lexical/html';
import { $setBlocksType } from '@lexical/selection';

export type TextStyle = 'bold' | 'italic' | 'underline' | 'strikethrough';
export type ListType = 'bullet' | 'number';
export type BlockType = 'paragraph' | 'h2' | 'h3' | 'quote' | 'code';
export type TableChange = 'insertRow' | 'insertColumn' | 'deleteRow' | 'deleteColumn' | 'deleteTable';

/** what the toolbar and placeholder reflect */
export type RichTextState = {
  /** other is a block the toolbar can't make, such as a larger heading */
  blockType: BlockType | ListType | 'other';
  formats: Partial<Record<TextStyle, boolean>>;
  inLink: boolean;
  inTable: boolean;
  empty: boolean;
};

export const LINK_PATTERN = /^(https?:\/\/|mailto:)/i;

interface Options {
  content: string;
  /** receives the HTML after each change, empty when nothing is written */
  onChange: (html: string) => void;
  onState: (state: RichTextState) => void;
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

  return root.getChildrenSize() <= 1 && root.getTextContent() === '' && root.getFirstChild()?.getType() === 'paragraph';
}

function $readSelection(): Omit<RichTextState, 'empty'> {
  const state: Omit<RichTextState, 'empty'> = { blockType: 'paragraph', formats: {}, inLink: false, inTable: false };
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
  };

  const anchor = selection.anchor.getNode();
  const lineage = [anchor, ...anchor.getParents()];
  state.inLink = lineage.some($isLinkNode);
  state.inTable = $findTableNode(anchor) !== null;

  // a nested list takes the style of the list closest to the cursor
  const list = lineage.find($isListNode);
  const heading = lineage.find($isHeadingNode);
  if (list) {
    state.blockType = list.getListType() === 'number' ? 'number' : 'bullet';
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

/** attaches a Lexical editor to the element, returning what the toolbar needs */
export function createRichTextEditor(root: HTMLElement, { content, onChange, onState }: Options) {
  const editor = buildEditorFromExtensions(
    defineExtension({
      name: 'thunderdome/rich-text',
      namespace: 'thunderdome',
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
        CodeExtension,
        // cell colors are dropped by the server
        configExtension(TableExtension, { hasCellBackgroundColor: false }),
        configExtension(LinkExtension, { validateUrl: (url: string) => LINK_PATTERN.test(url) }),
        ClipboardDOMImportExtension,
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
        // moving the cursor alone changes nothing
        if (dirtyElements.size > 0 || dirtyLeaves.size > 0) {
          onChange(empty ? '' : $generateHtmlFromNodes(editor, null));
        }
      },
      { editor },
    );
  });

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
    undo: () => editor.dispatchCommand(UNDO_COMMAND, undefined),
    redo: () => editor.dispatchCommand(REDO_COMMAND, undefined),
    format: (style: TextStyle) => editor.dispatchCommand(FORMAT_TEXT_COMMAND, style),
    setBlock(type: BlockType) {
      editor.update(() => {
        const selection = $getSelection();
        if ($isRangeSelection(selection)) {
          $setBlocksType(selection, blocks[type]);
        }
      });
      editor.focus();
    },
    insertList: (type: ListType) =>
      editor.dispatchCommand(
        type === 'number' ? INSERT_ORDERED_LIST_COMMAND : INSERT_UNORDERED_LIST_COMMAND,
        undefined,
      ),
    removeList: () => editor.dispatchCommand(REMOVE_LIST_COMMAND, undefined),
    /** links the selection, or removes its link when the URL is null */
    setLink: (url: string | null) => editor.dispatchCommand(TOGGLE_LINK_COMMAND, url),
    focus: () => editor.focus(),
    destroy() {
      unregister();
      editor.dispose();
    },
  };
}
