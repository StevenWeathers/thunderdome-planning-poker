// An image in the rich text editor. Lexical has none built in, its playground's is written for React.
import { DecoratorNode, type LexicalNode, type NodeKey, type SerializedLexicalNode, type Spread } from 'lexical';
import { defineImportRule, sel } from '@lexical/html';

// uploaded images are paths of this app, others come from pasted or API supplied HTML
const SOURCE_PATTERN = /^(https?:\/\/|\/(?!\/)|data:image\/(png|jpe?g|gif|webp);base64,)/i;

type SerializedImageNode = Spread<{ src: string; alt: string; width: string; height: string }, SerializedLexicalNode>;

export class ImageNode extends DecoratorNode<null> {
  __src: string;
  __alt: string;
  __width: string;
  __height: string;

  static getType(): string {
    return 'image';
  }

  static clone(node: ImageNode): ImageNode {
    return new ImageNode(node.__src, node.__alt, node.__width, node.__height, node.__key);
  }

  static importJSON(json: SerializedImageNode): ImageNode {
    return $createImageNode(json.src, json.alt, json.width, json.height);
  }

  constructor(src = '', alt = '', width = '', height = '', key?: NodeKey) {
    super(key);
    this.__src = src;
    this.__alt = alt;
    this.__width = width;
    this.__height = height;
  }

  exportJSON(): SerializedImageNode {
    return {
      ...super.exportJSON(),
      type: 'image',
      version: 1,
      src: this.__src,
      alt: this.__alt,
      width: this.__width,
      height: this.__height,
    };
  }

  private element(): HTMLImageElement {
    const image = document.createElement('img');
    image.setAttribute('src', this.__src);
    image.setAttribute('alt', this.__alt);
    if (this.__width) image.setAttribute('width', this.__width);
    if (this.__height) image.setAttribute('height', this.__height);

    return image;
  }

  createDOM(): HTMLElement {
    const wrapper = document.createElement('span');
    wrapper.appendChild(this.element());

    return wrapper;
  }

  updateDOM(): false {
    return false;
  }

  exportDOM() {
    return { element: this.element() };
  }

  decorate(): null {
    return null;
  }

  isInline(): true {
    return true;
  }
}

export function $createImageNode(src: string, alt: string, width = '', height = ''): ImageNode {
  return new ImageNode(src, alt, width, height);
}

export function $isImageNode(node: LexicalNode | null | undefined): node is ImageNode {
  return node instanceof ImageNode;
}

export const ImageImportRule = defineImportRule({
  name: 'thunderdome/image',
  match: sel.tag('img'),
  $import: (_context, element) => {
    const src = element.getAttribute('src') ?? '';
    if (!SOURCE_PATTERN.test(src)) {
      return [];
    }

    return [
      $createImageNode(
        src,
        element.getAttribute('alt') ?? '',
        element.getAttribute('width') ?? '',
        element.getAttribute('height') ?? '',
      ),
    ];
  },
});
