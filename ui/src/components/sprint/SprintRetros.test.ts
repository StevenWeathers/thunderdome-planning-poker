import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SprintRetros from './SprintRetros.svelte';
import SprintRetroOffer from './SprintRetroOffer.svelte';

const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
const router = { route: vi.fn() };
const api = (retros: unknown[], linkable: unknown[] = []) =>
  vi.fn((endpoint: string, _options?: any) => {
    const found = endpoint.includes('linkable-retros') ? linkable : retros;
    return Promise.resolve({
      json: () => Promise.resolve({ data: found, meta: { count: found.length } }),
    } as Response);
  });

describe('SprintRetros component', () => {
  const props = { notifications, router, projectId: 'project-1', sprintId: 'sprint-1' };

  it("lists the sprint's retros and links an existing one to the sprint", async () => {
    const xfetch = api([{ id: 'retro-1', name: 'Sprint 4 retro' }], [{ id: 'retro-2', name: 'Loose retro' }]);
    render(SprintRetros, { ...props, xfetch });

    await expect.element(page.getByRole('link', { name: 'Sprint 4 retro' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/project-1/retros?sprintId=sprint-1&limit=100');
    await page.getByTestId('sprint-retro-link').click();
    await page.getByRole('button', { name: 'Add', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/project-1/retros/retro-2', {
      method: 'POST',
      body: { sprintId: 'sprint-1' },
    });
    expect(
      xfetch.mock.calls.some(([url]) => url.startsWith('/api/projects/project-1/linkable-retros?withoutSprint=true')),
    ).toBe(true);
  });

  it('offers no changes to someone who may only look', async () => {
    render(SprintRetros, { ...props, xfetch: api([]), readOnly: true });

    await expect.element(page.getByText('No retrospectives for this sprint yet.')).toBeVisible();
    expect(page.getByTestId('sprint-retro-start').query()).toBeNull();
    expect(page.getByTestId('sprint-retro-link').query()).toBeNull();
  });
});

describe('SprintRetroOffer component', () => {
  it('can be put off', async () => {
    const toggleClose = vi.fn();
    render(SprintRetroOffer, {
      xfetch: api([]),
      notifications,
      router,
      toggleClose,
      sprint: { id: 'sprint-1', projectId: 'project-1', name: 'Sprint 4' } as any,
    });

    await expect.element(page.getByText('Sprint 4 is complete. Start its retro?')).toBeVisible();
    await page.getByRole('button', { name: 'Not now' }).click();

    expect(toggleClose).toHaveBeenCalled();
  });
});
