import { diagramSvg } from './diagramRender';
import { imageData } from './diagramImages';
import type { DiagramData } from '../../types/diagram';

// browsers refuse canvases larger than this on a side
const MAX_SIDE = 8192;

export const fileName = (name: string, extension: string) =>
  `${name.replace(/[\\/:*?"<>|]+/g, ' ').trim() || 'diagram'}.${extension}`;

function save(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function downloadSql(sql: string, name: string) {
  save(new Blob([sql], { type: 'application/sql' }), fileName(name, 'sql'));
}

export function downloadSvg(data: DiagramData, name: string, transparent = false) {
  save(new Blob([diagramSvg(data, { transparent }).svg], { type: 'image/svg+xml' }), fileName(name, 'svg'));
}

/** the diagram as a file it can be made again from, here or on another instance */
export function diagramFile(data: DiagramData, name: string, description: string, images: Record<string, string> = {}) {
  return JSON.stringify(
    {
      format: 'thunderdome-diagram',
      version: 1,
      name,
      description,
      data,
      ...(Object.keys(images).length && { images }),
    },
    null,
    2,
  );
}

export async function downloadJson(data: DiagramData, name: string, description: string, projectPrefix: string) {
  // the pictures go in the file, as where they are kept is of no use elsewhere
  const images: Record<string, string> = {};
  for (const id of new Set(data.nodes.flatMap(node => node.image ?? []))) {
    const src = await imageData(projectPrefix, id);
    if (src) images[id] = src;
  }
  const file = diagramFile(data, name, description, images);
  save(new Blob([file], { type: 'application/json' }), fileName(name, 'diagram.json'));
}

/** the diagram painted as a PNG, at twice its size unless that is more than a canvas can be */
export async function diagramPng(data: DiagramData, transparent = false): Promise<Blob> {
  const { svg, width, height } = diagramSvg(data, { transparent });
  const image = new Image();
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
  await image.decode();
  const scale = Math.min(2, MAX_SIDE / Math.max(width, height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(width * scale));
  canvas.height = Math.max(1, Math.round(height * scale));
  canvas.getContext('2d')!.drawImage(image, 0, 0, canvas.width, canvas.height);

  return new Promise((resolve, reject) =>
    canvas.toBlob(blob => (blob ? resolve(blob) : reject(new Error('could not draw'))), 'image/png'),
  );
}

export async function downloadPng(data: DiagramData, name: string, transparent = false) {
  save(await diagramPng(data, transparent), fileName(name, 'png'));
}
