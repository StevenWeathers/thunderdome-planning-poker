const blocks = new Set(['P', 'DIV', 'H1', 'H2', 'H3', 'H4', 'H5', 'H6', 'UL', 'OL', 'BLOCKQUOTE', 'PRE', 'TABLE']);

/** rich text as plain text, keeping paragraphs and lists readable */
export function htmlToText(html: string): string {
  // parsing this way runs and loads nothing
  const document = new DOMParser().parseFromString(html, 'text/html');
  let text = '';

  const walk = (node: Node) => {
    if (node.nodeType === Node.TEXT_NODE) {
      text += (node.textContent ?? '').replace(/\s+/g, ' ');
      return;
    }
    if (!(node instanceof Element)) {
      return;
    }
    if (node.tagName === 'BR') {
      text += '\n';
      return;
    }
    if (node.tagName === 'LI' || node.tagName === 'TR') {
      text += node.tagName === 'LI' ? '\n- ' : '\n';
    } else if (blocks.has(node.tagName)) {
      text += '\n\n';
    }
    node.childNodes.forEach(walk);
    if (blocks.has(node.tagName)) {
      text += '\n\n';
    }
  };
  document.body.childNodes.forEach(walk);

  return text
    .replace(/[ \t]+\n/g, '\n')
    .replace(/\n[ \t]+/g, '\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}
