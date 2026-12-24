import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import DiagramEditor from './DiagramEditor.svelte';
import { applyOps } from './diagramOps';
import type { DiagramData, DiagramNode, DiagramOp } from '../../types/diagram';

const empty: DiagramData = { nodes: [], edges: [] };
const server: DiagramNode = { id: 'a', type: 'server', x: 0, y: 0, w: 100, h: 60, text: 'Web', color: 'default' };

/** an editor whose changes go into its drawing, as the page does it */
function open(start: DiagramData = empty, props: Record<string, unknown> = {}) {
  let data = start;
  const onOps = vi.fn((ops: DiagramOp[]) => {
    data = applyOps({ name: '', data }, ops).data;
    void view.rerender({ data });
  });
  const view = render(DiagramEditor, { data, onOps, ...props });

  return { latest: () => data, onOps, view };
}

const canvas = () => page.getByTestId('diagram-canvas').element() as HTMLElement;

describe('DiagramEditor', () => {
  it('adds, connects, deletes and undoes', async () => {
    const { latest } = open();

    await page.getByRole('button', { name: 'Add Database' }).click();
    await page.getByRole('button', { name: 'Add Queue' }).click();
    expect(latest().nodes.map(n => n.type)).toEqual(['database', 'queue']);

    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}');
    await page.getByRole('button', { name: 'Connect the two selected shapes' }).click();
    expect(latest().edges).toHaveLength(1);

    await userEvent.fill(page.getByTestId('diagram-label'), 'publishes');
    await userEvent.tab();
    expect(latest().edges[0].text).toBe('publishes');

    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}{Delete}');
    expect(latest()).toEqual(empty);
    await userEvent.keyboard('{Control>}z{/Control}');
    expect(latest().nodes).toHaveLength(2);
    expect(latest().edges).toHaveLength(1);
  });

  it('undoes only what was done here', async () => {
    const theirs: DiagramData = { nodes: [server], edges: [] };
    const { latest, view } = open();

    await page.getByRole('button', { name: 'Add Database' }).click();
    // someone else's shape arrives afterwards
    const both = { nodes: [...latest().nodes, ...theirs.nodes], edges: [] };
    await view.rerender({ data: both });
    canvas().focus();
    await userEvent.keyboard('{Control>}z{/Control}');

    await expect.poll(() => view.container.querySelectorAll('[data-testid^="diagram-node-"]').length).toBeLessThan(2);
  });

  it('groups shapes, numbers them as steps and edits a label in place', async () => {
    const { latest } = open({ nodes: [server, { ...server, id: 'b', x: 200 }], edges: [] });

    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}{Control>}g{/Control}');
    expect(latest().nodes[0].group).toBeTruthy();
    expect(latest().nodes[0].group).toBe(latest().nodes[1].group);

    await page.getByRole('button', { name: 'Number steps' }).first().click();
    expect(latest().nodes.map(n => n.step)).toEqual([1, 2]);

    await page.getByTestId('diagram-node-server').first().click();
    canvas().focus();
    await userEvent.keyboard('{Escape}');
    await page.getByTestId('diagram-node-server').first().dblClick();
    await userEvent.fill(page.getByTestId('diagram-inline-text'), 'API');
    await userEvent.keyboard('{Enter}');
    expect(latest().nodes[0].text).toBe('API');
  });

  it('shows where others are', async () => {
    open(
      { nodes: [server], edges: [] },
      { others: [{ id: 't', userId: 'u', name: 'Sam', color: '#dc2626', x: 10, y: 10, selected: ['a'], seen: 0 }] },
    );

    await expect.element(page.getByTestId('diagram-cursor')).toHaveTextContent('Sam');
  });

  it('offers no changes when read only', async () => {
    const { onOps } = open({ nodes: [server], edges: [] }, { readonly: true });

    expect(page.getByRole('button', { name: 'Add Database' }).query()).toBeNull();
    await page.getByTestId('diagram-node-server').click();
    await userEvent.keyboard('{Delete}{ArrowRight}');
    expect(onOps).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('diagram-node-server')).toBeInTheDocument();
  });
});
