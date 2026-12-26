import { flushSync } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SketchboardEditor from './SketchboardEditor.svelte';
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

  it('moves and turns a card as one', async () => {
    const board = setup();

    await board.pick('Card');
    board.drag([
      [50, 50],
      [50, 50],
    ]);
    expect(board.elements()).toHaveLength(4);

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

  it('leaves a sticky note as it is when the style changes', async () => {
    const note: SketchElement = { ...rect('n', 100, 100), type: 'note' };
    const board = setup([note]);

    board.drag([
      [150, 130],
      [150, 130],
    ]);
    await board.pick('Clean');

    expect(board.elements()[0].style).toBe('sketchy');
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

    await expect.element(page.getByRole('button', { name: 'Export JSON' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Rectangle' }).query()).toBeNull();
    await userEvent.keyboard('{Delete}');
    expect(onchange).not.toHaveBeenCalled();
  });

  it('writes on a new sticky note', async () => {
    const board = setup();

    await board.pick('Sticky note');
    board.drag([
      [200, 200],
      [200, 200],
    ]);
    await userEvent.fill(page.getByRole('textbox', { name: 'Text' }), 'Ask about limits');
    await userEvent.keyboard('{Escape}');

    expect(board.elements()).toMatchObject([{ type: 'note', text: 'Ask about limits' }]);
  });
});
