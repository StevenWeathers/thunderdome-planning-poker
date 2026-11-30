// Shrinks and cleans an image in the browser before it's uploaded. The server checks what it receives either way.

/** images wider than this, 4K, are scaled down. Height is left alone so that full page captures stay readable. */
export const IMAGE_MAX_WIDTH = 3840;

const JPEG_QUALITY = 0.92;

const text = (bytes: Uint8Array) => String.fromCharCode(...bytes);

/** whether the file is an animation, which drawing it on a canvas would reduce to one frame */
async function isAnimated(file: File): Promise<boolean> {
  if (file.type === 'image/gif') {
    return true;
  }
  if (file.type === 'image/webp') {
    const header = new Uint8Array(await file.slice(0, 21).arrayBuffer());
    // the extended format flags animation in the byte after its chunk header
    return text(header.slice(12, 16)) === 'VP8X' && (header[20] & 0x02) !== 0;
  }
  if (file.type === 'image/png') {
    // an animation control chunk comes before the image data
    const data = new DataView(await file.arrayBuffer());
    for (let offset = 8; offset + 8 <= data.byteLength; offset += data.getUint32(offset) + 12) {
      const type = text(new Uint8Array(data.buffer, offset + 4, 4));
      if (type === 'acTL') {
        return true;
      }
      if (type === 'IDAT') {
        break;
      }
    }
  }

  return false;
}

/**
 * Returns the image to upload: scaled down when wider than IMAGE_MAX_WIDTH, in its own format. JPEGs are always
 * redrawn, which drops metadata such as where a photo was taken. Animations, and anything the browser can't draw,
 * are returned as they are.
 */
export async function prepareImage(file: File): Promise<File> {
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type) || (await isAnimated(file))) {
    return file;
  }

  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
  } catch {
    return file;
  }

  try {
    const scale = Math.min(1, IMAGE_MAX_WIDTH / bitmap.width);
    if (scale === 1 && file.type !== 'image/jpeg') {
      return file;
    }

    const canvas = document.createElement('canvas');
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.max(1, Math.round(bitmap.height * scale));
    const context = canvas.getContext('2d');
    if (!context) {
      return file;
    }
    context.imageSmoothingQuality = 'high';
    context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);

    const blob = await new Promise<Blob | null>(resolve => canvas.toBlob(resolve, file.type, JPEG_QUALITY));

    // a browser that can't write the format answers with a PNG, and says so in the type
    return blob ? new File([blob], file.name, { type: blob.type }) : file;
  } finally {
    bitmap.close();
  }
}
