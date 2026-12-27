import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import PublishWikiPage from './PublishWikiPage.svelte';

function setup(status = 200) {
  const xfetch = vi.fn(() =>
    status === 200
      ? Promise.resolve({
          json: () =>
            Promise.resolve({
              data: {
                id: 'g1',
                title: 'Sprint 4',
                projectId: '',
                teamId: 't1',
                departmentId: '',
                organizationId: '',
              },
            }),
        } as Response)
      : Promise.reject([new Error('no'), { status }]),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(PublishWikiPage, {
    path: '/api/retros/r1',
    name: 'Sprint 4',
    labels: () => ({ actionItemsLabel: 'Action Items', linksLabel: 'Links' }),
    notice: 'Adds a page',
    xfetch: xfetch as any,
    notifications,
    closeModal: vi.fn(),
  });

  return { xfetch, notifications, submit: page.getByTestId('retro-publish-wiki-submit') };
}

describe('publishing a retro to the team wiki', () => {
  it('titles the page after the retro and links to it', async () => {
    const { xfetch, notifications, submit } = setup();

    await submit.click();

    await expect.element(page.getByRole('link', { name: 'Sprint 4' })).toHaveAttribute('href', '/team/t1/wiki/g1');
    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/wiki-page', {
      body: { title: 'Sprint 4', actionItemsLabel: 'Action Items', linksLabel: 'Links' },
    });
    expect(notifications.success).toHaveBeenCalled();
  });

  it("says when the person can't write in the wiki", async () => {
    const { submit } = setup(403);

    await submit.click();

    await expect.element(page.getByRole('alert')).toHaveTextContent("Only those who can edit the team's wiki");
  });
});
