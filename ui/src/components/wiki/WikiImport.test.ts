import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiImport from './WikiImport.svelte';

const zip = new File(['zip'], 'TD.zip', { type: 'application/zip' });

function setup(answer: () => Promise<unknown>) {
  const xfetch = vi.fn(answer);
  const danger = vi.fn();
  const onImported = vi.fn();
  render(WikiImport, {
    path: '/api/teams/1/wiki/import',
    xfetch: xfetch as any,
    notifications: { danger, success: vi.fn() } as any,
    onImported,
    toggleClose: vi.fn(),
  });

  return { xfetch, danger, onImported };
}

async function upload() {
  await userEvent.upload(page.getByLabelText('Export zip'), zip);
  await page.getByRole('button', { name: 'Import', exact: true }).click();
}

describe('importing from Confluence', () => {
  it('uploads the zip, and says what came across', async () => {
    const result = { pages: 3, images: 1, files: 2, skippedImages: 1, skippedFiles: 0, emptiedPages: 0 };
    const { xfetch, onImported } = setup(() => Promise.resolve({ json: () => Promise.resolve({ data: result }) }));

    await upload();

    await expect.element(page.getByRole('status')).toHaveTextContent('Imported pages: 3, images: 1, files: 2.');
    await expect.element(page.getByRole('status')).toHaveTextContent('Images: 1, files: 0.');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/import/confluence', {
      method: 'POST',
      body: expect.any(File),
      headers: { 'content-type': 'application/zip' },
    });
    expect(onImported).toHaveBeenCalled();
  });

  it('says why a file was not taken', async () => {
    const { danger, onImported } = setup(() =>
      Promise.reject([
        new Error(),
        { status: 400, json: () => Promise.resolve({ error: 'CONFLUENCE_EXPORT_INVALID' }) },
      ]),
    );

    await upload();

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith("That isn't a Confluence space exported as HTML."));
    expect(onImported).not.toHaveBeenCalled();
  });
});
