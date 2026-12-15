<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { CatalogServiceRef } from '../../types/catalog';

  interface Props {
    name: string;
    dependsOn: CatalogServiceRef[];
    usedBy: CatalogServiceRef[];
    /** the page path of a service */
    hrefOf: (id: string) => string;
  }

  let { name, dependsOn, usedBy, hrefOf }: Props = $props();

  // the services that use this one on the left, those it depends on on the right, the arrows following the use
  const rowHeight = 36;
  const boxWidth = 180;
  const gap = 90;
  const width = boxWidth * 3 + gap * 2;
  const rows = $derived(Math.max(usedBy.length, dependsOn.length, 1));
  const height = $derived(rows * rowHeight + 16);
  const centerY = $derived(height / 2);

  function y(index: number, count: number): number {
    return centerY + (index - (count - 1) / 2) * rowHeight;
  }

  function clip(text: string): string {
    return text.length > 24 ? `${text.slice(0, 23)}…` : text;
  }
</script>

<svg
  viewBox="0 0 {width} {height}"
  class="w-full max-w-3xl text-gray-700 dark:text-gray-300"
  role="img"
  aria-label={$LL.serviceGraph()}
  data-testid="service-graph"
>
  <defs>
    <marker id="service-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
      <path d="M0 0 L10 5 L0 10 z" fill="currentColor" />
    </marker>
  </defs>

  {#each usedBy as ref, index (ref.id)}
    <line
      x1={boxWidth}
      y1={y(index, usedBy.length)}
      x2={boxWidth + gap}
      y2={centerY}
      stroke="currentColor"
      marker-end="url(#service-arrow)"
    />
    <a href={hrefOf(ref.id)}>
      <rect
        x="0"
        y={y(index, usedBy.length) - 14}
        width={boxWidth}
        height="28"
        rx="6"
        class="fill-white stroke-gray-400 dark:fill-gray-800"
      />
      <text x={boxWidth / 2} y={y(index, usedBy.length) + 4} text-anchor="middle" class="fill-current text-sm"
        >{clip(ref.name)}</text
      >
    </a>
  {/each}

  <rect
    x={boxWidth + gap}
    y={centerY - 16}
    width={boxWidth}
    height="32"
    rx="6"
    class="fill-indigo-100 stroke-indigo-500 dark:fill-indigo-900"
  />
  <text
    x={boxWidth + gap + boxWidth / 2}
    y={centerY + 5}
    text-anchor="middle"
    class="fill-current text-sm font-semibold"
    data-testid="service-graph-self">{clip(name)}</text
  >

  {#each dependsOn as ref, index (ref.id)}
    <line
      x1={boxWidth * 2 + gap}
      y1={centerY}
      x2={boxWidth * 2 + gap * 2}
      y2={y(index, dependsOn.length)}
      stroke="currentColor"
      marker-end="url(#service-arrow)"
    />
    <a href={hrefOf(ref.id)}>
      <rect
        x={boxWidth * 2 + gap * 2}
        y={y(index, dependsOn.length) - 14}
        width={boxWidth}
        height="28"
        rx="6"
        class="fill-white stroke-gray-400 dark:fill-gray-800"
      />
      <text
        x={boxWidth * 2 + gap * 2 + boxWidth / 2}
        y={y(index, dependsOn.length) + 4}
        text-anchor="middle"
        class="fill-current text-sm">{clip(ref.name)}</text
      >
    </a>
  {/each}
</svg>
