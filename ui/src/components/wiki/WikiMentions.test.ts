import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(mentionable: () => Promise<any>) {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (path.endsWith('/mentionable')) {
      return mentionable();
    }
    return ok(options?.body ? { id: 'a', ...options.body } : []);
  });
  render(Wiki, {
    apiPrefix: '/api/teams/t',
    basePath: '/team/t/wiki',
    canWrite: true,
    isAdmin: false,
    router: { route: vi.fn() },
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });

  return { xfetch };
}

describe('mentions in wiki pages', () => {
  afterEach(() => localStorage.clear());

  it('asks who there is once something is written, and mentions them', async () => {
    const { xfetch } = setup(() => ok([{ id: '0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11', name: 'Ada' }]));
    expect(xfetch).not.toHaveBeenCalledWith('/api/teams/t/wiki/mentionable', undefined);

    await userEvent.click(page.getByTestId('wiki-add-page'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Plan');
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('Ask @Ad');
    await userEvent.click(page.getByRole('option', { name: 'Ada' }));
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => {
      const saved = xfetch.mock.calls.find(([path, options]) => path === '/api/teams/t/wiki/pages' && options?.body);
      expect(saved?.[1].body.bodyHtml).toContain('data-mention="0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"');
    });
  });

  it('still lets a page be written when who there is cannot be had', async () => {
    setup(() => Promise.reject([new Error(), { status: 500 }]));

    await userEvent.click(page.getByTestId('wiki-add-page'));
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('Ask @Ad');

    await expect.element(page.getByRole('textbox', { name: 'Page content' })).toHaveTextContent('Ask @Ad');
  });
});
