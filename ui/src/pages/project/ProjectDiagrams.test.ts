import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectDiagrams from './ProjectDiagrams.svelte';
import { user } from '../../stores';

const diagram = (id: string, name: string, text: string) => ({
  id,
  name,
  description: '',
  version: 0,
  data: { nodes: [{ id: 'n', type: 'server', x: 0, y: 0, w: 100, h: 60, text, color: 'default' }], edges: [] },
});

describe('ProjectDiagrams search', () => {
  it('finds diagrams by what their shapes say, and links to the shape', async () => {
    user.create({ id: 'u', name: 'Sam', rank: 'REGISTERED' } as any);
    const xfetch = vi.fn((path: string) =>
      Promise.resolve({
        json: () =>
          Promise.resolve(
            path.endsWith('/diagrams')
              ? { data: [diagram('a', 'First', 'Orders DB'), diagram('b', 'Second', 'Web')] }
              : { data: { name: 'Project' }, meta: {} },
          ),
      }),
    );
    render(ProjectDiagrams, {
      xfetch: xfetch as any,
      router: { route: vi.fn() },
      notifications: { danger: vi.fn() } as any,
      projectId: 'p',
    });

    await userEvent.fill(page.getByTestId('diagram-search'), 'orders');

    await expect.element(page.getByTestId('diagram-match')).toHaveTextContent('Orders DB');
    await expect.element(page.getByText('Second')).not.toBeInTheDocument();
    expect(page.getByRole('link', { name: 'First' }).element().getAttribute('href')).toMatch(/diagrams\/a\?show=n$/);
  });

  it('acts on a diagram with icon buttons named for it', async () => {
    user.create({ id: 'u', name: 'Sam', rank: 'REGISTERED' } as any);
    const xfetch = vi.fn((path: string) =>
      Promise.resolve({
        json: () =>
          Promise.resolve(
            path.endsWith('/diagrams')
              ? { data: [diagram('a', 'First', 'Orders DB')] }
              : { data: { name: 'Project' }, meta: { role: 'ADMIN' } },
          ),
      }),
    );
    render(ProjectDiagrams, {
      xfetch: xfetch as any,
      router: { route: vi.fn() },
      notifications: { danger: vi.fn() } as any,
      projectId: 'p',
    });

    await expect.element(page.getByRole('button', { name: 'Clone First' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Move First' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Delete First' })).toBeVisible();
  });
});
