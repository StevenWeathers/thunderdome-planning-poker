import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import DiagramEditor from './DiagramEditor.svelte';
import type { DiagramData } from '../../types/diagram';

const empty: DiagramData = { nodes: [], edges: [] };

describe('DiagramEditor', () => {
  it('adds, connects, deletes and undoes', async () => {
    const onChange = vi.fn<(data: DiagramData) => void>();
    render(DiagramEditor, { initial: empty, onChange });
    const latest = () => onChange.mock.lastCall![0];

    await page.getByRole('button', { name: 'Add Database' }).click();
    await page.getByRole('button', { name: 'Add Queue' }).click();
    expect(latest().nodes.map(n => n.type)).toEqual(['database', 'queue']);

    page.getByTestId('diagram-canvas').element().focus();
    await userEvent.keyboard('{Control>}a{/Control}');
    await page.getByRole('button', { name: 'Connect the two selected shapes' }).click();
    expect(latest().edges).toHaveLength(1);

    await userEvent.fill(page.getByTestId('diagram-label'), 'publishes');
    await userEvent.tab();
    expect(latest().edges[0].text).toBe('publishes');

    page.getByTestId('diagram-canvas').element().focus();
    await userEvent.keyboard('{Control>}a{/Control}{Delete}');
    expect(latest()).toEqual(empty);
    await userEvent.keyboard('{Control>}z{/Control}');
    expect(latest().nodes).toHaveLength(2);
  });

  it('offers no changes when read only', async () => {
    const onChange = vi.fn();
    render(DiagramEditor, {
      initial: {
        nodes: [{ id: 'a', type: 'server', x: 0, y: 0, w: 100, h: 60, text: 'Web', color: 'default' }],
        edges: [],
      },
      readonly: true,
      onChange,
    });

    expect(page.getByRole('button', { name: 'Add Database' }).query()).toBeNull();
    await page.getByTestId('diagram-node-server').click();
    await userEvent.keyboard('{Delete}{ArrowRight}');
    expect(onChange).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('diagram-node-server')).toBeInTheDocument();
  });
});
