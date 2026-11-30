import { describe, expect, it } from 'vitest';
import { IMAGE_MAX_WIDTH, prepareImage } from './prepareImage';

async function draw(width: number, height: number, type: string): Promise<File> {
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext('2d')!;
  context.fillStyle = '#2563eb';
  context.fillRect(0, 0, width, height);
  const blob = await new Promise<Blob>(resolve => canvas.toBlob(result => resolve(result!), type));

  return new File([blob], 'shot', { type });
}

async function size(file: File) {
  const bitmap = await createImageBitmap(file);

  return [bitmap.width, bitmap.height];
}

const bytes = async (file: File) => new Uint8Array(await file.arrayBuffer());
const contains = async (file: File, value: string) => String.fromCharCode(...(await bytes(file))).includes(value);

describe('prepareImage', () => {
  it.each(['image/png', 'image/jpeg', 'image/webp'])('scales a wide %s down to 4K, keeping its format', async type => {
    const result = await prepareImage(await draw(IMAGE_MAX_WIDTH * 2, 1000, type));

    expect(result.type).toBe(type);
    expect(result.name).toBe('shot');
    expect(await size(result)).toEqual([IMAGE_MAX_WIDTH, 500]);
  });

  it('leaves 4K screenshots and tall captures as they are', async () => {
    for (const file of [await draw(IMAGE_MAX_WIDTH, 2160, 'image/png'), await draw(1000, 12000, 'image/png')]) {
      expect(await prepareImage(file)).toBe(file);
    }
  });

  it('drops the metadata of a JPEG, however small', async () => {
    const plain = await bytes(await draw(40, 20, 'image/jpeg'));
    // an EXIF segment straight after the start of image marker
    const exif = [...'Exif\0\0secret location'].map(character => character.charCodeAt(0));
    const photo = new File(
      [plain.slice(0, 2), new Uint8Array([0xff, 0xe1, 0, exif.length + 2, ...exif]), plain.slice(2)],
      'photo.jpg',
      { type: 'image/jpeg' },
    );
    expect(await contains(photo, 'secret location')).toBe(true);

    const result = await prepareImage(photo);

    expect(await contains(result, 'secret location')).toBe(false);
    expect(await size(result)).toEqual([40, 20]);
  });

  it('leaves animations alone', async () => {
    const png = await bytes(await draw(IMAGE_MAX_WIDTH + 10, 10, 'image/png'));
    // an animation control chunk after the 8 byte signature and 25 byte header chunk
    const control = new Uint8Array([
      0,
      0,
      0,
      8,
      ...[...'acTL'].map(c => c.charCodeAt(0)),
      0,
      0,
      0,
      2,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
    ]);
    const apng = new File([png.slice(0, 33), control, png.slice(33)], 'a.png', { type: 'image/png' });
    const webp = new File(
      [new Uint8Array([...'RIFF\0\0\0\0WEBPVP8X\x0a\0\0\0\x02'].map(c => c.charCodeAt(0)))],
      'a.webp',
      { type: 'image/webp' },
    );
    const gif = new File(['GIF89a'], 'a.gif', { type: 'image/gif' });

    for (const file of [apng, webp, gif]) {
      expect(await prepareImage(file)).toBe(file);
    }
  });

  it('leaves what it cannot read for the server to refuse', async () => {
    for (const type of ['image/jpeg', 'image/svg+xml']) {
      const file = new File(['not an image'], 'x', { type });
      expect(await prepareImage(file)).toBe(file);
    }
  });
});
