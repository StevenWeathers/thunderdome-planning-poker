import { describe, expect, it, vi } from 'vitest';
import { wikiFileUploader } from './uploadFile';

const file = (name: string, content = 'words') => new File([content], name, { type: 'text/plain' });

function setup(response: () => Promise<any>, maxBytes = 100) {
  const xfetch = vi.fn(response);
  const notifications = { danger: vi.fn() };

  return {
    xfetch,
    notifications,
    upload: wikiFileUploader(xfetch as any, notifications as any, '/api/teams/t', maxBytes),
  };
}

const stored = () => Promise.resolve({ json: () => Promise.resolve({ data: { id: 'f1', name: 'my notes.txt' } }) });

describe('wikiFileUploader', () => {
  it('sends a file as bytes and says how to link to it', async () => {
    const { xfetch, upload } = setup(stored);

    await expect(upload(file('my notes.txt'))).resolves.toEqual({
      url: '/api/teams/t/wiki/attachments/f1',
      name: 'my notes.txt',
    });
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/wiki/attachments?name=my%20notes.txt', {
      method: 'POST',
      body: expect.any(File),
      headers: { 'content-type': 'application/octet-stream' },
    });
  });

  it.each([
    ['of a type not allowed', 'page.html', 'words'],
    ['too large', 'notes.txt', 'x'.repeat(101)],
  ])('turns down a file %s without sending it', async (_, name, content) => {
    const { xfetch, notifications, upload } = setup(stored);

    await expect(upload(file(name, content))).rejects.toThrow();

    expect(xfetch).not.toHaveBeenCalled();
    expect(notifications.danger).toHaveBeenCalled();
  });

  it('says when the storage is full', async () => {
    const { notifications, upload } = setup(() =>
      Promise.reject([new Error(), { json: () => Promise.resolve({ error: 'ATTACHMENT_QUOTA_REACHED' }) }]),
    );

    await expect(upload(file('notes.txt'))).rejects.toBeTruthy();

    expect(notifications.danger).toHaveBeenCalledWith('The attachment storage is full.');
  });
});
