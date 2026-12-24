// A diagram printed, or saved as PDF by the browser's own print, alone on one page and in the light theme
import { diagramImage } from './diagramImage';
import type { DiagramData } from '../../types/diagram';

let finish: (() => void) | undefined;

export async function printDiagram(data: DiagramData, name: string) {
  finish?.();
  const { src, width, height } = diagramImage(data, 'light');
  const root = document.createElement('div');
  root.className = 'diagram-print-root';
  const title = document.createElement('h1');
  title.textContent = name;
  title.dir = 'auto';
  const image = new Image();
  image.alt = name;
  image.src = src;
  root.append(title, image);
  const page = document.createElement('style');
  page.textContent = `@page { size: ${width >= height ? 'landscape' : 'portrait'}; margin: 10mm; }`;
  // the browser suggests the page's title as the file's name
  const was = document.title;
  const done = () => {
    finish = undefined;
    window.removeEventListener('afterprint', done);
    document.body.classList.remove('diagram-printing');
    document.title = was;
    page.remove();
    root.remove();
  };
  finish = done;

  await image.decode().catch(() => {});
  // another print was asked for while this one was being drawn
  if (finish !== done) return;
  document.head.append(page);
  document.body.append(root);
  document.body.classList.add('diagram-printing');
  document.title = name;
  window.addEventListener('afterprint', done);
  window.print();
}
