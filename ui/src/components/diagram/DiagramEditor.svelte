<script lang="ts">
  import { fetchImage, hasImages, imagesUrl } from './diagramImages';
  import { clipText, MAX_EDGES, MAX_NODES, pasteable, readClip, type ClipOrigin } from './diagramClipboard';
  import { diagramFilesPrefix, isDiagramOwnerPath } from './diagramScope';
  import { onMount, tick, untrack, type Snippet } from 'svelte';
  import CustomColors from '../global/CustomColors.svelte';
  import { usedColors } from './palette';
  import {
    AArrowDown,
    AArrowUp,
    AlignCenterHorizontal,
    AlignCenterVertical,
    AlignEndHorizontal,
    AlignEndVertical,
    AlignHorizontalDistributeCenter,
    AlignStartHorizontal,
    AlignStartVertical,
    AlignVerticalDistributeCenter,
    BringToFront,
    Copy,
    Group,
    ImagePlus,
    ListOrdered,
    Network,
    Lock,
    Palette,
    LockOpen,
    Expand,
    Maximize,
    Shrink,
    Redo2,
    SendToBack,
    Spline,
    Trash2,
    Undo2,
    Ungroup,
    ZoomIn,
    ZoomOut,
  } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { canvasColors } from '../global/canvasColors';
  import type { CanvasColor } from '../../types/sketchboard';
  import LaserLayer from '../global/LaserLayer.svelte';
  import LaserPointer from '../icons/LaserPointer.svelte';
  import {
    addNode,
    align,
    connect,
    copyOf,
    deletable,
    distribute,
    keepLocked,
    handles,
    move,
    movingWith,
    nextStep,
    paste,
    remove,
    resize,
    restack,
    setGroup,
    snap,
    snapToShapes,
    unlocked,
    withGroups,
    newId,
    GRID,
    type Alignment,
    type Guide,
    type Handle,
  } from './diagramEdit';
  import {
    bendHandles,
    bounds,
    defaultSize,
    edgeHeads,
    edgeLabelMarkup,
    edgeMarkup,
    edgePoints,
    fitNode,
    headKinds,
    inkColor,
    isContainer,
    isC4,
    linkTag,
    labelPlace,
    layers,
    lineColor,
    nodeColors,
    nodeMarkup,
    paperColor,
    pointsPath,
    rowAt,
    rowBoxes,
    selfRows,
    shapeGroups,
    sidePoint,
    sides,
    stepFontSize,
    swatch,
    FONT_SIZE,
    type DiagramTheme,
  } from './diagramRender';
  import { applyOps, diffData } from './diagramOps';
  import { keyRows, writeTable, type EditColumn, type EditConstraints } from './diagramTable';
  import DiagramTableEditor from './DiagramTableEditor.svelte';
  import { elementName, shapeName, shapeMatches, colorName, headName, sideName } from './diagramNames';
  import FollowingBanner from '../global/FollowingBanner.svelte';
  import type { Collaborator, CursorState } from './diagramPresence';
  import type {
    DiagramColor,
    DiagramData,
    DiagramEdge,
    DiagramGrid,
    DiagramGridColor,
    DiagramHead,
    DiagramLink,
    DiagramNode,
    DiagramNodeType,
    DiagramOp,
    DiagramSide,
    DiagramPoint,
  } from '../../types/diagram';

  interface Props {
    /** the drawing as it is now, which others may change */
    data: DiagramData;
    readonly?: boolean;
    /** told of the changes made here, which it must put into data */
    onOps?: (ops: DiagramOp[]) => void;
    /** the diagram being edited, which tells what of pasted shapes' links still hold */
    origin?: ClipOrigin;
    /** pasted shapes would take the diagram past what it can hold */
    onPasteRefused?: () => void;
    /** asks for the shapes, or all of them when none are named, to be laid out */
    onArrange?: (ids: string[]) => void;
    /** stores a picture for an image shape, giving its ID. Left out where uploads are turned off. */
    onImage?: (file: File) => Promise<string>;
    /** a picture was dropped or pasted where uploads are turned off */
    onImagesOff?: () => void;
    /** the other people with the diagram open */
    others?: Collaborator[];
    /** told where this person is pointing and what they have hold of */
    onPointer?: (state: CursorState) => void;
    /** what ties the chosen shape to something of the project */
    linkSection?: Snippet<[DiagramLink | undefined, (link: DiagramLink | undefined) => void]>;
    /** the person whose view this one keeps to */
    following?: string | null;
    onUnfollow?: () => void;
    /** the diagrams there are, to tell a link to one that is gone, left out while not known */
    diagrams?: ReadonlySet<string>;
    /** follows a shape's link to another diagram */
    onOpenDiagram?: (id: string) => void;
    /** how many open comment threads each shape or connector has */
    commented?: ReadonlyMap<string, number>;
    /** asks for the comments on a shape or connector */
    onComment?: (id: string) => void;
    /** told what is selected */
    onSelect?: (ids: string[]) => void;
    /** leaves out the panel of what is selected, where something else is beside the drawing */
    hideProperties?: boolean;
    /** whether the editor has the whole window, which what holds it lays out */
    full?: boolean;
    /** asks for the whole window, or gives it back. Left out where it can't be had. */
    onFull?: (full: boolean) => void;
    /** told where this person's laser pointer is going, as x, y pairs */
    onLaser?: (trail: string, points: number[]) => void;
  }

  let {
    data,
    readonly = false,
    onOps = () => {},
    origin = { owner: '', diagramId: '' },
    onPasteRefused = () => {},
    onArrange,
    onImage,
    onImagesOff = () => {},
    others = [],
    onPointer,
    linkSection,
    following = null,
    onUnfollow = () => {},
    diagrams,
    onOpenDiagram,
    commented,
    onComment,
    onSelect,
    hideProperties = false,
    full = false,
    onFull,
    onLaser,
  }: Props = $props();

  const HISTORY = 100;

  // only one's own changes are undone, so each is kept as what undoes it and what makes it again
  let past = $state.raw<{ undo: DiagramOp[]; redo: DiagramOp[] }[]>([]);
  let future = $state.raw<{ undo: DiagramOp[]; redo: DiagramOp[] }[]>([]);
  let selection = $state.raw<ReadonlySet<string>>(new Set());
  // what was last copied here, for when the browser won't let the clipboard be read
  let copied = '';
  let view = $state({ x: 40, y: 40, zoom: 1 });
  let width = $state(0);
  let height = $state(0);
  let theme = $state<DiagramTheme>('light');
  let svg = $state() as SVGSVGElement;
  let textField = $state<HTMLTextAreaElement>();
  let inline = $state<HTMLTextAreaElement>();
  let editing = $state<string | null>(null);
  // the table whose columns are open in the form
  let tabled = $state<string | null>(null);
  let menu = $state<{ x: number; y: number } | null>(null);
  let pointer: { x: number; y: number } | undefined;

  type Gesture =
    | { kind: 'move'; x: number; y: number; before: DiagramData; after: DiagramData; ids: Set<string> }
    | { kind: 'resize'; x: number; y: number; before: DiagramData; after: DiagramData; id: string; handle: Handle }
    | { kind: 'bend'; before: DiagramData; after: DiagramData; id: string; index: number; insert: boolean }
    | { kind: 'connect'; from: string; side: DiagramSide; x: number; y: number }
    | { kind: 'reconnect'; id: string; end: 'from' | 'to'; x: number; y: number }
    | { kind: 'marquee'; x: number; y: number; toX: number; toY: number }
    | { kind: 'pan'; x: number; y: number; viewX: number; viewY: number };
  let gesture = $state.raw<Gesture | null>(null);
  let guides = $state.raw<Guide[]>([]);

  // a drag is drawn over the drawing as it is now, so that what others change meanwhile still shows
  const draft = $derived(
    gesture?.kind === 'move' || gesture?.kind === 'resize' || gesture?.kind === 'bend'
      ? diffData(gesture.before, gesture.after)
      : [],
  );
  // what others are dragging is shown where they have it
  const theirs = $derived<DiagramOp[]>(
    others.flatMap(other => (other.draft ?? []).map(({ id, ...fields }) => ({ op: 'set' as const, id, fields }))),
  );
  const shown = $derived(
    draft.length || theirs.length ? applyOps({ name: '', data }, [...theirs, ...draft]).data : data,
  );
  const byId = $derived(new Map(shown.nodes.map(node => [node.id, node])));
  const stacked = $derived(layers(shown));
  const chosenNodes = $derived(shown.nodes.filter(node => selection.has(node.id)));
  const chosenEdges = $derived(shown.edges.filter(edge => selection.has(edge.id)));
  // what was selected may have been removed by someone else
  const selected = $derived(new Set([...chosenNodes, ...chosenEdges].map(item => item.id)));
  const chosen = $derived([...chosenNodes, ...chosenEdges]);
  const single = $derived(chosen.length === 1 ? chosen[0] : null);
  const oneNode = $derived(single && !('from' in single) ? single : null);
  const oneEdge = $derived(single && 'from' in single ? single : null);
  const grouped = $derived(chosenNodes.some(node => node.group));
  const allLocked = $derived(chosen.length > 0 && chosen.every(item => item.locked));
  const someLocked = $derived(chosen.some(item => item.locked));
  const canDelete = $derived(deletable(shown, selected).size > 0);
  const leader = $derived(following ? others.find(other => other.id === following) : undefined);
  const editingItem = $derived([...shown.nodes, ...shown.edges].find(item => item.id === editing));

  // the connector or table row last pointed at or pressed, to light up what it joins
  let pointed = $state.raw<{ edge?: string; node?: string; row?: number }>({});

  function point(at: { x: number; y: number }, target: EventTarget | null) {
    const id = (target as Element | null)?.closest?.<SVGElement>('[data-id]')?.dataset.id;
    const node = id ? byId.get(id) : undefined;
    const next =
      node?.type === 'table' ? { node: node.id, row: rowAt(node, at.y) } : id && !node ? { edge: id } : {};
    if (next.edge !== pointed.edge || next.node !== pointed.node || next.row !== pointed.row) pointed = next;
  }

  // the foreign keys pointed at or selected, with the rows each joins
  const lit = $derived(
    shown.edges.flatMap(edge => {
      const from = byId.get(edge.from);
      const to = byId.get(edge.to);
      if (!edge.keys?.length || from?.type !== 'table' || to?.type !== 'table') return [];
      const rows = keyRows(edge.keys, from.text, to.text);
      const touched =
        (pointed.node === from.id && rows.from.includes(pointed.row!)) ||
        (pointed.node === to.id && rows.to.includes(pointed.row!));
      if (!touched && pointed.edge !== edge.id && !selected.has(edge.id)) return [];
      return [{ edge, from, to, boxes: [...rowBoxes(from, rows.from), ...rowBoxes(to, rows.to)] }];
    }),
  );

  // the rows of keys tables have to themselves, when one of them is pointed at
  const litOwn = $derived(
    shown.nodes.flatMap(node =>
      node.type !== 'table' || pointed.node !== node.id
        ? []
        : selfRows(node)
            .filter(({ from, to }) => from.includes(pointed.row!) || to.includes(pointed.row!))
            .flatMap(({ from, to }) => rowBoxes(node, [...new Set([...from, ...to])])),
    ),
  );

  let search = $state('');
  const found = $derived(
    shapeGroups
      .map(group => ({
        ...group,
        types: search.trim() ? group.types.filter(type => shapeMatches($LL, type, search)) : group.types,
      }))
      .filter(group => group.types.length),
  );

  // whether the choices of how the canvas looks are open
  let styling = $state(false);
  const paper = $derived(paperColor(data, theme));
  const backgrounds = $derived<[CanvasColor, string][]>([
    ['', $LL.diagramColorDefault()],
    ['gray', $LL.diagramColorGray()],
    ['blue', $LL.diagramColorBlue()],
    ['yellow', $LL.diagramColorYellow()],
    ['pink', $LL.diagramColorPink()],
  ]);

  const GRID_COLORS: Record<DiagramTheme, Record<DiagramGridColor, string>> = {
    light: { '': '#c3c9d2', blue: '#93c5fd', green: '#86efac', orange: '#fdba74', pink: '#f9a8d4' },
    dark: { '': '#4b5563', blue: '#2b5a99', green: '#22703f', orange: '#9a4a20', pink: '#94305f' },
  };
  const grids = $derived<[DiagramGrid, string][]>([
    ['none', $LL.diagramGridNone()],
    ['', $LL.diagramGridDots()],
    ['lines', $LL.diagramGridLines()],
  ]);
  const gridColors = $derived<[DiagramGridColor, string][]>([
    ['', $LL.diagramColorDefault()],
    ['blue', $LL.diagramColorBlue()],
    ['green', $LL.diagramColorGreen()],
    ['orange', $LL.diagramColorOrange()],
    ['pink', $LL.diagramColorPink()],
  ]);
  const gridColor = $derived(GRID_COLORS[theme][data.gridColor ?? '']);

  // how the canvas looks is everyone's, and not something to be undone along with the drawing
  const setCanvas = (fields: Record<string, string>) => onOps([{ op: 'canvas', fields }]);

  const SELF_LASER = '#dc2626';
  // whether the laser pointer is the tool in hand, which points without changing anything
  let pointing = $state(false);
  let laser = $state<ReturnType<typeof LaserLayer>>();
  // the press being followed: the trail being drawn, or where the view was last dragged from
  let press: { id: number; trail: string } | { id: number; x: number; y: number } | undefined;

  /** shows someone else's laser pointer, given as x, y pairs */
  export function showLaser(trail: string, color: string, points: number[]) {
    laser?.add(
      trail,
      color,
      Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i], y: points[2 * i + 1] })),
    );
  }

  function shine(trail: string, at: { x: number; y: number }) {
    laser?.add(`mine:${trail}`, SELF_LASER, [at]);
    onLaser?.(trail, [Math.round(at.x * 10) / 10, Math.round(at.y * 10) / 10]);
  }

  function togglePointing() {
    pointing = !pointing;
    menu = null;
    svg.focus({ preventScroll: true });
  }

  function laserDown(event: PointerEvent) {
    if (event.button > 1) return;
    event.preventDefault();
    svg.focus({ preventScroll: true });
    (event.currentTarget as Element).setPointerCapture(event.pointerId);
    if (event.button === 1) {
      press = { id: event.pointerId, x: event.clientX, y: event.clientY };
    } else {
      press = { id: event.pointerId, trail: newId() };
      shine(press.trail, toWorld(event.clientX, event.clientY));
    }
  }

  function laserMove(event: PointerEvent) {
    pointer = toWorld(event.clientX, event.clientY);
    if (press?.id === event.pointerId) {
      if ('trail' in press) shine(press.trail, pointer);
      else {
        unfollow();
        view = { ...view, x: view.x + event.clientX - press.x, y: view.y + event.clientY - press.y };
        press = { ...press, x: event.clientX, y: event.clientY };
      }
    }
    report();
  }

  const laserUp = () => (press = undefined);

  // it covers the drawing, so it passes scrolling and zooming on
  function scrolls(node: HTMLElement) {
    node.addEventListener('wheel', wheel, { passive: false });
    return () => node.removeEventListener('wheel', wheel);
  }

  const select = (ids: Iterable<string>) => (selection = new Set(ids));

  /** makes a change, keeping how to undo it */
  function commit(next: DiagramData, before: DiagramData = data) {
    if (readonly) return;
    const redo = diffData(before, keepLocked(before, next));
    if (!redo.length) return;
    past = [...past.slice(-HISTORY + 1), { redo, undo: diffData(next, before) }];
    future = [];
    onOps(redo);
  }

  /** replaces the whole drawing, such as with an earlier version, which can be undone like any change */
  export function replace(next: DiagramData) {
    select([]);
    commit(next);
    void tick().then(() => following || fit());
  }

  export const fitView = () => fit();

  /** makes changes worked out elsewhere, which can be undone in one step like any made here */
  export function apply(ops: DiagramOp[]) {
    commit(applyOps({ name: '', data }, ops).data);
  }

  /** selects a shape or connector and brings it to the middle */
  export function choose(id: string, zoom = view.zoom) {
    const node = data.nodes.find(n => n.id === id);
    const edge = data.edges.find(e => e.id === id);
    const at = node ?? data.nodes.find(n => n.id === edge?.from);
    if (!at) return;
    unfollow();
    select([id]);
    view = { zoom, x: width / 2 - (at.x + at.w / 2) * zoom, y: height / 2 - (at.y + at.h / 2) * zoom };
  }

  function step(from: 'past' | 'future') {
    const stack = from === 'past' ? past : future;
    if (!stack.length || readonly) return;
    const entry = stack[stack.length - 1];
    if (from === 'past') {
      past = past.slice(0, -1);
      future = [...future, entry];
    } else {
      future = future.slice(0, -1);
      past = [...past, entry];
    }
    const ops = from === 'past' ? entry.undo : entry.redo;
    // someone may have locked what this would change since
    if (![...data.nodes, ...data.edges].some(item => item.locked)) return onOps(ops);
    const allowed = diffData(data, keepLocked(data, applyOps({ name: '', data }, ops).data));
    if (allowed.length) onOps(allowed);
  }

  const toWorld = (clientX: number, clientY: number) => {
    const box = svg.getBoundingClientRect();
    return { x: (clientX - box.left - view.x) / view.zoom, y: (clientY - box.top - view.y) / view.zoom };
  };

  const nodeAt = (x: number, y: number) =>
    [...stacked.groups, ...stacked.shapes].findLast(n => x >= n.x && x <= n.x + n.w && y >= n.y && y <= n.y + n.h);

  /** the side of a shape the point is on, when it is near the middle of one */
  const sideAt = (node: DiagramNode, x: number, y: number) =>
    sides.find(side => {
      const [sx, sy] = sidePoint(node, side);
      return Math.hypot(sx - x, sy - y) <= 18;
    });

  function report() {
    onPointer?.({
      ...pointer,
      selected: [...selected],
      view: width
        ? { x: (width / 2 - view.x) / view.zoom, y: (height / 2 - view.y) / view.zoom, zoom: view.zoom }
        : undefined,
      draft: draft.flatMap(op => (op.op === 'set' ? [{ id: op.id, ...op.fields }] : [])),
    });
  }

  // tells the others when what is selected or looked at changes
  $effect(() => {
    void selection;
    report();
  });

  $effect(() => {
    const ids = [...selected];
    untrack(() => onSelect?.(ids));
  });

  // keeps to what the person followed is looking at, whatever the size of either window
  $effect(() => {
    const at = leader?.view;
    if (!at || !width) return;
    const next = { zoom: at.zoom, x: width / 2 - at.x * at.zoom, y: height / 2 - at.y * at.zoom };
    untrack(() => {
      // two following one another settle rather than passing the same view back and forth
      const moved = Math.abs(next.x - view.x) + Math.abs(next.y - view.y) > 1 || next.zoom !== view.zoom;
      if (moved) view = next;
    });
  });

  // they left
  $effect(() => {
    if (following && !leader) onUnfollow();
  });

  /** looking elsewhere oneself ends following */
  function unfollow() {
    if (following) onUnfollow();
  }

  /** locks what is chosen, or unlocks it when all of it is locked */
  function toggleLock() {
    if (!chosen.length) return;
    const locked = allLocked ? undefined : true;
    commit({
      nodes: data.nodes.map(n => (selected.has(n.id) ? patched(n, { locked }) : n)),
      edges: data.edges.map(e => (selected.has(e.id) ? patched(e, { locked }) : e)),
    });
  }

  function add(type: DiagramNodeType, at?: { x: number; y: number }) {
    const center = at ?? { x: (width / 2 - view.x) / view.zoom, y: (height / 2 - view.y) / view.zoom };
    const text =
      type === 'user'
        ? ''
        : type === 'card'
          ? $LL.diagramCardText()
          : type === 'table'
            ? 'table_name\nid uuid PK\nname text'
            : elementName($LL, type);
    const added = addNode(data, type, center.x, center.y, text);
    // a boundary is mostly drawn around a system, and says so until told otherwise
    const extra = type === 'c4Boundary' ? { tech: $LL.diagramShapeC4System() } : {};
    commit({ ...added.data, nodes: added.data.nodes.map(n => (n.id === added.id ? fitNode({ ...n, ...extra }) : n)) });
    select([added.id]);
  }

  function deleteSelected() {
    const ids = deletable(data, selected);
    if (!ids.size || readonly) return;
    commit(remove(data, ids));
    select([]);
  }

  function duplicate(source: DiagramData = copyOf(data, selected)) {
    if (!source.nodes.length || readonly) return;
    const pasted = paste(data, source);
    commit(pasted.data);
    select(pasted.ids);
  }

  function connectSelected() {
    const [from, to] = [...selection].filter(id => byId.has(id));
    const made = connect(data, from, to);
    if (made.id) {
      commit(made.data);
      select([made.id]);
    }
  }

  const group = () => chosenNodes.length > 1 && commit(setGroup(data, selected, newId()));
  const ungroup = () => commit(setGroup(data, selected, undefined));

  /** numbers those chosen that have no step, reading left to right and top to bottom, or takes their numbers away */
  function toggleSteps() {
    const unnumbered = chosenNodes.filter(n => !n.step).sort((a, b) => a.y - b.y || a.x - b.x);
    let next = nextStep(data);
    const numbers = new Map(unnumbered.map(n => [n.id, next++]));
    commit({
      ...data,
      nodes: data.nodes.map(n => {
        if (numbers.has(n.id)) return { ...n, step: numbers.get(n.id) };
        if (unnumbered.length || !selected.has(n.id)) return n;
        const { step: _, ...rest } = n;
        return rest;
      }),
    });
  }

  // sets fields of what is chosen, an undefined one being cleared
  function patched<T extends object>(item: T, patch: object): T {
    const next = { ...item, ...patch } as Record<string, unknown>;
    for (const key of Object.keys(next)) if (next[key] === undefined) delete next[key];
    return next as T;
  }

  function updateNode(patch: Partial<DiagramNode>) {
    commit({ ...data, nodes: data.nodes.map(n => (selected.has(n.id) ? fitNode(patched(n, patch)) : n)) });
  }

  function updateEdge(patch: Partial<DiagramEdge>) {
    commit({ ...data, edges: data.edges.map(e => (selected.has(e.id) ? patched(e, patch) : e)) });
  }

  /** changes how labels look, making shapes larger where the label no longer fits */
  function restyle(change: (item: DiagramNode | DiagramEdge) => { fontSize?: number; textColor?: DiagramColor }) {
    commit({
      nodes: data.nodes.map(n => (selected.has(n.id) ? fitNode({ ...n, ...change(n) }) : n)),
      edges: data.edges.map(e => (selected.has(e.id) ? { ...e, ...change(e) } : e)),
    });
  }

  const used = $derived(
    usedColors([
      ...data.nodes.flatMap(n => [n.color, n.strokeColor, n.textColor]),
      ...data.edges.flatMap(e => [e.color, e.textColor]),
    ]),
  );

  function setLabel(id: string, text: string) {
    commit({
      nodes: data.nodes.map(n => (n.id === id && n.text !== text ? fitNode({ ...n, text }) : n)),
      edges: data.edges.map(e => (e.id === id && e.text !== text ? { ...e, text } : e)),
    });
  }

  function saveTable(id: string, name: string, columns: EditColumn[], constraints: EditConstraints) {
    tabled = null;
    const next = writeTable(data, id, name, columns, constraints);
    if (next.edges.length > MAX_EDGES) return onPasteRefused();
    commit({ ...next, nodes: next.nodes.map(n => (n.id === id ? fitNode(n) : n)) });
  }

  function reverse(edge: DiagramEdge) {
    updateEdge({
      from: edge.to,
      to: edge.from,
      fromSide: edge.toSide,
      toSide: edge.fromSide,
      points: edge.points && [...edge.points].reverse(),
    });
  }

  const arrange = (to: Alignment) => commit(align(data, selected, to));

  function start(event: PointerEvent, next: Gesture) {
    gesture = next;
    svg.setPointerCapture(event.pointerId);
    event.stopPropagation();
  }

  function pressCanvas(event: PointerEvent) {
    menu = null;
    if (event.button === 2) return;
    point(toWorld(event.clientX, event.clientY), event.target);
    svg.focus({ preventScroll: true });
    if (event.button === 1 || (event.button === 0 && !event.shiftKey)) {
      select([]);
      start(event, { kind: 'pan', x: event.clientX, y: event.clientY, viewX: view.x, viewY: view.y });
    } else if (event.button === 0) {
      const at = toWorld(event.clientX, event.clientY);
      start(event, { kind: 'marquee', x: at.x, y: at.y, toX: at.x, toY: at.y });
    }
  }

  function pressItem(event: PointerEvent, id: string) {
    if (event.button !== 0) return;
    menu = null;
    point(toWorld(event.clientX, event.clientY), event.target);
    svg.focus({ preventScroll: true });
    const item = withGroups(shown, new Set([id]));
    if (event.shiftKey) {
      const next = new Set(selected);
      const had = next.has(id);
      for (const each of item) {
        if (had) next.delete(each);
        else next.add(each);
      }
      select(next);
      event.stopPropagation();
      return;
    }
    if (!selected.has(id)) select(item);
    const at = toWorld(event.clientX, event.clientY);
    if (!readonly && byId.has(id)) {
      const ids = unlocked(data, movingWith(data, selection));
      if (!ids.size) return event.stopPropagation();
      start(event, { kind: 'move', x: at.x, y: at.y, before: data, after: data, ids });
    } else {
      event.stopPropagation();
    }
  }

  function openMenu(event: MouseEvent, id?: string) {
    event.preventDefault();
    event.stopPropagation();
    if (readonly) return;
    if (id && !selected.has(id)) select(withGroups(shown, new Set([id])));
    const box = svg.getBoundingClientRect();
    // the keyboard's menu key gives no place, so it opens in the middle
    const x = event.clientX ? event.clientX - box.left : width / 2;
    const y = event.clientY ? event.clientY - box.top : height / 2;
    menu = { x: Math.min(x, Math.max(0, width - 200)), y: Math.min(y, Math.max(0, height - 320)) };
    void tick().then(() => document.querySelector<HTMLButtonElement>('[data-diagram-menu] button')?.focus());
  }

  function drag(event: PointerEvent) {
    const at = toWorld(event.clientX, event.clientY);
    pointer = at;
    const g = gesture;
    if (!g) point(at, event.target);
    if (g?.kind === 'pan') {
      if (event.clientX !== g.x || event.clientY !== g.y) unfollow();
      view = { ...view, x: g.viewX + event.clientX - g.x, y: g.viewY + event.clientY - g.y };
    } else if (g?.kind === 'move') {
      let dx = snap(at.x - g.x);
      let dy = snap(at.y - g.y);
      // shapes line up with each other unless Alt is held
      if (!event.altKey && (dx || dy)) ({ dx, dy, guides } = snapToShapes(g.before, g.ids, dx, dy));
      gesture = { ...g, after: move(g.before, g.ids, dx, dy) };
    } else if (g?.kind === 'resize') {
      const nodes = g.before.nodes.map(n => (n.id === g.id ? resize(n, g.handle, at.x - g.x, at.y - g.y) : n));
      gesture = { ...g, after: { ...g.before, nodes } };
    } else if (g?.kind === 'bend') {
      const edges = g.before.edges.map(e => {
        if (e.id !== g.id) return e;
        const points = [...(e.points ?? [])];
        points.splice(g.index, g.insert ? 0 : 1, { x: snap(at.x), y: snap(at.y) });
        return { ...e, points };
      });
      gesture = { ...g, after: { ...g.before, edges } };
    } else if (g?.kind === 'connect' || g?.kind === 'reconnect') {
      gesture = { ...g, x: at.x, y: at.y };
    } else if (g?.kind === 'marquee') {
      gesture = { ...g, toX: at.x, toY: at.y };
    }
    report();
  }

  function release() {
    const g = gesture;
    if (!g) return;
    if (g.kind === 'move' || g.kind === 'resize' || g.kind === 'bend') {
      // only what was dragged is changed, whatever others did meanwhile
      const ops = diffData(g.before, g.after);
      gesture = null;
      guides = [];
      if (ops.length) commit(applyOps({ name: '', data }, ops).data);
    } else {
      gesture = null;
      if (g.kind === 'connect') {
        const target = nodeAt(g.x, g.y);
        if (target) {
          const made = connect(data, g.from, target.id, { fromSide: g.side, toSide: sideAt(target, g.x, g.y) });
          if (made.id) {
            commit(made.data);
            select([made.id]);
          }
        }
      } else if (g.kind === 'reconnect') {
        const target = nodeAt(g.x, g.y);
        const edge = data.edges.find(e => e.id === g.id);
        if (target && edge && target.id !== (g.end === 'from' ? edge.to : edge.from)) {
          const side = sideAt(target, g.x, g.y);
          commit({
            ...data,
            edges: data.edges.map(e =>
              e.id === g.id ? patched(e, { [g.end]: target.id, [`${g.end}Side`]: side }) : e,
            ),
          });
        }
      } else if (g.kind === 'marquee') {
        const [left, right] = [Math.min(g.x, g.toX), Math.max(g.x, g.toX)];
        const [top, bottom] = [Math.min(g.y, g.toY), Math.max(g.y, g.toY)];
        const inside = shown.nodes.filter(
          n => n.x >= left && n.y >= top && n.x + n.w <= right && n.y + n.h <= bottom,
        );
        select(withGroups(shown, new Set(inside.map(n => n.id))));
      }
    }
    report();
  }

  // dragging takes the pointer for the canvas, so what was double clicked is found by where it was
  function doubleClick(event: MouseEvent) {
    const hit = document.elementFromPoint(event.clientX, event.clientY);
    const bend = hit?.closest<SVGElement>('[data-bend]')?.dataset.bend;
    if (bend !== undefined && oneEdge && !readonly) {
      const points = (oneEdge.points ?? []).filter((_, i) => i !== Number(bend));
      updateEdge({ points: points.length ? points : undefined });
      return;
    }
    const id = hit?.closest<SVGElement>('[data-id]')?.dataset.id;
    if (id) void editText(id);
  }

  function zoomAt(factor: number, x = width / 2, y = height / 2) {
    unfollow();
    const zoom = Math.min(3, Math.max(0.2, view.zoom * factor));
    const scale = zoom / view.zoom;
    view = { zoom, x: x - (x - view.x) * scale, y: y - (y - view.y) * scale };
  }

  function fit() {
    if (!data.nodes.length || !width) return;
    const box = bounds(data);
    const zoom = Math.min(1, Math.max(0.2, Math.min((width - 80) / box.w, (height - 80) / box.h)));
    view = { zoom, x: width / 2 - (box.x + box.w / 2) * zoom, y: height / 2 - (box.y + box.h / 2) * zoom };
  }

  function wheel(event: WheelEvent) {
    event.preventDefault();
    unfollow();
    if (event.ctrlKey || event.metaKey) {
      const box = svg.getBoundingClientRect();
      zoomAt(Math.exp(-event.deltaY * 0.005), event.clientX - box.left, event.clientY - box.top);
    } else {
      view = { ...view, x: view.x - event.deltaX, y: view.y - event.deltaY };
    }
  }

  /** selects the next or previous shape or connector, for those without a pointer */
  function cycle(by: 1 | -1) {
    const ids = [...shown.nodes, ...shown.edges].map(item => item.id);
    if (!ids.length) return;
    const at = ids.findIndex(id => selected.has(id));
    select([ids[at < 0 ? (by > 0 ? 0 : ids.length - 1) : (at + by + ids.length) % ids.length]]);
  }

  function keydown(event: KeyboardEvent) {
    const command = event.ctrlKey || event.metaKey;
    const key = event.key.toLowerCase();
    const nudge: Record<string, [number, number]> = {
      arrowleft: [-1, 0],
      arrowright: [1, 0],
      arrowup: [0, -1],
      arrowdown: [0, 1],
    };
    if (command && key === 'a') select([...shown.nodes, ...shown.edges].map(item => item.id));
    else if (command && key === 'd') duplicate();
    else if (command && key === 'g') {
      if (event.shiftKey) ungroup();
      else group();
    } else if (command && key === 'z') step(event.shiftKey ? 'future' : 'past');
    else if (command && key === 'y') step('future');
    else if (key === 'k' && !command) togglePointing();
    else if (key === 'delete' || key === 'backspace') deleteSelected();
    else if (key === 'escape') {
      // backed out of one thing at a time, leaving full screen last
      if (!menu && !selected.size && !pointing && !styling) return;
      pointing = false;
      styling = false;
      menu = null;
      select([]);
    } else if (key === 'pagedown' || key === 'pageup') cycle(key === 'pagedown' ? 1 : -1);
    else if (key === 'enter' && single) void editText(single.id);
    else if (nudge[key] && chosenNodes.length && !readonly) {
      const by = event.shiftKey ? 1 : GRID;
      commit(move(data, unlocked(data, movingWith(data, selected)), nudge[key][0] * by, nudge[key][1] * by));
    } else return;
    event.preventDefault();
    event.stopPropagation();
  }

  // Escape reaches here from anywhere on the page, once nothing nearer has used it
  function leaveFull(event: KeyboardEvent) {
    if (!full || event.key !== 'Escape' || event.defaultPrevented || document.querySelector('[role="dialog"]')) return;
    if ((event.target as Element | null)?.closest?.('input, textarea, select, [role="menu"]')) return;
    onFull?.(false);
  }

  const chosenIds = () => chosenNodes.map(node => node.id);

  // copying and pasting by the keyboard come as the browser's own events, which reach another diagram or tab. The
  // page hears them wherever the focus is, so they are only taken while it is on the canvas.
  const onCanvas = () => !!svg && svg.contains(document.activeElement);

  function copyEvent(event: ClipboardEvent) {
    if (!onCanvas() || !chosenNodes.length || !event.clipboardData) return;
    copied = clipText(copyOf(data, selected), origin);
    event.clipboardData.setData('text/plain', copied);
    event.preventDefault();
  }

  function pasteEvent(event: ClipboardEvent) {
    if (!onCanvas() || !event.clipboardData) return;
    event.preventDefault();
    const files = pictures(event.clipboardData.files);
    if (files.length) return void addImages(files);
    pasteText(event.clipboardData.getData('text/plain'));
  }

  function copySelected() {
    copied = clipText(copyOf(data, selected), origin);
    void navigator.clipboard?.writeText(copied).catch(() => {});
  }

  async function pasteFromMenu() {
    let text = copied;
    try {
      text = await navigator.clipboard.readText();
    } catch {
      // not allowed to read it, so what was copied here is pasted
    }
    pasteText(text);
  }

  /** puts copied shapes on this diagram, ignoring text that isn't any */
  async function pasteText(text: string) {
    const clip = readClip(text);
    if (!clip || readonly) return;
    let source = pasteable(clip, origin);
    if (data.nodes.length + source.nodes.length > MAX_NODES || data.edges.length + source.edges.length > MAX_EDGES) {
      onPasteRefused();
      return;
    }
    if (clip.owner !== origin.owner && hasImages(source)) source = await bringImages(source, clip.owner);
    // those of another diagram are put where one is looking, as where they were may be far off
    if (clip.diagramId === origin.diagramId || !width) return duplicate(source);
    const left = Math.min(...source.nodes.map(n => n.x));
    const top = Math.min(...source.nodes.map(n => n.y));
    const dx = Math.round((width / 2 - view.x) / view.zoom - (left + Math.max(...source.nodes.map(n => n.x + n.w))) / 2);
    const dy = Math.round((height / 2 - view.y) / view.zoom - (top + Math.max(...source.nodes.map(n => n.y + n.h))) / 2);
    const pasted = paste(
      data,
      {
        nodes: source.nodes.map(n => ({ ...n, x: n.x + dx, y: n.y + dy })),
        edges: source.edges.map(e => ({
          ...e,
          ...(e.points && { points: e.points.map(point => ({ x: point.x + dx, y: point.y + dy })) }),
        })),
      },
      0,
    );
    commit(pasted.data);
    select(pasted.ids);
  }

  const images = $derived(origin.owner ? imagesUrl(diagramFilesPrefix(origin.owner)) : '');
  let chooser = $state<HTMLInputElement>();

  const pictures = (files: FileList | undefined) => [...(files ?? [])].filter(file => file.type.startsWith('image/'));

  /** adds pictures as shapes, at a place or in the middle of what is seen */
  async function addImages(files: File[], at?: DiagramPoint) {
    if (readonly || !files.length) return;
    if (!onImage) {
      onImagesOff();
      return;
    }
    const to = at ?? { x: (width / 2 - view.x) / view.zoom, y: (height / 2 - view.y) / view.zoom };
    for (const [i, file] of files.entries()) {
      // what was wrong with one that can't be stored has been said already
      const image = await onImage(file).catch(() => '');
      if (!image) continue;
      if (data.nodes.length >= MAX_NODES) {
        onPasteRefused();
        return;
      }
      const bitmap = await createImageBitmap(file).catch(() => null);
      const [w, h] = bitmap ? [bitmap.width, bitmap.height] : [200, 150];
      const scale = Math.min(1, 320 / Math.max(w, h));
      const size = { w: Math.max(20, Math.round(w * scale)), h: Math.max(20, Math.round(h * scale)) };
      const node: DiagramNode = {
        id: newId(),
        type: 'image',
        text: '',
        color: 'default',
        image,
        x: Math.round(to.x - size.w / 2) + i * 20,
        y: Math.round(to.y - size.h / 2) + i * 20,
        ...size,
      };
      commit({ ...data, nodes: [...data.nodes, node] });
      select([node.id]);
    }
  }

  /** pictures of shapes from another owner are stored with this one, those that can't be are left empty */
  async function bringImages(shapes: DiagramData, owner: string): Promise<DiagramData> {
    const nodes = await Promise.all(
      shapes.nodes.map(async node => {
        if (!node.image) return node;
        const { image, ...rest } = node;
        const blob = onImage && isDiagramOwnerPath(owner) ? await fetchImage(diagramFilesPrefix(owner), image) : null;
        const stored = blob ? await onImage!(new File([blob], 'image', { type: blob.type })).catch(() => '') : '';

        return stored ? { ...node, image: stored } : rest;
      }),
    );
    if (!onImage) onImagesOff();

    return { ...shapes, nodes };
  }

  function dropShape(event: DragEvent) {
    if (readonly) return;
    const files = pictures(event.dataTransfer?.files);
    if (files.length) {
      event.preventDefault();
      void addImages(files, toWorld(event.clientX, event.clientY));
      return;
    }
    const type = event.dataTransfer?.getData('text/x-diagram-shape') as DiagramNodeType;
    if (!type) return;
    event.preventDefault();
    add(type, toWorld(event.clientX, event.clientY));
  }

  /** opens the label over the shape itself */
  async function editText(id: string) {
    if (readonly) return;
    menu = null;
    select([id]);
    if ([...data.nodes, ...data.edges].some(item => item.id === id && item.locked)) return;
    editing = id;
    await tick();
    inline?.focus();
    inline?.select();
  }

  function finishText(keep = true) {
    const id = editing;
    if (!id) return;
    const value = inline?.value ?? '';
    editing = null;
    if (keep) setLabel(id, value);
  }

  const manyLines = (item: DiagramNode | DiagramEdge) => 'type' in item && ['card', 'table', 'note'].includes(item.type);

  function textKeys(event: KeyboardEvent) {
    event.stopPropagation();
    if (event.key === 'Escape') {
      finishText(false);
      svg.focus();
    } else if (
      event.key === 'Enter' &&
      (event.ctrlKey || event.metaKey || (!event.shiftKey && editingItem && !manyLines(editingItem)))
    ) {
      event.preventDefault();
      finishText();
      svg.focus();
    }
  }

  // where the label being edited is, in the pixels of the canvas
  const inlineBox = $derived.by(() => {
    const item = editingItem;
    if (!item) return null;
    let box: { x: number; y: number; w: number; h: number };
    if ('from' in item) {
      const from = byId.get(item.from);
      const to = byId.get(item.to);
      if (!from || !to) return null;
      const place = labelPlace(item, from, to);
      box = { x: place.x - 100, y: place.y - 24, w: 200, h: 48 };
    } else {
      box = { x: item.x, y: item.y, w: item.w, h: isContainer(item.type) ? 48 : item.h };
    }
    return {
      left: box.x * view.zoom + view.x,
      top: box.y * view.zoom + view.y,
      width: Math.max(120, box.w * view.zoom),
      height: Math.max(40, box.h * view.zoom),
    };
  });

  onMount(() => {
    const read = () => (theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light');
    read();
    const observer = new MutationObserver(read);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
    // not passive, so that zooming the drawing doesn't zoom the page
    svg.addEventListener('wheel', wheel, { passive: false });
    void tick().then(() => following || fit());

    return () => {
      observer.disconnect();
      svg.removeEventListener('wheel', wheel);
    };
  });

  const toolClass =
    'rounded p-2 text-gray-700 hover:bg-gray-200 disabled:opacity-40 disabled:hover:bg-transparent dark:text-gray-200 dark:hover:bg-gray-700';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white p-2 text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
  const menuClass = 'block w-full px-3 py-1.5 text-start hover:bg-gray-100 disabled:opacity-40 dark:hover:bg-gray-700';
</script>

<svelte:window onkeydown={leaveFull} />
<svelte:document oncopy={copyEvent} onpaste={pasteEvent} />

{#snippet swatches(
  legend: string,
  value: DiagramColor | 'mixed',
  paint: (color: DiagramColor) => string,
  pick: (color: DiagramColor) => void,
)}
  <fieldset>
    <legend class="mb-1 font-semibold">{legend}</legend>
    <div class="flex flex-wrap gap-1">
      {#each nodeColors as color (color)}
        <button
          type="button"
          class="h-6 w-6 rounded-full border-2"
          style:background-color={paint(color)}
          style:border-color={swatch(color, theme).stroke}
          title={colorName($LL, color)}
          aria-label="{legend}: {colorName($LL, color)}"
          aria-pressed={value === color}
          class:ring-2={value === color}
          onclick={() => pick(color)}
        ></button>
      {/each}
    </div>
    <CustomColors label={legend} value={value === 'mixed' ? undefined : value} used={used} onpick={pick} />
  </fieldset>
{/snippet}

{#snippet tool(label: string, Icon: typeof Undo2, action: () => void, disabled = false)}
  <button type="button" class={toolClass} title={label} aria-label={label} onclick={action} {disabled}>
    <Icon class="h-5 w-5" aria-hidden="true" />
  </button>
{/snippet}

{#snippet choice(label: string, value: string, options: [string, string][], pick: (value: string) => void)}
  <label class="block">
    <span class="mb-1 block font-semibold">{label}</span>
    <select class={fieldClass} {value} onchange={event => pick(event.currentTarget.value)}>
      {#each options as [key, name] (key)}
        <option value={key}>{name}</option>
      {/each}
    </select>
  </label>
{/snippet}

<div
  class="flex h-full min-h-0 flex-col overflow-hidden rounded-lg border border-gray-300 bg-white dark:border-gray-700 dark:bg-gray-900"
>
  <div
    class="flex flex-wrap items-center gap-1 border-b border-gray-300 p-1 dark:border-gray-700"
    role="toolbar"
    aria-label={$LL.diagramToolbar()}
  >
    {#if !readonly}
      {@render tool($LL.diagramUndo(), Undo2, () => step('past'), !past.length)}
      {@render tool($LL.diagramRedo(), Redo2, () => step('future'), !future.length)}
      {@render tool($LL.diagramDuplicate(), Copy, () => duplicate(), !chosenNodes.length)}
      {@render tool($LL.diagramConnect(), Spline, connectSelected, chosenNodes.length !== 2)}
      {@render tool($LL.diagramGroup(), Group, group, chosenNodes.length < 2)}
      {@render tool($LL.diagramUngroup(), Ungroup, ungroup, !grouped)}
      {@render tool($LL.diagramNumberSteps(), ListOrdered, toggleSteps, !chosenNodes.length)}
      {#if onImage}
        {@render tool($LL.diagramAddImage(), ImagePlus, () => chooser?.click(), false)}
        <input
          bind:this={chooser}
          type="file"
          accept="image/png,image/jpeg,image/gif,image/webp"
          class="hidden"
          aria-label={$LL.diagramAddImage()}
          data-testid="diagram-image-file"
          onchange={event => {
            const files = pictures(event.currentTarget.files ?? undefined);
            event.currentTarget.value = '';
            void addImages(files);
          }}
        />
      {/if}
      {#if onArrange}
        {@render tool($LL.diagramTidy(), Network, () => onArrange(chosenIds()), data.nodes.length < 2)}
      {/if}
      {@render tool(
        $LL.diagramToFront(),
        BringToFront,
        () => commit(restack(data, selected, 'front')),
        !chosenNodes.length,
      )}
      {@render tool(
        $LL.diagramToBack(),
        SendToBack,
        () => commit(restack(data, selected, 'back')),
        !chosenNodes.length,
      )}
      {@render tool(
        allLocked ? $LL.diagramUnlock() : $LL.diagramLock(),
        allLocked ? LockOpen : Lock,
        toggleLock,
        !chosen.length,
      )}
      {@render tool($LL.diagramDeleteSelected(), Trash2, deleteSelected, !canDelete)}
    {/if}
    <button
      type="button"
      class="{toolClass} {pointing ? 'bg-gray-200 dark:bg-gray-700' : ''}"
      title="{$LL.diagramLaser()} (K)"
      aria-label={$LL.diagramLaser()}
      aria-pressed={pointing}
      onclick={togglePointing}
    >
      <LaserPointer class="h-5 w-5" aria-hidden="true" />
    </button>
    {#if !readonly}
      <button
        type="button"
        class="{toolClass} {styling ? 'bg-gray-200 dark:bg-gray-700' : ''}"
        title={$LL.diagramCanvasBackground()}
        aria-label={$LL.diagramCanvasBackground()}
        aria-expanded={styling}
        onclick={() => (styling = !styling)}
      >
        <Palette class="h-5 w-5" aria-hidden="true" />
      </button>
    {/if}
    <span class="ms-auto"></span>
    {@render tool($LL.diagramZoomOut(), ZoomOut, () => zoomAt(1 / 1.2))}
    <span class="w-12 text-center text-sm text-gray-600 dark:text-gray-400">{Math.round(view.zoom * 100)}%</span>
    {@render tool($LL.diagramZoomIn(), ZoomIn, () => zoomAt(1.2))}
    {@render tool($LL.diagramFit(), Maximize, () => {
      unfollow();
      fit();
    })}
    {#if onFull}
      {@render tool(full ? $LL.diagramExitFullScreen() : $LL.diagramFullScreen(), full ? Shrink : Expand, () =>
        onFull(!full),
      )}
    {/if}
  </div>

  <div class="flex min-h-0 flex-1" dir="ltr">
    {#if !readonly}
      <div
        class="w-28 shrink-0 overflow-y-auto border-e border-gray-300 p-1 dark:border-gray-700"
        role="group"
        aria-label={$LL.diagramShapes()}
      >
        <input
          type="search"
          class="w-full rounded border border-gray-300 bg-white px-2 py-1 text-xs text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          placeholder={$LL.diagramSearchShapes()}
          aria-label={$LL.diagramSearchShapes()}
          data-testid="diagram-shape-search"
          dir="auto"
          bind:value={search}
        />
        {#if !found.length}
          <p class="mt-2 text-xs text-gray-500 dark:text-gray-400" dir="auto">{$LL.diagramNoShapes()}</p>
        {/if}
        {#each found as category (category.id)}
          <h3 class="mb-1 mt-2 text-xs font-semibold uppercase text-gray-500 dark:text-gray-400">
            {category.id === 'basic'
              ? $LL.diagramBasic()
              : category.id === 'software'
                ? $LL.diagramSoftware()
                : category.id === 'infrastructure'
                  ? $LL.diagramInfrastructure()
                  : 'C4'}
          </h3>
          <div class="grid grid-cols-2 gap-1">
            {#each category.types as type (type)}
              {@const [w, h] = defaultSize(type)}
              <button
                type="button"
                class="flex h-10 items-center justify-center rounded border border-gray-200 p-1 hover:bg-gray-100 dark:border-gray-700 dark:hover:bg-gray-800"
                title={shapeName($LL, type)}
                aria-label={$LL.diagramAddShape({ shape: shapeName($LL, type) })}
                data-testid="diagram-add-{type}"
                draggable="true"
                ondragstart={event => event.dataTransfer?.setData('text/x-diagram-shape', type)}
                onclick={() => add(type)}
              >
                <svg
                  viewBox="-4 -4 {w + 8} {h + 8}"
                  class="h-full w-full [&_*]:[vector-effect:non-scaling-stroke]"
                  aria-hidden="true"
                >
                  {#if type === 'text'}
                    <text
                      x={w / 2}
                      y={h / 2}
                      text-anchor="middle"
                      dominant-baseline="central"
                      font-size="34"
                      class="fill-gray-800 dark:fill-gray-100"
                    >
                      Aa
                    </text>
                  {:else}
                    {@html nodeMarkup({ id: type, type, x: 0, y: 0, w, h, text: '', color: 'default' }, theme)}
                  {/if}
                </svg>
              </button>
            {/each}
          </div>
        {/each}
      </div>
    {/if}

    <div
      class="relative min-w-0 flex-1 overflow-hidden"
      style:background-color={paper}
      bind:clientWidth={width}
      bind:clientHeight={height}
      data-testid="diagram-surface"
    >
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <svg
        bind:this={svg}
        class="absolute inset-0 h-full w-full touch-none select-none outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
        class:cursor-grabbing={gesture?.kind === 'pan'}
        role="application"
        aria-label={$LL.diagramCanvas()}
        tabindex="0"
        data-testid="diagram-canvas"
        onpointerdown={pressCanvas}
        onpointermove={drag}
        onpointerup={release}
        onpointercancel={release}
        onpointerleave={() => {
          pointer = undefined;
          pointed = {};
          report();
        }}
        onkeydown={keydown}
        ondblclick={doubleClick}
        oncontextmenu={event => openMenu(event)}
        ondragover={event => event.preventDefault()}
        ondrop={dropShape}
      >
        <defs>
          <pattern
            id="diagram-grid"
            width={GRID * 2}
            height={GRID * 2}
            patternUnits="userSpaceOnUse"
            patternTransform="translate({view.x} {view.y}) scale({view.zoom})"
          >
            {#if data.grid === 'lines'}
            <path
              d="M{GRID * 2} 0H0V{GRID * 2}"
              fill="none"
              stroke={gridColor}
              stroke-width={1 / view.zoom}
              data-testid="diagram-grid-lines"
            />
          {:else}
            <circle cx="1" cy="1" r="1" fill={gridColor} data-testid="diagram-grid-dots" />
          {/if}
          </pattern>
        </defs>
        {#if data.grid !== 'none'}
          <rect width="100%" height="100%" fill="url(#diagram-grid)" data-testid="diagram-grid" />
        {/if}

        <g transform="translate({view.x} {view.y}) scale({view.zoom})">
          {#each stacked.groups as node (node.id)}
            {@render shape(node)}
          {/each}
          {#each shown.edges as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to}
              {@const path = pointsPath(edgePoints(edge, from, to))}
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <g
                data-testid="diagram-edge"
                onpointerdown={event => pressItem(event, edge.id)}
                data-id={edge.id}
                oncontextmenu={event => openMenu(event, edge.id)}
              >
                {#if selected.has(edge.id)}
                  <path d={path} fill="none" stroke="#3b82f6" stroke-width="7" stroke-opacity="0.45" />
                {/if}
                <path d={path} fill="none" stroke="transparent" stroke-width="14" />
                {@html edgeMarkup(edge, from, to, theme, paper)}
              </g>
            {/if}
          {/each}
          {#each stacked.shapes as node (node.id)}
            {@render shape(node)}
          {/each}
          {#each shown.edges as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to && (edge.text || edge.tech)}
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <g
                onpointerdown={event => pressItem(event, edge.id)}
                data-id={edge.id}
                oncontextmenu={event => openMenu(event, edge.id)}
              >
                {@html edgeLabelMarkup(edge, from, to, theme, paper)}
              </g>
            {/if}
          {/each}

          <g pointer-events="none">
            {#each litOwn as box, i (i)}
              <rect
                x={box.x}
                y={box.y}
                width={box.w}
                height={box.h}
                fill="#3b82f6"
                fill-opacity="0.18"
                data-testid="diagram-lit-row"
              />
            {/each}
            {#each lit as { edge, from, to, boxes } (edge.id)}
              <path
                d={pointsPath(edgePoints(edge, from, to))}
                fill="none"
                stroke="#3b82f6"
                stroke-width="4"
                stroke-opacity="0.5"
              />
              {#each boxes as box (`${box.x} ${box.y}`)}
                <rect
                  x={box.x}
                  y={box.y}
                  width={box.w}
                  height={box.h}
                  fill="#3b82f6"
                  fill-opacity="0.18"
                  data-testid="diagram-lit-row"
                />
              {/each}
            {/each}
          </g>

          {#if onOpenDiagram}
            {#each shown.nodes.filter(n => n.link?.type === 'diagram') as node (node.id)}
              {@render diagramLinkTarget(node)}
            {/each}
          {/if}

          {#each shown.nodes.filter(n => n.locked) as node (node.id)}
            {@render lockBadge(node.x + node.w, node.y)}
          {/each}
          {#each shown.edges.filter(e => e.locked) as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to}
              {@const at = labelPlace(edge, from, to)}
              {@render lockBadge(at.x, at.y - (edge.text || edge.tech ? 18 : 0))}
            {/if}
          {/each}

          {#each shown.nodes.filter(n => commented?.has(n.id)) as node (node.id)}
            {@render commentBadge(node.id, node.x, node.y)}
          {/each}
          {#each shown.edges.filter(e => commented?.has(e.id)) as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to}
              {@const at = labelPlace(edge, from, to)}
              {@render commentBadge(edge.id, at.x, at.y + (edge.text || edge.tech ? 18 : 0))}
            {/if}
          {/each}

          {#each others as other (other.id)}
            {#each shown.nodes.filter(n => other.selected.includes(n.id)) as node (node.id)}
              <rect
                x={node.x - 6}
                y={node.y - 6}
                width={node.w + 12}
                height={node.h + 12}
                rx="4"
                fill="none"
                stroke={other.color}
                stroke-width={2 / view.zoom}
                pointer-events="none"
              />
            {/each}
          {/each}

          {#if !readonly}
            {#each chosenNodes as node (node.id)}
              <rect
                x={node.x - 4}
                y={node.y - 4}
                width={node.w + 8}
                height={node.h + 8}
                fill="none"
                stroke="#3b82f6"
                stroke-width={1.5 / view.zoom}
                pointer-events="none"
              />
              {#if chosen.length === 1}
                {#each sides as side (side)}
                  {@const [px, py] = sidePoint(node, side)}
                  {@const out = { top: [0, -1], right: [1, 0], bottom: [0, 1], left: [-1, 0] }[side]}
                  <!-- svelte-ignore a11y_no_static_element_interactions -->
                  <circle
                    cx={px + out[0] * 16}
                    cy={py + out[1] * 16}
                    r={6 / view.zoom}
                    fill="#ffffff"
                    stroke="#3b82f6"
                    stroke-width={2 / view.zoom}
                    class="cursor-crosshair"
                    data-testid="diagram-port"
                    onpointerdown={event => start(event, { kind: 'connect', from: node.id, side, x: px, y: py })}
                  />
                {/each}
                {#each node.locked ? [] : handles as handle (`${handle.x} ${handle.y}`)}
                  <!-- svelte-ignore a11y_no_static_element_interactions -->
                  <rect
                    x={node.x + ((handle.x + 1) * node.w) / 2 + handle.x * 4 - 4.5 / view.zoom}
                    y={node.y + ((handle.y + 1) * node.h) / 2 + handle.y * 4 - 4.5 / view.zoom}
                    width={9 / view.zoom}
                    height={9 / view.zoom}
                    fill="#3b82f6"
                    stroke="#ffffff"
                    stroke-width={1 / view.zoom}
                    class={!handle.x
                      ? 'cursor-ns-resize'
                      : !handle.y
                        ? 'cursor-ew-resize'
                        : handle.x === handle.y
                          ? 'cursor-nwse-resize'
                          : 'cursor-nesw-resize'}
                    data-testid="diagram-resize-{handle.x}-{handle.y}"
                    onpointerdown={event => {
                      const at = toWorld(event.clientX, event.clientY);
                      const base = { x: at.x, y: at.y, before: data, after: data, id: node.id, handle };
                      start(event, { kind: 'resize', ...base });
                    }}
                  />
                {/each}
              {/if}
            {/each}
            {#if oneEdge && !oneEdge.locked && byId.get(oneEdge.from) && byId.get(oneEdge.to)}
              {@const edge = oneEdge}
              {@const path = edgePoints(edge, byId.get(edge.from)!, byId.get(edge.to)!)}
              {#each bendHandles(edge, byId.get(edge.from)!, byId.get(edge.to)!) as bend (`${bend.exists} ${bend.index}`)}
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <circle
                  cx={bend.x}
                  cy={bend.y}
                  r={(bend.exists ? 6 : 4.5) / view.zoom}
                  fill={bend.exists ? '#3b82f6' : '#ffffff'}
                  stroke="#3b82f6"
                  stroke-width={1.5 / view.zoom}
                  class="cursor-move"
                  data-testid={bend.exists ? 'diagram-bend' : 'diagram-bend-new'}
                  onpointerdown={event =>
                    start(event, {
                      kind: 'bend',
                      before: data,
                      after: data,
                      id: edge.id,
                      index: bend.index,
                      insert: !bend.exists,
                    })}
                  data-bend={bend.exists ? bend.index : undefined}
                />
              {/each}
              {#each [['from', path[0]], ['to', path[path.length - 1]]] as const as [end, [px, py]] (end)}
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <circle
                  cx={px}
                  cy={py}
                  r={7 / view.zoom}
                  fill="#ffffff"
                  stroke="#3b82f6"
                  stroke-width={2.5 / view.zoom}
                  class="cursor-crosshair"
                  data-testid="diagram-end-{end}"
                  onpointerdown={event => start(event, { kind: 'reconnect', id: edge.id, end, x: px, y: py })}
                />
              {/each}
            {/if}
          {/if}

          {#if gesture?.kind === 'connect' || gesture?.kind === 'reconnect'}
            {@const target = nodeAt(gesture.x, gesture.y)}
            {@const edge = gesture.kind === 'reconnect' ? shown.edges.find(e => e.id === (gesture as { id: string }).id) : null}
            {@const anchor =
              gesture.kind === 'connect'
                ? byId.get(gesture.from)
                : edge && byId.get(gesture.end === 'from' ? edge.to : edge.from)}
            {#if target}
              {#each sides as side (side)}
                {@const [px, py] = sidePoint(target, side)}
                <circle cx={px} cy={py} r={5 / view.zoom} fill="#3b82f6" pointer-events="none" />
              {/each}
            {/if}
            {#if anchor}
              <line
                x1={anchor.x + anchor.w / 2}
                y1={anchor.y + anchor.h / 2}
                x2={gesture.x}
                y2={gesture.y}
                stroke="#3b82f6"
                stroke-width="2"
                stroke-dasharray="6 4"
                pointer-events="none"
              />
            {/if}
          {/if}
          {#each guides as guide (`${guide.axis} ${guide.at}`)}
            <line
              x1={guide.axis === 'x' ? guide.at : -100000}
              x2={guide.axis === 'x' ? guide.at : 100000}
              y1={guide.axis === 'y' ? guide.at : -100000}
              y2={guide.axis === 'y' ? guide.at : 100000}
              stroke="#ec4899"
              stroke-width={1 / view.zoom}
              pointer-events="none"
              data-testid="diagram-guide"
            />
          {/each}
          {#if gesture?.kind === 'marquee'}
            <rect
              x={Math.min(gesture.x, gesture.toX)}
              y={Math.min(gesture.y, gesture.toY)}
              width={Math.abs(gesture.toX - gesture.x)}
              height={Math.abs(gesture.toY - gesture.y)}
              fill="#3b82f6"
              fill-opacity="0.1"
              stroke="#3b82f6"
              pointer-events="none"
            />
          {/if}
        </g>

        {#each others as other (other.id)}
          {#if other.x !== undefined && other.y !== undefined}
            <g
              transform="translate({other.x * view.zoom + view.x} {other.y * view.zoom + view.y})"
              pointer-events="none"
              data-testid="diagram-cursor"
            >
              <path d="M0 0L0 16L4.5 12L8 19L11 17.5L7.5 11L13 11Z" fill={other.color} stroke="#ffffff" />
              <text x="14" y="26" font-size="12" font-weight="600" fill={other.color}>{other.name}</text>
            </g>
          {/if}
        {/each}
      </svg>

      {#if pointing}
        <div
          class="absolute inset-0 cursor-crosshair touch-none"
          role="presentation"
          data-testid="diagram-laser"
          onpointerdown={laserDown}
          onpointermove={laserMove}
          onpointerup={laserUp}
          onpointercancel={laserUp}
          {@attach scrolls}
        ></div>
      {/if}
      <LaserLayer bind:this={laser} {view} />

      {#if styling && !readonly}
        <div
          class="absolute end-2 top-2 z-10 space-y-2 rounded-lg border border-gray-300 bg-white p-2 text-sm text-gray-800 shadow-lg dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
          dir="auto"
        >
          <div class="flex gap-1" role="group" aria-label={$LL.diagramCanvasBackground()}>
            {#each backgrounds as [value, label] (value)}
              <button
                type="button"
                class="h-7 w-7 rounded-md border {(data.background ?? '') === value
                  ? 'outline outline-2 outline-offset-1 outline-blue-500'
                  : 'border-gray-300 dark:border-gray-600'}"
                style:background-color={canvasColors[theme][value]}
                title={label}
                aria-label={label}
                aria-pressed={(data.background ?? '') === value}
                onclick={() => setCanvas({ background: value })}
              ></button>
            {/each}
          </div>
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramGrid()}</span>
            <select
              class={fieldClass}
              value={data.grid ?? ''}
              onchange={event => setCanvas({ grid: event.currentTarget.value })}
            >
              {#each grids as [value, label] (value)}
                <option {value}>{label}</option>
              {/each}
            </select>
          </label>
          {#if data.grid !== 'none'}
            <div class="flex gap-1" role="group" aria-label={$LL.diagramGridColor()}>
              {#each gridColors as [value, label] (value)}
                <button
                  type="button"
                  class="h-7 w-7 rounded-full border {(data.gridColor ?? '') === value
                    ? 'outline outline-2 outline-offset-1 outline-blue-500'
                    : 'border-gray-300 dark:border-gray-600'}"
                  style:background-color={GRID_COLORS[theme][value]}
                  title={label}
                  aria-label="{$LL.diagramGridColor()}: {label}"
                  aria-pressed={(data.gridColor ?? '') === value}
                  onclick={() => setCanvas({ gridColor: value })}
                ></button>
              {/each}
            </div>
          {/if}
        </div>
      {/if}

      {#if leader}
        <FollowingBanner name={leader.name} color={leader.color} onStop={onUnfollow} testid="diagram-following" />
      {/if}

      {#if editingItem && inlineBox}
        <textarea
          bind:this={inline}
          class="absolute resize-none rounded border-2 border-blue-500 bg-white p-1 text-center text-sm text-gray-900 shadow dark:bg-gray-900 dark:text-white"
          style:left="{inlineBox.left}px"
          style:top="{inlineBox.top}px"
          style:width="{inlineBox.width}px"
          style:height="{inlineBox.height}px"
          aria-label={$LL.diagramLabel()}
          maxlength="2000"
          data-testid="diagram-inline-text"
          value={editingItem.text}
          onblur={() => finishText()}
          onkeydown={textKeys}
        ></textarea>
      {/if}

      {#if menu}
        <!-- svelte-ignore a11y_interactive_supports_focus -->
        <div
          class="absolute z-10 w-48 rounded border border-gray-300 bg-white py-1 text-sm text-gray-800 shadow-lg dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
          style:left="{menu.x}px"
          style:top="{menu.y}px"
          role="menu"
          dir="auto"
          data-diagram-menu
          onkeydown={event => {
            if (event.key === 'Escape') {
              menu = null;
              svg.focus();
            }
          }}
        >
          {#each [{ name: $LL.diagramEditText(), run: () => single && editText(single.id), off: !single || someLocked }, { name: $LL.diagramDuplicate(), run: () => duplicate(), off: !chosenNodes.length }, { name: $LL.diagramCopy(), run: copySelected, off: !chosenNodes.length }, { name: $LL.diagramPaste(), run: () => void pasteFromMenu(), off: false }, { name: $LL.diagramGroup(), run: group, off: chosenNodes.length < 2 }, { name: $LL.diagramUngroup(), run: ungroup, off: !grouped }, { name: $LL.diagramNumberSteps(), run: toggleSteps, off: !chosenNodes.length }, ...(onArrange ? [{ name: $LL.diagramTidy(), run: () => onArrange(chosenIds()), off: data.nodes.length < 2 }] : []), { name: $LL.diagramToFront(), run: () => commit(restack(data, selected, 'front')), off: !chosenNodes.length }, { name: $LL.diagramToBack(), run: () => commit(restack(data, selected, 'back')), off: !chosenNodes.length }, ...(onComment ? [{ name: $LL.diagramComment(), run: () => single && onComment(single.id), off: !single }] : []), { name: allLocked ? $LL.diagramUnlock() : $LL.diagramLock(), run: toggleLock, off: !chosen.length }, { name: $LL.diagramDeleteSelected(), run: deleteSelected, off: !canDelete }] as item (item.name)}
            <button
              type="button"
              role="menuitem"
              class={menuClass}
              disabled={item.off}
              onclick={() => {
                menu = null;
                item.run();
              }}
            >
              {item.name}
            </button>
          {/each}
        </div>
      {/if}

      {#if !readonly}
        <p class="pointer-events-none absolute bottom-1 start-2 text-xs text-gray-500 dark:text-gray-400" dir="auto">
          {$LL.diagramHint()}
        </p>
      {/if}
    </div>

    {#if !readonly && !hideProperties && chosen.length}
      <div
        class="w-56 shrink-0 space-y-3 overflow-y-auto border-s border-gray-300 p-3 text-sm text-gray-700 dark:border-gray-700 dark:text-gray-200"
        role="group"
        aria-label={$LL.diagramProperties()}
        dir="auto"
      >
        {#if someLocked}
          <div class="space-y-1" data-testid="diagram-locked-note">
            <p class="flex items-center gap-2 font-semibold">
              <Lock class="h-4 w-4 shrink-0" aria-hidden="true" />
              {allLocked ? $LL.diagramLocked() : $LL.diagramSomeLocked()}
            </p>
            {#if allLocked}
              <button type="button" class="text-blue-600 hover:underline dark:text-sky-400" onclick={toggleLock}>
                {$LL.diagramUnlock()}
              </button>
            {/if}
          </div>
        {/if}
        <!-- nothing locked can be changed, so there is nothing to show for it -->
        {#if !allLocked}
        {#if chosenNodes.length > 1}
          <div class="flex flex-wrap" role="group" aria-label={$LL.diagramAlign()} dir="ltr">
            {@render tool($LL.diagramAlignLeft(), AlignStartVertical, () => arrange('left'))}
            {@render tool($LL.diagramAlignCenter(), AlignCenterVertical, () => arrange('center'))}
            {@render tool($LL.diagramAlignRight(), AlignEndVertical, () => arrange('right'))}
            {@render tool($LL.diagramAlignTop(), AlignStartHorizontal, () => arrange('top'))}
            {@render tool($LL.diagramAlignMiddle(), AlignCenterHorizontal, () => arrange('middle'))}
            {@render tool($LL.diagramAlignBottom(), AlignEndHorizontal, () => arrange('bottom'))}
            {@render tool(
              $LL.diagramDistributeAcross(),
              AlignHorizontalDistributeCenter,
              () => commit(distribute(data, selected, 'x')),
              chosenNodes.length < 3,
            )}
            {@render tool(
              $LL.diagramDistributeDown(),
              AlignVerticalDistributeCenter,
              () => commit(distribute(data, selected, 'y')),
              chosenNodes.length < 3,
            )}
          </div>
        {/if}
        {#if single}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramLabel()}</span>
            <textarea
              bind:this={textField}
              class={fieldClass}
              rows="3"
              maxlength="2000"
              value={single.text}
              data-testid="diagram-label"
              onchange={event => setLabel(single.id, event.currentTarget.value)}
            ></textarea>
          </label>
        {/if}
        {#if oneNode?.type === 'table'}
          <button
            type="button"
            class="text-blue-600 hover:underline dark:text-sky-400"
            data-testid="diagram-table-edit"
            onclick={() => (tabled = oneNode.id)}
          >
            {$LL.diagramTableEdit()}
          </button>
        {/if}
        {#if oneNode && isC4(oneNode.type) && oneNode.type !== 'c4Person' && oneNode.type !== 'c4System'}
          <label class="block">
            <span class="mb-1 block font-semibold">
              {oneNode.type === 'c4Boundary' ? $LL.diagramBoundaryType() : $LL.diagramTechnology()}
            </span>
            <input
              class={fieldClass}
              maxlength="200"
              value={oneNode.tech ?? ''}
              data-testid="diagram-tech"
              onchange={event => updateNode({ tech: event.currentTarget.value || undefined })}
            />
          </label>
        {/if}
        {#if oneNode && isC4(oneNode.type) && oneNode.type !== 'c4Boundary'}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramDescription()}</span>
            <textarea
              class={fieldClass}
              rows="3"
              maxlength="200"
              value={oneNode.caption ?? ''}
              data-testid="diagram-element-description"
              onchange={event => updateNode({ caption: event.currentTarget.value || undefined })}></textarea>
          </label>
        {/if}
        {#if oneEdge}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramTechnology()}</span>
            <input
              class={fieldClass}
              maxlength="200"
              value={oneEdge.tech ?? ''}
              data-testid="diagram-edge-tech"
              onchange={event => updateEdge({ tech: event.currentTarget.value || undefined })}
            />
          </label>
        {/if}
        {#if oneNode?.type === 'card'}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramCaption()}</span>
            <input
              class={fieldClass}
              maxlength="200"
              value={oneNode.caption ?? ''}
              data-testid="diagram-caption"
              onchange={event => updateNode({ caption: event.currentTarget.value || undefined })}
            />
          </label>
        {/if}
        {#if oneNode}
          <label class="flex items-center justify-between gap-2">
            <span class="font-semibold">{$LL.diagramStep()}</span>
            <input
              type="number"
              min="0"
              max="999"
              class="w-20 rounded border border-gray-300 bg-white p-1 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
              value={oneNode.step ?? ''}
              data-testid="diagram-step"
              onchange={event => {
                const value = Math.min(999, Math.max(0, Math.round(event.currentTarget.valueAsNumber || 0)));
                updateNode({ step: value || undefined });
              }}
            />
          </label>
          {#if linkSection}
            {@render linkSection(oneNode.link, link => updateNode({ link }))}
          {/if}
        {/if}

        {#if chosen[0]}
          {@const size = chosen[0].fontSize ?? FONT_SIZE}
        <div class="flex items-center gap-1">
          <span class="me-auto font-semibold">{$LL.diagramTextSize()}</span>
          {@render tool($LL.diagramTextSmaller(), AArrowDown, () =>
            restyle(item => ({ fontSize: stepFontSize(item.fontSize, -1) })),
          )}
          <span class="w-6 text-center" data-testid="diagram-text-size">{size}</span>
          {@render tool($LL.diagramTextLarger(), AArrowUp, () =>
            restyle(item => ({ fontSize: stepFontSize(item.fontSize, 1) })),
          )}
        </div>
        {@render swatches(
          $LL.diagramTextColor(),
          chosen.every(item => (item.textColor ?? 'default') === (chosen[0].textColor ?? 'default'))
            ? (chosen[0].textColor ?? 'default')
            : 'mixed',
          color => inkColor(color, theme),
          textColor => restyle(() => ({ textColor })),
        )}
        {/if}
        {#if chosenNodes.length}
          {@render swatches(
            $LL.diagramColor(),
            chosenNodes.every(n => n.color === chosenNodes[0].color) ? chosenNodes[0].color : 'mixed',
            color => swatch(color, theme).fill,
            color => updateNode({ color }),
          )}
          {@render swatches(
            $LL.diagramBorderColor(),
            chosenNodes.every(n => n.strokeColor === chosenNodes[0].strokeColor)
              ? (chosenNodes[0].strokeColor ?? 'default')
              : 'mixed',
            color => lineColor(color, theme),
            // the usual border is that of the shape's color
            color => updateNode({ strokeColor: color === 'default' ? undefined : color }),
          )}
        {/if}
        {#if chosenEdges.length}
          {@const edge = chosenEdges[0]}
          {@const [startHead, endHead] = edgeHeads(edge)}
          {@const heads = headKinds.map(kind => [kind, headName($LL, kind)] as [string, string])}
          {@const ends = [['', $LL.diagramSideAuto()], ...sides.map(side => [side, sideName($LL, side)])] as [string, string][]}
          {@render swatches(
            $LL.diagramLineColor(),
            chosenEdges.every(e => (e.color ?? 'default') === (edge.color ?? 'default'))
              ? (edge.color ?? 'default')
              : 'mixed',
            color => lineColor(color, theme),
            color => updateEdge({ color }),
          )}
          {@render choice(
            $LL.diagramLine(),
            edge.route,
            [
              ['elbow', $LL.diagramElbow()],
              ['straight', $LL.diagramStraight()],
            ],
            route => updateEdge({ route: route as DiagramEdge['route'] }),
          )}
          {@render choice($LL.diagramStartHead(), startHead, heads, value =>
            updateEdge({ startHead: value as DiagramHead }),
          )}
          {@render choice($LL.diagramEndHead(), endHead, heads, value => updateEdge({ endHead: value as DiagramHead }))}
          {@render choice($LL.diagramStartSide(), edge.fromSide ?? '', ends, value =>
            updateEdge({ fromSide: (value || undefined) as DiagramSide | undefined }),
          )}
          {@render choice($LL.diagramEndSide(), edge.toSide ?? '', ends, value =>
            updateEdge({ toSide: (value || undefined) as DiagramSide | undefined }),
          )}
          <label class="flex items-center gap-2">
            <input
              type="checkbox"
              checked={edge.dashed}
              onchange={event => updateEdge({ dashed: event.currentTarget.checked })}
            />
            {$LL.diagramDashed()}
          </label>
          {#if oneEdge}
            <div class="flex flex-wrap gap-3 text-blue-600 dark:text-sky-400">
              <button type="button" class="hover:underline" onclick={() => reverse(oneEdge)}>
                {$LL.diagramReverse()}
              </button>
              {#if oneEdge.points?.length}
                <button type="button" class="hover:underline" onclick={() => updateEdge({ points: undefined })}>
                  {$LL.diagramRemoveBends()}
                </button>
              {/if}
            </div>
          {/if}
        {/if}
        {/if}
      </div>
    {/if}
  </div>
</div>

<!-- someone else may have removed or locked it meanwhile -->
{#if tabled && !readonly && data.nodes.some(n => n.id === tabled && !n.locked)}
  <DiagramTableEditor {data} id={tabled} onSave={(name, columns, constraints) => saveTable(tabled!, name, columns, constraints)} onClose={() => (tabled = null)} />
{/if}

<!-- over the tag of a shape linked to a diagram, to follow it by -->
{#snippet diagramLinkTarget(node: DiagramNode)}
  {@const tag = linkTag(node)}
  {@const gone = diagrams && !diagrams.has(node.link!.id)}
  {@const follow = () => onOpenDiagram!(node.link!.id)}
  <g
    class={gone ? 'cursor-not-allowed' : 'cursor-pointer'}
    role="link"
    tabindex="0"
    aria-label={gone
      ? $LL.diagramLinkedUnavailable({ name: node.link!.label })
      : $LL.diagramOpenLinked({ name: node.link!.label })}
    data-testid="diagram-open-linked"
    onpointerdown={event => {
      event.stopPropagation();
      if (event.button === 0) follow();
    }}
    onkeydown={event => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      event.stopPropagation();
      follow();
    }}
  >
    <rect x={node.x + tag.x} y={node.y + tag.y} width={tag.width} height={tag.height} rx="9" fill="transparent" />
    {#if gone}
      <path d="M{node.x + tag.x + 6} {node.y + node.h}h{tag.width - 12}" stroke="#dc2626" stroke-width="2" />
    {/if}
  </g>
{/snippet}

{#snippet commentBadge(id: string, x: number, y: number)}
  {@const count = commented!.get(id)!}
  <g
    transform="translate({x} {y}) scale({1 / view.zoom})"
    class="cursor-pointer"
    role="button"
    tabindex="0"
    aria-label={$LL.diagramShapeComments({ count })}
    data-testid="diagram-comment-marker"
    onpointerdown={event => {
      event.stopPropagation();
      if (event.button !== 0) return;
      select([id]);
      onComment?.(id);
    }}
    onkeydown={event => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      event.stopPropagation();
      select([id]);
      onComment?.(id);
    }}
  >
    <circle r="10" fill="#f59e0b" stroke="#ffffff" stroke-width="1.5" />
    <text text-anchor="middle" dominant-baseline="central" font-size="11" font-weight="700" fill="#111827">{count}</text>
  </g>
{/snippet}

{#snippet lockBadge(x: number, y: number)}
  <g transform="translate({x} {y}) scale({1 / view.zoom})" pointer-events="none" data-testid="diagram-locked">
    <circle r="9" fill="#4b5563" stroke="#ffffff" />
    <path d="M-2.5 -1V-2.5a2.5 2.5 0 0 1 5 0V-1" fill="none" stroke="#ffffff" stroke-width="1.5" />
    <rect x="-4" y="-1" width="8" height="6" rx="1" fill="#ffffff" />
  </g>
{/snippet}

{#snippet shape(node: DiagramNode)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <g
    class={readonly ? '' : 'cursor-move'}
    data-testid="diagram-node-{node.type}"
    onpointerdown={event => pressItem(event, node.id)}
    data-id={node.id}
    oncontextmenu={event => openMenu(event, node.id)}
  >
    {#if node.type === 'group' || node.type === 'c4Boundary'}
      <!-- a boundary is taken hold of by its title or its edge, leaving what is inside to be worked on -->
      <rect x={node.x} y={node.y} width={node.w} height={node.type === 'group' ? 36 : 48} fill="transparent" />
      <rect x={node.x} y={node.y} width={node.w} height={node.h} fill="none" stroke="transparent" stroke-width="14" />
    {/if}
    {@html nodeMarkup(node, theme, images, paper)}
  </g>
{/snippet}
