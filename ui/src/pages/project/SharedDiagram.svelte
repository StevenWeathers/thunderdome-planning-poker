<script lang="ts">
  import { onMount, tick } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import DiagramEditor from '../../components/diagram/DiagramEditor.svelte';
  import { PathPrefix } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { SharedDiagram } from '../../types/diagram';

  interface Props {
    xfetch: ApiClient;
    /** the share token, from the link */
    token: string;
  }

  let { xfetch, token }: Props = $props();

  let diagram = $state.raw<SharedDiagram | null>(null);
  let missing = $state(false);
  let full = $state(false);
  let editor = $state<ReturnType<typeof DiagramEditor>>();

  onMount(() => {
    const path = `/api/shared/diagrams/${encodeURIComponent(token)}`;
    xfetch(path)
      .then(res => res.json())
      .then(async result => {
        const found: SharedDiagram = result.data;
        // the images are read through the link too, as the reader can't read the project's
        const nodes = found.data.nodes.map(node =>
          node.image ? { ...node, src: `${PathPrefix}${path}/files/${encodeURIComponent(node.image)}` } : node,
        );
        diagram = { ...found, data: { ...found.data, nodes } };
        await tick();
        editor?.fitView();
      })
      .catch(() => (missing = true));
  });
</script>

<svelte:head>
  <title>{diagram?.name ?? $LL.diagrams()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="px-4 py-4 text-gray-800 dark:text-gray-200">
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="shared-diagram-missing">
        {$LL.diagramShareNotFound()}
      </p>
    {:else if diagram}
      <h1 class="break-words font-rajdhani text-3xl font-semibold" dir="auto">{diagram.name}</h1>
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">
        {$LL.diagramVersionNumber({ version: diagram.version })} · {new Date(diagram.publishedAt).toLocaleDateString()}
      </p>
      <div
        class={full ? 'fixed inset-0 z-50 bg-slate-100 p-3 dark:bg-gray-900' : 'h-[calc(100vh-14rem)] min-h-[24rem]'}
        data-testid="shared-diagram"
      >
        <DiagramEditor bind:this={editor} data={diagram.data} readonly {full} onFull={next => (full = next)} />
      </div>
    {/if}
  </div>
</PageLayout>
