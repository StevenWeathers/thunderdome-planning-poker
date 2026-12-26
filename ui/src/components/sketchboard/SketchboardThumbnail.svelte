<script lang="ts">
  // a small picture of a board, fetched and drawn once it is scrolled to
  import { onMount } from 'svelte';
  import { bounds, boxOf } from './sketchModel';
  import { picture } from './sketchImages';
  import { AppConfig } from '../../config';
  import { canvasColors, drawScene, roughFor, themes } from './sketchRender';

  import type { CanvasColor } from '../../types/sketchboard';
  import type { ApiClient } from '../../types/apiclient';
  import type { SketchElement } from './sketchModel';

  interface Props {
    xfetch: ApiClient;
    /** the API path of the board */
    path: string;
    background?: CanvasColor;
    /** what to draw, for a board as it was. Left out, the board is read */
    elements?: SketchElement[];
    label?: string;
    class?: string;
    /** elements to outline, each in a color */
    outlines?: { id: string; color: string }[];
    /** what to fit into view, so that two pictures line up. Left out, what is drawn */
    frame?: SketchElement[];
  }

  let {
    xfetch,
    path,
    background = '',
    elements,
    label,
    class: size = 'h-40',
    outlines = [],
    frame,
  }: Props = $props();

  let canvas: HTMLCanvasElement;

  function draw(elements: SketchElement[]) {
    const framed = frame?.length ? frame : elements;
    if (!canvas || !framed.length) return;
    const byId = new Map(elements.map(el => [el.id, el]));
    const framedById = new Map(framed.map(el => [el.id, el]));
    const box = boxOf(
      framed.flatMap(el => {
        const b = bounds(el, framedById);
        return [b, { x: b.x + b.w, y: b.y + b.h }];
      }),
    );
    const width = canvas.clientWidth || 300;
    const height = canvas.clientHeight || 160;
    const ratio = window.devicePixelRatio || 1;
    canvas.width = width * ratio;
    canvas.height = height * ratio;
    const zoom = Math.min(1, (width - 16) / Math.max(box.w, 1), (height - 16) / Math.max(box.h, 1));
    const view = { x: (width - box.w * zoom) / 2 - box.x * zoom, y: (height - box.h * zoom) / 2 - box.y * zoom, zoom };
    const mode = document.documentElement.classList.contains('dark') ? 'dark' : 'light';
    const theme = {
      ...themes[mode],
      background: canvasColors[mode][background],
      // drawn again as each picture arrives
      picture: (id: string) => picture(`${AppConfig.PathPrefix}${path}/images/${id}`, () => draw(elements)),
    };
    canvas.style.backgroundColor = theme.background;
    drawScene(canvas, roughFor(canvas), elements, byId, view, theme, ratio);
    const context = canvas.getContext('2d');
    if (!context) return;
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    context.lineWidth = 2;
    for (const outline of outlines) {
      const el = byId.get(outline.id);
      if (!el) continue;
      const b = bounds(el, byId);
      context.strokeStyle = outline.color;
      context.strokeRect(view.x + b.x * zoom - 4, view.y + b.y * zoom - 4, b.w * zoom + 8, b.h * zoom + 8);
    }
  }

  $effect(() => {
    if (!elements) return;
    // a board that was empty then is drawn empty
    canvas.getContext('2d')?.clearRect(0, 0, canvas.width, canvas.height);
    draw(elements);
  });

  onMount(() => {
    if (elements) return;
    const seen = new IntersectionObserver(entries => {
      if (!entries.some(entry => entry.isIntersecting)) return;
      seen.disconnect();
      xfetch(`${path}?preview=true`)
        .then(res => res.json())
        .then(result => draw(result.data.elements ?? []))
        // the card still names the board without its picture
        .catch(() => {});
    });
    seen.observe(canvas);
    return () => seen.disconnect();
  });
</script>

<canvas
  bind:this={canvas}
  class="{size} w-full bg-white dark:bg-gray-900"
  aria-hidden={label ? undefined : true}
  role={label ? 'img' : undefined}
  aria-label={label}
></canvas>
