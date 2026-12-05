import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ItemAttachments from './ItemAttachments.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';
import { formatFileSize, hasAttachmentExtension } from './fileSize';

const person = (id: string, name: string) => ({ id, name, avatar: '', gravatarHash: '', pictureUrl: '' });

const files = [
  {
    id: 'a1',
    itemId: 'i1',
    name: 'spec.pdf',
    contentType: 'application/pdf',
    size: 1536 * 1024,
    createdAt: new Date().toISOString(),
    createdBy: person('me', 'Sam'),
  },
  {
    id: 'a2',
    itemId: 'i1',
    name: 'notes.txt',
    contentType: 'text/plain',
    size: 200,
    createdAt: new Date().toISOString(),
    createdBy: person('other', 'Alex'),
  },
];

function setup({ data = files, isAdmin = false, readOnly = false, failure = '', canUpload = true } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }
    const body = {
      data: {
        attachments: data,
        usedBytes: 3 * 1024 * 1024,
        limitBytes: 500 * 1024 * 1024,
        maxFileBytes: 1024,
        canUpload,
      },
    };

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemAttachments, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    isAdmin,
    readOnly,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

const base = '/api/projects/p1/items/i1/attachments';

describe('ItemAttachments', () => {
  beforeEach(() => {
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as any);
    (AppConfig as any).FeatureProjectAttachments = true;
  });

  it('lists the files with their size and who added them, as downloads', async () => {
    setup();

    const row = page.getByTestId('item-attachment').first();
    await expect.element(row.getByRole('link', { name: 'spec.pdf' })).toHaveAttribute('href', `${base}/a1`);
    await expect.element(row.getByRole('link', { name: 'spec.pdf' })).toHaveAttribute('download', 'spec.pdf');
    await expect.element(row).toHaveTextContent('1.5 MB');
    await expect.element(row).toHaveTextContent('Sam');
    await expect.element(page.getByText('3 MB of 500 MB used in this project')).toBeVisible();
  });

  it('is not there where files are kept in the database', async () => {
    (AppConfig as any).FeatureProjectAttachments = false;
    const { xfetch } = setup();

    expect(page.getByTestId('item-attachments').query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('lets people remove their own files, and admins remove any', async () => {
    const { xfetch, onChange } = setup();

    await expect.element(page.getByRole('button', { name: 'Remove spec.pdf' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Remove notes.txt' }).query()).toBeNull();

    await userEvent.click(page.getByRole('button', { name: 'Remove spec.pdf' }));
    expect(xfetch).toHaveBeenCalledWith(`${base}/a1`, { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('offers admins every file', async () => {
    setup({ isAdmin: true });

    await expect.element(page.getByRole('button', { name: 'Remove notes.txt' })).toBeVisible();
  });

  it('attaches a file, sending it as it is with the name in the address', async () => {
    const { xfetch, notifications, onChange } = setup({ data: [] });
    const file = new File(['hello'], 'my notes.txt', { type: 'text/plain' });

    await userEvent.upload(page.getByTestId('item-attachment-input'), file);

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}?name=my%20notes.txt`, {
        method: 'POST',
        body: file,
        headers: { 'content-type': 'application/octet-stream' },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('File attached.');
  });

  it('refuses a type that is not allowed, or a file that is too large, without asking the server', async () => {
    const { xfetch, notifications } = setup({ data: [] });
    xfetch.mockClear();

    await userEvent.upload(page.getByTestId('item-attachment-input'), new File(['<svg/>'], 'logo.svg'));
    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledTimes(1));
    expect(notifications.danger.mock.calls[0][0]).toContain('Only PNG, JPG');

    await userEvent.upload(page.getByTestId('item-attachment-input'), new File(['a'.repeat(2048)], 'big.txt'));
    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledTimes(2));
    expect(notifications.danger.mock.calls[1][0]).toBe("Files can't be larger than 1 KB.");

    expect(xfetch.mock.calls.filter(([, config]) => config?.method === 'POST')).toHaveLength(0);
  });

  it.each([
    ['ATTACHMENT_QUOTA_REACHED', "This project's attachment storage is full."],
    ['ATTACHMENT_INVALID', 'Only PNG, JPG'],
    ['SOMETHING_ELSE', "Couldn't attach the file."],
  ])('says why the server refused with %s', async (failure, message) => {
    const { notifications } = setup({ data: [], failure });

    await userEvent.upload(page.getByTestId('item-attachment-input'), new File(['hello'], 'notes.txt'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    expect(notifications.danger.mock.calls[0][0]).toContain(message);
  });

  it('keeps the files of a project without a subscription, offering the subscription instead of attaching', async () => {
    const { xfetch } = setup({ canUpload: false });

    await expect.element(page.getByRole('link', { name: 'spec.pdf' })).toBeVisible();
    await expect.element(page.getByTestId('item-attachments-subscribe')).toBeVisible();
    expect(page.getByTestId('item-add-attachment').query()).toBeNull();
    expect(page.getByText(/of 500 MB used/).query()).toBeNull();
    // what was attached can still be removed
    await expect.element(page.getByRole('button', { name: 'Remove spec.pdf' })).toBeVisible();

    await userEvent.click(page.getByRole('button', { name: 'Remove spec.pdf' }));
    expect(xfetch).toHaveBeenCalledWith(`${base}/a1`, { method: 'DELETE' });
  });

  it('does not take dropped files without a subscription', async () => {
    const { xfetch } = setup({ canUpload: false, data: [] });
    xfetch.mockClear();

    await expect.element(page.getByTestId('item-attachments-subscribe')).toBeVisible();
    const dropped = new DataTransfer();
    dropped.items.add(new File(['hello'], 'notes.txt'));
    page
      .getByTestId('item-attachments')
      .element()
      .dispatchEvent(new DragEvent('drop', { dataTransfer: dropped, bubbles: true, cancelable: true }));

    expect(xfetch.mock.calls.filter(([, config]) => config?.method === 'POST')).toHaveLength(0);
  });

  it('says a subscription is needed when the server refuses with that', async () => {
    const { notifications } = setup({ data: [], failure: 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED' });

    await userEvent.upload(page.getByTestId('item-attachment-input'), new File(['hello'], 'notes.txt'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    expect(notifications.danger.mock.calls[0][0]).toContain('Attach files to work items');
  });

  it('only lists the files of an archived item', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByRole('link', { name: 'spec.pdf' })).toBeVisible();
    expect(page.getByTestId('item-add-attachment').query()).toBeNull();
    expect(page.getByRole('button', { name: /Remove/ }).query()).toBeNull();
  });

  it('shows nothing for an archived item without files', async () => {
    setup({ readOnly: true, data: [] });

    await vi.waitFor(() => expect(page.getByTestId('item-attachments').query()).toBeNull());
  });
});

describe('file sizes', () => {
  it('reads as people write it', () => {
    expect(formatFileSize(0)).toBe('0 B');
    expect(formatFileSize(1023)).toBe('1,023 B');
    expect(formatFileSize(1536 * 1024)).toBe('1.5 MB');
    expect(formatFileSize(500 * 1024 * 1024)).toBe('500 MB');
  });

  it('knows the types that can be attached', () => {
    expect(hasAttachmentExtension('Spec.PDF')).toBe(true);
    expect(hasAttachmentExtension('a.tar.gz')).toBe(false);
    expect(hasAttachmentExtension('logo.svg')).toBe(false);
    expect(hasAttachmentExtension('noextension')).toBe(false);
  });
});

describe('ItemAttachments links', () => {
  it('are left to the browser, so the router and the item dialog do not take the click', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup();

    const link = page.getByRole('link', { name: 'spec.pdf' });
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(link).toHaveAttribute('download', 'spec.pdf');
  });
});
