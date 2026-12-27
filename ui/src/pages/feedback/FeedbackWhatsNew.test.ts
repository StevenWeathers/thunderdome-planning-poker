import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import FeedbackWhatsNew from './FeedbackWhatsNew.svelte';

const ok = (data: any) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const portal = { slug: 'acme', projectName: 'Acme', title: '', description: '', categories: [], hasReleaseNotes: true };
const entry = {
  releaseId: 'r1',
  title: 'Spring release',
  body: '<p>Boards are faster</p>',
  releasedAt: '2027-03-01T10:00:00Z',
  ideas: [{ id: 'i1', title: 'Faster boards', status: 'shipped' }],
};
const notifications = { success: vi.fn(), danger: vi.fn(), info: vi.fn() } as any;

describe('FeedbackWhatsNew', () => {
  it('lists what shipped, each with a link and its ideas', async () => {
    const xfetch = vi.fn((url: string) =>
      url.includes('/release-notes') ? ok({ entries: [entry], total: 1 }) : ok(portal),
    );
    render(FeedbackWhatsNew, { xfetch: xfetch as any, notifications, slug: 'acme' });

    await expect
      .element(page.getByRole('link', { name: 'Spring release' }))
      .toHaveAttribute('href', expect.stringContaining('/feedback/acme/whats-new/r1'));
    await expect.element(page.getByText('Boards are faster')).toBeVisible();
    await expect.element(page.getByText('Faster boards')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Ideas' })).toBeVisible();
  });

  it('says so when an entry is not published', async () => {
    const xfetch = vi.fn((url: string) =>
      url.includes('/release-notes') ? Promise.reject([new Error(), { status: 404 }]) : ok(portal),
    );
    render(FeedbackWhatsNew, { xfetch: xfetch as any, notifications, slug: 'acme', releaseId: 'r2' });

    await expect.element(page.getByTestId('feedback-notes-missing')).toBeVisible();
  });
});
