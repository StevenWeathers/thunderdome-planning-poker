import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramTransfer from './DiagramTransfer.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DiagramTransfer', () => {
  const show = (mode: 'clone' | 'move') => {
    const xfetch = vi.fn((path: string) =>
      answer(
        path.endsWith('diagram-targets')
          ? [
              { kind: 'project', id: 'p', name: 'Here' },
              { kind: 'team', id: 'other', name: 'Platform', organizationId: 'o' },
            ]
          : { id: 'new' },
      ),
    );
    const onDone = vi.fn();
    render(DiagramTransfer, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      apiPrefix: '/api/projects/p',
      route: '/projects/p/diagrams',
      diagram: { id: 'd', name: 'Flow' },
      mode,
      onDone,
      onClose: vi.fn(),
    });

    return { xfetch, onDone };
  };

  it('clones for the same owner by default', async () => {
    const { xfetch, onDone } = show('clone');

    await expect.element(page.getByTestId('diagram-transfer-name')).toHaveValue('Clone of Flow');
    await expect.element(page.getByTestId('diagram-transfer-note')).not.toBeInTheDocument();
    await page.getByTestId('diagram-transfer-submit').click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith({ route: '/projects/p/diagrams', diagramId: 'new' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/clone', {
      body: { name: 'Clone of Flow', version: 0 },
    });
  });

  it('moves only once an owner is chosen, saying what is left behind', async () => {
    const { xfetch, onDone } = show('move');

    await expect.element(page.getByTestId('diagram-transfer-note')).toBeInTheDocument();
    await expect.element(page.getByTestId('diagram-transfer-submit')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('diagram-transfer-target'), 'other');
    await page.getByTestId('diagram-transfer-submit').click();

    await vi.waitFor(() =>
      expect(onDone).toHaveBeenCalledWith({ route: '/organization/o/team/other/diagrams', diagramId: 'd' }),
    );
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/move', {
      method: 'POST',
      body: { kind: 'team', id: 'other' },
    });
  });
});
