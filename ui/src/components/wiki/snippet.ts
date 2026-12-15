const START = '';
const END = '';

/** a stretch of a search result's snippet, which is one of the words found when marked */
export type SnippetPart = { text: string; mark: boolean };

/** splits a snippet from the server at the words found in it, which it puts between U+E000 and U+E001 */
export function snippetParts(snippet: string): SnippetPart[] {
  const parts: SnippetPart[] = [];
  let mark = false;
  for (const piece of snippet.split(/([])/)) {
    if (piece === START) {
      mark = true;
    } else if (piece === END) {
      mark = false;
    } else if (piece) {
      parts.push({ text: piece, mark });
    }
  }

  return parts;
}
