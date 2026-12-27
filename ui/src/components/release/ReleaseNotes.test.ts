import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ReleaseNotes from './ReleaseNotes.svelte';

const notes = (changes = {}) => ({
  releaseId: 'r1',
  title: '1.0',
  body: '',
  version: 0,
  publishedAt: null,
  updatedAt: null,
  portalSlug: '',
  ...changes,
});

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('ReleaseNotes', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), info: vi.fn() } as any;
  beforeEach(() => vi.clearAllMocks());

  const show = (xfetch: any, isAdmin = true) =>
    render(ReleaseNotes, {
      xfetch,
      notifications,
      projectPrefix: '/api/projects/p1',
      releaseId: 'r1',
      isAdmin,
      released: true,
    });

  it('shows members a draft without a way to change it', async () => {
    show(
      vi.fn(() => respond(notes({ title: 'Spring', body: '<p>Faster boards</p>', version: 2 }))),
      false,
    );

    await expect.element(page.getByRole('heading', { name: 'Spring' })).toBeVisible();
    await expect.element(page.getByText('Faster boards')).toBeVisible();
    await expect.element(page.getByText('Draft')).toBeVisible();
    expect(page.getByRole('button', { name: 'Edit' }).query()).toBeNull();
  });

  it('shows members nothing before notes are written', async () => {
    const xfetch = vi.fn(() => respond(notes()));
    show(xfetch, false);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByText('Release notes').query()).toBeNull();
  });

  it('starts from work items, adding to what is written, and saves the version it opened', async () => {
    const xfetch = vi.fn((url: string, options?: any) => {
      if (url.endsWith('/work-items')) {
        return respond([{ typeName: 'Story', titles: ['Dark <mode>'] }]);
      }
      return respond(options?.method === 'PUT' ? notes({ version: 4 }) : notes({ body: '<p>Hello</p>', version: 3 }));
    });
    show(xfetch);

    await userEvent.click(page.getByRole('button', { name: 'Edit' }));
    await expect.element(page.getByRole('textbox', { name: 'Release notes' })).toHaveTextContent('Hello');
    await userEvent.click(page.getByRole('button', { name: 'Start from work items' }));
    await expect
      .element(page.getByRole('textbox', { name: 'Release notes' }))
      .toHaveTextContent('HelloStoryDark <mode>');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    const save = xfetch.mock.calls.find(call => call[1]?.method === 'PUT')!;
    expect(save[0]).toBe('/api/projects/p1/releases/r1/notes');
    expect(save[1].body.version).toBe(3);
    expect(save[1].body.body).toContain('Hello');
    expect(save[1].body.body).toContain('Dark &lt;mode&gt;');
  });

  it('publishes a draft when a portal can show it', async () => {
    const xfetch = vi.fn((_url: string, options?: any) =>
      respond(notes({ version: 1, portalSlug: 'acme', publishedAt: options?.method === 'POST' ? '2027-01-01' : null })),
    );
    show(xfetch);

    await userEvent.click(page.getByRole('button', { name: 'Publish', exact: true }));

    await expect.element(page.getByRole('button', { name: 'Unpublish' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/releases/r1/notes/publish', { method: 'POST' });
  });

  it('says why a draft cannot be published without a portal', async () => {
    show(vi.fn(() => respond(notes({ version: 1 }))));

    await expect.element(page.getByText(/needs a feedback portal/)).toBeVisible();
    expect(page.getByRole('button', { name: 'Publish', exact: true }).query()).toBeNull();
  });

  it('keeps the typing when someone else saved first', async () => {
    const xfetch = vi.fn((_url: string, options?: any) =>
      options?.method === 'PUT'
        ? Promise.reject([
            new Error(),
            { status: 409, json: () => Promise.resolve({ error: 'RELEASE_NOTES_CHANGED' }) },
          ])
        : respond(notes()),
    );
    show(xfetch);

    await userEvent.click(page.getByRole('button', { name: 'Write release notes' }));
    await userEvent.fill(page.getByLabelText('Title'), 'Mine');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('Someone else saved')),
    );
    await expect.element(page.getByLabelText('Title')).toHaveValue('Mine');
  });
});
