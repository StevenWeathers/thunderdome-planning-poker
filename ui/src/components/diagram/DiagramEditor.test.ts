import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { clipText } from './diagramClipboard';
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

  it('takes custom fill, border and text colors, and drops the border again', async () => {
    const { latest } = open({ nodes: [server], edges: [] });
    const type = async (name: string, color: string) => {
      await userEvent.fill(page.getByRole('textbox', { name: `${name}: Hex color`, exact: true }), color);
      await userEvent.keyboard('{Enter}');
    };

    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}');
    await type('Color', '#336699');
    await type('Border color', 'ff0000');
    await type('Text color', '#00ff00');
    expect(latest().nodes[0]).toMatchObject({ color: '#336699', strokeColor: '#ff0000', textColor: '#00ff00' });

    await page.getByRole('button', { name: 'Border color: Default' }).click();
    expect(latest().nodes[0]).not.toHaveProperty('strokeColor');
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

  it('asks for the whole window, and leaves it with Escape once nothing else is to be backed out of', async () => {
    const onFull = vi.fn();
    const { view } = open({ nodes: [server], edges: [] }, { onFull });

    await page.getByRole('button', { name: 'Full screen' }).click();
    expect(onFull).toHaveBeenLastCalledWith(true);

    await view.rerender({ full: true });
    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}{Escape}');
    // the first one only lets go of what was selected
    expect(onFull).toHaveBeenCalledTimes(1);
    await userEvent.keyboard('{Escape}');
    expect(onFull).toHaveBeenLastCalledWith(false);
  });

  it('points with the laser pointer without changing anything, those who only look too', async () => {
    const onLaser = vi.fn();
    const { onOps } = open({ nodes: [server], edges: [] }, { onLaser, readonly: true });

    canvas().focus();
    await userEvent.keyboard('k');
    // without the page's styles it has no size to be clicked, so it is pressed directly
    const surface = page.getByTestId('diagram-laser').element() as HTMLElement;
    surface.setPointerCapture = () => {};
    surface.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, pointerId: 1 }));

    expect(onLaser).toHaveBeenCalledWith(expect.any(String), [expect.any(Number), expect.any(Number)]);
    expect(onOps).not.toHaveBeenCalled();

    await userEvent.keyboard('{Escape}');
    await expect.element(page.getByTestId('diagram-laser')).not.toBeInTheDocument();
  });

  it('sets the color of the canvas for everyone, which undo leaves alone', async () => {
    const { latest } = open({ nodes: [server], edges: [] });

    await page.getByRole('button', { name: 'Canvas background' }).click();
    await page.getByRole('button', { name: 'Blue', exact: true }).click();
    expect(latest().background).toBe('blue');
    canvas().focus();
    await userEvent.keyboard('{Control>}z{/Control}');
    expect(latest().background).toBe('blue');

    await page.getByRole('button', { name: 'Default', exact: true }).click();
    expect(latest()).not.toHaveProperty('background');
  });

  it('shows the grid chosen for the diagram', async () => {
    const { latest, view } = open({ nodes: [server], edges: [] });
    const shown = (id: string) => view.container.querySelector(`[data-testid="${id}"]`);

    expect(shown('diagram-grid-dots')).not.toBeNull();
    await page.getByRole('button', { name: 'Canvas background' }).click();
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Grid' }), 'Lines');
    await page.getByRole('button', { name: 'Grid color: Green' }).click();
    expect(latest()).toMatchObject({ grid: 'lines', gridColor: 'green' });
    await expect.poll(() => shown('diagram-grid-lines')?.getAttribute('stroke')).toBe('#86efac');

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Grid' }), 'None');
    await expect.poll(() => shown('diagram-grid')).toBeNull();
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

  it('keeps a locked shape as it is until it is unlocked', async () => {
    const other = { ...server, id: 'b', x: 200 };
    const { latest, view } = open({ nodes: [server, other], edges: [] });
    const drawn = () => view.container.querySelectorAll('[data-testid="diagram-locked"]').length;

    await page.getByTestId('diagram-node-server').first().click();
    await page.getByRole('button', { name: 'Lock', exact: true }).click();
    expect(latest().nodes[0].locked).toBe(true);
    await expect.poll(drawn).toBe(1);
    await expect.element(page.getByTestId('diagram-locked-note')).toBeVisible();
    await expect.element(page.getByTestId('diagram-label')).not.toBeInTheDocument();
    expect(view.container.querySelector('[data-testid^="diagram-resize-"]')).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Delete selected' })).toBeDisabled();

    // neither deleted nor nudged along with what isn't locked
    canvas().focus();
    await userEvent.keyboard('{Control>}a{/Control}{ArrowRight}');
    expect(latest().nodes.map(n => n.x)).toEqual([0, 210]);
    await userEvent.keyboard('{Delete}');
    expect(latest().nodes.map(n => n.id)).toEqual(['a']);

    await page.getByTestId('diagram-node-server').click();
    await page.getByRole('button', { name: 'Unlock' }).first().click();
    expect(latest().nodes[0].locked).toBeUndefined();
    await expect.poll(drawn).toBe(0);
  });

  it('keeps to the view of the person followed, until one looks elsewhere', async () => {
    const onPointer = vi.fn();
    const onUnfollow = vi.fn();
    const sam = { id: 't', userId: 'u', name: 'Sam', color: '#dc2626', selected: [], seen: 0 };
    const { view } = open(
      { nodes: [server], edges: [] },
      { others: [{ ...sam, view: { x: 500, y: 300, zoom: 2 } }], following: 't', onUnfollow, onPointer },
    );

    await expect.element(page.getByTestId('diagram-following')).toHaveTextContent('Following Sam');
    // what is looked at here is then the same middle and closeness
    await expect.poll(() => onPointer.mock.lastCall?.[0].view?.zoom).toBe(2);
    expect(onPointer.mock.lastCall![0].view.x).toBeCloseTo(500, 0);
    expect(onPointer.mock.lastCall![0].view.y).toBeCloseTo(300, 0);
    expect(onUnfollow).not.toHaveBeenCalled();

    await page.getByRole('button', { name: 'Zoom in' }).click();
    expect(onUnfollow).toHaveBeenCalled();

    onUnfollow.mockClear();
    await view.rerender({ others: [] });
    await expect.poll(() => onUnfollow.mock.calls.length).toBeGreaterThan(0);
  });

  it('marks what has been commented on, and opens its comments', async () => {
    const onComment = vi.fn();
    const onSelect = vi.fn();
    open({ nodes: [server], edges: [] }, { commented: new Map([['a', 2]]), onComment, onSelect, readonly: true });

    const marker = page.getByRole('button', { name: 'Open comment threads: 2' });
    await expect.element(marker).toHaveTextContent('2');
    await marker.click();
    expect(onComment).toHaveBeenCalledWith('a');
    await expect.poll(() => onSelect.mock.lastCall?.[0]).toEqual(['a']);
  });

  it('adds C4 elements and takes their technology and description', async () => {
    const { onOps } = open({ nodes: [], edges: [] });

    await page.getByTestId('diagram-add-c4Container').click();
    await userEvent.fill(page.getByTestId('diagram-tech'), 'Go');
    await userEvent.tab();
    await userEvent.fill(page.getByTestId('diagram-element-description'), 'Takes orders');
    await userEvent.tab();

    await expect.element(page.getByTestId('diagram-node-c4Container')).toHaveTextContent('[Container: Go]');
    await expect.element(page.getByTestId('diagram-node-c4Container')).toHaveTextContent('Takes orders');
    expect(onOps).toHaveBeenCalled();
  });

  it('follows a link to another diagram, and marks one to a diagram that is gone', async () => {
    const onOpenDiagram = vi.fn();
    const linked = (id: string, x: number, label: string): DiagramNode => ({
      ...server,
      id,
      x,
      link: { type: 'diagram', id: `diagram-${id}`, label },
    });
    open(
      { nodes: [linked('a', 0, 'Payments'), linked('b', 300, 'Old')], edges: [] },
      { onOpenDiagram, diagrams: new Set(['diagram-a']), readonly: true },
    );

    await expect.element(page.getByTestId('diagram-node-server').first()).toHaveTextContent('⤵ Payments');
    await page.getByRole('link', { name: 'Open diagram Payments' }).click();
    expect(onOpenDiagram).toHaveBeenCalledWith('diagram-a');
    await expect.element(page.getByRole('link', { name: 'Diagram Old is unavailable' })).toBeInTheDocument();
  });
});

