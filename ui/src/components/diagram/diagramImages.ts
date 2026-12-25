// The pictures of image shapes. Where a drawing is made into an image of its own, nothing outside it is fetched, so
// what the pictures show is put into it.
import { AppConfig } from '../../config';
import type { DiagramData } from '../../types/diagram';

/** where a project's images are fetched from, an image's ID following */
export const imagesUrl = (projectPrefix: string) => `${AppConfig.PathPrefix}${projectPrefix}/images/`;

const read = new Map<string, Promise<string | null>>();

const dataUrl = (blob: Blob) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(blob);
  });

/** an image of a project, or null when it can't be read */
export async function fetchImage(projectPrefix: string, id: string): Promise<Blob | null> {
  try {
    const response = await fetch(imagesUrl(projectPrefix) + encodeURIComponent(id), { credentials: 'same-origin' });

    return response.ok ? await response.blob() : null;
  } catch {
    return null;
  }
}

/** an image as a data address, read once however often it is drawn */
export function imageData(projectPrefix: string, id: string): Promise<string | null> {
  const key = `${projectPrefix}/${id}`;
  let found = read.get(key);
  if (!found) {
    found = fetchImage(projectPrefix, id).then(blob => (blob ? dataUrl(blob) : null));
    read.set(key, found);
    // one that couldn't be read is tried again the next time
    void found.then(src => src ?? read.delete(key));
  }

  return found;
}

export const hasImages = (data: DiagramData) => data.nodes.some(node => node.image);

/** a copy of the drawing that holds its pictures, the drawing itself when it has none */
export async function withImages(projectPrefix: string, data: DiagramData): Promise<DiagramData> {
  if (!hasImages(data)) return data;
  const nodes = await Promise.all(
    data.nodes.map(async node => {
      const src = node.image ? await imageData(projectPrefix, node.image) : null;

      return src ? { ...node, src } : node;
    }),
  );

  return { ...data, nodes };
}
