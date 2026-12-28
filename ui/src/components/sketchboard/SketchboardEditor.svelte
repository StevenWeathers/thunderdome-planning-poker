<script lang="ts">
  import { usedColors } from '../diagram/palette';
  import { onMount, tick, untrack } from 'svelte';
  import {
    Circle,
    Diamond,
    Download,
    Eraser,
    Frame,
    Hand,
    Image as ImageIcon,
    Lasso,
    Expand,
    Maximize,
    Shrink,
    Minus,
    MousePointer2,
    MoveUpRight,
    PaintBucket,
    Palette,
    PanelsTopLeft,
    Pencil,
    Redo2,
    Square,
    StickyNote,
    Type,
    Undo2,
    Upload,
  } from '@lucide/svelte';

  import SketchProperties, { type Layer, type Look } from './SketchProperties.svelte';
  import LaserLayer from '../global/LaserLayer.svelte';
  import type { Snippet } from 'svelte';
  import type { CanvasColor } from '../../types/sketchboard';
  import { NOTE_SIZE } from '../diagram/stickyNote';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import {
    MAX_ARROW_POINTS,
    MAX_ELEMENTS,
    MAX_TEXT,
    arrowEnds,
    arrowPath,
    midpoints,
    withPath,
    bounds,
    boxOf,
    center,
    corners,
    distanceToSegment,
    framed,
    hitTest,
    fillTarget,
    hits,
    isClosed,
    isLinear,
    isShape,
    lassoed,
    linkHref, linkMark,
    moved,
    newId,
    overlaps,
    resized,
    restacked,
    rotate,
    strokeElement,
    topZ,
    turned,
  } from './sketchModel';
  import type { Point, SketchElement, SketchKind } from './sketchModel';
  import { across, slid, squared, tidied } from './sketchRoute';
  import { clipboardText, pasted, pastedFrom } from './sketchClipboard';
  import { fileText, fromFile, readFile, rehomed } from './sketchFile';
  import { fetchPicture, loadPicture, picture } from './sketchImages';
  import { printBoard, saveAs, toPng, toSvg } from './sketchExport';
  import LaserPointer from '../icons/LaserPointer.svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { LIBRARY, libraryElements, type LibraryItem } from './sketchLibrary';
  import { sketchWords } from './sketchWords';
  import { merged, ordered } from './sketchMerge';
  import type { SketchChange } from './sketchMerge';
  import FollowingBanner from '../global/FollowingBanner.svelte';
  import type { Collaborator, PresenceState } from './sketchLive';
  import { canvasColors, drawElement, drawScene, noteColors, roughFor, textHeight, themes, writingOf } from './sketchRender';
  import type { Theme, View } from './sketchRender';
  import type { DiagramColor } from '../../types/diagram';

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
    /** where the pictures of image elements are read from, their ID following, and how more are added */
    images?: { base: string; upload?: (file: File) => Promise<string> };
    /** something went wrong that the person should be told of */
    onproblem?: (message: string) => void;
    /** those with the board open in other tabs, ours included */
    others?: Collaborator[];
    /** whose view is being kept to, until we look elsewhere */
    following?: string;
    background?: CanvasColor;
    /** left out where the canvas color can't be changed */
    onbackground?: (color: CanvasColor) => void;
    onlaser?: (trail: string, points: number[]) => void;
    /** how saving is going, shown here when the board covers the page */
    status?: Snippet;
    /** where we are and what we are drawing, told often */
    onpresence?: (state: PresenceState) => void;
    /** the elements we are in the middle of changing, none when done */
    onchanging?: (ids: string[]) => void;
    /** what is selected, and what is on the board, as either changes */
    onselect?: (ids: string[], elements: SketchElement[]) => void;
    /** elements something was said about, which are marked with how much */
    marks?: { id: string; count: number; label: string }[];
    onmark?: (id: string) => void;
    /** export and import are offered by the page's menu, so the toolbar has them only when it fills the screen */
    filesInMenu?: boolean;
    /** finds things of the app of a kind for an element to link to */
    findLinks?: (kind: string, search: string) => Promise<{ label: string; path: string }[]>;
  }

  let {
    initial = [],
    readOnly = false,
    background = '',
    onbackground,
    onlaser,
    status,
    fileName = 'sketchboard',
    onchange,
    onfull,
    images,
    onproblem,
    others = [],
    following = $bindable(),
    onpresence,
    onchanging,
    onselect,
    marks = [],
    onmark,
    filesInMenu = false,
    findLinks,
  }: Props = $props();

  type Drawn = 'rect' | 'ellipse' | 'diamond' | 'arrow' | 'line' | 'frame';
  type Tool = 'select' | 'hand' | Drawn | 'draw' | 'text' | 'note' | 'stamp' | 'eraser' | 'lasso' | 'bucket' | 'laser';
  const isDrawn = (t: Tool): t is Drawn => ['rect', 'ellipse', 'diamond', 'arrow', 'line', 'frame'].includes(t);
  const tools = $derived([
    { tool: 'select' as const, label: $LL.sketchToolSelect(), key: 'v', icon: MousePointer2 },
    { tool: 'hand' as const, label: $LL.sketchToolHand(), key: 'h', icon: Hand },
    { tool: 'rect' as const, label: $LL.sketchToolRectangle(), key: 'r', icon: Square },
    { tool: 'diamond' as const, label: $LL.sketchToolDiamond(), key: 'i', icon: Diamond },
    { tool: 'ellipse' as const, label: $LL.sketchToolEllipse(), key: 'o', icon: Circle },
    { tool: 'arrow' as const, label: $LL.sketchToolArrow(), key: 'a', icon: MoveUpRight },
    { tool: 'line' as const, label: $LL.sketchToolLine(), key: 'l', icon: Minus },
    { tool: 'draw' as const, label: $LL.sketchToolDraw(), key: 'd', icon: Pencil },
    { tool: 'text' as const, label: $LL.sketchToolText(), key: 't', icon: Type },
    { tool: 'note' as const, label: $LL.sketchToolNote(), key: 'n', icon: StickyNote },
    { tool: 'frame' as const, label: $LL.sketchToolFrame(), key: 'f', icon: Frame },
    { tool: 'lasso' as const, label: $LL.sketchToolLasso(), key: 'q', icon: Lasso },
    { tool: 'bucket' as const, label: $LL.sketchToolBucket(), key: 'b', icon: PaintBucket },
    { tool: 'laser' as const, label: $LL.sketchToolLaser(), key: 'k', icon: LaserPointer },
    { tool: 'eraser' as const, label: $LL.sketchToolEraser(), key: 'e', icon: Eraser },
  ]);
  type Raw = Point & { pressure?: number };
  type Gesture = { pointer: number; before: SketchElement[]; from: Point } & (
    | { kind: 'pan'; view: View; screen: Point }
    | { kind: 'draw'; raw: Raw[]; id: string }
    | { kind: 'create'; id: string }
    | { kind: 'move'; moving: ReadonlySet<string> }
    | { kind: 'erase'; last: Point }
    | { kind: 'rotate'; around: Point; moving: ReadonlySet<string>; turning: SketchElement[] }
    | { kind: 'resize'; id: string; sx: -1 | 1; sy: -1 | 1 }
    | { kind: 'end'; id: string; end: 0 | 1 }
    | { kind: 'point'; id: string; index: number; added: boolean }
    | { kind: 'segment'; id: string; index: number; path: Point[] }
    | { kind: 'band'; to: Point }
    | { kind: 'lasso'; path: Point[] }
    | { kind: 'laser'; trail: string }
  );

  // someone who can't draw can still move around
  let tool = $state<Tool>(untrack(() => (readOnly ? 'hand' : 'select')));
  // how what is drawn next looks
  let next = $state<Look>({ color: 'default', fill: 'default', strokeWidth: 1, dash: 'solid', style: 'sketchy', round: false, font: 'sans',
    fontSize: 16,
    align: 'start',
    valign: 'middle',
    opacity: 100,
    arrowType: 'straight',
    startHead: 'none',
    endHead: 'arrow',
  });
  // notes keep their own, so that a color chosen for shapes does not take the yellow from the next note
  let nextNote = $state<Look>({ ...untrack(() => next), font: 'hand', align: 'center' });
  // what the bucket pours, where the usual color takes a shape's fill away
  let poured = $state<DiagramColor>('yellow');
  let linking = $state(false);
  // whether the board takes over the window
  let full = $state(false);
  let coloring = $state(false);
  // which of the other panels is open over the board
  let browsing = $state(false);
  let exporting = $state(false);
  // the piece of interface that pressing the board puts down
  let stamp = $state<LibraryItem>('button');
  let onlySelected = $state(false);
  let withCanvas = $state(true);
  let picker = $state<HTMLInputElement>();
  let importer = $state<HTMLInputElement>();
  const libraryNames = $derived<Record<LibraryItem, string>>({
    button: $LL.sketchLibButton(),
    input: $LL.sketchLibInput(),
    checkbox: $LL.sketchLibCheckbox(),
    dropdown: $LL.sketchLibDropdown(),
    form: $LL.sketchLibForm(),
    card: $LL.sketchToolCard(),
    list: $LL.sketchLibList(),
    table: $LL.sketchLibTable(),
    nav: $LL.sketchLibNav(),
    dialog: $LL.sketchLibDialog(),
    placeholder: $LL.sketchLibPlaceholder(),
  });
  let laser = $state<ReturnType<typeof LaserLayer>>();
  const canvasColorNames = $derived<[CanvasColor, string][]>([
    ['', $LL.diagramColorDefault()],
    ['gray', $LL.diagramColorGray()],
    ['blue', $LL.diagramColorBlue()],
    ['yellow', $LL.diagramColorYellow()],
    ['pink', $LL.diagramColorPink()],
  ]);
  const SELF_LASER = '#dc2626';
  // the trail is so many points long, so they are taken about once a frame: a fast mouse would use them up at once
  const LASER_APART = 14;
  let pointedAt = 0;
  // goes up with each change to the elements, for what is shown about the selection
  let version = $state(0);
  const leader = $derived(others.find(other => other.id === following));
  let dark = $state(false);
  let selected = $state.raw<ReadonlySet<string>>(new Set());
  let view = $state.raw<View>({ x: 0, y: 0, zoom: 1 });
  let editing = $state.raw<SketchElement>();
  // the line or arrow whose points are being edited, and which of them is picked
  let pointsOf = $state<string>();
  let pointPicked: number | undefined;

  let holder: HTMLDivElement;
  let still: HTMLCanvasElement;
  let live: HTMLCanvasElement;
  let textbox = $state<HTMLTextAreaElement>();

  // not reactive: the canvases are redrawn by hand, and a board can hold thousands of elements
  let elements: SketchElement[] = [];
  let byId = new Map<string, SketchElement>();
  // each step is what it did to the elements it touched, so undoing it leaves everyone else's work alone
  type Step = { id: string; from?: SketchElement; to?: SketchElement }[];
  let past: Step[] = [];
  let future: Step[] = [];
  /** the elements someone else is in the middle of changing, and who */
  let busy = new Map<string, Collaborator>();
  let hidden = '';
  let changing = '';
  let active = 0;
  let gesture: Gesture | undefined;
  // what the board held before text that is still being written was added to it
  let composing: SketchElement[] | undefined;
  // where the pointer last was over the board, which is where a paste goes
  let hover: Point | undefined;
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
    version++;
  }

  const saved = () => onchange?.(elements);

  const chosen = () => [...selected].map(id => byId.get(id)).filter(el => el !== undefined);
  const picked = $derived((void version, chosen()));
  const used = $derived((void version, usedColors(elements.flatMap(el => [el.color, el.fill]))));
  const anyLocked = $derived(picked.some(el => el.locked));
  const anyGrouped = $derived(picked.some(el => el.group));

  const SHAPES: SketchKind[] = ['rect', 'ellipse', 'diamond'];
  const LINES: SketchKind[] = [...SHAPES, 'arrow', 'line'];
  /** which kinds of element each property changes */
  const applies: Record<keyof Look, (kind: SketchKind) => boolean> = {
    color: kind => kind !== 'image',
    fill: kind => SHAPES.includes(kind) || kind === 'note',
    strokeWidth: kind => LINES.includes(kind) || kind === 'draw',
    dash: kind => LINES.includes(kind),
    style: kind => LINES.includes(kind),
    round: kind => kind === 'rect' || kind === 'diamond',
    font: kind => kind === 'note' || kind === 'text',
    fontSize: kind => kind === 'note' || kind === 'text',
    align: kind => kind === 'note' || kind === 'text',
    valign: kind => kind === 'note',
    opacity: () => true,
    arrowType: kind => kind === 'arrow' || kind === 'line',
    startHead: kind => kind === 'arrow',
    endHead: kind => kind === 'arrow',
  };

  /** as shown in the panel: what is left out of an element is the usual */
  const lookOf = (el: SketchElement): Look => ({
    color: el.color ?? 'default',
    fill: el.fill ?? 'default',
    strokeWidth: el.strokeWidth ?? 1,
    dash: el.dash ?? 'solid',
    style: el.style,
    round: !!el.round,
    font: el.font ?? (el.type === 'note' ? 'hand' : 'sans'),
    fontSize: el.fontSize ?? 16,
    align: el.align ?? (el.type === 'note' ? 'center' : 'start'),
    valign: el.valign ?? 'middle',
    opacity: el.opacity ?? 100,
    arrowType: el.arrowType ?? 'straight',
    startHead: el.startHead ?? 'none',
    endHead: el.endHead ?? 'arrow',
  });

  const USUAL: Partial<Record<keyof Look, unknown[]>> = {
    color: ['default'],
    fill: ['default'],
    strokeWidth: [1],
    dash: ['solid'],
    round: [false],
    fontSize: [16],
    valign: ['middle'],
    opacity: [100],
    arrowType: ['straight'],
    startHead: ['none'],
    endHead: ['arrow'],
  };

  /** as kept on an element, leaving out what is the usual, which for writing differs between a note and text */
  const kept = <K extends keyof Look>(key: K, value: Look[K], kind: SketchKind) => {
    const writing: Partial<Look> = kind === 'note' ? { font: 'hand', align: 'center' } : { font: 'sans', align: 'start' };
    // only an arrow is elbowed
    if (value === 'elbow' && kind !== 'arrow') return;
    return writing[key] === value || USUAL[key]?.includes(value) ? undefined : value;
  };

  const nextFor = (kind?: SketchKind) => (kind === 'note' ? nextNote : next);

  const drawn = (kind: SketchKind) =>
    Object.fromEntries(
      (Object.keys(applies) as (keyof Look)[])
        .filter(key => key !== 'style' && applies[key](kind))
        .map(key => [key, kept(key, nextFor(kind)[key], kind)]),
    ) as Partial<SketchElement>;

  const panelKind = $derived(isDrawn(tool) || tool === 'draw' || tool === 'text' || tool === 'note' ? tool : undefined);

  /** whether a property changes this element, which for a pencil stroke depends on it making a loop */
  const takes = (key: keyof Look, el: SketchElement) => applies[key](el.type) || (key === 'fill' && isClosed(el));
  const shown = $derived(
    new Set(
      (Object.keys(applies) as (keyof Look)[]).filter(key =>
        picked.length
          ? picked.some(el => takes(key, el))
          : tool === 'bucket'
            ? key === 'fill'
            : panelKind && applies[key](panelKind),
      ),
    ),
  );
  const values = $derived.by(() => {
    if (!picked.length) {
      if (tool === 'bucket') return { fill: poured };
      const look = nextFor(panelKind);
      return panelKind === 'line' && look.arrowType === 'elbow' ? { ...look, arrowType: 'straight' as const } : look;
    }
    const found: Partial<Look> = {};
    for (const key of shown) {
      const all = new Set(picked.filter(el => takes(key, el)).map(el => lookOf(el)[key]));
      if (all.size === 1) Object.assign(found, { [key]: [...all][0] });
    }
    return found;
  });
  /** what is selected and may be changed */
  const unlocked = () => new Set(chosen().flatMap(el => (fixed(el) ? [] : [el.id])));
  /** what goes along when the selection is moved or copied, which for a frame is what is inside it */
  const carried = () => new Set([...selected, ...framed(elements, selected, byId)]);
  /** the one line or arrow selected, whose points can be edited */
  const editable = $derived(picked.length === 1 && !anyLocked && isLinear(picked[0]) ? picked[0] : undefined);

  function record(before: SketchElement[]) {
    if (before === elements) return;
    const was = new Map(before.map(el => [el.id, el]));
    const made: Step = [
      ...elements.filter(el => was.get(el.id) !== el).map(el => ({ id: el.id, from: was.get(el.id), to: el })),
      ...before.filter(el => !byId.has(el.id)).map(el => ({ id: el.id, from: el })),
    ];
    if (!made.length) return;
    past.push(made);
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

  /** undoes or redoes the latest step of ours that still can be: what others have changed since is left as it is */
  function step(from: Step[], to: Step[], back: boolean) {
    let made: Step | undefined;
    while ((made = from.pop())) {
      const next = new Map(byId);
      const applied = made.filter(c => !busy.has(c.id) && next.get(c.id) === (back ? c.to : c.from));
      if (!applied.length) continue;
      for (const c of applied) {
        const el = back ? c.from : c.to;
        if (el) next.set(c.id, el);
        else next.delete(c.id);
      }
      to.push(applied);
      // the points are not the same ones after
      pointPicked = undefined;
      set(ordered([...next.values()]));
      selected = new Set([...selected].filter(id => byId.has(id)));
      saved();
      invalidate();
      return;
    }
  }

  const undo = () => step(past, future, true);
  const redo = () => step(future, past, false);

  /** takes in what others have saved, under whatever we are in the middle of */
  export function receive(news: SketchChange) {
    if (!news.upsert.length && !news.remove.length) return;
    if (news.upsert.some(el => el.id === pointsOf)) pointPicked = undefined;
    set(merged(elements, news));
    if (gesture) {
      gesture.before = merged(gesture.before, news);
      if (gesture.kind === 'rotate') gesture.turning = merged(gesture.turning, news);
    }
    if (composing) composing = merged(composing, news);
    selected = new Set([...selected].filter(id => byId.has(id)));
    if (editing && news.remove.includes(editing.id)) editing = composing = undefined;
    invalidate();
  }

  export function openExport() {
    closePanels();
    exporting = true;
  }

  /** asks for the file to bring in */
  export function openImport() {
    importer?.click();
  }

  /** selects an element and brings it into the middle */
  export function show(id: string) {
    const el = byId.get(id);
    if (!el || !holder) return;
    selected = new Set([id]);
    const box = bounds(el, byId);
    view = {
      ...view,
      x: holder.clientWidth / 2 - (box.x + box.w / 2) * view.zoom,
      y: holder.clientHeight / 2 - (box.y + box.h / 2) * view.zoom,
    };
    invalidate();
  }

  // selecting anything else is done with the points
  $effect(() => {
    if (pointsOf && (selected.size !== 1 || !selected.has(pointsOf))) untrack(() => editPoints());
  });

  $effect(() => {
    void version;
    const ids = [...selected];
    const all = elements;
    untrack(() => onselect?.(ids, all));
  });

  // where the marks go, at the top right of what they are about
  const marked = $derived(
    (void version,
    marks.flatMap(mark => {
      const el = byId.get(mark.id);
      if (!el) return [];
      const box = bounds(el, byId);
      return [{ ...mark, left: view.x + (box.x + box.w) * view.zoom, top: view.y + box.y * view.zoom }];
    })),
  );

  /** brings everything on the board into view, no closer than full size */
  function fit() {
    if (!elements.length || !holder) return;
    const box = boxOf(
      elements.flatMap(el => {
        const b = bounds(el, byId);
        return [b, { x: b.x + b.w, y: b.y + b.h }];
      }),
    );
    const { clientWidth: width, clientHeight: height } = holder;
    const zoom = Math.min(1, Math.max(0.1, Math.min((width - 80) / box.w, (height - 80) / box.h)));
    following = undefined;
    view = { zoom, x: width / 2 - (box.x + box.w / 2) * zoom, y: height / 2 - (box.y + box.h / 2) * zoom };
    invalidate();
  }

  /** shows someone else's laser pointer, given as x, y pairs */
  export function pointed(trail: string, color: string, points: number[]) {
    laser?.add(
      trail,
      color,
      Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i], y: points[2 * i + 1] })),
    );
  }

  function point(trail: string, at: Point) {
    laser?.add(`mine:${trail}`, SELF_LASER, [at]);
    onlaser?.(trail, [Math.round(at.x * 10) / 10, Math.round(at.y * 10) / 10]);
  }

  function toggleFull() {
    full = !full;
    holder.focus({ preventScroll: true });
  }

  /** what we are changing this moment */
  function changingNow() {
    if (editing) return [editing.id];
    if (gesture?.kind === 'move' || gesture?.kind === 'rotate') return [...gesture.moving];
    if (
      gesture?.kind === 'resize' ||
      gesture?.kind === 'end' ||
      gesture?.kind === 'point' ||
      gesture?.kind === 'segment'
    )
      return [gesture.id];
    return [];
  }

  /** gives up what we are in the middle of, as when someone else has it or we have left it too long */
  function letGo() {
    if (editing) {
      if (composing) set(composing);
      editing = composing = undefined;
    }
    cancel();
    invalidate();
  }

  /** someone else got there first */
  export function denied(ids: string[]) {
    if (changingNow().some(id => ids.includes(id))) letGo();
  }

  const fixed = (el: SketchElement) => !!el.locked || busy.has(el.id);

  function tell() {
    const now = changingNow();
    const key = now.join();
    if (key !== changing) {
      changing = key;
      active = Date.now();
      onchanging?.(now);
    }
    if (!onpresence || !holder) return;
    const drawing = gesture?.kind === 'draw' ? gesture : undefined;
    const dragged = gesture && !drawing && gesture.kind !== 'pan' && gesture.kind !== 'band' && gesture.kind !== 'lasso' && gesture.kind !== 'laser' ? [...liveIds] : [];
    onpresence({
      ...(hover ? { x: Math.round(hover.x), y: Math.round(hover.y) } : {}),
      selected: [...selected].slice(0, 500),
      view: {
        x: Math.round((holder.clientWidth / 2 - view.x) / view.zoom),
        y: Math.round((holder.clientHeight / 2 - view.y) / view.zoom),
        zoom: view.zoom,
      },
      // a large selection is shown once it has been saved
      ...(dragged.length && dragged.length <= 30
        ? { draft: dragged.map(id => byId.get(id)).filter(el => el !== undefined && el.type !== 'draw') as SketchElement[] }
        : {}),
      ...(drawing
        ? {
            stroke: {
              id: drawing.id,
              style: next.style,
              ...(drawn('draw') as object),
              points: drawing.raw.flatMap(p => [Math.round(p.x * 10) / 10, Math.round(p.y * 10) / 10]),
            },
          }
        : {}),
    });
  }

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
    // what others are making is drawn from what they send, not from what was last saved
    const drafts = others.flatMap(other => other.draft);
    const draftIds = drafts.map(el => el.id).join();
    if (draftIds !== hidden) {
      hidden = draftIds;
      stillDirty = true;
    }
    if (stillDirty) {
      stillDirty = false;
      const away = new Set([...liveIds, ...drafts.map(el => el.id)]);
      const rest = away.size ? elements.filter(el => !away.has(el.id)) : elements;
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
      const stroke = strokeElement(gesture.raw, next.style, 0, gesture.id);
      drawElement(ctx, roughCanvas, { ...stroke, ...drawn('draw') }, byId, theme);
    }
    for (const el of drafts) drawElement(ctx, roughCanvas, el, byId, theme);
    drawOthers(ctx);
    drawSelection(ctx);
    tell();
  }

  /** where the others are, what they have selected and what they are changing */
  function drawOthers(ctx: CanvasRenderingContext2D) {
    const scale = 1 / view.zoom;
    const name = (other: Collaborator, x: number, y: number) => {
      ctx.font = `${12 * scale}px ui-sans-serif, system-ui, sans-serif`;
      ctx.textBaseline = 'top';
      ctx.textAlign = 'start';
      ctx.fillStyle = other.color;
      ctx.fillRect(x, y, ctx.measureText(other.name).width + 8 * scale, 16 * scale);
      ctx.fillStyle = '#ffffff';
      // drawn from its left whichever way the language reads
      ctx.direction = 'ltr';
      ctx.fillText(other.name, x + 4 * scale, y + 2 * scale);
      ctx.direction = 'inherit';
    };
    for (const other of others) {
      ctx.strokeStyle = other.color;
      ctx.lineWidth = 1.5 * scale;
      for (const id of new Set([...other.selected, ...other.editing])) {
        const el = other.draft.find(d => d.id === id) ?? byId.get(id);
        if (!el) continue;
        const b = bounds(el, byId);
        // held while being changed, only selected otherwise
        const has = other.editing.includes(id);
        ctx.setLineDash(has ? [] : [5 * scale, 4 * scale]);
        ctx.strokeRect(b.x - 4 * scale, b.y - 4 * scale, b.w + 8 * scale, b.h + 8 * scale);
        if (has) name(other, b.x - 4 * scale, b.y - 20 * scale);
      }
      ctx.setLineDash([]);
      if (other.x === undefined || other.y === undefined) continue;
      ctx.fillStyle = other.color;
      ctx.beginPath();
      ctx.moveTo(other.x, other.y);
      ctx.lineTo(other.x, other.y + 16 * scale);
      ctx.lineTo(other.x + 4 * scale, other.y + 12 * scale);
      ctx.lineTo(other.x + 11 * scale, other.y + 11 * scale);
      ctx.closePath();
      ctx.fill();
      name(other, other.x + 10 * scale, other.y + 14 * scale);
    }
  }

  interface Handles {
    outline: Point[];
    corners: { at: Point; sx: -1 | 1; sy: -1 | 1 }[];
    ends: Point[];
    /** the points a line goes through, and the middles of its stretches, while its points are edited */
    through: Point[];
    mids: { at: Point; segment: number }[];
    turn?: Point;
    middle: Point;
  }

  /** the line or arrow whose points are being edited, while it is the one selected and may be changed */
  function editedLine() {
    const el = pointsOf && selected.size === 1 && selected.has(pointsOf) ? byId.get(pointsOf) : undefined;
    return el && !fixed(el) ? el : undefined;
  }

  function editPoints(id?: string) {
    pointsOf = id;
    pointPicked = undefined;
    schedule();
  }

  function pointHandles(el: SketchElement): Pick<Handles, 'through' | 'mids'> {
    const path = arrowPath(el, byId);
    const elbow = el.arrowType === 'elbow';
    const full = !elbow && path.length - 2 >= MAX_ARROW_POINTS;
    return {
      through: elbow ? [] : path.slice(1, -1),
      // a stretch too short to take hold of apart from its ends has no handle
      mids: full
        ? []
        : midpoints(el, byId).flatMap((at, segment) => {
            const [a, b] = [path[segment], path[segment + 1]];
            return Math.hypot(b.x - a.x, b.y - a.y) * view.zoom > 24 ? [{ at, segment }] : [];
          }),
    };
  }

  function handles(): Handles | undefined {
    const shown = chosen();
    if (!shown.length) return;
    const stalk = 28 / view.zoom;
    // a locked element is outlined, with nothing to take hold of
    const still = shown.some(fixed);
    if (shown.length === 1 && isLinear(shown[0]) && !still) {
      const ends = arrowEnds(shown[0], byId);
      const points = editedLine() ? pointHandles(shown[0]) : { through: [], mids: [] };
      return { outline: [], corners: [], ends, ...points, middle: center(shown[0]) };
    }
    if (shown.length === 1) {
      const el = shown[0];
      const points = corners(el);
      const signs = [
        [-1, -1],
        [1, -1],
        [1, 1],
        [-1, 1],
      ] as const;
      return {
        outline: points,
        corners: still ? [] : points.map((at, i) => ({ at, sx: signs[i][0], sy: signs[i][1] })),
        ends: [],
        through: [],
        mids: [],
        turn: still ? undefined : rotate({ x: el.x + el.w / 2, y: el.y - stalk }, center(el), el.angle),
        middle: center(el),
      };
    }
    const box = boxOf(
      shown.flatMap(el => {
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
      through: [],
      mids: [],
      turn: still ? undefined : { x: box.x + box.w / 2, y: box.y - stalk },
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
    if (gesture?.kind === 'lasso') {
      ctx.setLineDash([5 / view.zoom, 4 / view.zoom]);
      ctx.beginPath();
      gesture.path.forEach(p => ctx.lineTo(p.x, p.y));
      ctx.closePath();
      ctx.stroke();
      ctx.setLineDash([]);
    }
    const shown = gesture?.kind === 'draw' ? undefined : handles();
    if (!shown) return;
    if (shown.outline.length) {
      ctx.beginPath();
      shown.outline.forEach((p, i) => (i ? ctx.lineTo(p.x, p.y) : ctx.moveTo(p.x, p.y)));
      ctx.closePath();
      ctx.stroke();
    }
    const dot = (p: Point, radius = 5) => {
      ctx.beginPath();
      ctx.arc(p.x, p.y, radius / view.zoom, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    };
    shown.corners.forEach(c => dot(c.at));
    shown.ends.forEach(p => dot(p));
    shown.mids.forEach(m => dot(m.at, 3.5));
    shown.through.forEach((p, i) => {
      ctx.fillStyle = pointPicked === i + 1 ? '#3b82f6' : '#ffffff';
      dot(p);
    });
    ctx.fillStyle = '#ffffff';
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
      elements.filter(el => el.id !== except && isShape(el) && el.type !== 'text' && el.type !== 'frame'),
      at,
      byId,
    )?.id;

  /** what is kept of a line's way: its ends and points, not a route that is found for it */
  const keptPath = (el: SketchElement) =>
    el.arrowType === 'elbow' && !el.points ? arrowEnds(el, byId) : arrowPath(el, byId);

  /** an arrow laid where it is now drawn, keeping only the attachments to the shapes asked for */
  function freed(el: SketchElement, keep: (shape: string) => boolean = () => true): SketchElement {
    const from = el.from && keep(el.from) ? el.from : undefined;
    const to = el.to && keep(el.to) ? el.to : undefined;
    // letting go of a shape keeps the way round it, which would otherwise be found afresh without it
    const path = from === el.from && to === el.to ? keptPath(el) : arrowPath(el, byId);
    return { ...withPath(el, path), from, to };
  }

  /** an end of a line taken somewhere else, its points staying where they are */
  function endMoved(el: SketchElement, end: 0 | 1, to: Point): SketchElement {
    const path = keptPath({ ...el, from: undefined, to: undefined });
    const last = path.length - 1;
    const flat = [across(path[0], path[1]), across(path[last - 1], path[last])] as const;
    path[end === 0 ? 0 : last] = to;
    const laid = withPath(el, el.arrowType === 'elbow' ? squared(path, ...flat) : path);
    return { ...laid, [end === 0 ? 'from' : 'to']: shapeAt(to, el.id) };
  }

  /** which stretch of a line is at a point */
  function stretchAt(el: SketchElement, at: Point, slack: number) {
    const path = arrowPath(el, byId);
    const found = path.slice(1).findIndex((b, i) => distanceToSegment(at, path[i], b) <= slack);
    return found < 0 ? undefined : found;
  }

  function removePoint() {
    const el = editedLine();
    if (!el || pointPicked === undefined) return false;
    const path = arrowPath(el, byId);
    // the ends stay
    if (pointPicked > 0 && pointPicked < path.length - 1) {
      const next = withPath(el, path.toSpliced(pointPicked, 1));
      pointPicked = undefined;
      change(elements.map(other => (other === el ? next : other)));
    }
    return true;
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

  /** the elements without some, with the arrows that were attached to those left where they are */
  function without(gone: ReadonlySet<string>) {
    return elements
      .filter(el => !gone.has(el.id))
      .map(el =>
        el.type === 'arrow' && (gone.has(el.from ?? '') || gone.has(el.to ?? ''))
          ? freed(el, id => !gone.has(id))
          : el,
      );
  }

  /** takes away whatever lies along the way the eraser went */
  function erase(from: Point, to: Point) {
    const slack = 6 / view.zoom;
    const steps = Math.max(1, Math.ceil(Math.hypot(to.x - from.x, to.y - from.y) / slack));
    const gone = new Set<string>();
    for (let i = 0; i <= steps; i++) {
      const at = { x: from.x + ((to.x - from.x) * i) / steps, y: from.y + ((to.y - from.y) * i) / steps };
      for (const el of elements) {
        if (!fixed(el) && hits(el, at, byId, slack)) gone.add(el.id);
      }
    }
    if (!gone.size) return;
    set(without(gone));
    selected = new Set([...selected].filter(id => byId.has(id)));
    invalidate();
  }

  function closePanels() {
    // the components drawer stays, to place one after another, until another tool is picked
    coloring = exporting = false;
  }

  /** a drawing tool lets go of the selection, so the look chosen next is for what is drawn, not for what was */
  function pick(picked: Tool) {
    tool = picked;
    editPoints();
    if (picked !== 'stamp') browsing = false;
    if (!['select', 'hand', 'lasso'].includes(picked)) selected = new Set();
    linking = false;
    schedule();
  }

  // the canvas color panel takes the drawer's place while it is open
  const libraryShown = $derived(browsing && !coloring);

  /** closing the drawer lets go of the piece that was picked from it */
  function toggleLibrary() {
    const open = !libraryShown;
    closePanels();
    browsing = open;
    if (!open && tool === 'stamp') pick('select');
  }

  function press(event: PointerEvent) {
    // scrolling the board into view would move it from under the pointer
    holder.focus({ preventScroll: true });
    following = undefined;
    active = Date.now();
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
    // a handle of the selection is taken hold of before a mark that is near it
    const held = handles();
    const onHandle = [
      ...(held?.corners.map(c => c.at) ?? []),
      ...(held?.ends ?? []),
      ...(held?.through ?? []),
      ...(held?.mids.map(m => m.at) ?? []),
    ].some(
      at => Math.hypot(at.x - from.x, at.y - from.y) <= 12 / view.zoom,
    );
    if ((tool === 'select' || tool === 'hand' || readOnly) && event.button === 0 && !onHandle) {
      const marked = elements.findLast(el => {
        if (!el.link) return false;
        const mark = linkMark(el, byId);
        return Math.hypot(mark.x - from.x, mark.y - from.y) <= 10;
      });
      if (marked)
        return void window.open(linkHref(marked.link!, AppConfig.PathPrefix), '_blank', 'noopener,noreferrer');
    }
    linking = false;
    const base = { pointer: event.pointerId, before: elements, from };

    closePanels();
    if (tool === 'laser' && event.button === 0) {
      const trail = newId();
      gesture = { ...base, kind: 'laser', trail };
      pointedAt = -Infinity;
      return point(trail, from);
    }
    if (tool === 'hand' || event.button === 1 || readOnly) {
      gesture = { ...base, kind: 'pan', view, screen };
      return;
    }
    if (tool === 'draw') {
      selected = new Set();
      gesture = { ...base, kind: 'draw', raw: [rawPoint(event)], id: newId() };
      return schedule();
    }
    if (tool === 'eraser') {
      gesture = { ...base, kind: 'erase', last: from };
      return erase(from, from);
    }
    if (tool === 'bucket') {
      const target = fillTarget(elements, from, byId);
      const fill = poured === 'default' ? undefined : poured;
      if (target && !fixed(target) && target.fill !== fill) {
        change(elements.map(el => (el === target ? { ...el, fill } : el)));
      }
      return;
    }
    if (tool === 'lasso') {
      if (!event.shiftKey) selected = new Set();
      gesture = { ...base, kind: 'lasso', path: [from] };
      return schedule();
    }
    if (isDrawn(tool)) {
      const id = newId();
      if (!room(1)) return;
      const el: SketchElement = { id, type: tool, x: from.x, y: from.y, w: 0, h: 0, angle: 0, z: 0, style: next.style };
      Object.assign(el, drawn(tool));
      if (tool === 'arrow') el.from = shapeAt(from, id);
      if (tool === 'frame') el.text = $LL.sketchFrameName();
      add(el);
      gesture = { ...base, kind: 'create', id };
      return lift([id]);
    }
    if (tool === 'text') {
      if (!room(1)) return;
      const at = { x: from.x, y: from.y - 12, w: 220, h: 24, angle: 0, z: 0 };
      const text: SketchElement = { id: newId(), type: 'text', ...at, style: next.style, ...drawn('text') };
      add({ ...text, h: textHeight(text) });
      // kept once something has been written
      composing = base.before;
      tool = 'select';
      invalidate();
      event.preventDefault();
      return void edit(elements.at(-1)!);
    }
    if (tool === 'note') {
      if (!room(1)) return;
      const { w, h } = NOTE_SIZE;
      const at = { x: from.x - w / 2, y: from.y - h / 2, w, h, angle: 0, z: 0 };
      add({ id: newId(), type: 'note', ...at, style: next.style, text: '', ...drawn('note') });
      record(base.before);
      tool = 'select';
      invalidate();
      // otherwise the browser gives the canvas the focus back after the text box takes it
      event.preventDefault();
      return void edit(elements.at(-1)!);
    }
    if (tool === 'stamp') {
      const piece = libraryElements(stamp, from, next.style, sketchWords($LL));
      if (!room(piece.length)) return;
      add(...piece);
      record(base.before);
      // the piece is still picked, so the next press puts down another
      selected = new Set();
      return invalidate();
    }

    const grab = 12 / view.zoom;
    const near = (p: Point) => Math.hypot(p.x - from.x, p.y - from.y) <= grab;
    const shown = handles();
    const only = selected.size === 1 ? [...selected][0] : '';
    const corner = shown?.corners.find(c => near(c.at));
    const end = shown?.ends.findIndex(near) ?? -1;
    const line = editedLine();
    const through = line ? (shown?.through.findIndex(near) ?? -1) : -1;
    const mid = line && end < 0 ? shown?.mids.find(m => near(m.at)) : undefined;

    if (line && through >= 0) {
      pointPicked = through + 1;
      gesture = { ...base, kind: 'point', id: line.id, index: through + 1, added: false };
    } else if (line && mid && line.arrowType === 'elbow') {
      pointPicked = undefined;
      gesture = { ...base, kind: 'segment', id: line.id, index: mid.segment, path: arrowPath(line, byId) };
    } else if (line && mid) {
      const index = mid.segment + 1;
      const next = withPath(line, arrowPath(line, byId).toSpliced(index, 0, from));
      set(elements.map(el => (el === line ? next : el)));
      pointPicked = index;
      gesture = { ...base, kind: 'point', id: line.id, index, added: true };
    } else if (shown?.turn && near(shown.turn)) {
      const moving = new Set([...carried()].filter(id => !fixed(byId.get(id)!)));
      // attached arrows that are turned by hand let go of what they are not turned with
      set(elements.map(el => (moving.has(el.id) && el.type === 'arrow' ? freed(el, id => moving.has(id)) : el)));
      gesture = { ...base, kind: 'rotate', around: shown.middle, moving, turning: elements };
    } else if (corner) {
      gesture = { ...base, kind: 'resize', id: only, sx: corner.sx, sy: corner.sy };
    } else if (end >= 0) {
      // an elbow has no points to delete, so its ends are not picked
      if (line && line.arrowType !== 'elbow') pointPicked = end === 0 ? 0 : arrowPath(line, byId).length - 1;
      set(elements.map(el => (el.id === only ? freed(el) : el)));
      gesture = { ...base, kind: 'end', id: only, end: end as 0 | 1 };
    } else {
      // a stretch of an elbow is taken hold of anywhere along it
      const stretch = line?.arrowType === 'elbow' ? stretchAt(line, from, grab / 2) : undefined;
      if (stretch !== undefined) {
        pointPicked = undefined;
        gesture = { ...base, kind: 'segment', id: line!.id, index: stretch, path: arrowPath(line!, byId) };
        return lift(selected);
      }
      const hit = hitTest(elements, from, byId, 6 / view.zoom);
      // pressing anything else is done with the points
      if (pointsOf && hit?.id !== pointsOf) editPoints();
      pointPicked = undefined;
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
      // nothing moves when what was taken hold of is locked
      if (fixed(hit)) return schedule();
      const moving = new Set([...carried()].filter(id => !fixed(byId.get(id)!)));
      gesture = { ...base, kind: 'move', moving };
      return lift(moving);
    }
    lift(gesture.kind === 'rotate' ? gesture.moving : selected);
  }

  function drag(event: PointerEvent) {
    if (event.pointerType === 'touch' && touches.has(event.pointerId)) {
      touches.set(event.pointerId, screenPoint(event));
      if (pinch) return movePinch();
    }
    const screen = screenPoint(event);
    const at = boardPoint(screen);
    hover = at;
    active = Date.now();
    if (!gesture || event.pointerId !== gesture.pointer) return schedule();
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
      case 'laser':
        if (event.timeStamp - pointedAt >= LASER_APART) {
          pointedAt = event.timeStamp;
          point(gesture.trail, at);
        }
        break;
      case 'lasso':
        gesture.path.push(at);
        break;
      case 'erase':
        erase(gesture.last, at);
        gesture.last = at;
        break;
      case 'create':
        update(gesture.id, el =>
          isLinear(el)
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
      case 'move': {
        const { moving } = gesture;
        set(
          before.map(el => {
            if (!moving.has(el.id)) return el;
            if (el.type !== 'arrow' || (!el.from && !el.to)) return moved(el, at.x - from.x, at.y - from.y);
            return moved(freed(el, id => moving.has(id)), at.x - from.x, at.y - from.y);
          }),
        );
        break;
      }
      case 'rotate': {
        const { around, turning, moving } = gesture;
        let by = Math.atan2(at.y - around.y, at.x - around.x) - Math.atan2(from.y - around.y, from.x - around.x);
        const snap = Math.PI / 12;
        if (event.shiftKey) by = Math.round(by / snap) * snap;
        set(turning.map(el => (moving.has(el.id) ? turned(el, around, by) : el)));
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
        update(id, el => endMoved(el, end, at));
        break;
      }
      case 'point': {
        const { id, index } = gesture;
        update(id, el => withPath(el, arrowPath(el, byId).with(index, at)));
        break;
      }
      case 'segment': {
        const { id, index, path } = gesture;
        const way = slid(path, index, { x: at.x - from.x, y: at.y - from.y });
        if (way.length - 2 <= MAX_ARROW_POINTS) update(id, el => withPath(el, way));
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
      if (room(1)) {
        // under the ID it was shown to others by, so theirs becomes the saved one
        const stroke = strokeElement(done.raw, next.style, 0.5 / view.zoom, done.id);
        set([...elements, { ...stroke, z: topZ(elements) + 1, ...drawn('draw') }]);
      }
    } else if (done.kind === 'band') {
      const band = boxOf([done.from, at]);
      selected = withGroups(elements.filter(el => !el.locked && overlaps(bounds(el, byId), band)).map(el => el.id));
    } else if (done.kind === 'lasso') {
      const found = lassoed(elements, done.path, byId).filter(el => !el.locked);
      selected = withGroups([...selected, ...found.map(el => el.id)]);
      tool = 'select';
    } else if (done.kind === 'create') {
      const el = byId.get(done.id)!;
      if (Math.hypot(at.x - done.from.x, at.y - done.from.y) < 4) {
        set(done.before);
        selected = new Set();
      } else if (el.type === 'arrow') {
        set(elements.map(other => (other.id === el.id ? { ...other, to: shapeAt(at, el.id) } : other)));
      }
      tool = 'select';
    } else if (done.kind !== 'pan' && done.kind !== 'erase' && at.x === done.from.x && at.y === done.from.y) {
      // a click: nothing was moved, so attachments stay as they were
      set(done.before);
      if (done.kind === 'point' && done.added) pointPicked = undefined;
    } else if (done.kind === 'segment') {
      // stretches that now run into one another are one
      set(elements.map(el => (el.id === done.id ? withPath(el, tidied(arrowPath(el, byId))) : el)));
    }

    if (done.kind !== 'pan' && done.kind !== 'laser') record(done.before);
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
    following = undefined;
    view =
      event.ctrlKey || event.metaKey
        ? zoomed(view, screenPoint(event), view.zoom * Math.exp(-event.deltaY / 200))
        : { ...view, x: view.x - event.deltaX, y: view.y - event.deltaY };
    invalidate();
  }

  async function edit(el: SketchElement) {
    editing = el;
    schedule();
    await tick();
    textbox?.focus();
  }

  function doubleClick(event: MouseEvent) {
    if (readOnly) return;
    const hit = hitTest(elements, boardPoint(screenPoint(event)), byId);
    if (!hit || fixed(hit)) return;
    if (isShape(hit)) void edit(hit);
    else if (isLinear(hit)) {
      selected = new Set([hit.id]);
      editPoints(hit.id);
    }
  }

  function finishEditing() {
    const el = editing;
    if (!el || !textbox) return;
    const text = textbox.value;
    // text on its own is as tall as its lines, a shape keeps its size
    const height = el.type === 'text' ? Math.max(24, Math.round(textbox.scrollHeight / view.zoom)) : el.h;
    const before = composing;
    editing = composing = undefined;
    schedule();
    if (el.type === 'text' && !text.trim()) {
      // text with nothing written is nothing
      if (before) {
        set(before);
        selected = new Set();
        invalidate();
      } else {
        change(without(new Set([el.id])));
        selected = new Set();
      }
      return;
    }
    if (text === (el.text ?? '')) return;
    const next = elements.map(other => (other.id === el.id ? { ...other, text, h: height } : other));
    if (!before) return change(next);
    set(next);
    record(before);
    invalidate();
  }

  function remove() {
    const gone = unlocked();
    if (!gone.size) return;
    change(without(gone));
    selected = new Set([...selected].filter(id => byId.has(id)));
  }

  /** changes the selected elements that may be changed and that the change is for */
  function apply(next: (el: SketchElement) => SketchElement | undefined) {
    const ids = unlocked();
    let changed = false;
    const all = elements.map(el => {
      const made = ids.has(el.id) ? next(el) : undefined;
      changed ||= !!made;
      return made ?? el;
    });
    if (changed) change(all);
  }

  /** changes how the selection looks, and what is drawn next */
  function paintWith<K extends keyof Look>(key: K, value: Look[K]) {
    const notes = picked.length ? picked.every(el => el.type === 'note') : panelKind === 'note';
    if (tool === 'bucket' && !picked.length) poured = value as DiagramColor;
    else (notes ? nextNote : next)[key] = value;
    apply(el => {
      const stored = kept(key, value, el.type);
      // a line has no elbow to be given
      if (!takes(key, el) || el[key] === stored || (value === 'elbow' && el.type !== 'arrow')) return;
      // to or from an elbow, the points it went through are not the new way's
      const relaid = key === 'arrowType' && (value === 'elbow' || el.arrowType === 'elbow');
      const changed = { ...(relaid ? { ...freed(el), points: undefined } : el), [key]: stored };
      // other writing wraps elsewhere, and the box of a text is as tall as what it holds
      if (el.type === 'text' && (key === 'font' || key === 'fontSize')) changed.h = textHeight(changed);
      return changed;
    });
    holder.focus({ preventScroll: true });
  }

  function restack(to: Layer) {
    const ids = unlocked();
    if (!ids.size) return;
    const all = restacked(elements, ids, to);
    if (all.some((el, i) => el !== elements[i])) change(all);
  }

  function group() {
    if (unlocked().size < 2) return;
    const id = newId();
    apply(el => ({ ...el, group: id }));
  }

  const ungroup = () => apply(el => (el.group ? { ...el, group: undefined } : undefined));

  function toggleLock() {
    const ids = new Set([...selected].filter(id => !busy.has(id)));
    if (!ids.size) return;
    const locked = anyLocked ? undefined : true;
    change(elements.map(el => (ids.has(el.id) ? { ...el, locked } : el)));
  }

  const setLink = (link: string | undefined, linkLabel?: string) =>
    apply(el => (el.link === link && el.linkLabel === linkLabel ? undefined : { ...el, link, linkLabel }));

  function copied() {
    const ids = carried();
    // attached arrows also carry where their ends are, for when they are pasted without their shapes
    const taken = elements
      .filter(el => ids.has(el.id))
      .map(el => (el.type === 'arrow' ? { ...freed(el, id => ids.has(id)), from: el.from, to: el.to } : el));
    return clipboardText(taken, taken.some(el => el.image) ? images?.base : undefined);
  }

  /** adds copied elements, moved by what the given function says of the box around them */
  function place(found: SketchElement[], offset: (box: { x: number; y: number; w: number; h: number }) => Point) {
    if (!found.length || !room(found.length)) return false;
    const map = new Map(found.map(el => [el.id, el]));
    const box = boxOf(
      found.flatMap(el => {
        const b = bounds(el, map);
        return [b, { x: b.x + b.w, y: b.y + b.h }];
      }),
    );
    const by = offset(box);
    const before = elements;
    add(...found.map(el => moved(el, by.x, by.y)));
    record(before);
    invalidate();
    return true;
  }

  const duplicate = () => {
    if (selected.size) place(pasted(copied()), () => ({ x: 16, y: 16 }));
  };

  function copy(event: ClipboardEvent) {
    if (editing || !selected.size) return;
    event.clipboardData?.setData('text/plain', copied());
    event.preventDefault();
  }

  function cut(event: ClipboardEvent) {
    if (editing || readOnly) return;
    copy(event);
    remove();
  }

  const middle = () => boardPoint({ x: holder.clientWidth / 2, y: holder.clientHeight / 2 });
  const centeredOn = (at: Point) => (box: { x: number; y: number; w: number; h: number }) => ({
    x: at.x - box.x - box.w / 2,
    y: at.y - box.y - box.h / 2,
  });

  /** the files that are pictures, of those pasted or dropped */
  const picturesIn = (files: FileList | undefined) => [...(files ?? [])].filter(file => file.type.startsWith('image/'));

  /** uploads pictures and puts each on the board, no larger than fits comfortably */
  async function insertPictures(files: File[], at: Point) {
    if (!images?.upload) return;
    let placed = 0;
    for (const file of files) {
      if (!room(1)) return;
      let id: string;
      try {
        id = await images.upload(file);
      } catch {
        continue;
      }
      const loaded = await loadPicture(images.base + id);
      if (!loaded) continue;
      const scale = Math.min(
        1,
        480 / loaded.naturalWidth,
        360 / loaded.naturalHeight,
        (holder.clientWidth * 0.8) / view.zoom / loaded.naturalWidth,
      );
      const [w, h] = [loaded.naturalWidth * scale, loaded.naturalHeight * scale];
      const x = at.x - w / 2 + placed * 24;
      const y = at.y - h / 2 + placed++ * 24;
      const before = elements;
      add({ id: newId(), type: 'image', x, y, w, h, angle: 0, z: 0, style: next.style, image: id });
      record(before);
      tool = 'select';
      invalidate();
    }
  }

  /** puts down elements that came from elsewhere, bringing their pictures with them */
  async function arrive(
    found: SketchElement[],
    source: (id: string) => Promise<Blob | null>,
    here: ((id: string) => Promise<boolean>) | undefined,
    at: Point,
  ) {
    const ready = found.some(el => el.image) ? await rehomed(found, source, images?.upload, here) : found;
    if (ready.length < found.length) onproblem?.($LL.sketchPicturesMissing());
    place(ready, centeredOn(at));
  }

  const shownHere = async (id: string) => !!images && !!(await fetchPicture(images.base + id));

  /** puts what was copied, from this board or another, or a picture, under the pointer */
  function paste(event: ClipboardEvent) {
    if (editing || readOnly || gesture) return;
    const at = hover ?? middle();
    const files = picturesIn(event.clipboardData?.files);
    if (files.length && images?.upload) {
      event.preventDefault();
      return void insertPictures(files, at);
    }
    const text = event.clipboardData?.getData('text/plain') ?? '';
    const found = pasted(text);
    if (!found.length) return;
    event.preventDefault();
    const from = pastedFrom(text);
    if (!found.some(el => el.image) || from === images?.base) return void place(found, centeredOn(at));
    void arrive(found, async id => (from ? fetchPicture(from + id) : null), shownHere, at);
  }

  function drop(event: DragEvent) {
    const files = picturesIn(event.dataTransfer?.files);
    if (readOnly || !files.length || !images?.upload) return;
    event.preventDefault();
    void insertPictures(files, boardPoint(screenPoint(event)));
  }

  function pickedFiles(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    void insertPictures(picturesIn(input.files ?? undefined), middle());
    input.value = '';
  }

  async function importFile(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const chosenFile = input.files?.[0];
    input.value = '';
    if (!chosenFile) return;
    const file = readFile(await chosenFile.text());
    if (!file?.elements.length) return onproblem?.($LL.sketchImportInvalid());
    // a picture this board already has is not stored twice
    await arrive(file.elements, fromFile(file), shownHere, middle());
  }

  function keydown(event: KeyboardEvent) {
    const key = event.key.toLowerCase();
    // undoing halfway through a drag would be undone by the next movement
    if (editing || (gesture && key !== 'escape')) return;
    if (readOnly && !['h', 'k', 'escape'].includes(key)) return;
    if (event.ctrlKey || event.metaKey) {
      // copy, cut and paste are left to the browser, which then says so with their own events
      if (key === 'z' && !event.shiftKey) undo();
      else if (key === 'y' || key === 'z') redo();
      else if (key === 'd') duplicate();
      else if (key === 'g') event.shiftKey ? ungroup() : group();
      else if (key === 'k' && picked.length === 1) linking = true;
      else if (key === 'enter' && editable) editPoints(editedLine() ? undefined : editable.id);
      else if (event.code === 'BracketRight') restack(event.shiftKey ? 'front' : 'forward');
      else if (event.code === 'BracketLeft') restack(event.shiftKey ? 'back' : 'backward');
      else return;
    } else if (key === 'delete' || key === 'backspace') {
      // a picked point goes before the line it is on
      if (!removePoint()) remove();
    } else if (key === 'escape' && editedLine() && !gesture) editPoints();
    else if (key === 'escape') {
      // leaves full screen once there is nothing else to back out of
      if (full && !gesture && !coloring && !browsing && !exporting && !selected.size && ['select', 'hand'].includes(tool))
        full = false;
      closePanels();
      browsing = false;
      cancel();
      selected = new Set();
      tool = readOnly ? 'hand' : 'select';
      schedule();
    } else if (key === 'c') {
      toggleLibrary();
    } else {
      const found = tools.find(t => t.key === key);
      if (!found) return;
      pick(found.tool);
    }
    event.preventDefault();
  }

  async function exportAs(format: 'png' | 'svg' | 'print' | 'json') {
    const ids = onlySelected && selected.size ? carried() : undefined;
    const out = ids ? elements.filter(el => ids.has(el.id)) : elements;
    closePanels();
    if (format === 'json') {
      const text = await fileText({ name: fileName, background, elements: out }, images?.base);
      return saveAs(new Blob([text], { type: 'application/json' }), `${fileName}.json`);
    }
    if (!out.length) return onproblem?.($LL.sketchExportEmpty());
    const drawing = {
      elements: out,
      background,
      filled: withCanvas,
      base: images?.base,
      direction: getComputedStyle(holder).direction as 'ltr' | 'rtl',
    };
    if (format === 'print') return printBoard(drawing, fileName);
    if (format === 'svg') {
      return saveAs(new Blob([(await toSvg(drawing)).svg], { type: 'image/svg+xml' }), `${fileName}.svg`);
    }
    const png = await toPng(drawing);
    if (png) saveAs(png, `${fileName}.png`);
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
      dark = document.documentElement.classList.contains('dark');
      invalidate();
    };
    const themed = new MutationObserver(paint);
    themed.observe(document.documentElement, { attributeFilter: ['class'] });
    paint();

    live.addEventListener('wheel', wheel, { passive: false });
    // what is left in the middle of being changed is given up, so others can have it
    const idle = setInterval(() => {
      if (changing && Date.now() - active > 60_000) letGo();
    }, 5000);
    return () => {
      clearInterval(idle);
      sized.disconnect();
      themed.disconnect();
      live.removeEventListener('wheel', wheel);
      cancelAnimationFrame(pending);
    };
  });

  $effect(() => {
    const mode = dark ? 'dark' : 'light';
    const base = images?.base;
    theme = {
      ...themes[mode],
      background: canvasColors[mode][background],
      picture: base ? id => picture(base + id, invalidate) : undefined,
    };
    untrack(invalidate);
  });

  $effect(() => {
    busy = new Map(others.flatMap(other => other.editing.map(id => [id, other] as const)));
    const kept = others.find(other => other.id === following)?.view;
    if (kept && holder) {
      const zoom = Math.min(8, Math.max(0.1, kept.zoom));
      view = { x: holder.clientWidth / 2 - kept.x * zoom, y: holder.clientHeight / 2 - kept.y * zoom, zoom };
      stillDirty = true;
    }
    untrack(schedule);
  });

  const box = 'flex gap-1 rounded-lg border border-gray-200 bg-white p-1 dark:border-gray-700 dark:bg-gray-800';
  const button = 'rounded-md p-2 hover:bg-gray-100 dark:hover:bg-gray-700';
  const pressed = 'bg-blue-600 text-white hover:bg-blue-600 dark:hover:bg-blue-600';
</script>

<!-- over the page and its header, under dialogs and notices -->
<div
  class="flex flex-col gap-2 text-gray-900 dark:text-gray-100 {full ? 'bg-slate-100 p-2 dark:bg-gray-900' : ''}"
  style:position={full ? 'fixed' : undefined}
  style:inset={full ? '0' : undefined}
  style:z-index={full ? '60' : undefined}
>
  <div class="flex flex-wrap items-center gap-2" role="toolbar" aria-label={$LL.sketchToolbar()}>
    <div class={box}>
        {#each readOnly ? tools.filter(t => t.tool === 'hand' || t.tool === 'laser') : tools as item (item.tool)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {tool === item.tool ? pressed : ''}"
            aria-pressed={tool === item.tool}
            aria-label={item.label}
            title="{item.label} ({item.key.toUpperCase()})"
            onclick={() => pick(item.tool)}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
        {#if !readOnly}
          <button
            type="button"
            class="{button} {libraryShown || tool === 'stamp' ? pressed : ''}"
            aria-label={$LL.sketchLibrary()}
            aria-expanded={libraryShown}
            title="{$LL.sketchLibrary()} (C)"
            onclick={toggleLibrary}
          >
            <PanelsTopLeft class="h-5 w-5" aria-hidden="true" />
          </button>
          {#if images?.upload}
            <button
              type="button"
              class={button}
              aria-label={$LL.sketchAddImage()}
              title={$LL.sketchAddImage()}
              onclick={() => picker?.click()}
            >
              <ImageIcon class="h-5 w-5" aria-hidden="true" />
            </button>
          {/if}
        {/if}
      </div>
    {#if !readOnly}
      <div class={box}>
        <button type="button" class={button} aria-label={$LL.sketchUndo()} title={$LL.sketchUndo()} onclick={undo}>
          <Undo2 class="h-5 w-5 rtl:-scale-x-100" aria-hidden="true" />
        </button>
        <button type="button" class={button} aria-label={$LL.sketchRedo()} title={$LL.sketchRedo()} onclick={redo}>
          <Redo2 class="h-5 w-5 rtl:-scale-x-100" aria-hidden="true" />
        </button>
      </div>
    {/if}
    <div class={box}>
      {#if !filesInMenu || full}
        <button
          type="button"
          class="{button}"
          aria-label={$LL.sketchExport()}
          aria-haspopup="dialog"
          title={$LL.sketchExport()}
          onclick={openExport}
        >
          <Download class="h-5 w-5" aria-hidden="true" />
        </button>
        {#if !readOnly}
          <button
            type="button"
            class={button}
            aria-label={$LL.sketchImport()}
            title={$LL.sketchImport()}
            onclick={() => importer?.click()}
          >
            <Upload class="h-5 w-5" aria-hidden="true" />
          </button>
        {/if}
      {/if}
      {#if !readOnly && onbackground}
        <button
          type="button"
          class="{button} {coloring ? pressed : ''}"
          aria-label={$LL.sketchCanvasBackground()}
          aria-expanded={coloring}
          title={$LL.sketchCanvasBackground()}
          onclick={() => {
            const open = !coloring;
            closePanels();
            coloring = open;
          }}
        >
          <Palette class="h-5 w-5" aria-hidden="true" />
        </button>
      {/if}
      <button type="button" class={button} aria-label={$LL.sketchFit()} title={$LL.sketchFit()} onclick={fit}>
        <Maximize class="h-5 w-5" aria-hidden="true" />
      </button>
      <button
        type="button"
        class={button}
        aria-label={full ? $LL.sketchExitFullScreen() : $LL.sketchFullScreen()}
        title={full ? $LL.sketchExitFullScreen() : $LL.sketchFullScreen()}
        onclick={toggleFull}
      >
        {#if full}<Shrink class="h-5 w-5" aria-hidden="true" />{:else}<Expand class="h-5 w-5" aria-hidden="true" />{/if}
      </button>
    </div>
    {#if full}<div class="ms-auto flex flex-wrap items-center gap-3 text-sm">{@render status?.()}</div>{/if}
  </div>
  <input
    bind:this={picker}
    type="file"
    accept="image/png,image/jpeg,image/gif,image/webp"
    multiple
    class="hidden"
    aria-label={$LL.sketchAddImage()}
    onchange={pickedFiles}
  />
  <input
    bind:this={importer}
    type="file"
    accept="application/json,.json"
    class="hidden"
    aria-label={$LL.sketchImport()}
    onchange={importFile}
  />
  {#if libraryShown}
    <div class="{box} flex-wrap" role="group" aria-label={$LL.sketchLibrary()}>
      {#each LIBRARY as item (item)}
        <button
          type="button"
          class="{button} text-sm {tool === 'stamp' && stamp === item ? pressed : ''}"
          aria-pressed={tool === 'stamp' && stamp === item}
          onclick={() => {
            // picking it again lets go of it
            if (tool === 'stamp' && stamp === item) return toggleLibrary();
            stamp = item;
            pick('stamp');
          }}
        >
          {libraryNames[item]}
        </button>
      {/each}
    </div>
  {/if}
  {#if exporting}
    <Modal closeModal={() => (exporting = false)} ariaLabel={$LL.sketchExport()} widthClasses="md:w-1/2 lg:w-1/3">
      <div class="space-y-4 pt-8 text-gray-900 dark:text-gray-100" role="group" aria-label={$LL.sketchExport()}>
        <h2 class="text-xl font-semibold">{$LL.sketchExport()}</h2>
        <div class="flex flex-col gap-2">
          <label class="flex items-center gap-2">
            <input type="checkbox" bind:checked={withCanvas} />
            {$LL.sketchExportBackground()}
          </label>
          {#if selected.size}
            <label class="flex items-center gap-2">
              <input type="checkbox" bind:checked={onlySelected} />
              {$LL.sketchExportSelection()}
            </label>
          {/if}
        </div>
        <div class="flex flex-wrap gap-2">
          {#each [['png', 'PNG'], ['svg', 'SVG'], ['print', $LL.sketchPrint()], ['json', 'JSON']] as const as [format, label] (format)}
            <HollowButton onClick={() => exportAs(format)}>{label}</HollowButton>
          {/each}
        </div>
      </div>
    </Modal>
  {/if}

  <div style:position="relative" style:flex={full ? '1' : undefined} style:min-height="0">
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    bind:this={holder}
    style:position="relative"
    style:height={full ? '100%' : '70vh'}
    style:background-color={canvasColors[dark ? 'dark' : 'light'][background]}
    class="overflow-hidden rounded border border-gray-300 dark:border-gray-600"
    tabindex="0"
    role="application"
    aria-label={$LL.sketchCanvas()}
    onkeydown={keydown}
    oncopy={copy}
    oncut={cut}
    onpaste={paste}
    ondrop={drop}
    ondragover={event => !readOnly && event.preventDefault()}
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
      onpointerleave={() => {
        hover = undefined;
        schedule();
      }}
      ondblclick={doubleClick}
    ></canvas>
    <LaserLayer bind:this={laser} {view} />
    {#each marked as mark (mark.id)}
      <button
        type="button"
        class="absolute flex h-6 min-w-6 -translate-y-1/2 items-center justify-center rounded-full border border-white bg-amber-500 px-1 text-xs font-bold text-gray-900"
        style:left="{mark.left}px"
        style:top="{mark.top}px"
        aria-label={mark.label}
        title={mark.label}
        data-testid="sketchboard-comment-mark"
        onclick={() => onmark?.(mark.id)}
      >
        {mark.count}
      </button>
    {/each}
    {#if editing}
      <textarea
        bind:this={textbox}
        class="absolute resize-none {editing.type === 'text' ? 'outline-2 outline-blue-500' : 'border-2 border-blue-500 p-2'} {editing.type === 'note'
          ? ''
          : 'bg-white text-gray-900'} {editing.type === 'text' ? 'overflow-hidden p-0' : ''}"
        style:line-height="{(editing.type === 'frame' ? 20 : writingOf(editing).line) * view.zoom}px"
        style:font-family={editing.type === 'note' || editing.type === 'text' ? writingOf(editing).family : undefined}
        style:font-style={(editing.type === 'note' || editing.type === 'text') && writingOf(editing).italic
          ? 'italic'
          : undefined}
        style:text-align={editing.align ?? (editing.type === 'text' ? 'start' : editing.type === 'frame' ? undefined : 'center')}
        style:background-color={editing.type === 'note' ? noteColors(editing, dark ? 'dark' : 'light').fill : undefined}
        style:color={editing.type === 'note' ? noteColors(editing, dark ? 'dark' : 'light').ink : undefined}
        style:left="{view.x + editing.x * view.zoom}px"
        style:top="{view.y + editing.y * view.zoom}px"
        style:width="{editing.w * view.zoom}px"
        style:height="{(editing.type === 'frame' ? 36 : Math.max(editing.h, editing.type === 'text' ? 24 : 40)) * view.zoom}px"
        style:font-size="{(editing.type === 'frame' ? 16 : writingOf(editing).size) * view.zoom}px"
        style:transform="rotate({editing.angle}rad)"
        aria-label={$LL.sketchText()}
        maxlength={MAX_TEXT}
        onkeyup={() => (active = Date.now())}
        dir="auto"
        value={editing.text ?? ''}
        onblur={finishEditing}
        oninput={event => {
          if (editing?.type !== 'text') return;
          // grows with what is written, so its height can be read when done
          const field = event.currentTarget;
          field.style.height = 'auto';
          field.style.height = `${field.scrollHeight}px`;
        }}
        onkeydown={event => {
          if (event.key === 'Escape') finishEditing();
        }}></textarea>
    {/if}
  </div>
    {#if leader}
      <FollowingBanner
        name={leader.name}
        color={leader.color}
        onStop={() => (following = undefined)}
        testid="sketchboard-following"
      />
    {/if}
    {#if coloring}
      <div
        style:position="absolute"
        style:top="8px"
        style:inset-inline-end="8px"
        class="flex gap-1 rounded-lg border border-gray-200 bg-white p-2 shadow-lg dark:border-gray-700 dark:bg-gray-800"
        role="group"
        aria-label={$LL.sketchCanvasBackground()}
      >
        {#each canvasColorNames as [value, label] (value)}
          <button
            type="button"
            class="h-7 w-7 rounded-md border {background === value
              ? 'outline outline-2 outline-offset-1 outline-blue-500'
              : 'border-gray-300 dark:border-gray-600'}"
            style:background-color={canvasColors[dark ? 'dark' : 'light'][value]}
            aria-label={label}
            aria-pressed={background === value}
            title={label}
            onclick={() => onbackground?.(value)}
          ></button>
        {/each}
      </div>
    {/if}
    {#if !readOnly && (picked.length || panelKind || tool === 'bucket')}
      <!-- beside the board's own keys, so typing here moves and deletes nothing -->
      <aside
        style:position="absolute"
        style:top="8px"
        style:inset-inline-start="8px"
        style:width="14rem"
        style:max-height="calc(100% - 16px)"
        class="overflow-y-auto rounded-lg border border-gray-200 bg-white shadow-lg dark:border-gray-700 dark:bg-gray-800"
        aria-label={$LL.sketchProperties()}
      >
        <SketchProperties {findLinks}
          {values}
          {shown}
          {dark}
          {used}
          elbow={picked.length ? picked.every(el => el.type !== 'line') : panelKind !== 'line'}
          note={picked.length ? picked.every(el => el.type === 'note') : panelKind === 'note'}
          bind:linking
          onset={paintWith}
          selection={picked.length
            ? {
                link: picked.length === 1 ? picked[0].link : undefined,
                single: picked.length === 1,
                several: picked.length > 1,
                locked: anyLocked,
                grouped: anyGrouped,
                restack,
                duplicate,
                remove,
                group,
                ungroup,
                toggleLock,
                setLink,
                linkLabel: picked.length === 1 ? picked[0].linkLabel : undefined,
                points: editable
                  ? {
                      arrow: editable.type === 'arrow',
                      editing: pointsOf === editable.id,
                      toggle: () => {
                        editPoints(pointsOf === editable.id ? undefined : editable.id);
                        holder.focus({ preventScroll: true });
                      },
                      reset:
                        editable.arrowType === 'elbow' && editable.points
                          ? () => apply(el => ({ ...el, points: undefined }))
                          : undefined,
                    }
                  : undefined,
              }
            : undefined}
        />
      </aside>
    {/if}
  </div>

</div>
