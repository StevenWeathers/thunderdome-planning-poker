import { flushSync } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { cleanup, render } from 'vitest-browser-svelte';

import SketchboardEditor from './SketchboardEditor.svelte';
import type { Collaborator } from './sketchLive';
import type { SketchElement } from './sketchModel';

function setup(initial: SketchElement[] = []) {
  let latest = initial;
  const onchange = vi.fn((elements: SketchElement[]) => (latest = elements));
  const screen = render(SketchboardEditor, { initial, onchange });
  const canvas = screen.getByTestId('sketchboard-canvas').element() as HTMLCanvasElement;

  const fire = (type: string, x: number, y: number, more: PointerEventInit = {}) => {
    const box = canvas.getBoundingClientRect();
    canvas.dispatchEvent(
      new PointerEvent(type, {
        bubbles: true,
        pointerId: 1,
        pointerType: 'mouse',
        button: 0,
        clientX: box.left + x,
        clientY: box.top + y,
        ...more,
      }),
    );
  };
  const drag = (path: [number, number][], more: PointerEventInit = {}) => {
    fire('pointerdown', ...path[0], more);
    path.slice(1).forEach(point => fire('pointermove', ...point, more));
    fire('pointerup', ...path[path.length - 1], more);
    flushSync();
  };
  const pick = async (name: string) => {
    await userEvent.click(page.getByRole('button', { name, exact: true }));
  };

  return { elements: () => latest, drag, fire, pick };
}

const rect = (id: string, x: number, y: number): SketchElement => ({
  id,
  type: 'rect',
  x,
  y,
  w: 100,
  h: 60,
  angle: 0,
  z: 1,
  style: 'sketchy',
});

