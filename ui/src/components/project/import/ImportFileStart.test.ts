import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ImportFileStart from './ImportFileStart.svelte';

const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

function setup(
  answer: () => Promise<unknown> = () =>
    Promise.resolve({ json: () => Promise.resolve({ data: { id: 'i1', state: 'ready' } }) }),
) {
  const xfetch = vi.fn(answer);
  const onstarted = vi.fn();
  const notifications = { danger: vi.fn() } as any;
  render(ImportFileStart, { projectId: 'p1', format: 'csv', onstarted, xfetch: xfetch as any, notifications });

  return { xfetch, onstarted, notifications };
}

const csv = (name = 'issues.csv') => new File(['title\nOne\n'], name, { type: 'text/csv' });

describe('ImportFileStart', () => {
  it('has nothing to read until a file is chosen', async () => {
    setup();

    await expect.element(page.getByTestId('import-file-read')).toBeDisabled();
  });

  it('sends the file as it is and hands over the import that started', async () => {
    const { xfetch, onstarted } = setup();
    const file = csv();

    await userEvent.upload(page.getByTestId('import-file-input'), file);
    await expect.element(page.getByTestId('import-file-name')).toHaveTextContent('issues.csv');
    await userEvent.click(page.getByTestId('import-file-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalledWith({ id: 'i1', state: 'ready' }));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports/file?format=csv', {
      method: 'POST',
      body: expect.any(File),
      headers: { 'content-type': 'application/octet-stream' },
    });
  });

  it('says why the file was refused', async () => {
    const { notifications, onstarted } = setup(() => failure('IMPORT_FILE_DUPLICATE_KEY'));

    await userEvent.upload(page.getByTestId('import-file-input'), csv());
    await userEvent.click(page.getByTestId('import-file-read'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('have the same key')),
    );
    expect(onstarted).not.toHaveBeenCalled();
  });

  it('turns down a file over the limit without sending it', async () => {
    const { xfetch, notifications } = setup();
    const big = new File([new Uint8Array(10 * 1024 * 1024 + 1)], 'big.csv', { type: 'text/csv' });

    await userEvent.upload(page.getByTestId('import-file-input'), big);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('over 10 MB')));
    await expect.element(page.getByTestId('import-file-read')).toBeDisabled();
    expect(xfetch).not.toHaveBeenCalled();
  });
});
