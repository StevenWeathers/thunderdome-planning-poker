import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramLabels from './DiagramLabels.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DiagramLabels', () => {
  it('renames a label and deletes it once confirmed', async () => {
    const xfetch = vi.fn((path: string, config?: { method?: string }) =>
      answer(config ? null : [{ id: 'l', name: 'Draft', color: 'gray' }]),
    );
    const onChanged = vi.fn();
    render(DiagramLabels, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      projectPrefix: '/api/projects/p',
      onChanged,
      onClose: vi.fn(),
    });

    const name = page.getByRole('textbox');
    await userEvent.fill(name, 'Proposed');
    await userEvent.tab();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-labels/l', {
        method: 'PUT',
        body: { name: 'Proposed', color: 'gray' },
      }),
    );

    await page.getByTestId('diagram-label-delete').click();
    await page.getByTestId('confirm-confirm').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-labels/l', { method: 'DELETE' }),
    );
    expect(onChanged).toHaveBeenCalledTimes(2);
  });
});