describe('SketchboardEditor', () => {
  it('draws a rectangle, moves it and undoes the move', async () => {
    const board = setup();

    await board.pick('Rectangle');
    board.drag([
      [20, 20],
      [120, 80],
    ]);
    expect(board.elements()).toMatchObject([{ type: 'rect', x: 20, y: 20, w: 100, h: 60, angle: 0 }]);

    board.drag([
      [70, 50],
      [170, 90],
    ]);
    expect(board.elements()).toMatchObject([{ x: 120, y: 60 }]);

    await board.pick('Undo');
    expect(board.elements()).toMatchObject([{ x: 20, y: 20 }]);
  });

  it('attaches an arrow to the shapes it starts and ends on, and frees it when one is deleted', async () => {
    const board = setup([rect('a', 20, 20), rect('b', 300, 20)]);

    await board.pick('Arrow');
    board.drag([
      [70, 50],
      [350, 50],
    ]);
    expect(board.elements()[2]).toMatchObject({ type: 'arrow', from: 'a', to: 'b' });

    board.drag([
      [350, 30],
      [350, 230],
    ]);
    expect(board.elements()[1]).toMatchObject({ y: 220 });
    expect(board.elements()[2]).toMatchObject({ from: 'a', to: 'b' });

    await board.pick('Delete');
    expect(board.elements()).toHaveLength(2);
    expect(board.elements()[1].to).toBeUndefined();
    expect(board.elements()[1].from).toBe('a');
  });

  it('turns a shape by the handle above it, snapping with Shift', async () => {
    const board = setup([rect('a', 100, 100)]);

    board.drag([
      [150, 130],
      [150, 130],
    ]);
    board.drag(
      [
        [150, 72],
        [208, 130],
      ],
      { shiftKey: true },
    );

    expect(board.elements()[0].angle).toBeCloseTo(Math.PI / 2);
    expect(board.elements()[0]).toMatchObject({ x: 100, y: 100 });
  });

  it('fits what is out of sight into view', async () => {
    const board = setup([rect('a', 3000, 3000), rect('b', 5000, 4000)]);
    const holder = page.getByRole('application').element();

    await board.pick('Fit to screen');
    // the middle of everything is now the middle of the board, so a lasso around it all finds both
    board.drag([
      [1, 1],
      [holder.clientWidth - 2, holder.clientHeight - 2],
    ]);
    await board.pick('Delete');

    expect(board.elements()).toHaveLength(0);
  });

  it('keeps the drawer open to place one component after another, until another tool is picked', async () => {
    const board = setup();
    const at = (x: number, y: number) =>
      board.drag([
        [x, y],
        [x, y],
      ]);
    const drawer = page.getByRole('group', { name: 'Components' });

    await board.pick('Components');
    await board.pick('Button');
    at(50, 50);
    const one = board.elements().length;
    at(250, 50);
    expect(board.elements()).toHaveLength(one * 2);
    await expect.element(drawer).toBeVisible();

    await board.pick('Select');
    await expect.element(drawer).not.toBeInTheDocument();

    // picking the component again lets go of it, and the drawer with it
    await board.pick('Components');
    await board.pick('Button');
    await board.pick('Button');
    await expect.element(drawer).not.toBeInTheDocument();
    at(450, 50);
    expect(board.elements()).toHaveLength(one * 2);
  });

  it('moves and turns a card as one', async () => {
    const board = setup();

    await board.pick('Components');
    await board.pick('Card');
    board.drag([
      [50, 50],
      [50, 50],
    ]);
    expect(board.elements()).toHaveLength(4);

    await board.pick('Select');
    board.drag([
      [60, 190],
      [160, 190],
    ]);
    expect(board.elements().map(el => el.x)).toEqual([150, 162, 162, 278]);

    board.drag([
      [260, 22],
      [400, 125],
    ]);
    const angles = new Set(board.elements().map(el => el.angle.toFixed(3)));
    expect(angles.size).toBe(1);
    expect(Number([...angles][0])).toBeGreaterThan(1);
  });

  it('keeps the pressure of a pen stroke, and none for a mouse', async () => {
    const board = setup();
    const path: [number, number][] = [
      [10, 10],
      [30, 40],
      [60, 20],
    ];

    await board.pick('Draw');
    board.drag(path);
    board.drag(path, { pointerType: 'pen', pressure: 0.8 });

    expect(board.elements()[0].pressures).toBeUndefined();
    expect(board.elements()[1].pressures).toEqual([0.8, 0.8, 0.8]);
  });

  it('pans with two fingers instead of drawing', async () => {
    const board = setup();

    await board.pick('Draw');
    const touch = (pointerId: number) => ({ pointerId, pointerType: 'touch' });
    board.fire('pointerdown', 100, 100, touch(2));
    board.fire('pointerdown', 200, 100, touch(3));
    board.fire('pointermove', 260, 100, touch(3));
    board.fire('pointerup', 260, 100, touch(3));
    board.fire('pointerup', 100, 100, touch(2));
    flushSync();

    expect(board.elements()).toEqual([]);
    // zoomed to 160% around the middle of the two fingers
    await board.pick('Rectangle');
    board.drag([
      [0, 0],
      [160, 80],
    ]);
    expect(board.elements()[0].w).toBeCloseTo(100);
  });

  it('puts what is new on top', async () => {
    const board = setup([{ ...rect('a', 20, 20), z: 7 }]);

    await board.pick('Rectangle');
    board.drag([
      [200, 200],
      [260, 260],
    ]);

    expect(board.elements()[1].z).toBe(8);
  });

  it('offers no drawing tools and changes nothing when read only', async () => {
    const onchange = vi.fn();
    render(SketchboardEditor, { initial: [rect('a', 20, 20)], readOnly: true, onchange });

    await expect.element(page.getByRole('button', { name: 'Export', exact: true })).toBeVisible();
    expect(page.getByRole('button', { name: 'Rectangle' }).query()).toBeNull();
    await userEvent.keyboard('{Delete}');
    expect(onchange).not.toHaveBeenCalled();
  });

  it.each([
    ['Diamond', 'diamond'],
    ['Ellipse', 'ellipse'],
    ['Line', 'line'],
    ['Frame', 'frame'],
  ])('draws with the %s tool', async (name, type) => {
    const board = setup([]);

    await board.pick(name);
    board.drag([
      [40, 40],
      [200, 140],
    ]);

    expect(board.elements()[0]).toMatchObject({ type, w: 160, h: 100 });
  });

  it('keeps written text, and nothing for text left empty', async () => {
    const board = setup([]);
    const at = async () => {
      await board.pick('Text');
      // clear of the properties, which tests show without styles
      board.drag([
        [400, 100],
        [400, 100],
      ]);
      await expect.element(page.getByRole('textbox', { name: 'Text', exact: true })).toHaveFocus();
    };

    await at();
    await userEvent.keyboard('{Escape}');
    expect(board.elements()).toEqual([]);

    await at();
    await userEvent.keyboard('Hello{Escape}');
    expect(board.elements()).toMatchObject([{ type: 'text', text: 'Hello' }]);
  });

  it('colors and sets the writing of a sticky note, without carrying over what shapes were given', async () => {
    const board = setup([]);
    await board.pick('Rectangle');
    await userEvent.click(page.getByRole('group', { name: 'Background color' }).getByRole('button', { name: 'Blue' }));
    await board.pick('Sticky note');
    board.drag([
      [300, 100],
      [300, 100],
    ]);
    await userEvent.keyboard('{Escape}');
    expect(board.elements()[0].fill).toBeUndefined();

    board.drag([
      [300, 100],
      [300, 100],
    ]);
    await userEvent.click(page.getByRole('group', { name: 'Text color' }).getByRole('button', { name: 'Red' }));
    await userEvent.click(page.getByRole('group', { name: 'Background color' }).getByRole('button', { name: 'Green' }));
    for (const name of ['Monospace', 'Large', 'Align end', 'Align bottom']) {
      await userEvent.click(page.getByRole('button', { name, exact: true }));
    }

    expect(board.elements()[0]).toMatchObject({
      color: 'red',
      fill: 'green',
      font: 'mono',
      fontSize: 22,
      align: 'end',
      valign: 'bottom',
    });
  });

  it('sets how text is written, its box fitting the writing', async () => {
    const board = setup([{ ...rect('t', 40, 40), type: 'text', h: 24, text: 'Hello' }]);
    board.drag([
      [80, 50],
      [80, 50],
    ]);
    expect(page.getByRole('group', { name: 'Vertical align' }).query()).toBeNull();

    await userEvent.click(page.getByRole('group', { name: 'Stroke color' }).getByRole('button', { name: 'Red' }));
    for (const name of ['Handwritten', 'Extra large', 'Align center']) {
      await userEvent.click(page.getByRole('button', { name, exact: true }));
    }

    expect(board.elements()[0]).toMatchObject({ color: 'red', font: 'hand', fontSize: 30, align: 'center', h: 42 });
  });

  it('selects what a lasso is drawn around', async () => {
    const board = setup([rect('a', 300, 40), rect('b', 300, 200)]);
    await board.pick('Lasso');
    board.drag([
      [280, 20],
      [460, 20],
      [460, 160],
      [280, 160],
    ]);
    await userEvent.click(page.getByRole('button', { name: 'Delete', exact: true }));

    expect(board.elements().map(el => el.id)).toEqual(['b']);
  });

  it('fills what the bucket is pressed in, and takes the fill away again', async () => {
    const board = setup([rect('a', 300, 40)]);
    await board.pick('Bucket fill');
    const press = () =>
      board.drag([
        [340, 70],
        [340, 70],
      ]);

    press();
    expect(board.elements()[0].fill).toBe('yellow');

    const background = page.getByRole('group', { name: 'Background color' });
    await userEvent.click(background.getByRole('button', { name: 'Default' }));
    press();
    expect(board.elements()[0].fill).toBeUndefined();
  });

  it('points with the laser without changing the board', async () => {
    const onlaser = vi.fn();
    const onchange = vi.fn();
    const screen = render(SketchboardEditor, { initial: [], onchange, onlaser });
    await userEvent.click(page.getByRole('button', { name: 'Laser pointer', exact: true }));
    const canvas = screen.getByTestId('sketchboard-canvas').element();
    const at = (type: string, x: number) =>
      canvas.dispatchEvent(
        new PointerEvent(type, { pointerId: 1, button: 0, clientX: x, clientY: 100, bubbles: true }),
      );

    at('pointerdown', 300);
    at('pointermove', 340);
    at('pointerup', 340);

    expect(onlaser).toHaveBeenCalledTimes(2);
    expect(onchange).not.toHaveBeenCalled();
  });

  it('keeps a long laser trail however often the mouse reports', async () => {
    const screen = render(SketchboardEditor, { initial: [] });
    await userEvent.click(page.getByRole('button', { name: 'Laser pointer', exact: true }));
    const canvas = screen.getByTestId('sketchboard-canvas').element();
    const { left, top } = canvas.getBoundingClientRect();
    const fire = (type: string, x: number) =>
      canvas.dispatchEvent(
        new PointerEvent(type, { pointerId: 1, button: 0, clientX: left + x, clientY: top + 100, bubbles: true }),
      );
    const trail = screen.container.querySelector<HTMLCanvasElement>('canvas[aria-hidden="true"]')!;
    /** how many screen pixels across the trail is drawn */
    const across = () => {
      const { data } = trail.getContext('2d')!.getImageData(0, 0, trail.width, trail.height);
      let [left, right] = [Infinity, -Infinity];
      for (let i = 3; i < data.length; i += 4) {
        if (!data[i]) continue;
        const x = ((i - 3) / 4) % trail.width;
        [left, right] = [Math.min(left, x), Math.max(right, x)];
      }
      return (right - left) / window.devicePixelRatio;
    };

    // 300 pixels in 300 samples a millisecond apart, as a fast mouse reports them
    fire('pointerdown', 100);
    for (let moved = 1; moved <= 300; moved++) {
      const next = performance.now() + 1;
      while (performance.now() < next);
      fire('pointermove', 100 + moved);
    }
    await new Promise(resolve => requestAnimationFrame(resolve));

    expect(across()).toBeGreaterThan(150);
    fire('pointerup', 400);
  });

  // Tailwind draws no outline from a width and color without the style
  it('outlines the chosen swatch of an element, not only colors the outline', async () => {
    const board = setup([]);
    await board.pick('Rectangle');
    for (const group of ['Stroke color', 'Background color']) {
      const swatch = page.getByRole('group', { name: group }).getByRole('button', { name: 'Blue' });
      await userEvent.click(swatch);
      await expect.element(swatch).toHaveClass('outline', 'outline-2');
    }
  });

  it('outlines the chosen canvas color', async () => {
    render(SketchboardEditor, { initial: [], background: 'blue', onbackground: vi.fn() });
    await userEvent.click(page.getByRole('button', { name: 'Canvas background', exact: true }));
    await expect.element(page.getByRole('button', { name: 'Blue', exact: true })).toHaveClass('outline', 'outline-2');
  });

  it('offers canvas colors and takes over the window until Escape', async () => {
    const onbackground = vi.fn();
    const screen = render(SketchboardEditor, { initial: [], onbackground });
    await userEvent.click(page.getByRole('button', { name: 'Canvas background', exact: true }));
    await userEvent.click(page.getByRole('button', { name: 'Blue', exact: true }));
    expect(onbackground).toHaveBeenCalledExactlyOnceWith('blue');

    await userEvent.click(page.getByRole('button', { name: 'Full screen', exact: true }));
    await expect.element(page.getByRole('button', { name: 'Exit full screen' })).toBeVisible();
    // the first Escape closes the colors, the next leaves full screen
    await userEvent.keyboard('{Escape}{Escape}');
    await expect.element(page.getByRole('button', { name: 'Full screen', exact: true })).toBeVisible();
    expect(screen.container).toBeTruthy();
  });

  it('shows the properties of what is selected, and only those that apply', async () => {
    const board = setup([{ ...rect('n', 40, 40), type: 'note' }]);
    expect(page.getByRole('group', { name: 'Layers' }).query()).toBeNull();

    board.drag([
      [80, 60],
      [80, 60],
    ]);

    await expect.element(page.getByRole('group', { name: 'Layers' })).toBeVisible();
    expect(page.getByRole('group', { name: 'Stroke color' }).query()).toBeNull();
    await expect.element(page.getByRole('group', { name: 'Text color' })).toBeVisible();
    expect(page.getByRole('group', { name: 'Sloppiness' }).query()).toBeNull();
  });

  it('changes how the selection looks, leaving out what is usual', async () => {
    const board = setup([rect('a', 40, 40)]);
    board.drag([
      [80, 60],
      [80, 60],
    ]);

    for (const name of ['Extra bold', 'Dotted', 'Cartoon', 'Rounded']) {
      await userEvent.click(page.getByRole('button', { name, exact: true }));
    }
    expect(board.elements()[0]).toMatchObject({ strokeWidth: 3, dash: 'dotted', style: 'cartoon', round: true });

    await userEvent.click(page.getByRole('button', { name: 'Thin', exact: true }));
    expect(board.elements()[0].strokeWidth).toBeUndefined();
  });

  it('chooses a look for what is drawn next without changing what was drawn', async () => {
    const board = setup([]);
    await board.pick('Rectangle');
    board.drag([
      [300, 40],
      [400, 100],
    ]);

    await board.pick('Rectangle');
    await userEvent.click(page.getByRole('button', { name: 'Bold', exact: true }));
    board.drag([
      [300, 200],
      [400, 260],
    ]);

    expect(board.elements().map(el => el.strokeWidth)).toEqual([undefined, 2]);
  });

  it('gives an element a link, and opens it from its mark', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null);
    const board = setup([rect('a', 40, 40)]);
    board.drag([
      [80, 60],
      [80, 60],
    ]);

    await userEvent.click(page.getByRole('button', { name: 'Link', exact: true }));
    await userEvent.type(page.getByRole('textbox', { name: 'Link address' }), 'javascript:alert(1){Enter}');
    await expect.element(page.getByRole('alert')).toBeVisible();
    await userEvent.fill(page.getByRole('textbox', { name: 'Link address' }), 'example.com/spec');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));
    const [el] = board.elements();
    expect(el.link).toBe('https://example.com/spec');

    board.drag([
      [el.x + el.w + 14, el.y - 14],
      [el.x + el.w + 14, el.y - 14],
    ]);
    expect(open).toHaveBeenCalledExactlyOnceWith('https://example.com/spec', '_blank', 'noopener,noreferrer');
    // the corner itself still resizes
    board.drag([
      [el.x + el.w, el.y],
      [el.x + el.w + 40, el.y],
    ]);
    expect(board.elements()[0].w).toBeCloseTo(el.w + 40);
    expect(open).toHaveBeenCalledOnce();
    open.mockRestore();
  });

  it('erases what it is dragged over, but not what is locked', async () => {
    const board = setup([rect('a', 40, 40), { ...rect('b', 240, 40), locked: true }]);

    await board.pick('Eraser');
    board.drag([
      [10, 60],
      [400, 60],
    ]);

    expect(board.elements().map(el => el.id)).toEqual(['b']);
  });

  it('does not move or delete a locked element until it is unlocked', async () => {
    const board = setup([{ ...rect('a', 40, 40), locked: true }]);
    const drag = () =>
      board.drag([
        [80, 60],
        [180, 60],
      ]);

    drag();
    await userEvent.click(page.getByRole('button', { name: 'Delete' }));
    expect(board.elements()).toMatchObject([{ x: 40, locked: true }]);

    await userEvent.click(page.getByRole('button', { name: 'Unlock' }));
    drag();
    expect(board.elements()[0].x).toBe(140);
  });

  it('moves what is inside a frame along with it', async () => {
    const board = setup([
      { ...rect('f', 20, 20), type: 'frame', w: 300, h: 200 },
      rect('in', 80, 80),
      rect('out', 400, 80),
    ]);

    // by its edge, as the inside of a frame is for what is in it
    board.drag([
      [20, 150],
      [70, 150],
    ]);

    expect(board.elements().map(el => el.x)).toEqual([70, 130, 400]);
  });

  it('colors the selection and what is drawn next', async () => {
    const board = setup([rect('a', 40, 40)]);

    board.drag([
      [80, 60],
      [80, 60],
    ]);
    await userEvent.click(page.getByRole('group', { name: 'Background color' }).getByRole('button', { name: 'Blue' }));
    expect(board.elements()[0].fill).toBe('blue');

    await board.pick('Ellipse');
    board.drag([
      [200, 200],
      [300, 260],
    ]);
    expect(board.elements()[1].fill).toBe('blue');
  });

  it('takes a custom color typed as hex, and offers it again', async () => {
    const board = setup([rect('a', 40, 40)]);

    board.drag([
      [80, 60],
      [80, 60],
    ]);
    await userEvent.fill(page.getByRole('textbox', { name: 'Background color: Hex color' }), '#336699');
    await userEvent.keyboard('{Enter}');

    expect(board.elements()[0].fill).toBe('#336699');
    await page.getByRole('button', { name: 'Stroke color: #336699' }).click();
    expect(board.elements()[0].color).toBe('#336699');
  });

  it('sends the selection to the back and groups what is selected', async () => {
    const board = setup([rect('a', 40, 40), { ...rect('b', 240, 40), z: 2 }]);

    board.drag([
      [300, 60],
      [300, 60],
    ]);
    await userEvent.click(page.getByRole('button', { name: 'Send to back' }));
    expect(board.elements().map(el => el.id)).toEqual(['b', 'a']);

    board.drag([
      [10, 10],
      [400, 200],
    ]);
    await userEvent.click(page.getByRole('button', { name: 'Group', exact: true }));
    const [first, second] = board.elements();
    expect(first.group).toBeTruthy();
    expect(second.group).toBe(first.group);
  });

  it('copies from one board and pastes onto another', async () => {
    const data = new DataTransfer();
    const first = setup([rect('a', 40, 40)]);
    first.drag([
      [80, 60],
      [80, 60],
    ]);
    page
      .getByRole('application')
      .element()
      .dispatchEvent(new ClipboardEvent('copy', { clipboardData: data, bubbles: true }));
    cleanup();

    const second = setup([]);
    page
      .getByRole('application')
      .element()
      .dispatchEvent(new ClipboardEvent('paste', { clipboardData: data, bubbles: true }));

    expect(second.elements()).toHaveLength(1);
    expect(second.elements()[0]).toMatchObject({ type: 'rect', w: 100 });
    expect(second.elements()[0].id).not.toBe('a');
  });

  const bob = (more: Partial<Collaborator> = {}): Collaborator => ({
    id: 'bob',
    userId: 'u2',
    name: 'Bob',
    color: '#000000',
    selected: [],
    draft: [],
    editing: [],
    ...more,
  });

  function together(initial: SketchElement[], others: Collaborator[] = []) {
    let latest = initial;
    const onchanging = vi.fn();
    const screen = render(SketchboardEditor, {
      initial,
      others,
      onchanging,
      onchange: (elements: SketchElement[]) => (latest = elements),
    });
    const canvas = screen.getByTestId('sketchboard-canvas').element() as HTMLCanvasElement;
    const drag = (from: [number, number], to: [number, number]) => {
      const box = canvas.getBoundingClientRect();
      for (const [type, point] of [
        ['pointerdown', from],
        ['pointermove', to],
        ['pointerup', to],
      ] as const) {
        const [clientX, clientY] = [box.left + point[0], box.top + point[1]];
        canvas.dispatchEvent(
          new PointerEvent(type, { bubbles: true, pointerId: 1, pointerType: 'mouse', clientX, clientY }),
        );
      }
    };

    return { drag, onchanging, component: screen.component, elements: () => latest };
  }

  it('says whose view is followed until told to stop', async () => {
    render(SketchboardEditor, { others: [bob()], following: 'bob' });

    await expect.element(page.getByTestId('sketchboard-following')).toHaveTextContent('Following Bob');
    await userEvent.click(page.getByRole('button', { name: 'Stop', exact: true }));

    expect(page.getByTestId('sketchboard-following').query()).toBeNull();
  });

  it('undoes only what was done here', async () => {
    const board = together([rect('a', 40, 40), rect('b', 240, 40)]);
    board.drag([80, 60], [80, 160]);
    board.component.receive({ upsert: [{ ...rect('b', 500, 500), z: 1 }], remove: [] });

    await userEvent.click(page.getByRole('button', { name: 'Undo' }));

    const byId = new Map(board.elements().map(el => [el.id, el]));
    expect(byId.get('a')!.y).toBe(40);
    expect(byId.get('b')!.x).toBe(500);
  });

  it('leaves alone what someone else has since changed', async () => {
    const board = together([rect('a', 40, 40)]);
    board.drag([80, 60], [80, 160]);
    board.component.receive({ upsert: [rect('a', 300, 300)], remove: [] });
    const onchange = board.elements();

    await userEvent.click(page.getByRole('button', { name: 'Undo' }));

    expect(board.elements()).toBe(onchange);
  });

  it('does not move what someone else is changing', async () => {
    const board = together([rect('a', 40, 40)], [bob({ editing: ['a'] })]);

    board.drag([80, 60], [80, 160]);
    await userEvent.click(page.getByRole('button', { name: 'Delete' }));

    expect(board.elements()).toMatchObject([{ y: 40 }]);
    expect(board.onchanging).not.toHaveBeenCalled();
  });

  it('says what it is changing while it changes it', async () => {
    const board = together([rect('a', 40, 40)]);
    const canvas = page.getByTestId('sketchboard-canvas').element();
    const box = canvas.getBoundingClientRect();
    const fire = (type: string, y: number) =>
      canvas.dispatchEvent(
        new PointerEvent(type, { bubbles: true, pointerId: 1, clientX: box.left + 80, clientY: box.top + y }),
      );

    fire('pointerdown', 60);
    fire('pointermove', 90);
    await vi.waitFor(() => expect(board.onchanging).toHaveBeenLastCalledWith(['a']));

    fire('pointerup', 90);
    await vi.waitFor(() => expect(board.onchanging).toHaveBeenLastCalledWith([]));
  });

  it('writes on a new sticky note', async () => {
    const board = setup();

    await board.pick('Sticky note');
    board.drag([
      [200, 200],
      [200, 200],
    ]);
    await userEvent.fill(page.getByRole('textbox', { name: 'Text', exact: true }), 'Ask about limits');
    await userEvent.keyboard('{Escape}');

    expect(board.elements()).toMatchObject([{ type: 'note', text: 'Ask about limits' }]);
  });
});

