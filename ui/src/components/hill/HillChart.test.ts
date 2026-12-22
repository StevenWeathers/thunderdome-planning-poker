import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import HillChart from './HillChart.svelte';

const lookups = {
  types: [],
  priorities: [],
  statuses: [
    { id: 'todo', category: 'todo' },
    { id: 'done', category: 'done' },
  ],
} as any;

const items = [
  { id: 'a', itemKey: 'APP-1', title: 'Sync', statusId: 'todo', hillPosition: 30 },
  { id: 'b', itemKey: 'APP-2', title: 'Login', statusId: 'done', hillPosition: 20 },
];

const open = () => {
  const xfetch = vi.fn((_url: string, _options?: unknown) =>
    Promise.resolve({ json: () => Promise.resolve({ data: [] }) }),
  );
  const onChanged = vi.fn();
  render(HillChart, {
    items: items as any,
    lookups,
    projectId: 'p1',
    projectPrefix: '/api/projects/p1',
    onChanged,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onChanged };
};

describe('HillChart', () => {
  it('puts done work at the far end, where it stays', async () => {
    open();

    await expect
      .element(page.getByRole('button', { name: 'APP-2 Login' }).first())
      .toHaveAttribute('data-position', '100');
    await userEvent.click(page.getByTestId('hill-item').nth(1));

    await expect.element(page.getByTestId('hill-selected')).toHaveTextContent('Done work stays at the far end');
    expect(page.getByTestId('hill-save').query()).toBeNull();
  });

  it('follows an item reopened or moved by someone else while selected', async () => {
    const props = {
      items: [{ ...items[0], statusId: 'done' }] as any,
      lookups,
      projectId: 'p1',
      projectPrefix: '/api/projects/p1',
      onChanged: vi.fn(),
      xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) })) as any,
      notifications: { danger: vi.fn() } as any,
    };
    const { rerender } = render(HillChart, props);
    await userEvent.click(page.getByTestId('hill-item'));
    await expect.element(page.getByTestId('hill-dot')).toHaveAttribute('data-position', '100');

    await rerender({ ...props, items: [items[0]] as any });

    await expect.element(page.getByTestId('hill-dot')).toHaveAttribute('data-position', '30');
    await expect.element(page.getByRole('slider')).toHaveValue('30');
  });

  it('moves a dot with a note, from the keyboard too', async () => {
    const { xfetch, onChanged } = open();
    const dot = page.getByRole('button', { name: 'APP-1 Sync' }).first();

    (dot.element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}{ArrowRight}');
    await expect.element(dot).toHaveAttribute('data-position', '40');
    await userEvent.fill(page.getByRole('textbox'), 'spiked');
    await userEvent.click(page.getByTestId('hill-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/a/hill-position', {
      method: 'PUT',
      body: { position: 40, note: 'spiked' },
    });
    await vi.waitFor(() => expect(onChanged).toHaveBeenCalled());
  });
});
