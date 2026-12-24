<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import {
    AArrowDown,
    AArrowUp,
    BringToFront,
    Copy,
    Maximize,
    Redo2,
    SendToBack,
    Spline,
    Trash2,
    Undo2,
    ZoomIn,
    ZoomOut,
  } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import {
    addNode,
    connect,
    copyOf,
    handles,
    move,
    movingWith,
    paste,
    remove,
    resize,
    restack,
    snap,
    GRID,
    type Handle,
  } from './diagramEdit';
  import {
    bounds,
    defaultSize,
    edgeLabelMarkup,
    edgeMarkup,
    edgePoints,
    fitNode,
    inkColor,
    layers,
    lineColor,
    nodeColors,
    nodeMarkup,
    pointsPath,
    shapeGroups,
    stepFontSize,
    swatch,
    FONT_SIZE,
    type DiagramTheme,
  } from './diagramRender';
  import { shapeName, shapeMatches, colorName } from './diagramNames';
  import type { DiagramColor, DiagramData, DiagramEdge, DiagramNode, DiagramNodeType } from '../../types/diagram';

  interface Props {
    /** what the editor starts with, later changes come back through onChange */
    initial: DiagramData;
    readonly?: boolean;
    onChange?: (data: DiagramData) => void;
  }

  let { initial, readonly = false, onChange = () => {} }: Props = $props();

  const HISTORY = 100;

  let data = $state.raw<DiagramData>(untrack(() => initial));
  let past = $state.raw<DiagramData[]>([]);
  let future = $state.raw<DiagramData[]>([]);
  let selected = $state.raw<ReadonlySet<string>>(new Set());
  let clipboard: DiagramData | null = null;
  let view = $state({ x: 40, y: 40, zoom: 1 });
  let width = $state(0);
  let height = $state(0);
  let theme = $state<DiagramTheme>('light');
  let svg: SVGSVGElement;
  let textField = $state<HTMLTextAreaElement>();

  type Gesture =
    | { kind: 'move'; x: number; y: number; before: DiagramData; ids: Set<string> }
    | { kind: 'resize'; x: number; y: number; before: DiagramData; id: string; handle: Handle }
    | { kind: 'connect'; from: string; x: number; y: number }
    | { kind: 'marquee'; x: number; y: number; toX: number; toY: number }
    | { kind: 'pan'; x: number; y: number; viewX: number; viewY: number };
  let gesture = $state.raw<Gesture | null>(null);

  const byId = $derived(new Map(data.nodes.map(node => [node.id, node])));
  const stacked = $derived(layers(data));
  const chosenNodes = $derived(data.nodes.filter(node => selected.has(node.id)));
  const chosenEdges = $derived(data.edges.filter(edge => selected.has(edge.id)));
  const single = $derived(selected.size === 1 ? (chosenNodes[0] ?? chosenEdges[0] ?? null) : null);

  let search = $state('');
  const found = $derived(
    shapeGroups
      .map(group => ({
        ...group,
        types: search.trim() ? group.types.filter(type => shapeMatches($LL, type, search)) : group.types,
      }))
      .filter(group => group.types.length),
  );
  // what the text controls act on
  const chosen = $derived([...chosenNodes, ...chosenEdges]);

  /** records a change so that it can be undone */
  function commit(next: DiagramData, before: DiagramData = data) {
    if (readonly) return;
    if (next === before) {
      data = next;
      return;
    }
    past = [...past.slice(-HISTORY + 1), before];
    future = [];
    data = next;
    onChange(next);
  }

  /** replaces the whole drawing, such as with an earlier version, which can be undone like any change */
  export function replace(next: DiagramData) {
    selected = new Set();
    commit(next);
    void tick().then(fit);
  }

  function step(from: 'past' | 'future') {
    const stack = from === 'past' ? past : future;
    if (!stack.length || readonly) return;
    const next = stack[stack.length - 1];
    if (from === 'past') {
      past = past.slice(0, -1);
      future = [...future, data];
    } else {
      future = future.slice(0, -1);
      past = [...past, data];
    }
    data = next;
    selected = new Set([...selected].filter(id => [...next.nodes, ...next.edges].some(item => item.id === id)));
    onChange(next);
  }

  const toWorld = (clientX: number, clientY: number) => {
    const box = svg.getBoundingClientRect();
    return { x: (clientX - box.left - view.x) / view.zoom, y: (clientY - box.top - view.y) / view.zoom };
  };

  const nodeAt = (x: number, y: number) =>
    [...stacked.groups, ...stacked.shapes].findLast(n => x >= n.x && x <= n.x + n.w && y >= n.y && y <= n.y + n.h);

  function add(type: DiagramNodeType, at?: { x: number; y: number }) {
    const center = at ?? { x: (width / 2 - view.x) / view.zoom, y: (height / 2 - view.y) / view.zoom };
    const added = addNode(data, type, center.x, center.y, type === 'user' ? '' : shapeName($LL, type));
    commit(added.data);
    selected = new Set([added.id]);
  }

  function deleteSelected() {
    if (!selected.size || readonly) return;
    commit(remove(data, selected));
    selected = new Set();
  }

  function duplicate(source: DiagramData = copyOf(data, selected)) {
    if (!source.nodes.length || readonly) return;
    const pasted = paste(data, source);
    commit(pasted.data);
    selected = new Set(pasted.ids);
  }

  function connectSelected() {
    const [from, to] = [...selected].filter(id => byId.has(id));
    const made = connect(data, from, to);
    if (made.id) {
      commit(made.data);
      selected = new Set([made.id]);
    }
  }

  function updateNode(patch: Partial<DiagramNode>) {
    commit({ ...data, nodes: data.nodes.map(n => (selected.has(n.id) ? { ...n, ...patch } : n)) });
  }

  function updateEdge(patch: Partial<DiagramEdge>) {
    commit({ ...data, edges: data.edges.map(e => (selected.has(e.id) ? { ...e, ...patch } : e)) });
  }

  /** changes how labels look, making shapes larger where the label no longer fits */
  function restyle(change: (item: DiagramNode | DiagramEdge) => { fontSize?: number; textColor?: DiagramColor }) {
    commit({
      nodes: data.nodes.map(n => (selected.has(n.id) ? fitNode({ ...n, ...change(n) }) : n)),
      edges: data.edges.map(e => (selected.has(e.id) ? { ...e, ...change(e) } : e)),
    });
  }

  function setLabel(item: DiagramNode | DiagramEdge, text: string) {
    if ('from' in item) updateEdge({ text });
    else commit({ ...data, nodes: data.nodes.map(n => (n.id === item.id ? fitNode({ ...n, text }) : n)) });
  }

  function reverse(id: string) {
    commit({ ...data, edges: data.edges.map(e => (e.id === id ? { ...e, from: e.to, to: e.from } : e)) });
  }

  function start(event: PointerEvent, next: Gesture) {
    gesture = next;
    svg.setPointerCapture(event.pointerId);
    event.stopPropagation();
  }

  function pressCanvas(event: PointerEvent) {
    svg.focus({ preventScroll: true });
    if (event.button === 1 || (event.button === 0 && !event.shiftKey)) {
      selected = new Set();
      start(event, { kind: 'pan', x: event.clientX, y: event.clientY, viewX: view.x, viewY: view.y });
    } else if (event.button === 0) {
      const at = toWorld(event.clientX, event.clientY);
      start(event, { kind: 'marquee', x: at.x, y: at.y, toX: at.x, toY: at.y });
    }
  }

  function pressItem(event: PointerEvent, id: string) {
    if (event.button !== 0) return;
    svg.focus({ preventScroll: true });
    if (event.shiftKey) {
      const next = new Set(selected);
      if (!next.delete(id)) next.add(id);
      selected = next;
      event.stopPropagation();
      return;
    }
    if (!selected.has(id)) selected = new Set([id]);
    const at = toWorld(event.clientX, event.clientY);
    if (!readonly && byId.has(id)) {
      start(event, { kind: 'move', x: at.x, y: at.y, before: data, ids: movingWith(data, selected) });
    } else {
      event.stopPropagation();
    }
  }

  function drag(event: PointerEvent) {
    const g = gesture;
    if (!g) return;
    if (g.kind === 'pan') {
      view = { ...view, x: g.viewX + event.clientX - g.x, y: g.viewY + event.clientY - g.y };
      return;
    }
    const at = toWorld(event.clientX, event.clientY);
    if (g.kind === 'move') {
      data = move(g.before, g.ids, snap(at.x - g.x), snap(at.y - g.y));
    } else if (g.kind === 'resize') {
      data = {
        ...g.before,
        nodes: g.before.nodes.map(n => (n.id === g.id ? resize(n, g.handle, at.x - g.x, at.y - g.y) : n)),
      };
    } else if (g.kind === 'connect') {
      gesture = { ...g, x: at.x, y: at.y };
    } else {
      gesture = { ...g, toX: at.x, toY: at.y };
    }
  }

  function release() {
    const g = gesture;
    gesture = null;
    if (!g) return;
    if (g.kind === 'move' || g.kind === 'resize') {
      // a click that moved nothing is not a change
      const moved = data.nodes.some((n, i) => {
        const was = g.before.nodes[i];
        return n.x !== was.x || n.y !== was.y || n.w !== was.w || n.h !== was.h;
      });
      if (moved) commit(data, g.before);
      else data = g.before;
    } else if (g.kind === 'connect') {
      const target = nodeAt(g.x, g.y);
      if (target) {
        const made = connect(data, g.from, target.id);
        if (made.id) {
          commit(made.data);
          selected = new Set([made.id]);
        }
      }
    } else if (g.kind === 'marquee') {
      const [left, right] = [Math.min(g.x, g.toX), Math.max(g.x, g.toX)];
      const [top, bottom] = [Math.min(g.y, g.toY), Math.max(g.y, g.toY)];
      selected = new Set(
        data.nodes.filter(n => n.x >= left && n.y >= top && n.x + n.w <= right && n.y + n.h <= bottom).map(n => n.id),
      );
    }
  }

  function zoomAt(factor: number, x = width / 2, y = height / 2) {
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
    if (event.ctrlKey || event.metaKey) {
      const box = svg.getBoundingClientRect();
      zoomAt(Math.exp(-event.deltaY * 0.005), event.clientX - box.left, event.clientY - box.top);
    } else {
      view = { ...view, x: view.x - event.deltaX, y: view.y - event.deltaY };
    }
  }

  /** selects the next or previous shape or connector, for those without a pointer */
  function cycle(by: 1 | -1) {
    const ids = [...data.nodes, ...data.edges].map(item => item.id);
    if (!ids.length) return;
    const at = ids.findIndex(id => selected.has(id));
    selected = new Set([ids[at < 0 ? (by > 0 ? 0 : ids.length - 1) : (at + by + ids.length) % ids.length]]);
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
    if (command && key === 'a') selected = new Set([...data.nodes, ...data.edges].map(item => item.id));
    else if (command && key === 'c') clipboard = copyOf(data, selected);
    else if (command && key === 'v' && clipboard) duplicate(clipboard);
    else if (command && key === 'd') duplicate();
    else if (command && key === 'z') step(event.shiftKey ? 'future' : 'past');
    else if (command && key === 'y') step('future');
    else if (key === 'delete' || key === 'backspace') deleteSelected();
    else if (key === 'escape') selected = new Set();
    else if (key === 'pagedown' || key === 'pageup') cycle(key === 'pagedown' ? 1 : -1);
    else if (key === 'enter' && single) textField?.focus();
    else if (nudge[key] && chosenNodes.length && !readonly) {
      const by = event.shiftKey ? 1 : GRID;
      commit(move(data, movingWith(data, selected), nudge[key][0] * by, nudge[key][1] * by));
    } else return;
    event.preventDefault();
    event.stopPropagation();
  }

  function dropShape(event: DragEvent) {
    const type = event.dataTransfer?.getData('text/x-diagram-shape') as DiagramNodeType;
    if (!type || readonly) return;
    event.preventDefault();
    add(type, toWorld(event.clientX, event.clientY));
  }

  async function editText(id: string) {
    selected = new Set([id]);
    await tick();
    textField?.focus();
    textField?.select();
  }

  onMount(() => {
    const read = () => (theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light');
    read();
    const observer = new MutationObserver(read);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
    // not passive, so that zooming the drawing doesn't zoom the page
    svg.addEventListener('wheel', wheel, { passive: false });
    void tick().then(fit);

    return () => {
      observer.disconnect();
      svg.removeEventListener('wheel', wheel);
    };
  });

  const toolClass =
    'rounded p-2 text-gray-700 hover:bg-gray-200 disabled:opacity-40 disabled:hover:bg-transparent dark:text-gray-200 dark:hover:bg-gray-700';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white p-2 text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

{#snippet swatches(legend: string, value: DiagramColor | 'mixed', paint: (color: DiagramColor) => string, pick: (color: DiagramColor) => void)}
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
  </fieldset>
{/snippet}

{#snippet tool(label: string, Icon: typeof Undo2, action: () => void, disabled = false)}
  <button type="button" class={toolClass} title={label} aria-label={label} onclick={action} {disabled}>
    <Icon class="h-5 w-5" aria-hidden="true" />
  </button>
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
      {@render tool($LL.diagramDeleteSelected(), Trash2, deleteSelected, !selected.size)}
    {/if}
    <span class="ms-auto"></span>
    {@render tool($LL.diagramZoomOut(), ZoomOut, () => zoomAt(1 / 1.2))}
    <span class="w-12 text-center text-sm text-gray-600 dark:text-gray-400">{Math.round(view.zoom * 100)}%</span>
    {@render tool($LL.diagramZoomIn(), ZoomIn, () => zoomAt(1.2))}
    {@render tool($LL.diagramFit(), Maximize, fit)}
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
        {#each found as group (group.id)}
          <h3 class="mb-1 mt-2 text-xs font-semibold uppercase text-gray-500 dark:text-gray-400">
            {group.id === 'basic'
              ? $LL.diagramBasic()
              : group.id === 'software'
                ? $LL.diagramSoftware()
                : $LL.diagramInfrastructure()}
          </h3>
          <div class="grid grid-cols-2 gap-1">
            {#each group.types as type (type)}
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
                <svg viewBox="-4 -4 {w + 8} {h + 8}" class="h-full w-full [&_*]:[vector-effect:non-scaling-stroke]" aria-hidden="true">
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

    <div class="relative min-w-0 flex-1" bind:clientWidth={width} bind:clientHeight={height}>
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
        onkeydown={keydown}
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
            <circle cx="1" cy="1" r="1" class="fill-gray-300 dark:fill-gray-700" />
          </pattern>
        </defs>
        <rect width="100%" height="100%" fill="url(#diagram-grid)" />

        <g transform="translate({view.x} {view.y}) scale({view.zoom})">
          {#each stacked.groups as node (node.id)}
            {@render shape(node)}
          {/each}
          {#each data.edges as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to}
              {@const path = pointsPath(edgePoints(edge, from, to))}
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <g
                data-testid="diagram-edge"
                onpointerdown={event => pressItem(event, edge.id)}
                ondblclick={() => editText(edge.id)}
              >
                {#if selected.has(edge.id)}
                  <path d={path} fill="none" stroke="#3b82f6" stroke-width="7" stroke-opacity="0.45" />
                {/if}
                <path d={path} fill="none" stroke="transparent" stroke-width="14" />
                {@html edgeMarkup(edge, from, to, theme)}
              </g>
            {/if}
          {/each}
          {#each stacked.shapes as node (node.id)}
            {@render shape(node)}
          {/each}
          {#each data.edges as edge (edge.id)}
            {@const from = byId.get(edge.from)}
            {@const to = byId.get(edge.to)}
            {#if from && to && edge.text}
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <g onpointerdown={event => pressItem(event, edge.id)} ondblclick={() => editText(edge.id)}>
                {@html edgeLabelMarkup(edge, from, to, theme)}
              </g>
            {/if}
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
              {#if selected.size === 1}
                {#each
                  [
                    [node.w / 2, -14],
                    [node.w + 14, node.h / 2],
                    [node.w / 2, node.h + 14],
                    [-14, node.h / 2],
                  ] as [px, py], i (i)
                }
                  <!-- svelte-ignore a11y_no_static_element_interactions -->
                  <circle
                    cx={node.x + px}
                    cy={node.y + py}
                    r={6 / view.zoom}
                    fill="#ffffff"
                    stroke="#3b82f6"
                    stroke-width={2 / view.zoom}
                    class="cursor-crosshair"
                    data-testid="diagram-port"
                    onpointerdown={event =>
                      start(event, { kind: 'connect', from: node.id, x: node.x + px, y: node.y + py })
                    }
                  />
                {/each}
                {#each handles as handle (`${handle.x} ${handle.y}`)}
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
                      start(event, { kind: 'resize', x: at.x, y: at.y, before: data, id: node.id, handle });
                    }}
                  />
                {/each}
              {/if}
            {/each}
          {/if}
          {#if gesture?.kind === 'connect' && byId.get(gesture.from)}
            {@const from = byId.get(gesture.from)!}
            <line
              x1={from.x + from.w / 2}
              y1={from.y + from.h / 2}
              x2={gesture.x}
              y2={gesture.y}
              stroke="#3b82f6"
              stroke-width="2"
              stroke-dasharray="6 4"
              pointer-events="none"
            />
          {/if}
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
      </svg>
      {#if !readonly}
        <p class="pointer-events-none absolute bottom-1 start-2 text-xs text-gray-500 dark:text-gray-400" dir="auto">
          {$LL.diagramHint()}
        </p>
      {/if}
    </div>

    {#if !readonly && selected.size}
      <div
        class="w-56 shrink-0 space-y-3 overflow-y-auto border-s border-gray-300 p-3 text-sm text-gray-700 dark:border-gray-700 dark:text-gray-200"
        role="group"
        aria-label={$LL.diagramProperties()}
        dir="auto"
      >
        {#if single}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramLabel()}</span>
            <textarea
              bind:this={textField}
              class={fieldClass}
              rows="3"
              maxlength="500"
              value={single.text}
              data-testid="diagram-label"
              onchange={event => setLabel(single, event.currentTarget.value)}
            ></textarea>
          </label>
        {/if}
        {#if chosen.length}
          {@const size = chosen[0].fontSize ?? FONT_SIZE}
          <div class="flex items-center gap-1">
            <span class="me-auto font-semibold">{$LL.diagramTextSize()}</span>
            <button
              type="button"
              class={toolClass}
              aria-label={$LL.diagramTextSmaller()}
              title={$LL.diagramTextSmaller()}
              onclick={() => restyle(item => ({ fontSize: stepFontSize(item.fontSize, -1) }))}
            >
              <AArrowDown class="h-5 w-5" aria-hidden="true" />
            </button>
            <span class="w-6 text-center" data-testid="diagram-text-size">{size}</span>
            <button
              type="button"
              class={toolClass}
              aria-label={$LL.diagramTextLarger()}
              title={$LL.diagramTextLarger()}
              onclick={() => restyle(item => ({ fontSize: stepFontSize(item.fontSize, 1) }))}
            >
              <AArrowUp class="h-5 w-5" aria-hidden="true" />
            </button>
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
        {/if}
        {#if chosenEdges.length}
          {@render swatches(
            $LL.diagramLineColor(),
            chosenEdges.every(e => (e.color ?? 'default') === (chosenEdges[0].color ?? 'default'))
              ? (chosenEdges[0].color ?? 'default')
              : 'mixed',
            color => lineColor(color, theme),
            color => updateEdge({ color }),
          )}
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramLine()}</span>
            <select
              class={fieldClass}
              value={chosenEdges[0].route}
              onchange={event => updateEdge({ route: event.currentTarget.value as DiagramEdge['route'] })}
            >
              <option value="elbow">{$LL.diagramElbow()}</option>
              <option value="straight">{$LL.diagramStraight()}</option>
            </select>
          </label>
          <label class="block">
            <span class="mb-1 block font-semibold">{$LL.diagramArrows()}</span>
            <select
              class={fieldClass}
              value={chosenEdges[0].arrows}
              onchange={event => updateEdge({ arrows: event.currentTarget.value as DiagramEdge['arrows'] })}
            >
              <option value="end">{$LL.diagramArrowEnd()}</option>
              <option value="both">{$LL.diagramArrowBoth()}</option>
              <option value="none">{$LL.diagramArrowNone()}</option>
            </select>
          </label>
          <label class="flex items-center gap-2">
            <input
              type="checkbox"
              checked={chosenEdges[0].dashed}
              onchange={event => updateEdge({ dashed: event.currentTarget.checked })}
            />
            {$LL.diagramDashed()}
          </label>
          {#if single && 'from' in single}
            <button
              type="button"
              class="text-blue-600 hover:underline dark:text-sky-400"
              onclick={() => reverse(single.id)}
            >
              {$LL.diagramReverse()}
            </button>
          {/if}
        {/if}
      </div>
    {/if}
  </div>
</div>

{#snippet shape(node: DiagramNode)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <g
    class={readonly ? '' : 'cursor-move'}
    data-testid="diagram-node-{node.type}"
    onpointerdown={event => pressItem(event, node.id)}
    ondblclick={() => editText(node.id)}
  >
    {@html nodeMarkup(node, theme)}
  </g>
{/snippet}