describe('sketchboard pictures and pieces', () => {
  it('puts down a library piece and uploads a chosen picture', async () => {
    let latest: SketchElement[] = [];
    const png = await new Promise<Blob>(resolve => {
      const canvas = document.createElement('canvas');
      canvas.width = 40;
      canvas.height = 20;
      canvas.toBlob(blob => resolve(blob!));
    });
    const address = URL.createObjectURL(png);
    const upload = vi.fn().mockResolvedValue('');
    render(SketchboardEditor, {
      initial: [],
      onchange: (elements: SketchElement[]) => (latest = elements),
      images: { base: address, upload },
    });

    await userEvent.upload(page.getByLabelText('Add image').last(), new File([png], 'a.png', { type: 'image/png' }));
    await expect.poll(() => latest).toMatchObject([{ type: 'image', w: 40, h: 20 }]);
    expect(upload).toHaveBeenCalledOnce();
  });

  it('brings a file in', async () => {
    let latest: SketchElement[] = [];
    const onproblem = vi.fn();
    render(SketchboardEditor, {
      initial: [],
      onchange: (elements: SketchElement[]) => (latest = elements),
      onproblem,
    });
    const chooser = page.getByLabelText('Import').last();

    await userEvent.upload(chooser, new File(['{}'], 'a.json', { type: 'application/json' }));
    await expect.poll(() => onproblem.mock.calls.length).toBe(1);

    const file = { schema: 'thunderdome.sketchboard', version: 1, elements: [rect('a', 0, 0), rect('b', 200, 0)] };
    await userEvent.upload(chooser, new File([JSON.stringify(file)], 'b.json', { type: 'application/json' }));
    await expect.poll(() => latest.length).toBe(2);
    expect(latest[1].x - latest[0].x).toBe(200);
  });
});

