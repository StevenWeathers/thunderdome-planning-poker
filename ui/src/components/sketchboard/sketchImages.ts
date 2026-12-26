// The pictures of image elements, each fetched once however often it is drawn.

const pictures = new Map<string, HTMLImageElement>();
const waiting = new Map<string, Set<() => void>>();

/** the picture at an address, once it has arrived. Until then `ready` is kept, to be told when it does. */
export function picture(url: string, ready: () => void): HTMLImageElement | undefined {
  let image = pictures.get(url);
  if (!image) {
    image = new Image();
    const made = image;
    pictures.set(url, made);
    made.onload = () => {
      waiting.get(url)?.forEach(told => told());
      waiting.delete(url);
    };
    made.onerror = () => {
      // tried again the next time it is asked for
      pictures.delete(url);
      waiting.delete(url);
    };
    made.src = url;
  }
  if (image.complete && image.naturalWidth) return image;
  const told = waiting.get(url) ?? new Set();
  waiting.set(url, told.add(ready));
  return undefined;
}

export async function fetchPicture(url: string): Promise<Blob | null> {
  try {
    const response = await fetch(url, { credentials: 'same-origin' });
    return response.ok ? await response.blob() : null;
  } catch {
    return null;
  }
}

export const dataUrl = (blob: Blob) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(blob);
  });

export function loadPicture(src: string) {
  return new Promise<HTMLImageElement | undefined>(resolve => {
    const image = new Image();
    image.onload = () => resolve(image);
    image.onerror = () => resolve(undefined);
    image.src = src;
  });
}
