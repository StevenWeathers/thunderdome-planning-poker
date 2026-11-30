// A mention of a person in the rich text editor: their name as one piece of text, remembering who it is
import {
  $applyNodeReplacement,
  TextNode,
  type EditorConfig,
  type LexicalNode,
  type NodeKey,
  type SerializedTextNode,
  type Spread,
} from 'lexical';
import { defineImportRule, sel } from '@lexical/html';

type SerializedMentionNode = Spread<{ userId: string }, SerializedTextNode>;

export class MentionNode extends TextNode {
  __userId: string;

  static getType(): string {
    return 'mention';
  }

  static clone(node: MentionNode): MentionNode {
    return new MentionNode(node.__userId, node.__text, node.__key);
  }

  static importJSON(json: SerializedMentionNode): MentionNode {
    return $createMentionNode(json.userId, json.text);
  }

  constructor(userId = '', text = '', key?: NodeKey) {
    super(text, key);
    this.__userId = userId;
  }

  exportJSON(): SerializedMentionNode {
    return { ...super.exportJSON(), type: 'mention', version: 1, userId: this.__userId };
  }

  createDOM(config: EditorConfig): HTMLElement {
    const element = super.createDOM(config);
    element.setAttribute('data-mention', this.__userId);

    return element;
  }

  exportDOM() {
    const element = document.createElement('span');
    element.setAttribute('data-mention', this.__userId);
    element.textContent = this.__text;

    return { element };
  }

  // typing next to a mention must not become part of the name
  canInsertTextBefore(): false {
    return false;
  }

  canInsertTextAfter(): false {
    return false;
  }

  isTextEntity(): true {
    return true;
  }
}

export function $createMentionNode(userId: string, text: string): MentionNode {
  // a token is deleted whole and can't be edited inside
  const node = new MentionNode(userId, text).setMode('token');

  return $applyNodeReplacement(node);
}

export function $isMentionNode(node: LexicalNode | null | undefined): node is MentionNode {
  return node instanceof MentionNode;
}

export const MentionImportRule = defineImportRule({
  name: 'thunderdome/mention',
  match: sel.tag('span').attr('data-mention', true),
  $import: (_context, element) => [
    $createMentionNode(element.getAttribute('data-mention') ?? '', element.textContent ?? ''),
  ],
});
