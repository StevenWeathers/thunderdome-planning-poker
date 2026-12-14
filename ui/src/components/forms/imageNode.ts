// An image in the rich text editor. Lexical has none built in, its playground's is written for React.
import { DecoratorNode, type LexicalNode, type NodeKey, type SerializedLexicalNode, type Spread } from 'lexical';
import { defineImportRule, sel } from '@lexical/html';
import { frameImage } from './imageFrame';

// uploaded images are paths of this app, others come from pasted or API supplied HTML
const SOURCE_PATTERN = /^(https?:\/\/|\/(?!\/)|data:image\/(png|jpe?g|gif|webp);base64,)/i;

type SerializedImageNode = Spread<
  { src: string; alt: string; width: string; height: string; caption: string },
  SerializedLexicalNode
>;

export interface ImageLook {
  width: string;
  caption: string;
}

export class ImageNode extends DecoratorNode<null> {
  __src: string;
  __alt: string;
  __width: string;
  __height: string;
  __caption: string;

  static getType(): string {
    return 'image';
  }

  static clone(node: ImageNode): ImageNode {
    return new ImageNode(node.__src, node.__alt, node.__width, node.__height, node.__caption, node.__key);
  }

  static importJSON(json: SerializedImageNode): ImageNode {
    return $createImageNode(json.src, json.alt, json.width, json.height, json.caption);
  }

  constructor(src = '', alt = '', width = '', height = '', caption = '', key?: NodeKey) {
    super(key);
    this.__src = src;
    this.__alt = alt;
    this.__width = width;
    this.__height = height;
    this.__caption = caption;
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
      caption: this.__caption,
    };
  }

  private element(): HTMLImageElement {
    const image = document.createElement('img');
    image.setAttribute('src', this.__src);
    image.setAttribute('alt', this.__alt);
    if (this.__width) image.setAttribute('width', this.__width);
    if (this.__height) image.setAttribute('height', this.__height);
    if (this.__caption) image.setAttribute('title', this.__caption);

    return image;
  }

  createDOM(): HTMLElement {
    const image = this.element();
    if (this.__caption) {
      return frameImage(image);
    }
    const wrapper = document.createElement('span');
    wrapper.appendChild(image);

    return wrapper;
  }

  updateDOM(prevNode: this): boolean {
    return prevNode.__width !== this.__width || prevNode.__caption !== this.__caption;
  }

  /** the size and caption it is shown with */
  getLook(): ImageLook {
    const node = this.getLatest();

    return { width: node.__width, caption: node.__caption };
  }

  setLook({ width, caption }: ImageLook): void {
    const node = this.getWritable();
    // a height left behind would stretch an image given another width
    if (width !== node.__width) {
      node.__height = '';
    }
    node.__width = width;
    node.__caption = caption;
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

export function $createImageNode(src: string, alt: string, width = '', height = '', caption = ''): ImageNode {
  return new ImageNode(src, alt, width, height, caption);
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
        element.getAttribute('title') ?? '',
      ),
    ];
  },
});
