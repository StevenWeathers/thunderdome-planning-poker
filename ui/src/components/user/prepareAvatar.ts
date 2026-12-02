// Cuts a picture down to the middle of it as a square before it's uploaded, so that a large photo isn't refused for its
// size. The server does the same to what it receives, and checks it either way.

/** the width and height the square is drawn at, the server stores it smaller */
export const AVATAR_PICTURE_SIZE = 512;

/** the largest file the server takes */
export const AVATAR_MAX_BYTES = 2 * 1024 * 1024;

/**
 * Returns the picture to upload: a PNG of the middle of it. A picture the browser can't draw is returned as it is.
 */
export async function prepareAvatar(file: File): Promise<File> {
  if (!['image/png', 'image/jpeg', 'image/webp', 'image/gif'].includes(file.type)) {
    return file;
  }

  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
  } catch {
    return file;
  }

  try {
    const side = Math.min(bitmap.width, bitmap.height);
    // a small picture isn't made larger, which would only blur it
    const size = Math.min(side, AVATAR_PICTURE_SIZE);
    const canvas = document.createElement('canvas');
    canvas.width = size;
    canvas.height = size;
    const context = canvas.getContext('2d');
    if (!context) {
      return file;
    }
    context.drawImage(bitmap, (bitmap.width - side) / 2, (bitmap.height - side) / 2, side, side, 0, 0, size, size);

    const blob = await new Promise<Blob | null>(resolve => canvas.toBlob(resolve, 'image/png'));

    return blob ? new File([blob], 'avatar.png', { type: 'image/png' }) : file;
  } finally {
    bitmap.close();
  }
}
