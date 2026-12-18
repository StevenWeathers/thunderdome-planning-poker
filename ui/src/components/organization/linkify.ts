export type TextPart = { text: string; href?: string };

// punctuation that ends a sentence isn't part of the address before it
const link = /https?:\/\/[^\s<>"]*[^\s<>".,;:!?)\]}'’]/gi;

/** splits plain text into what is shown as written and the web addresses in it */
export function linkify(text: string): TextPart[] {
  const parts: TextPart[] = [];
  let end = 0;
  for (const match of text.matchAll(link)) {
    if (match.index > end) parts.push({ text: text.slice(end, match.index) });
    parts.push({ text: match[0], href: match[0] });
    end = match.index + match[0].length;
  }
  if (end < text.length) parts.push({ text: text.slice(end) });

  return parts;
}
