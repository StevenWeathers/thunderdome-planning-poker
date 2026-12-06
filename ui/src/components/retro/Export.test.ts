import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import Export from './Export.svelte';

const retro = {
  name: 'Sprint 12',
  template: {
    format: { columns: [{ name: 'worked', label: 'Went well', color: 'green' as const, icon: '' as const }] },
  },
  items: [{ id: '1', groupId: 'g1', userId: 'u1', type: 'worked', content: 'Fast deploys' }],
  actionItems: [],
};

const setup = () => {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(Export, { retro, notifications: notifications as any });
  return notifications;
};

describe('Retro export', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('downloads the retro as a Markdown file', async () => {
    let filename = '';
    let blob: Blob | undefined;
    vi.spyOn(URL, 'createObjectURL').mockImplementation(b => {
      blob = b as Blob;
      return 'blob:retro';
    });
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      filename = this.download;
    });
    setup();

    await page.getByRole('button', { name: 'Download Markdown' }).click();

    expect(filename).toBe('Sprint_12-retro.md');
    expect(await blob!.text()).toContain('## Went well\n\n- Fast deploys');
  });

  it('copies the Markdown to the clipboard', async () => {
    const writeText = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
    const notifications = setup();

    await page.getByRole('button', { name: 'Copy Markdown' }).click();

    expect(writeText).toHaveBeenCalledWith(expect.stringContaining('# Sprint 12'));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Markdown copied to clipboard'));
  });

  it('reports when the Markdown cannot be copied', async () => {
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const notifications = setup();

    await page.getByRole('button', { name: 'Copy Markdown' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Unable to copy Markdown'));
  });

  it('opens the print dialog to export a PDF', async () => {
    const print = vi.spyOn(window, 'print').mockImplementation(() => {});
    setup();

    await page.getByRole('button', { name: 'Export PDF' }).click();

    expect(print).toHaveBeenCalledOnce();
  });
});

describe('Retro export publishing', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ana', rank: 'REGISTERED', locale: 'en', subscribed: true } as any);
  });

  afterEach(() => {
    user.delete();
  });

  const publishable = (props: object = {}) =>
    render(Export, {
      retro,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      retroId: 'r1',
      xfetch: vi.fn(() => Promise.reject(new Error('not asked'))) as any,
      isFacilitator: true,
      ...props,
    });

  it('lets a facilitator publish to Confluence', async () => {
    publishable();

    await page.getByRole('button', { name: 'Publish to Confluence/GitLab Wiki' }).click();

    await expect.element(page.getByTestId('retro-publish')).toBeInTheDocument();
  });

  it('offers publishing to no one else', async () => {
    publishable({ isFacilitator: false });

    await expect.element(page.getByRole('button', { name: 'Export PDF' })).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Publish to Confluence/GitLab Wiki' }).query()).toBeNull();
  });

  it('offers publishing to no guest', async () => {
    user.update({ id: 'g1', rank: 'GUEST' } as any);
    publishable();

    await expect.element(page.getByRole('button', { name: 'Export PDF' })).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Publish to Confluence/GitLab Wiki' }).query()).toBeNull();
  });
});
