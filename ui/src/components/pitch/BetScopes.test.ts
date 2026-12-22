import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import BetScopes from './BetScopes.svelte';

const item = (id: string, title: string, niceToHave = false) => ({
  id,
  itemKey: `PIT-${id}`,
  title,
  statusId: 'todo',
  niceToHave,
});

const lookups = { types: [], priorities: [], statuses: [{ id: 'todo', category: 'todo', name: 'Waiting' }] } as any;

describe('BetScopes', () => {
  it('lists each scope with its tasks and marks what can be cut', async () => {
    const onChanged = vi.fn();
    const xfetch = vi.fn((url: string) =>
      Promise.resolve(
        new Response(
          JSON.stringify({
            data: url.includes('parentId=2') ? [item('3', 'Choose a ranker')] : [],
            meta: { count: 1 },
          }),
        ),
      ),
    );
    render(BetScopes, {
      scopes: [item('2', 'Index titles')] as any,
      lookups,
      projectId: 'p1',
      projectPrefix: '/api/projects/p1',
      onChanged,
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
    });

    await expect.element(page.getByTestId('bet-task')).toHaveTextContent('Choose a ranker');
    await page.getByLabelText('Nice to have').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/2/nice-to-have', {
      method: 'PUT',
      body: { niceToHave: true },
    });
  });
});