describe('DiagramEditor paste', () => {
  const shape = (id: string): DiagramNode => ({
    id,
    type: 'server',
    x: 0,
    y: 0,
    w: 160,
    h: 80,
    text: id,
    color: 'default',
    link: { type: 'workItem', id: 'i', label: 'POC-1' },
  });
  const pasting = (text: string) => {
    const clipboardData = new DataTransfer();
    clipboardData.setData('text/plain', text);
    (document.querySelector('[data-testid="diagram-canvas"]') as SVGElement).focus();
    document.activeElement!.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true }));
  };

  it('takes shapes copied from another project, without their links, and ignores other text', async () => {
    const onOps = vi.fn();
    render(DiagramEditor, {
      data: { nodes: [], edges: [] },
      onOps,
      origin: { owner: '/api/projects/here', diagramId: 'd' },
    });

    pasting('just some text');
    expect(onOps).not.toHaveBeenCalled();
    pasting(clipText({ nodes: [shape('a')], edges: [] }, { owner: '/api/projects/there', diagramId: 'e' }));

    expect(onOps).toHaveBeenCalledTimes(1);
    const added = onOps.mock.calls[0][0][0].node;
    expect(added.id).not.toBe('a');
    expect(added.text).toBe('a');
    expect(added.link).toBeUndefined();
  });

  it('refuses more than a diagram holds', async () => {
    const onOps = vi.fn();
    const onPasteRefused = vi.fn();
    render(DiagramEditor, {
      data: { nodes: Array.from({ length: 500 }, (_, i) => shape(`n${i}`)), edges: [] },
      onOps,
      onPasteRefused,
    });

    pasting(clipText({ nodes: [shape('a')], edges: [] }, { owner: '', diagramId: '' }));

    expect(onPasteRefused).toHaveBeenCalled();
    expect(onOps).not.toHaveBeenCalled();
  });
});

