import { describe, expect, it } from 'vitest';

import { AVATAR_PICTURE_SIZE, prepareAvatar } from './prepareAvatar';

async function picture(width: number, height: number, type = 'image/png'): Promise<File> {
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext('2d')!;
  context.fillStyle = '#336699';
  context.fillRect(0, 0, width, height);
  const blob = await new Promise<Blob>(resolve => canvas.toBlob(b => resolve(b!), type));

  return new File([blob], 'picture', { type });
}

async function size(file: File): Promise<[number, number]> {
  const bitmap = await createImageBitmap(file);
  const dimensions: [number, number] = [bitmap.width, bitmap.height];
  bitmap.close();

  return dimensions;
}

describe('prepareAvatar', () => {
  it('cuts a wide picture to a square and scales it down', async () => {
    const file = await prepareAvatar(await picture(2000, 1200));

    expect(file.type).toBe('image/png');
    expect(await size(file)).toEqual([AVATAR_PICTURE_SIZE, AVATAR_PICTURE_SIZE]);
  });

  it('cuts a tall picture to a square', async () => {
    const file = await prepareAvatar(await picture(300, 900, 'image/jpeg'));

    expect(await size(file)).toEqual([300, 300]);
  });

  it('does not make a small picture larger', async () => {
    const file = await prepareAvatar(await picture(64, 64));

    expect(await size(file)).toEqual([64, 64]);
  });

  it('leaves a file the browser cannot draw as it is', async () => {
    const svg = new File(['<svg xmlns="http://www.w3.org/2000/svg"/>'], 'a.svg', { type: 'image/svg+xml' });

    expect(await prepareAvatar(svg)).toBe(svg);
  });

  it('leaves a broken picture as it is', async () => {
    const broken = new File([new Uint8Array([1, 2, 3])], 'a.png', { type: 'image/png' });

    expect(await prepareAvatar(broken)).toBe(broken);
  });
});
