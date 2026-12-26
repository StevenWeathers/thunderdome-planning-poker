<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import {
    Download,
    Hand,
    MousePointer2,
    MoveUpRight,
    PanelsTopLeft,
    Pencil,
    Redo2,
    Ruler,
    Signature,
    Square,
    StickyNote,
    Trash2,
    Undo2,
  } from '@lucide/svelte';

  import { NOTE_SIZE, HAND } from '../diagram/stickyNote';
  import LL from '../../i18n/i18n-svelte';
  import {
    MAX_ELEMENTS,
    MAX_TEXT,
    arrowEnds,
    bounds,
    boxOf,
    cardElements,
    center,
    corners,
    hitTest,
    isShape,
    moved,
    newId,
    overlaps,
    resized,
    rotate,
    strokeElement,
    topZ,
    turned,
  } from './sketchModel';
  import type { Point, SketchElement, SketchStyle } from './sketchModel';
  import { drawElement, drawScene, roughFor, themes } from './sketchRender';
  import type { Theme, View } from './sketchRender';

  interface Props {
    /** what is on the board when it opens, back to front */
    initial?: SketchElement[];
    /** looking only: nothing can be drawn or changed */
    readOnly?: boolean;
    /** the name of an exported file, without its extension */
    fileName?: string;
    onchange?: (elements: SketchElement[]) => void;
    /** something was not added because the board holds as much as it can */
    onfull?: () => void;
  }

  let { initial = [], readOnly = false, fileName = 'sketchboard', onchange, onfull }: Props = $props();

  type Tool = 'select' | 'hand' | 'rect' | 'arrow' | 'draw' | 'note' | 'card';
  const tools = $derived([
    { tool: 'select' as const, label: $LL.sketchToolSelect(), key: 'v', icon: MousePointer2 },
    { tool: 'hand' as const, label: $LL.sketchToolHand(), key: 'h', icon: Hand },
    { tool: 'rect' as const, label: $LL.sketchToolRectangle(), key: 'r', icon: Square },
    { tool: 'arrow' as const, label: $LL.sketchToolArrow(), key: 'a', icon: MoveUpRight },
    { tool: 'draw' as const, label: $LL.sketchToolDraw(), key: 'd', icon: Pencil },
    { tool: 'note' as const, label: $LL.sketchToolNote(), key: 'n', icon: StickyNote },
    { tool: 'card' as const, label: $LL.sketchToolCard(), key: 'c', icon: PanelsTopLeft },
  ]);
  const styles = $derived([
    { option: 'sketchy' as const, label: $LL.sketchStyleSketchy(), icon: Signature },
    { option: 'clean' as const, label: $LL.sketchStyleClean(), icon: Ruler },
  ]);

  type Raw = Point & { pressure?: number };
  type Gesture = { pointer: number; before: SketchElement[]; from: Point } & (
    | { kind: 'pan'; view: View; screen: Point }
    | { kind: 'draw'; raw: Raw[] }
    | { kind: 'create'; id: string }
    | { kind: 'move' }
    | { kind: 'rotate'; around: Point; turning: SketchElement[] }
    | { kind: 'resize'; id: string; sx: -1 | 1; sy: -1 | 1 }
    | { kind: 'end'; id: string; end: 0 | 1 }
    | { kind: 'band'; to: Point }
  );

  // someone who can't draw can still move around
  let tool = $state<Tool>(untrack(() => (readOnly ? 'hand' : 'select')));
  let style = $state<SketchStyle>('sketchy');
  let count = $state(0);
  let selected = $state.raw<ReadonlySet<string>>(new Set());
  let view = $state.raw<View>({ x: 0, y: 0, zoom: 1 });
  let editing = $state.raw<SketchElement>();

  let holder: HTMLDivElement;
  let still: HTMLCanvasElement;
  let live: HTMLCanvasElement;
  let textbox = $state<HTMLTextAreaElement>();

  // not reactive: the canvases are redrawn by hand, and a board can hold thousands of elements
  let elements: SketchElement[] = [];
  let byId = new Map<string, SketchElement>();
  let past: SketchElement[][] = [];
  let future: SketchElement[][] = [];
  let gesture: Gesture | undefined;
  let theme: Theme = themes.light;
  let ratio = 1;
  let pending = 0;
  let stillDirty = true;
  let liveIds = new Set<string>();
  const touches = new Map<number, Point>();
  let pinch: { distance: number; middle: Point; view: View } | undefined;
  let penDown = false;

  function set(next: SketchElement[]) {
    elements = next;
    byId = new Map(next.map(el => [el.id, el]));
    count = next.length;
  }

  const saved = () => onchange?.(elements);

  function record(before: SketchElement[]) {
    if (before === elements) return;
    past.push(before);
    if (past.length > 100) past.shift();
    future = [];
    saved();
  }

  function change(next: SketchElement[]) {
    const before = elements;
    set(next);
    record(before);
    invalidate();
  }

  function step(from: SketchElement[][], to: SketchElement[][]) {
    const next = from.pop();
    if (!next) return;
    to.push(elements);
    set(next);
    selected = new Set([...selected].filter(id => byId.has(id)));
    saved();
    invalidate();
  }

  const undo = () => step(past, future);
  const redo = () => step(future, past);

  function schedule() {
    pending ||= requestAnimationFrame(render);
  }

  function invalidate() {
    stillDirty = true;
    schedule();
  }

  /** what a gesture changes, with the arrows attached to it, is drawn on the upper canvas so the rest stays put */
  function lift(ids: Iterable<string>) {
    liveIds = new Set(ids);
    for (const el of elements) {
      if (el.type === 'arrow' && (liveIds.has(el.from ?? '') || liveIds.has(el.to ?? ''))) liveIds.add(el.id);
    }
    invalidate();
  }

  function render() {
    pending = 0;
    if (!still) return;
    if (stillDirty) {
      stillDirty = false;
      const rest = liveIds.size ? elements.filter(el => !liveIds.has(el.id)) : elements;
      drawScene(still, roughFor(still), rest, byId, view, theme, ratio);
    }
    const ctx = live.getContext('2d')!;
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, live.width, live.height);
    ctx.setTransform(ratio * view.zoom, 0, 0, ratio * view.zoom, ratio * view.x, ratio * view.y);
    const roughCanvas = roughFor(live);
    for (const id of liveIds) {
      const el = byId.get(id);
      if (el) drawElement(ctx, roughCanvas, el, byId, theme);
    }
    if (gesture?.kind === 'draw' && gesture.raw.length > 1) {
      drawElement(ctx, roughCanvas, strokeElement(gesture.raw, style, 0, 'drawing'), byId, theme);
    }
    drawSelection(ctx);
  }

  interface Handles {
    outline: Point[];
    corners: { at: Point; sx: -1 | 1; sy: -1 | 1 }[];
    ends: Point[];
    turn?: Point;
    middle: Point;
  }

  function handles(): Handles | undefined {
    const chosen = [...selected].map(id => byId.get(id)).filter(el => el !== undefined);
    if (!chosen.length) return;
    const stalk = 28 / view.zoom;
    if (chosen.length === 1 && chosen[0].type === 'arrow') {
      const ends = arrowEnds(chosen[0], byId);
      return { outline: [], corners: [], ends, middle: center(chosen[0]) };
    }
    if (chosen.length === 1) {
      const el = chosen[0];
      const points = corners(el);
      const signs = [
        [-1, -1],
        [1, -1],
        [1, 1],
        [-1, 1],
      ] as const;
      return {
        outline: points,
        corners: points.map((at, i) => ({ at, sx: signs[i][0], sy: signs[i][1] })),
        ends: [],
        turn: rotate({ x: el.x + el.w / 2, y: el.y - stalk }, center(el), el.angle),
        middle: center(el),
      };
    }
    const box = boxOf(
      chosen.flatMap(el => {
        const b = bounds(el, byId);
        return [b, { x: b.x + b.w, y: b.y + b.h }];
      }),
    );
    return {
      outline: [
        { x: box.x, y: box.y },
        { x: box.x + box.w, y: box.y },
        { x: box.x + box.w, y: box.y + box.h },
        { x: box.x, y: box.y + box.h },
      ],
      corners: [],
      ends: [],
      turn: { x: box.x + box.w / 2, y: box.y - stalk },
      middle: { x: box.x + box.w / 2, y: box.y + box.h / 2 },
    };
  }

  function drawSelection(ctx: CanvasRenderingContext2D) {
    ctx.strokeStyle = '#3b82f6';
    ctx.fillStyle = '#ffffff';
    ctx.lineWidth = 1 / view.zoom;
    if (gesture?.kind === 'band') {
      const { from, to } = gesture;
      ctx.strokeRect(from.x, from.y, to.x - from.x, to.y - from.y);
    }
    const shown = gesture?.kind === 'draw' ? undefined : handles();
    if (!shown) return;
    if (shown.outline.length) {
      ctx.beginPath();
      shown.outline.forEach((p, i) => (i ? ctx.lineTo(p.x, p.y) : ctx.moveTo(p.x, p.y)));
      ctx.closePath();
      ctx.stroke();
    }
    const dot = (p: Point) => {
      ctx.beginPath();
      ctx.arc(p.x, p.y, 5 / view.zoom, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    };
    shown.corners.forEach(c => dot(c.at));
    shown.ends.forEach(dot);
    if (shown.turn) dot(shown.turn);
  }

  function screenPoint(event: { clientX: number; clientY: number }): Point {
    const rect = live.getBoundingClientRect();
    return { x: event.clientX - rect.left, y: event.clientY - rect.top };
  }

  const boardPoint = (screen: Point): Point => ({
    x: (screen.x - view.x) / view.zoom,
    y: (screen.y - view.y) / view.zoom,
  });

  const rawPoint = (event: PointerEvent): Raw => ({
    ...boardPoint(screenPoint(event)),
    ...(event.pointerType === 'pen' ? { pressure: event.pressure } : {}),
  });

  const withGroups = (ids: string[]) => {
    const groups = new Set(ids.map(id => byId.get(id)?.group).filter(Boolean));
    return new Set([...ids, ...elements.filter(el => el.group && groups.has(el.group)).map(el => el.id)]);
  };

  const shapeAt = (at: Point, except: string) =>
    hitTest(
      elements.filter(el => el.id !== except && isShape(el) && el.type !== 'text'),
      at,
      byId,
    )?.id;

  /** an arrow as free ends where it is now drawn, keeping only the attachments to the shapes asked for */
  function freed(el: SketchElement, keep: (shape: string) => boolean = () => true): SketchElement {
    const [a, b] = arrowEnds(el, byId);
    const from = el.from && keep(el.from) ? el.from : undefined;
    const to = el.to && keep(el.to) ? el.to : undefined;
    return { ...el, x: a.x, y: a.y, w: b.x - a.x, h: b.y - a.y, angle: 0, from, to };
  }

  const isSelected = (id: string) => selected.has(id);

  /** whether there is room for more, saying so when there isn't */
  function room(more: number) {
    if (elements.length + more <= MAX_ELEMENTS) return true;
    onfull?.();
    return false;
  }

  /** puts elements on top of the rest, and selects them */
  function add(...added: SketchElement[]) {
    const z = topZ(elements);
    const placed = added.map((el, i) => ({ ...el, z: z + i + 1 }));
    set([...elements, ...placed]);
    selected = new Set(placed.map(el => el.id));
  }

  function press(event: PointerEvent) {
    holder.focus();
    if (event.pointerType === 'touch') {
      // a resting hand while writing with a pen is not a touch
      if (penDown) return;
      touches.set(event.pointerId, screenPoint(event));
      if (touches.size === 2) return startPinch();
    }
    if (gesture || pinch || event.button === 2) return;
    if (event.pointerType === 'pen') penDown = true;
    try {
      live.setPointerCapture(event.pointerId);
    } catch {
      // the pointer is already gone
    }

    const screen = screenPoint(event);
    const from = boardPoint(screen);
    const base = { pointer: event.pointerId, before: elements, from };

    if (tool === 'hand' || event.button === 1 || readOnly) {
      gesture = { ...base, kind: 'pan', view, screen };
      return;
    }
    if (tool === 'draw') {
      selected = new Set();
      gesture = { ...base, kind: 'draw', raw: [rawPoint(event)] };
      return schedule();
    }
    if (tool === 'rect' || tool === 'arrow') {
      const id = newId();
      if (!room(1)) return;
      const el: SketchElement = { id, type: tool, x: from.x, y: from.y, w: 0, h: 0, angle: 0, z: 0, style };
      if (tool === 'arrow') el.from = shapeAt(from, id);
      add(el);
      gesture = { ...base, kind: 'create', id };
      return lift([id]);
    }
    if (tool === 'note') {
      if (!room(1)) return;
      const { w, h } = NOTE_SIZE;
      add({ id: newId(), type: 'note', x: from.x - w / 2, y: from.y - h / 2, w, h, angle: 0, z: 0, style, text: '' });
      record(base.before);
      tool = 'select';
      invalidate();
      // otherwise the browser gives the canvas the focus back after the text box takes it
      event.preventDefault();
      return void edit(elements.at(-1)!);
    }
    if (tool === 'card') {
      const words = { title: $LL.sketchCardTitle(), text: $LL.sketchCardText(), button: $LL.sketchCardButton() };
      const card = cardElements(from, style, words);
      if (!room(card.length)) return;
      add(...card);
      record(base.before);
      tool = 'select';
      return invalidate();
    }

    const grab = 12 / view.zoom;
    const near = (p: Point) => Math.hypot(p.x - from.x, p.y - from.y) <= grab;
    const shown = handles();
    const only = selected.size === 1 ? [...selected][0] : '';
    const corner = shown?.corners.find(c => near(c.at));
    const end = shown?.ends.findIndex(near) ?? -1;

    if (shown?.turn && near(shown.turn)) {
      // attached arrows that are turned by hand let go of what they are not turned with
      set(
        elements.map(el => (selected.has(el.id) && el.type === 'arrow' ? freed(el, isSelected) : el)),
      );
      gesture = { ...base, kind: 'rotate', around: shown.middle, turning: elements };
    } else if (corner) {
      gesture = { ...base, kind: 'resize', id: only, sx: corner.sx, sy: corner.sy };
    } else if (end >= 0) {
      set(elements.map(el => (el.id === only ? freed(el) : el)));
      gesture = { ...base, kind: 'end', id: only, end: end as 0 | 1 };
    } else {
      const hit = hitTest(elements, from, byId, 6 / view.zoom);
      if (!hit) {
        selected = new Set();
        gesture = { ...base, kind: 'band', to: from };
        return schedule();
      }
      if (event.shiftKey) {
        const next = new Set(selected);
        const whole = withGroups([hit.id]);
        whole.forEach(id => (selected.has(hit.id) ? next.delete(id) : next.add(id)));
        selected = next;
        return schedule();
      }
      if (!selected.has(hit.id)) selected = withGroups([hit.id]);
      gesture = { ...base, kind: 'move' };
    }
    lift(selected);
  }

  function drag(event: PointerEvent) {
    if (event.pointerType === 'touch' && touches.has(event.pointerId)) {
      touches.set(event.pointerId, screenPoint(event));
      if (pinch) return movePinch();
    }
    if (!gesture || event.pointerId !== gesture.pointer) return;
    const screen = screenPoint(event);
    const at = boardPoint(screen);
    const { before, from } = gesture;
    const update = (id: string, next: (el: SketchElement) => SketchElement) =>
      set(elements.map(el => (el.id === id ? next(el) : el)));

    switch (gesture.kind) {
      case 'pan':
        view = {
          ...gesture.view,
          x: gesture.view.x + screen.x - gesture.screen.x,
          y: gesture.view.y + screen.y - gesture.screen.y,
        };
        return invalidate();
      case 'draw': {
        // every sample the device took, not only one per frame
        const samples = event.getCoalescedEvents?.() ?? [];
        gesture.raw.push(...(samples.length ? samples : [event]).map(rawPoint));
        break;
      }
      case 'band':
        gesture.to = at;
        break;
      case 'create':
        update(gesture.id, el =>
          el.type === 'arrow'
            ? { ...el, w: at.x - from.x, h: at.y - from.y }
            : {
                ...el,
                x: Math.min(from.x, at.x),
                y: Math.min(from.y, at.y),
                w: Math.abs(at.x - from.x),
                h: Math.abs(at.y - from.y),
              },
        );
        break;
      case 'move':
        set(
          before.map(el => {
            if (!selected.has(el.id)) return el;
            if (el.type !== 'arrow' || (!el.from && !el.to)) return moved(el, at.x - from.x, at.y - from.y);
            return moved(freed(el, isSelected), at.x - from.x, at.y - from.y);
          }),
        );
        break;
      case 'rotate': {
        const { around, turning } = gesture;
        let by = Math.atan2(at.y - around.y, at.x - around.x) - Math.atan2(from.y - around.y, from.x - around.x);
        const snap = Math.PI / 12;
        if (event.shiftKey) by = Math.round(by / snap) * snap;
        set(turning.map(el => (selected.has(el.id) ? turned(el, around, by) : el)));
        break;
      }
      case 'resize': {
        const { id, sx, sy } = gesture;
        const original = before.find(el => el.id === id)!;
        update(id, () => resized(original, sx, sy, at));
        break;
      }
      case 'end': {
        const { id, end } = gesture;
        update(id, el => {
          const [a, b] = arrowEnds({ ...el, from: undefined, to: undefined }, byId);
          const [start, finish] = end === 0 ? [at, b] : [a, at];
          return {
            ...el,
            x: start.x,
            y: start.y,
            w: finish.x - start.x,
            h: finish.y - start.y,
            [end === 0 ? 'from' : 'to']: shapeAt(at, id),
          };
        });
        break;
      }
    }
    schedule();
  }

  function release(event: PointerEvent) {
    touches.delete(event.pointerId);
    if (event.pointerType === 'pen') penDown = false;
    if (pinch) {
      if (touches.size < 2) pinch = undefined;
      return;
    }
    if (!gesture || event.pointerId !== gesture.pointer) return;
    const done = gesture;
    gesture = undefined;
    const at = boardPoint(screenPoint(event));

    if (done.kind === 'draw' && done.raw.length > 1) {
      // half a screen pixel, so a stroke drawn zoomed in keeps its detail
      if (room(1)) set([...elements, { ...strokeElement(done.raw, style, 0.5 / view.zoom), z: topZ(elements) + 1 }]);
    } else if (done.kind === 'band') {
      const band = boxOf([done.from, at]);
      selected = withGroups(elements.filter(el => overlaps(bounds(el, byId), band)).map(el => el.id));
    } else if (done.kind === 'create') {
      const el = byId.get(done.id)!;
      if (Math.hypot(at.x - done.from.x, at.y - done.from.y) < 4) {
        set(done.before);
        selected = new Set();
      } else if (el.type === 'arrow') {
        set(elements.map(other => (other.id === el.id ? { ...other, to: shapeAt(at, el.id) } : other)));
      }
      tool = 'select';
    } else if (done.kind !== 'pan' && at.x === done.from.x && at.y === done.from.y) {
      // a click: nothing was moved, so attachments stay as they were
      set(done.before);
    }

    if (done.kind !== 'pan') record(done.before);
    lift([]);
  }

  function cancel() {
    if (!gesture) return;
    set(gesture.before);
    selected = new Set([...selected].filter(id => byId.has(id)));
    gesture = undefined;
    lift([]);
  }

  /** the browser took the pointer away, as for a system gesture, so nothing it was doing is kept */
  function abort(event: PointerEvent) {
    touches.delete(event.pointerId);
    if (event.pointerType === 'pen') penDown = false;
    if (touches.size < 2) pinch = undefined;
    if (gesture?.pointer === event.pointerId) cancel();
  }

  function startPinch() {
    cancel();
    const [a, b] = [...touches.values()];
    pinch = {
      distance: Math.hypot(a.x - b.x, a.y - b.y) || 1,
      middle: { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 },
      view,
    };
  }

  function zoomed(from: View, around: Point, zoom: number, to: Point = around): View {
    const next = Math.min(8, Math.max(0.1, zoom));
    const board = { x: (around.x - from.x) / from.zoom, y: (around.y - from.y) / from.zoom };
    return { x: to.x - board.x * next, y: to.y - board.y * next, zoom: next };
  }

  function movePinch() {
    const [a, b] = [...touches.values()];
    if (!pinch || !b) return;
    const middle = { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
    const zoom = (pinch.view.zoom * Math.hypot(a.x - b.x, a.y - b.y)) / pinch.distance;
    view = zoomed(pinch.view, pinch.middle, zoom, middle);
    invalidate();
  }

  function wheel(event: WheelEvent) {
    event.preventDefault();
    view =
      event.ctrlKey || event.metaKey
        ? zoomed(view, screenPoint(event), view.zoom * Math.exp(-event.deltaY / 200))
        : { ...view, x: view.x - event.deltaX, y: view.y - event.deltaY };
    invalidate();
  }

  async function edit(el: SketchElement) {
    editing = el;
    await tick();
    textbox?.focus();
  }

  function doubleClick(event: MouseEvent) {
    if (readOnly) return;
    const hit = hitTest(elements, boardPoint(screenPoint(event)), byId);
    if (hit && isShape(hit)) void edit(hit);
  }

  function finishEditing() {
    const el = editing;
    if (!el || !textbox) return;
    const text = textbox.value;
    editing = undefined;
    if (text !== (el.text ?? '')) change(elements.map(other => (other.id === el.id ? { ...other, text } : other)));
  }

  function remove() {
    if (!selected.size) return;
    change(
      elements
        .filter(el => !selected.has(el.id))
        .map(el =>
          el.type === 'arrow' && (selected.has(el.from ?? '') || selected.has(el.to ?? ''))
            ? freed(el, id => !selected.has(id))
            : el,
        ),
    );
    selected = new Set();
  }

  function keydown(event: KeyboardEvent) {
    const key = event.key.toLowerCase();
    // undoing halfway through a drag would be undone by the next movement
    if (editing || (gesture && key !== 'escape')) return;
    if (readOnly && key !== 'h') return;
    if (event.ctrlKey || event.metaKey) {
      if (key === 'z' && !event.shiftKey) step(past, future);
      else if (key === 'y' || key === 'z') step(future, past);
      else return;
    } else if (key === 'delete' || key === 'backspace') remove();
    else if (key === 'escape') {
      cancel();
      selected = new Set();
      tool = 'select';
      schedule();
    } else {
      const chosen = tools.find(t => t.key === key);
      if (!chosen) return;
      tool = chosen.tool;
    }
    event.preventDefault();
  }

  /** applies the style to what is selected, and to what is drawn next */
  function restyle(next: SketchStyle) {
    style = next;
    // a sticky note looks the same either way
    const restyled = (el: SketchElement) => selected.has(el.id) && el.type !== 'note' && el.style !== next;
    if (elements.some(restyled)) change(elements.map(el => (restyled(el) ? { ...el, style: next } : el)));
  }

  function download() {
    const file = { schema: 'thunderdome.sketchboard', version: 1, elements };
    const link = document.createElement('a');
    link.href = URL.createObjectURL(new Blob([JSON.stringify(file)], { type: 'application/json' }));
    link.download = `${fileName}.json`;
    link.click();
    URL.revokeObjectURL(link.href);
  }

  onMount(() => {
    set(initial);

    const resize = () => {
      ratio = window.devicePixelRatio || 1;
      for (const canvas of [still, live]) {
        canvas.width = holder.clientWidth * ratio;
        canvas.height = holder.clientHeight * ratio;
      }
      invalidate();
    };
    const sized = new ResizeObserver(resize);
    sized.observe(holder);

    const paint = () => {
      theme = themes[document.documentElement.classList.contains('dark') ? 'dark' : 'light'];
      invalidate();
    };
    const themed = new MutationObserver(paint);
    themed.observe(document.documentElement, { attributeFilter: ['class'] });
    paint();

    live.addEventListener('wheel', wheel, { passive: false });
    return () => {
      sized.disconnect();
      themed.disconnect();
      live.removeEventListener('wheel', wheel);
      cancelAnimationFrame(pending);
    };
  });

  const group = 'flex gap-1 rounded-lg border border-gray-200 bg-white p-1 dark:border-gray-700 dark:bg-gray-800';
  const button = 'rounded-md p-2 hover:bg-gray-100 dark:hover:bg-gray-700';
  const pressed = 'bg-blue-600 text-white hover:bg-blue-600 dark:hover:bg-blue-600';
</script>

<div class="flex flex-col gap-2 text-gray-900 dark:text-gray-100">
  <div class="flex flex-wrap items-center gap-2" role="toolbar" aria-label={$LL.sketchToolbar()}>
    {#if !readOnly}
      <div class={group}>
        {#each tools as item (item.tool)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {tool === item.tool ? pressed : ''}"
            aria-pressed={tool === item.tool}
            aria-label={item.label}
            title="{item.label} ({item.key.toUpperCase()})"
            onclick={() => (tool = item.tool)}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
      </div>
      <div class={group}>
        {#each styles as item (item.option)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {style === item.option ? pressed : ''}"
            aria-pressed={style === item.option}
            aria-label={item.label}
            title={item.label}
            onclick={() => restyle(item.option)}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
      </div>
      <div class={group}>
        <button type="button" class={button} aria-label={$LL.sketchUndo()} title={$LL.sketchUndo()} onclick={undo}>
          <Undo2 class="h-5 w-5 rtl:-scale-x-100" aria-hidden="true" />
        </button>
        <button type="button" class={button} aria-label={$LL.sketchRedo()} title={$LL.sketchRedo()} onclick={redo}>
          <Redo2 class="h-5 w-5 rtl:-scale-x-100" aria-hidden="true" />
        </button>
        <button type="button" class={button} aria-label={$LL.delete()} title={$LL.delete()} onclick={remove}>
          <Trash2 class="h-5 w-5" aria-hidden="true" />
        </button>
      </div>
    {/if}
    <div class={group}>
      <button type="button" class={button} aria-label={$LL.sketchExport()} title={$LL.sketchExport()} onclick={download}>
        <Download class="h-5 w-5" aria-hidden="true" />
      </button>
    </div>
  </div>

  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    bind:this={holder}
    style:position="relative"
    style:height="70vh"
    class="overflow-hidden rounded border border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-900"
    tabindex="0"
    role="application"
    aria-label={$LL.sketchCanvas()}
    onkeydown={keydown}
  >
    <canvas bind:this={still} style:position="absolute" style:inset="0" style:width="100%" style:height="100%"></canvas>
    <canvas
      bind:this={live}
      style:position="absolute"
      style:inset="0"
      style:width="100%"
      style:height="100%"
      class="touch-none select-none {tool === 'hand' ? 'cursor-grab' : ''}"
      data-testid="sketchboard-canvas"
      onpointerdown={press}
      onpointermove={drag}
      onpointerup={release}
      onpointercancel={abort}
      ondblclick={doubleClick}
    ></canvas>
    {#if editing}
      <textarea
        bind:this={textbox}
        class="absolute resize-none border-2 border-blue-500 p-2 {editing.type === 'note'
          ? 'bg-yellow-200 text-center italic text-yellow-950'
          : 'bg-white text-gray-900'}"
        style:font-family={editing.type === 'note' ? HAND : undefined}
        style:left="{view.x + editing.x * view.zoom}px"
        style:top="{view.y + editing.y * view.zoom}px"
        style:width="{editing.w * view.zoom}px"
        style:height="{Math.max(editing.h, 40) * view.zoom}px"
        style:font-size="{16 * view.zoom}px"
        style:transform="rotate({editing.angle}rad)"
        aria-label={$LL.sketchText()}
        maxlength={MAX_TEXT}
        dir="auto"
        value={editing.text ?? ''}
        onblur={finishEditing}
        onkeydown={event => {
          if (event.key === 'Escape') finishEditing();
        }}></textarea>
    {/if}
  </div>

</div>
