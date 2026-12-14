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

describe('importing a space over a connection', () => {
  it('asks which space, and imports it', async () => {
    const result = { pages: 4, images: 0, files: 0, skippedImages: 0, skippedFiles: 0, emptiedPages: 0 };
    const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
    const xfetch = vi.fn((path: string) => {
      if (path.endsWith('/connections')) {
        return answer([{ id: 'c1', name: 'Our Confluence', provider: 'confluence_cloud', status: 'ok' }]);
      }
      return path.includes('/spaces') ? answer([{ key: 'ENG', name: 'Engineering' }]) : answer(result);
    });
    render(WikiImport, {
      path: '/api/teams/1/wiki/import',
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onImported: vi.fn(),
      toggleClose: vi.fn(),
    });

    await page.getByRole('radio', { name: 'Connection' }).click();
    await page.getByRole('combobox', { name: 'Space', exact: true }).selectOptions('ENG');
    await page.getByRole('button', { name: 'Import', exact: true }).click();

    await expect.element(page.getByRole('status')).toHaveTextContent('Imported pages: 4');
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/1/wiki/import/connection', {
      body: { connectionId: 'c1', spaceKey: 'ENG' },
    });
  });
});