describe('DiagramEditor tidy up', () => {
  it('asks to arrange the selected shapes, or all of them', async () => {
    const onArrange = vi.fn();
    render(DiagramEditor, {
      data: { nodes: [server, { ...server, id: 'b', x: 300 }], edges: [] },
      onArrange,
    });
    const tidy = page.getByRole('button', { name: 'Tidy up' });

    await tidy.click();
    expect(onArrange).toHaveBeenLastCalledWith([]);

    (document.querySelector('[data-testid="diagram-canvas"]') as SVGElement).focus();
    await userEvent.keyboard('{Control>}a{/Control}');
    await tidy.click();
    expect(onArrange).toHaveBeenLastCalledWith(['a', 'b']);
  });
});

describe('DiagramEditor images', () => {
  const png = async () => {
    const canvas = document.createElement('canvas');
    canvas.width = 640;
    canvas.height = 320;
    const blob = await new Promise<Blob>(resolve => canvas.toBlob(found => resolve(found!), 'image/png'));

    return new File([blob], 'logo.png', { type: 'image/png' });
  };

  it('adds a chosen picture as a shape no larger than fits', async () => {
    const onOps = vi.fn();
    const onImage = vi.fn(() => Promise.resolve('7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55'));
    render(DiagramEditor, { data: { nodes: [], edges: [] }, onOps, onImage });

    await userEvent.upload(page.getByTestId('diagram-image-file'), await png());

    await vi.waitFor(() => expect(onOps).toHaveBeenCalled());
    expect(onOps.mock.calls[0][0][0].node).toMatchObject({
      type: 'image',
      image: '7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55',
      w: 320,
      h: 160,
    });
  });

  it('says so when pictures can’t be uploaded', async () => {
    const onImagesOff = vi.fn();
    render(DiagramEditor, { data: { nodes: [], edges: [] }, onImagesOff });
    const clipboardData = new DataTransfer();
    clipboardData.items.add(await png());
    (document.querySelector('[data-testid="diagram-canvas"]') as SVGElement).focus();

    document.activeElement!.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true }));

    expect(onImagesOff).toHaveBeenCalled();
    await expect.element(page.getByRole('button', { name: 'Add image' })).not.toBeInTheDocument();
  });
});

describe('the table editor', () => {
  const tables = (id: string, x: number, text: string): DiagramNode => ({
    id,
    type: 'table',
    x,
    y: 0,
    w: 200,
    h: 100,
    text,
    color: 'default',
  });

  it('adds a column that refers to another table', async () => {
    const { latest } = open({
      nodes: [tables('u', 0, 'users\nid uuid PK'), tables('o', 400, 'orders\nid int PK')],
      edges: [],
    });
    canvas().focus();
    await userEvent.keyboard('{PageDown}{PageDown}');
    await page.getByTestId('diagram-table-edit').click();

    await page.getByTestId('diagram-table-add').click();
    await userEvent.fill(page.getByRole('textbox', { name: 'Column 2' }), 'user_id');
    await userEvent.fill(page.getByRole('combobox', { name: 'Type: user_id' }), 'uuid');
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'References: user_id' }), 'users.id');
    await page.getByTestId('diagram-table-save').click();

    expect(latest().nodes[1].text).toBe('orders\nid int PK\nuser_id uuid FK');
    expect(latest().edges).toMatchObject([{ from: 'u', to: 'o', keys: [{ columns: ['user_id'] }] }]);
  });
});
