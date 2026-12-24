import { diagramSvg, type DiagramTheme } from './diagramRender';
import type { DiagramData } from '../../types/diagram';

/** a diagram as the address of an image, which runs nothing that is drawn on it */
export function diagramImage(data: DiagramData, theme: DiagramTheme = 'light') {
  const { svg, width, height } = diagramSvg(data, { theme });

  return { src: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`, width, height };
}
