// A toggle: a section under a title that folds away. It is saved as details and summary, and always open in the
// editor, where folding would hide what is being written.
import {
  $applyNodeReplacement,
  $createParagraphNode,
  $isElementNode,
  ElementNode,
  type LexicalNode,
  type ParagraphNode,
  type SerializedElementNode,
} from 'lexical';
import { defineImportRule, sel } from '@lexical/html';

export class DetailsNode extends ElementNode {
  static getType(): string {
    return 'details';
  }

  static clone(node: DetailsNode): DetailsNode {
    return new DetailsNode(node.__key);
  }

  static importJSON(json: SerializedElementNode): DetailsNode {
    return $createDetailsNode().updateFromJSON(json);
  }

  // a title first, something to hide, and somewhere to go on writing after it
  static transform() {
    return (node: LexicalNode) => {
      if (!$isDetailsNode(node)) {
        return;
      }
      if (!$isSummaryNode(node.getFirstChild())) {
        node.splice(0, 0, [$createSummaryNode()]);
      }
      if (node.getChildrenSize() === 1) {
        node.append($createParagraphNode());
      }
      if (!node.getNextSibling()) {
        node.insertAfter($createParagraphNode());
      }
    };
  }

  createDOM(): HTMLElement {
    const element = document.createElement('div');
    element.setAttribute('data-details', '');

    return element;
  }

  updateDOM(): false {
    return false;
  }

  exportDOM() {
    return { element: document.createElement('details') };
  }

  // holds blocks, which are edited as they are anywhere else
  isShadowRoot(): boolean {
    return true;
  }

  canBeEmpty(): false {
    return false;
  }
}

export class SummaryNode extends ElementNode {
  static getType(): string {
    return 'summary';
  }

  static clone(node: SummaryNode): SummaryNode {
    return new SummaryNode(node.__key);
  }

  static importJSON(json: SerializedElementNode): SummaryNode {
    return $createSummaryNode().updateFromJSON(json);
  }

  // a title that has left its toggle, or follows another, is ordinary text
  static transform() {
    return (node: LexicalNode) => {
      if ($isSummaryNode(node) && (!$isDetailsNode(node.getParent()) || node.getPreviousSibling())) {
        const paragraph = $createParagraphNode();
        paragraph.append(...node.getChildren());
        node.replace(paragraph);
      }
    };
  }

  createDOM(): HTMLElement {
    const element = document.createElement('div');
    element.setAttribute('data-summary', '');

    return element;
  }

  updateDOM(): false {
    return false;
  }

  exportDOM() {
    return { element: document.createElement('summary') };
  }

  // Enter goes on into what the title is over
  insertNewAfter(): ParagraphNode {
    const paragraph = $createParagraphNode();
    this.insertAfter(paragraph);

    return paragraph;
  }

  // Backspace at the start of the title takes the toggle away and leaves what was in it
  collapseAtStart(): boolean {
    const details = this.getParent();
    if (!$isDetailsNode(details)) {
      return false;
    }
    const title = $createParagraphNode();
    title.append(...this.getChildren());
    details.insertBefore(title);
    details
      .getChildren()
      .slice(1)
      .forEach(block => details.insertBefore(block));
    details.remove();
    title.selectStart();

    return true;
  }
}

export function $createDetailsNode(): DetailsNode {
  return $applyNodeReplacement(new DetailsNode());
}

export function $createSummaryNode(): SummaryNode {
  return $applyNodeReplacement(new SummaryNode());
}

export function $isDetailsNode(node: LexicalNode | null | undefined): node is DetailsNode {
  return node instanceof DetailsNode;
}

export function $isSummaryNode(node: LexicalNode | null | undefined): node is SummaryNode {
  return node instanceof SummaryNode;
}

export const DetailsImportRule = defineImportRule({
  name: 'thunderdome/details',
  match: sel.tag('details'),
  $import: (context, element) => {
    const details = $createDetailsNode();
    // text written straight into it needs a paragraph to be in
    let loose: ParagraphNode | null = null;
    for (const child of context.$importChildren(element)) {
      if ($isElementNode(child) && !child.isInline()) {
        loose = null;
        details.append(child);
      } else {
        if (!loose) {
          loose = $createParagraphNode();
          details.append(loose);
        }
        loose.append(child);
      }
    }

    return [details];
  },
});

export const SummaryImportRule = defineImportRule({
  name: 'thunderdome/summary',
  match: sel.tag('summary'),
  $import: (context, element) => {
    const summary = $createSummaryNode();
    summary.append(...context.$importChildren(element));

    return [summary];
  },
});
