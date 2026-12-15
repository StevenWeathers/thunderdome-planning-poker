<script lang="ts">
  import { Lock, OctagonAlert } from '@lucide/svelte';
  import { layoutGraph, nodeHeight, nodeWidth } from './dependencyLayout';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { DependencyNode } from '../../types/workitem';

  interface Props {
    nodes: DependencyNode[];
    edges: { from: string; to: string }[];
  }

  let { nodes, edges }: Props = $props();

  const layout = $derived(layoutGraph(nodes, edges));
  const byId = $derived(new Map(nodes.map(node => [node.id, node])));
  const positions = $derived(new Map(layout.nodes.map(placed => [placed.id, placed])));

  const stripe: Record<string, string> = {
    todo: 'border-s-gray-400',
    in_progress: 'border-s-blue-500',
    done: 'border-s-green-500',
  };

  // an edge is red while the blocker holds up the work, amber along the critical path
  function edgeKind(from: string, to: string, back: boolean) {
    const blocker = byId.get(from);
    const blocked = byId.get(to);
    if (back) {
      return 'cycle';
    }
    if (blocker?.onCriticalPath && blocked?.onCriticalPath) {
      return 'critical';
    }
    if (blocker && blocked && !blocker.done && !blocked.done) {
      return 'blocking';
    }

    return 'finished';
  }

  const edgeClass: Record<string, string> = {
    cycle: 'stroke-purple-500',
    critical: 'stroke-amber-500',
    blocking: 'stroke-red-400 dark:stroke-red-500',
    finished: 'stroke-gray-300 dark:stroke-gray-600',
  };
  const arrowClass: Record<string, string> = {
    cycle: 'fill-purple-500',
    critical: 'fill-amber-500',
    blocking: 'fill-red-400 dark:fill-red-500',
    finished: 'fill-gray-300 dark:fill-gray-600',
  };

  function ring(node: DependencyNode) {
    if (node.inCycle) {
      return 'ring-2 ring-purple-500';
    }
    if (node.onCriticalPath) {
      return 'ring-2 ring-amber-500';
    }
    if (node.blockedBy.length > 0) {
      return 'ring-1 ring-red-400 dark:ring-red-500';
    }

    return 'ring-1 ring-gray-200 dark:ring-gray-700';
  }
</script>

<div
  class="max-h-[70vh] overflow-auto rounded-lg border border-gray-200 bg-white dark:border-gray-700 dark:bg-gray-900"
  data-testid="dependency-chart"
  dir="ltr"
>
  <div class="relative" style="width: {layout.width}px; height: {layout.height}px;">
    <svg class="absolute inset-0" width={layout.width} height={layout.height} aria-hidden="true">
      <defs>
        {#each Object.keys(arrowClass) as kind (kind)}
          <marker
            id="dependency-arrow-{kind}"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="7"
            markerHeight="7"
            orient="auto-start-reverse"
          >
            <path d="M 0 0 L 10 5 L 0 10 z" class={arrowClass[kind]} />
          </marker>
        {/each}
      </defs>
      {#each layout.edges as edge (`${edge.from}>${edge.to}`)}
        {@const kind = edgeKind(edge.from, edge.to, edge.back)}
        <path
          d={edge.path}
          fill="none"
          class={edgeClass[kind]}
          stroke-width={kind === 'critical' ? 3 : 1.75}
          stroke-dasharray={kind === 'cycle' ? '5 4' : undefined}
          marker-end="url(#dependency-arrow-{kind})"
          data-testid="dependency-edge"
          data-kind={kind}
        />
      {/each}
    </svg>
    {#each nodes as node (node.id)}
      {@const spot = positions.get(node.id)}
      {#if spot}
        <svelte:element
          this={node.restricted ? 'div' : 'a'}
          href={node.restricted ? undefined : `${appRoutes.projects}/${node.projectId}/items/${node.id}`}
          data-nav-link={node.restricted ? undefined : ''}
          class="absolute flex flex-col justify-center gap-0.5 rounded-md border-s-4 bg-white px-2 py-1 text-sm shadow-sm dark:bg-gray-800 {ring(
            node,
          )} {node.restricted
            ? 'border-s-gray-300 text-gray-500 dark:border-s-gray-600 dark:text-gray-400'
            : `${stripe[node.status.category] ?? stripe.todo} text-gray-800 hover:bg-gray-50 dark:text-gray-100 dark:hover:bg-gray-700`} {node.done
            ? 'opacity-70'
            : ''}"
          style="left: {spot.x}px; top: {spot.y}px; width: {nodeWidth}px; height: {nodeHeight}px;"
          data-testid="dependency-node"
          data-key={node.itemKey}
          aria-label={node.restricted ? `${node.itemKey} ${$LL.dependencyRestricted()}` : `${node.itemKey} ${node.title}`}
        >
          <span class="flex items-center gap-1 font-mono text-xs" dir="ltr">
            {#if node.restricted}<Lock class="h-3 w-3" aria-hidden="true" />{/if}
            {node.itemKey}
            {#if node.blocksCount > 0}
              <span
                class="ms-auto inline-flex items-center gap-0.5 rounded bg-red-100 px-1 font-sans text-xs font-semibold text-red-800 dark:bg-red-900 dark:text-red-200"
                title={$LL.dependencyBlocksCount({ count: node.blocksCount })}
                data-testid="dependency-blocks"
              >
                <OctagonAlert class="h-3 w-3" aria-hidden="true" />
                {node.blocksCount}
              </span>
            {/if}
          </span>
          <span class="line-clamp-2 break-words leading-tight">
            {node.restricted ? $LL.dependencyRestricted() : node.title}
          </span>
        </svelte:element>
      {/if}
    {/each}
  </div>
</div>
