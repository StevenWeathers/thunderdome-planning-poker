import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardSaveTemplate from './SketchboardSaveTemplate.svelte';

function show(xfetch: ReturnType<typeof vi.fn>) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const onClose = vi.fn();
  render(SketchboardSaveTemplate, {
    xfetch: xfetch as never,
    notifications: notifications as never,
    apiPrefix: '/api/teams/t',
    sketchboardId: 's',
    suggested: 'Release plan',
    onClose,
  });

  return { notifications, onClose };
}

describe('SketchboardSaveTemplate', () => {
  it('saves the board under the name given', async () => {
    const xfetch = vi.fn().mockResolvedValue({});
    const { onClose } = show(xfetch);

    await page.getByRole('textbox').fill('Planning');
    await page.getByTestId('sketchboard-template-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/sketchboard-templates', {
      method: 'POST',
      body: { name: 'Planning', sketchboardId: 's' },
    });
    await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  it('stays open and says the name is taken', async () => {
    const response = { json: () => Promise.resolve({ error: 'SKETCHBOARD_TEMPLATE_EXISTS' }) };
    const { notifications, onClose } = show(vi.fn().mockRejectedValue([new Error(), response]));

    await page.getByTestId('sketchboard-template-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith(expect.stringMatching(/already/i)));
    expect(onClose).not.toHaveBeenCalled();
  });
});
