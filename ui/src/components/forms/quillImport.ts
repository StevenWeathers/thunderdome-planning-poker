// Reads the classes Quill 1.x wrote for alignment, indent and direction, which Lexical ignores
import { $isElementNode, type ElementFormatType, type LexicalNode } from 'lexical';
import { $createListItemNode, $createListNode, $isListNode, type ListNode } from '@lexical/list';
import { defineImportRule, sel } from '@lexical/html';

const ALIGNMENTS: Record<string, ElementFormatType> = {
  'ql-align-center': 'center',
  'ql-align-right': 'right',
  'ql-align-justify': 'justify',
};
const MAX_INDENT = 8;

function indentOf(element: Element): number {
  const match = /(?:^|\s)ql-indent-([1-8])(?:\s|$)/.exec(element.getAttribute('class') ?? '');

  return match ? Math.min(Number(match[1]), MAX_INDENT) : 0;
}

function $applyBlockClasses(node: LexicalNode, element: Element) {
  if (!$isElementNode(node)) {
    return;
  }
  for (const [name, format] of Object.entries(ALIGNMENTS)) {
    if (element.classList.contains(name)) {
      node.setFormat(format);
    }
  }
  if (element.classList.contains('ql-direction-rtl')) {
    node.setDirection('rtl');
  }
}

export const QuillBlockImportRule = defineImportRule({
  name: 'thunderdome/quill-block',
  match: sel.tag('p', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'blockquote', 'pre'),
  $import: (_context, element, $next) => {
    const nodes = $next();
    const indent = indentOf(element);
    nodes.forEach(node => {
      $applyBlockClasses(node, element);
      if (indent > 0 && $isElementNode(node)) {
        node.setIndent(indent);
      }
    });

    return nodes;
  },
});

// Quill lists are flat with an indent class on each item, Lexical nests a list inside an item
export const QuillListImportRule = defineImportRule({
  name: 'thunderdome/quill-list',
  match: sel.tag('ul', 'ol'),
  $import: (_context, element, $next) => {
    const nodes = $next();
    const list = nodes[0];
    const rows = Array.from(element.children).filter(child => child.tagName === 'LI');
    if (nodes.length !== 1 || !$isListNode(list) || list.getChildrenSize() !== rows.length) {
      return nodes;
    }
    const items = list.getChildren();
    if (!rows.some(row => indentOf(row) > 0)) {
      items.forEach((item, i) => $applyBlockClasses(item, rows[i]));

      return nodes;
    }

    list.clear();
    const lists: ListNode[] = [list];
    items.forEach((item, i) => {
      // an item can only go one level deeper than the one before it
      const level = Math.min(indentOf(rows[i]), lists.length);
      lists.length = Math.min(lists.length, level + 1);
      if (level === lists.length) {
        const inner = $createListNode(list.getListType());
        const holder = $createListItemNode();
        holder.append(inner);
        lists[level - 1].append(holder);
        lists.push(inner);
      }
      $applyBlockClasses(item, rows[i]);
      lists[level].append(item);
    });

    return nodes;
  },
});
