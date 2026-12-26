<script lang="ts">
  // the fading trails of laser pointers, drawn over a board. Nothing of them is kept.
  import { onMount } from 'svelte';
  import { getStroke } from 'perfect-freehand';

  interface Props {
    /** where the board is scrolled to and how close it is seen */
    view: { x: number; y: number; zoom: number };
  }

  let { view }: Props = $props();

  // how long a point is seen, and how many the trail is long at most
  const DECAY_MS = 1000;
  const DECAY_LENGTH = 50;
  const ease = (k: number) => 1 - (1 - Math.max(0, Math.min(1, k))) ** 4;

  let canvas: HTMLCanvasElement;
  let frame = 0;
  const trails = new Map<string, { color: string; points: { x: number; y: number; time: number }[] }>();

  /** adds to a trail, in board coordinates */
  export function add(key: string, color: string, points: { x: number; y: number }[]) {
    const time = performance.now();
    let trail = trails.get(key);
    if (!trail) trails.set(key, (trail = { color, points: [] }));
    trail.points.push(...points.map(point => ({ ...point, time })));
    frame ||= requestAnimationFrame(draw);
  }

  function draw() {
    frame = 0;
    const ratio = window.devicePixelRatio || 1;
    const [width, height] = [canvas.clientWidth * ratio, canvas.clientHeight * ratio];
    if (canvas.width !== width || canvas.height !== height) Object.assign(canvas, { width, height });
    const ctx = canvas.getContext('2d')!;
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    // as thick on screen however close the board is seen
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    const now = performance.now();
    for (const [key, trail] of trails) {
      trail.points = trail.points.filter(point => now - point.time < DECAY_MS).slice(-DECAY_LENGTH);
      if (!trail.points.length) {
        trails.delete(key);
        continue;
      }
      // thinner the older a point is, and the further back along the trail
      const last = trail.points.length - 1;
      const input = trail.points.map((point, i) => [
        view.x + point.x * view.zoom,
        view.y + point.y * view.zoom,
        Math.min(ease(1 - (now - point.time) / DECAY_MS), ease(1 - (last - i) / DECAY_LENGTH)),
      ]);
      const outline = getStroke(input, {
        size: 3.5,
        thinning: 1,
        smoothing: 0.5,
        streamline: 0.4,
        easing: k => k,
        simulatePressure: false,
        last: true,
      });
      ctx.fillStyle = trail.color;
      ctx.beginPath();
      outline.forEach(([x, y], i) => {
        const [nextX, nextY] = outline[(i + 1) % outline.length];
        if (i === 0) ctx.moveTo(x, y);
        ctx.quadraticCurveTo(x, y, (x + nextX) / 2, (y + nextY) / 2);
      });
      ctx.fill();
    }
    if (trails.size) frame = requestAnimationFrame(draw);
  }

  onMount(() => () => cancelAnimationFrame(frame));
</script>

<canvas
  bind:this={canvas}
  style:position="absolute"
  style:inset="0"
  style:width="100%"
  style:height="100%"
  style:pointer-events="none"
  aria-hidden="true"
></canvas>
