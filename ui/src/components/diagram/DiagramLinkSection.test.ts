import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramLinkSection from './DiagramLinkSection.svelte';

const diagrams = [
  { id: 'here', name: 'Overview' },
  { id: 'there', name: 'Payments' },
];

function show(props: Record<string, unknown> = {}) {
  const onChange = vi.fn();
  const onOpenDiagram = vi.fn();
  render(DiagramLinkSection, {
    xfetch: vi.fn() as any,
    apiPrefix: '/api/projects/p',
    link: undefined,
    diagramId: 'here',
    diagrams,
    loadDiagrams: () => Promise.resolve(diagrams),
    onChange,
    onOpenDiagram,
    ...props,
  });

  return { onChange, onOpenDiagram };
}

describe('DiagramLinkSection', () => {
  it('links to another diagram of the project, not the one it is on', async () => {
    const { onChange } = show();

    await page.getByRole('combobox').selectOptions('diagram');
    await page.getByTestId('diagram-link-search').click();
    await expect.poll(() => page.getByTestId('diagram-link-result').elements().length).toBe(1);
    await page.getByTestId('diagram-link-result').click();

    expect(onChange).toHaveBeenCalledWith({ type: 'diagram', id: 'there', label: 'Payments' });
  });

  it('opens the linked diagram by what it is called now', async () => {
    const { onOpenDiagram } = show({ link: { type: 'diagram', id: 'there', label: 'Billing' } });

    await page.getByRole('button', { name: 'Payments' }).click();
    expect(onOpenDiagram).toHaveBeenCalledWith('there');
  });

  it('says when the linked diagram is gone', async () => {
    show({ link: { type: 'diagram', id: 'deleted', label: 'Old flow' } });

    await expect
      .element(page.getByTestId('diagram-link-unavailable'))
      .toHaveTextContent('Diagram Old flow is unavailable');
    await expect.element(page.getByTestId('diagram-link-open')).not.toBeInTheDocument();
  });
});
