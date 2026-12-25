import type { DiagramData } from '../../types/diagram';

/** a shape or connector whose text holds what was searched for */
export interface DiagramMatch {
  id: string;
  /** the line that matched, after its first line when it is another, such as a table's name */
  line: string;
}

const MAX_LINE = 80;

/** a line cut short around what was found in it */
function around(line: string, words: string) {
  if (line.length <= MAX_LINE) return line;
  const from = Math.max(0, Math.min(line.toLocaleLowerCase().indexOf(words) - 20, line.length - MAX_LINE));

  return `${from ? '…' : ''}${line.slice(from, from + MAX_LINE)}${from + MAX_LINE < line.length ? '…' : ''}`;
}

/** the shapes and connectors of a diagram that mention the words, which are expected in lower case */
export function matchShapes(data: DiagramData, words: string): DiagramMatch[] {
  if (!words) return [];
  const found: DiagramMatch[] = [];
  const has = (line: string) => line.toLocaleLowerCase().includes(words);
  const look = (id: string, fields: (string | undefined)[]) => {
    for (const field of fields) {
      const lines = (field ?? '').split('\n');
      const line = lines.find(has);
      if (line === undefined) continue;
      const title = lines[0] && line !== lines[0] ? `${around(lines[0], words)} › ` : '';
      found.push({ id, line: title + around(line, words) });
      return;
    }
  };
  for (const node of data.nodes) look(node.id, [node.text, node.caption, node.tech, node.link?.label]);
  for (const edge of data.edges) look(edge.id, [edge.text, edge.tech]);

  return found;
}
