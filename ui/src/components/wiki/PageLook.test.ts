import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import PageLook from './PageLook.svelte';

describe('choosing a page icon and cover', () => {
  it('saves what is chosen', async () => {
    const onSave = vi.fn();
    render(PageLook, { icon: '', cover: '', onSave, onClose: vi.fn() });

    await page.getByRole('button', { name: '🚀' }).click();
    await page.getByRole('button', { name: 'Purple' }).click();
    await page.getByTestId('wiki-look-save').click();

    expect(onSave).toHaveBeenCalledWith({ icon: '🚀', cover: 'color:purple' });
  });

  it('takes them away, and offers an image only when one can be uploaded', async () => {
    const onSave = vi.fn();
    render(PageLook, { icon: '📘', cover: 'color:red', onSave, onClose: vi.fn() });

    expect(page.getByLabelText('Cover image file').query()).toBeNull();
    await userEvent.clear(page.getByRole('textbox', { name: 'Icon' }));
    await page.getByRole('button', { name: 'None' }).click();
    await page.getByTestId('wiki-look-save').click();

    expect(onSave).toHaveBeenCalledWith({ icon: '', cover: '' });
  });

  it('keeps the address of an uploaded image', async () => {
    const onSave = vi.fn();
    const uploadImage = vi.fn().mockResolvedValue('/api/projects/p/wiki/files/i');
    render(PageLook, { icon: '', cover: '', uploadImage, onSave, onClose: vi.fn() });

    await userEvent.upload(
      page.getByLabelText('Cover image file'),
      new File([new Uint8Array([1])], 'a.png', { type: 'image/png' }),
    );
    await vi.waitFor(() => expect(uploadImage).toHaveBeenCalled());
    await page.getByTestId('wiki-look-save').click();

    expect(onSave).toHaveBeenCalledWith({ icon: '', cover: '/api/projects/p/wiki/files/i' });
  });
});
