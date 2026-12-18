import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import ProfileTransfer from './ProfileTransfer.svelte';

const path = '/api/organizations/o1/certification-records';

function setup(errors: { row: number; code: string; value: string }[]) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const handleImported = vi.fn();
  const xfetch = vi.fn((url: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve(
      new Response(
        JSON.stringify({
          data: { rows: 2, added: 2, updated: 0, unchanged: 0, errors, applied: !url.includes('preview') },
        }),
      ),
    ),
  );
  render(ProfileTransfer, {
    xfetch,
    notifications: notifications as any,
    path,
    title: 'Certification records',
    help: 'Help',
    testid: 'transfer',
    handleImported,
  });

  return { xfetch, handleImported };
}

async function chooseFile() {
  await userEvent.click(page.getByTestId('transfer-import'));
  await userEvent.upload(page.getByLabelText('CSV file'), new File(['Email,Certification'], 'records.csv'));
}

describe('ProfileTransfer', () => {
  it('previews a file before saving it', async () => {
    const { xfetch, handleImported } = setup([]);

    await chooseFile();
    await expect.element(page.getByTestId('profile-import-summary')).toHaveTextContent('To add: 2.');
    expect(xfetch).toHaveBeenLastCalledWith(`${path}/import?preview=true`, expect.objectContaining({ method: 'POST' }));
    expect(handleImported).not.toHaveBeenCalled();

    await userEvent.click(page.getByTestId('profile-import-save'));
    expect(xfetch).toHaveBeenLastCalledWith(`${path}/import`, expect.objectContaining({ method: 'POST' }));
    await vi.waitFor(() => expect(handleImported).toHaveBeenCalled());
  });

  it('will not save a file with errors', async () => {
    setup([{ row: 3, code: 'UNKNOWN_PERSON', value: 'x@example.com' }]);

    await chooseFile();
    await expect.element(page.getByTestId('profile-import-error')).toHaveTextContent('Row 3: Not a member');
    await expect.element(page.getByTestId('profile-import-save')).toBeDisabled();
  });
});
