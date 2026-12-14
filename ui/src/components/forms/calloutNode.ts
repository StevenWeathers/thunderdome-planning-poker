// A callout: a quote that says what kind of thing it is pointing out
import { $applyNodeReplacement, type EditorConfig, type LexicalNode, type NodeKey } from 'lexical';
import { QuoteNode, type SerializedQuoteNode } from '@lexical/rich-text';
import { defineImportRule, sel } from '@lexical/html';

// GitHub's five, which Markdown writes as > [!NOTE] and so on
export const CALLOUT_KINDS = ['note', 'tip', 'important', 'warning', 'caution'] as const;
export type CalloutKind = (typeof CALLOUT_KINDS)[number];

type SerializedCalloutNode = SerializedQuoteNode & { kind: CalloutKind };

const isCalloutKind = (value: string | null): value is CalloutKind =>
  (CALLOUT_KINDS as readonly string[]).includes(value ?? '');

export class CalloutNode extends QuoteNode {
  __kind: CalloutKind;

  static getType(): string {
    return 'callout';
  }

  static clone(node: CalloutNode): CalloutNode {
    return new CalloutNode(node.__kind, node.__key);
  }

  static importJSON(json: SerializedCalloutNode): CalloutNode {
    return $createCalloutNode(json.kind).updateFromJSON(json);
  }

  constructor(kind: CalloutKind = 'note', key?: NodeKey) {
    super(key);
    this.__kind = kind;
  }

  exportJSON(): SerializedCalloutNode {
    return { ...super.exportJSON(), type: 'callout', version: 1, kind: this.__kind };
  }

  createDOM(config: EditorConfig): HTMLElement {
    const element = super.createDOM(config);
    element.setAttribute('data-callout', this.__kind);

    return element;
  }

  updateDOM(prevNode: this, dom: HTMLElement, config: EditorConfig): boolean {
    return prevNode.__kind !== this.__kind || super.updateDOM(prevNode, dom, config);
  }

  getKind(): CalloutKind {
    return this.getLatest().__kind;
  }
}

export function $createCalloutNode(kind: CalloutKind): CalloutNode {
  return $applyNodeReplacement(new CalloutNode(kind));
}

export function $isCalloutNode(node: LexicalNode | null | undefined): node is CalloutNode {
  return node instanceof CalloutNode;
}

export const CalloutImportRule = defineImportRule({
  name: 'thunderdome/callout',
  match: sel.tag('blockquote').attr('data-callout', true),
  $import: (_context, element, $next) => {
    const kind = element.getAttribute('data-callout');
    const nodes = $next();
    if (!isCalloutKind(kind)) {
      return nodes;
    }

    return nodes.map(node => {
      if (!(node instanceof QuoteNode)) {
        return node;
      }
      const callout = $createCalloutNode(kind);
      callout.setFormat(node.getFormatType());
      callout.setIndent(node.getIndent());
      callout.setDirection(node.getDirection());
      callout.append(...node.getChildren());

      return callout;
    });
  },
});