describe('SketchboardEditor arrows', () => {
  const arrow = (more: Partial<SketchElement> = {}): SketchElement => ({
    id: 'ar',
    type: 'arrow',
    x: 100,
    y: 200,
    w: 300,
    h: 0,
    angle: 0,
    z: 1,
    style: 'clean',
    ...more,
  });
  const press = (board: ReturnType<typeof setup>, x: number, y: number) =>
    board.drag([
      [x, y],
      [x, y],
    ]);
  const key = (name: string, more: KeyboardEventInit = {}) => {
    page
      .getByRole('application')
      .element()
      .dispatchEvent(new KeyboardEvent('keydown', { key: name, bubbles: true, ...more }));
    flushSync();
  };

  it('draws the next arrow with the type and heads chosen, and changes the selected one', async () => {
    const board = setup();

    await board.pick('Arrow');
    await board.pick('Curved');
    await userEvent.click(page.getByRole('group', { name: 'Start arrowhead' }).getByRole('button', { name: 'Bar' }));
    board.drag([
      [100, 200],
      [400, 200],
    ]);
    expect(board.elements()[0]).toMatchObject({ arrowType: 'curved', startHead: 'bar' });
    expect(board.elements()[0].endHead).toBeUndefined();

    await userEvent.click(page.getByRole('group', { name: 'End arrowhead' }).getByRole('button', { name: 'None' }));
    await board.pick('Straight');
    expect(board.elements()[0]).toMatchObject({ startHead: 'bar', endHead: 'none' });
    expect(board.elements()[0].arrowType).toBeUndefined();
  });

  it('draws a line without an elbow, which only arrows have', async () => {
    const board = setup();

    await board.pick('Arrow');
    await board.pick('Elbow');
    await board.pick('Line');
    await expect.element(page.getByRole('button', { name: 'Elbow', exact: true })).not.toBeInTheDocument();
    board.drag([
      [100, 200],
      [400, 300],
    ]);
    expect(board.elements()[0].arrowType).toBeUndefined();
  });

  it('adds a point by dragging the middle of a stretch, moves it and deletes it, each one undo step', async () => {
    const board = setup([arrow()]);

    press(board, 150, 200);
    await board.pick('Edit arrow');
    board.drag([
      [250, 200],
      [250, 300],
    ]);
    expect(board.elements()[0].points).toEqual([150, 100]);

    board.drag([
      [250, 300],
      [260, 320],
    ]);
    expect(board.elements()[0].points).toEqual([160, 120]);
    await board.pick('Undo');
    expect(board.elements()[0].points).toEqual([150, 100]);

    press(board, 250, 300);
    key('Delete');
    expect(board.elements()).toHaveLength(1);
    expect(board.elements()[0].points).toBeUndefined();
  });

  it('keeps the two ends, and leaves editing on Escape with the arrow still selected', async () => {
    const board = setup([arrow({ points: [150, 100] })]);

    press(board, 175, 250);
    key('Enter', { ctrlKey: true });
    press(board, 100, 200);
    key('Delete');
    expect(board.elements()).toMatchObject([{ x: 100, points: [150, 100] }]);

    key('Escape');
    // the middle of a stretch is now just part of the line, so dragging it moves the whole
    board.drag([
      [175, 250],
      [185, 260],
    ]);
    expect(board.elements()).toMatchObject([{ x: 110, y: 210, points: [150, 100] }]);
  });

  it('edits points after a double click', async () => {
    const board = setup([arrow()]);
    const canvas = page.getByTestId('sketchboard-canvas').element();
    const box = canvas.getBoundingClientRect();

    canvas.dispatchEvent(
      new MouseEvent('dblclick', { clientX: box.left + 150, clientY: box.top + 200, bubbles: true }),
    );
    flushSync();
    board.drag([
      [250, 200],
      [250, 260],
    ]);
    expect(board.elements()[0].points).toEqual([150, 60]);
  });

  it('keeps the points where they are when an end is dragged', async () => {
    const board = setup([arrow({ points: [150, 100] })]);

    press(board, 175, 250);
    board.drag([
      [100, 200],
      [50, 100],
    ]);
    expect(board.elements()[0]).toMatchObject({ x: 50, y: 100, w: 350, h: 100, points: [200, 200] });
  });

  it('does not edit a locked arrow', async () => {
    const board = setup([arrow({ locked: true })]);

    press(board, 150, 200);
    key('Enter', { ctrlKey: true });
    await expect.element(page.getByRole('button', { name: 'Edit arrow' })).not.toBeInTheDocument();
    board.drag([
      [250, 200],
      [250, 300],
    ]);
    expect(board.elements()[0].points).toBeUndefined();
  });

  it('moves a stretch of an elbow arrow taken hold of anywhere along it', async () => {
    const board = setup([arrow({ h: 100, arrowType: 'elbow' })]);

    press(board, 130, 200);
    await board.pick('Edit arrow');
    board.drag([
      [250, 220],
      [300, 220],
    ]);
    expect(board.elements()[0]).toMatchObject({ x: 100, y: 200, points: [200, 0, 200, 100] });
  });

  it('keeps the way an elbow arrow went around a shape that is then deleted', async () => {
    const a = rect('a', 300, 200);
    const b = rect('b', 100, 350);
    const board = setup([a, b, arrow({ x: 350, y: 230, w: -200, h: 150, from: 'a', to: 'b', arrowType: 'elbow' })]);

    press(board, 390, 210);
    await board.pick('Delete');
    expect(board.elements()).toHaveLength(2);
    expect(board.elements()[1].from).toBeUndefined();
    expect(board.elements()[1].points?.length).toBeGreaterThan(2);
  });

  it('forgets which point was picked when it is undone', async () => {
    const board = setup([arrow()]);

    press(board, 150, 200);
    await board.pick('Edit arrow');
    board.drag([
      [250, 200],
      [250, 300],
    ]);
    board.drag([
      [175, 250],
      [175, 300],
    ]);
    press(board, 175, 300);
    await board.pick('Undo');
    key('Delete');
    expect(board.elements()).toHaveLength(0);
  });

  it('stops editing points when something else is selected', async () => {
    const board = setup([arrow()]);

    press(board, 150, 200);
    await board.pick('Edit arrow');
    key('d', { ctrlKey: true });
    press(board, 120, 200);
    board.drag([
      [250, 200],
      [250, 260],
    ]);
    expect(board.elements()[0]).toMatchObject({ y: 260 });
    expect(board.elements()[0].points).toBeUndefined();
  });

  it('moves a stretch of an elbow arrow sideways, and goes back to its own route', async () => {
    const board = setup([arrow({ h: 100, arrowType: 'elbow' })]);

    // the way there is across, down the middle and across
    press(board, 130, 200);
    await board.pick('Edit arrow');
    board.drag([
      [250, 250],
      [300, 270],
    ]);
    expect(board.elements()[0].points).toEqual([200, 0, 200, 100]);

    await board.pick('Reset route');
    expect(board.elements()[0].points).toBeUndefined();
  });
});
