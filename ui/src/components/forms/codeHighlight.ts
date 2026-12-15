// What code blocks can be written in, and the highlighting of saved ones. Only Prism is loaded, so that reading code
// doesn't download the editor. Its core has markup, CSS and JavaScript, and a grammar goes after what it builds on.
import Prism from 'prismjs';
import 'prismjs/components/prism-bash.js';
import 'prismjs/components/prism-c.js';
import 'prismjs/components/prism-cpp.js';
import 'prismjs/components/prism-diff.js';
import 'prismjs/components/prism-go.js';
import 'prismjs/components/prism-java.js';
import 'prismjs/components/prism-json.js';
import 'prismjs/components/prism-markdown.js';
import 'prismjs/components/prism-objectivec.js';
import 'prismjs/components/prism-powershell.js';
import 'prismjs/components/prism-python.js';
import 'prismjs/components/prism-rust.js';
import 'prismjs/components/prism-sql.js';
import 'prismjs/components/prism-swift.js';
import 'prismjs/components/prism-typescript.js';
import 'prismjs/components/prism-yaml.js';

/** the languages offered, by the name saved with the block */
export const CODE_LANGUAGES: Record<string, string> = {
  bash: 'Bash',
  c: 'C',
  cpp: 'C++',
  css: 'CSS',
  diff: 'Diff',
  go: 'Go',
  markup: 'HTML / XML',
  java: 'Java',
  javascript: 'JavaScript',
  json: 'JSON',
  markdown: 'Markdown',
  objectivec: 'Objective-C',
  powershell: 'PowerShell',
  python: 'Python',
  rust: 'Rust',
  sql: 'SQL',
  swift: 'Swift',
  typescript: 'TypeScript',
  mermaid: 'Mermaid diagram',
  math: 'LaTeX equation',
  yaml: 'YAML',
};

/** colors the code blocks that say which language they are */
export function highlightCode(container: HTMLElement) {
  container.querySelectorAll<HTMLElement>('pre[data-language]').forEach(block => {
    const language = block.dataset.language ?? '';
    const grammar = Prism.languages[language];
    if (!grammar) {
      return;
    }
    block.querySelectorAll('br').forEach(line => line.replaceWith('\n'));
    // Prism escapes the text it is given
    block.innerHTML = Prism.highlight(block.textContent ?? '', grammar, language);
  });
}
