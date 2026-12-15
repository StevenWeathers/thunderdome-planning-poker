/** the title and icon a page's Markdown file begins with, as an export of the wiki writes them */
export type FrontMatter = { title?: string; icon?: string };

const block = /^\uFEFF?---[ \t]*\r?\n([\s\S]*?)\r?\n---[ \t]*(?:\r?\n|$)/;

function value(raw: string): string {
  const text = raw.trim();
  if (text.startsWith('"')) {
    try {
      const parsed = JSON.parse(text);
      return typeof parsed === 'string' ? parsed : text;
    } catch {
      return text;
    }
  }
  if (text.length > 1 && text.startsWith("'") && text.endsWith("'")) {
    return text.slice(1, -1).replace(/''/g, "'");
  }

  return text;
}

/** splits off the front matter, which is left in place unless it has a title or an icon in it */
export function splitFrontMatter(text: string): { front: FrontMatter; body: string } {
  const found = block.exec(text);
  if (!found) {
    return { front: {}, body: text };
  }
  const front: FrontMatter = {};
  for (const line of found[1].split(/\r?\n/)) {
    const pair = /^(title|icon):(.*)$/.exec(line);
    if (pair) {
      front[pair[1] as keyof FrontMatter] = value(pair[2]);
    }
  }
  if (!front.title && !front.icon) {
    return { front: {}, body: text };
  }

  return { front, body: text.slice(found[0].length).replace(/^(?:[ \t]*\r?\n)+/, '') };
}
