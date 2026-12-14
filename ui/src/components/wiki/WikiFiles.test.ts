import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiEditor from './WikiEditor.svelte';
import RichText from '../workitem/RichText.svelte';
import type { WikiContent } from '../../types/wiki';

const link = '/api/teams/t/wiki/attachments/f1';

function setup(content: WikiContent) {
  const onChange = vi.fn();
  const uploadFile = vi.fn(async (file: File) => ({ url: link, name: file.name }));
  const uploadImage = vi.fn(async () => '/api/teams/t/wiki/files/i1');
  render(WikiEditor, {
    content,
    apiPrefix: '/api/teams/t',
    xfetch: vi.fn() as any,
    notifications: { danger: vi.fn() } as any,
    uploadFile,
    uploadImage,
    onChange,
  });

  return { uploadFile, uploadImage, latest: () => onChange.mock.lastCall?.[0] as WikiContent };
}

const pdf = () => new File(['%PDF-'], 'plan.pdf', { type: 'application/pdf' });

function drop(target: Element, ...files: File[]) {
  const transfer = new DataTransfer();
  files.forEach(file => transfer.items.add(file));
  target.dispatchEvent(new DragEvent('drop', { dataTransfer: transfer, bubbles: true, cancelable: true }));
}

describe('wiki files', () => {
  it('links to a file chosen in rich text', async () => {
    const { uploadFile, latest } = setup({ format: 'rich', bodyHtml: '', markdown: '' });

    await expect.element(page.getByRole('button', { name: 'Attach file' })).toBeVisible();
    await userEvent.upload(page.getByLabelText('File', { exact: true }), pdf());

    await vi.waitFor(() => expect(latest().bodyHtml).toContain(`href="${link}"`));
    expect(latest().bodyHtml).toContain('plan.pdf');
    expect(uploadFile).toHaveBeenCalledTimes(1);
  });

  it('links to a file chosen in Markdown', async () => {
    const { latest } = setup({ format: 'markdown', bodyHtml: '', markdown: '' });

    await userEvent.upload(page.getByLabelText('File', { exact: true }), pdf());

    await vi.waitFor(() => expect(latest().markdown).toBe(`[plan.pdf](${link})`));
  });

  it('takes a dropped image as an image and anything else as a file', async () => {
    const { uploadFile, uploadImage, latest } = setup({ format: 'markdown', bodyHtml: '', markdown: '' });
    const source = page.getByRole('textbox', { name: 'Markdown source' });
    await expect.element(source).toBeVisible();

    drop(source.element(), new File(['png'], 'chart.png', { type: 'image/png' }), pdf());

    await vi.waitFor(() => expect(latest().markdown).toContain('![chart](/api/teams/t/wiki/files/i1)'));
    await vi.waitFor(() => expect(latest().markdown).toContain(`[plan.pdf](${link})`));
    expect(uploadFile).toHaveBeenCalledTimes(1);
    expect(uploadImage).toHaveBeenCalledTimes(1);
  });

  it('downloads a linked file without the router taking the click', async () => {
    render(RichText, { html: `<p><a href="${link}">plan.pdf</a> <a href="/team/t">team</a></p>` });

    await expect.element(page.getByRole('link', { name: 'plan.pdf' })).toHaveAttribute('target', '_blank');
    await expect.element(page.getByRole('link', { name: 'plan.pdf' })).toHaveAttribute('download');
    await expect.element(page.getByRole('link', { name: 'team' })).not.toHaveAttribute('target');
  });
});

describe('the editor appearing', () => {
  it('leaves the cursor where someone is typing', async () => {
    const elsewhere = document.createElement('input');
    document.body.appendChild(elsewhere);
    elsewhere.focus();

    setup({ format: 'rich', bodyHtml: '<p>already written</p>', markdown: '' });

    await expect.element(page.getByRole('textbox', { name: 'Page content' })).toHaveTextContent('already written');
    await new Promise(resolve => setTimeout(resolve, 100));
    expect(document.activeElement).toBe(elsewhere);
    elsewhere.remove();
  });
});
