// The code block languages that are drawn when read, rather than colored. Kept apart from the drawing, which is a
// large download only a page using it makes.
export const DIAGRAM_LANGUAGE = 'mermaid';
export const MATH_LANGUAGE = 'math';
export const DRAWN_LANGUAGES = [DIAGRAM_LANGUAGE, MATH_LANGUAGE];

/** what is written in a new diagram, which a reader sees drawn at once */
export const DIAGRAM_STARTER = 'flowchart LR\n  A[Start] --> B{Choice}\n  B -->|yes| C[Done]\n  B -->|no| A';

/** what is written in a new equation */
export const MATH_STARTER = 'x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}';

/** whether text may hold a diagram or an equation, so that the drawing is only downloaded when it does */
export function hasDrawing(html: string) {
  return /data-language="(mermaid|math)"/.test(html) || /\$[^\s$][^$]*\$/.test(html);
}
