import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramDetails from './DiagramDetails.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DiagramDetails', () => {
  it('saves the description and labels, making a label that is new', async () => {
    const xfetch = vi.fn((path: string, config?: { body?: any; method?: string }) => {
      if (config?.method === 'PUT') return answer(null);
      if (config?.body) return answer({ id: 'new', name: config.body.name, color: 'gray' });
      return answer([{ id: 'old', name: 'Proposed', color: 'blue' }]);
    });
    const onSaved = vi.fn();
    render(DiagramDetails, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      projectPrefix: '/api/projects/p',
      diagramId: 'd',
      description: '',
      labels: [],
      onSaved,
      onClose: vi.fn(),
    });
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    await userEvent.fill(page.getByTestId('diagram-description'), 'How it flows');
    await userEvent.fill(page.getByTestId('diagram-label-input'), 'proposed');
    await page.getByTestId('diagram-label-add').click();
    await userEvent.fill(page.getByTestId('diagram-label-input'), 'Data');
    // what is typed and not added yet is saved too
    await page.getByTestId('diagram-details-save').click();

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/details', {
      method: 'PUT',
      body: { description: 'How it flows', labelIds: ['old', 'new'] },
    });
  });

  it('only shows them to those who cannot change them', async () => {
    const xfetch = vi.fn();
    render(DiagramDetails, {
      xfetch,
      notifications: {} as any,
      projectPrefix: '/api/projects/p',
      diagramId: 'd',
      description: 'How it flows',
      labels: [{ id: 'old', name: 'Proposed', color: 'blue' }],
      readOnly: true,
      onSaved: vi.fn(),
      onClose: vi.fn(),
    });

    await expect.element(page.getByTestId('diagram-label')).toHaveTextContent('Proposed');
    await expect.element(page.getByTestId('diagram-description')).toHaveAttribute('readonly');
    await expect.element(page.getByTestId('diagram-details-save')).not.toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalled();
  });
});
