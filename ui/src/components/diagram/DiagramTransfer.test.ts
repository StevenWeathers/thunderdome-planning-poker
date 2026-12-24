import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramTransfer from './DiagramTransfer.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DiagramTransfer', () => {
  const show = (mode: 'clone' | 'move') => {
    const xfetch = vi.fn((path: string) =>
      answer(
        path.includes('transfer-targets')
          ? [{ id: 'other', name: 'Platform', projectKey: 'PLT' }]
          : { id: 'new', projectId: 'p' },
      ),
    );
    const onDone = vi.fn();
    render(DiagramTransfer, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      projectId: 'p',
      diagram: { id: 'd', name: 'Flow' },
      mode,
      onDone,
      onClose: vi.fn(),
    });

    return { xfetch, onDone };
  };

  it('clones within the project by default', async () => {
    const { xfetch, onDone } = show('clone');

    await expect.element(page.getByTestId('diagram-transfer-name')).toHaveValue('Clone of Flow');
    await expect.element(page.getByTestId('diagram-transfer-note')).not.toBeInTheDocument();
    await page.getByTestId('diagram-transfer-submit').click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith({ projectId: 'p', diagramId: 'new' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/clone', {
      body: { name: 'Clone of Flow', targetProjectId: '', version: 0 },
    });
  });

  it('moves only once a project is chosen, saying what is left behind', async () => {
    const { xfetch, onDone } = show('move');

    await expect.element(page.getByTestId('diagram-transfer-note')).toBeInTheDocument();
    await expect.element(page.getByTestId('diagram-transfer-submit')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('diagram-transfer-target'), 'other');
    await page.getByTestId('diagram-transfer-submit').click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith({ projectId: 'other', diagramId: 'd' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/project', {
      method: 'PUT',
      body: { targetProjectId: 'other' },
    });
  });
});
