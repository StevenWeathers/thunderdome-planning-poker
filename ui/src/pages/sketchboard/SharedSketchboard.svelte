<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import SketchboardEditor from '../../components/sketchboard/SketchboardEditor.svelte';
  import { PathPrefix } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { SharedSketchboard } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    /** the share token, from the link */
    token: string;
  }

  let { xfetch, token }: Props = $props();

  let board = $state.raw<SharedSketchboard | null>(null);
  let missing = $state(false);

  const path = $derived(`/api/shared/sketchboards/${encodeURIComponent(token)}`);

  onMount(() => {
    xfetch(path)
      .then(res => res.json())
      .then(result => (board = result.data))
      .catch(() => (missing = true));
  });
</script>

<svelte:head>
  <title>{board?.name ?? $LL.sketchboards()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="px-4 py-4 text-gray-800 dark:text-gray-200">
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="shared-sketchboard-missing">
        {$LL.sketchShareNotFound()}
      </p>
    {:else if board}
      <h1 class="break-words font-rajdhani text-3xl font-semibold" dir="auto">{board.name}</h1>
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">
        {$LL.diagramVersionNumber({ version: board.version })} · {new Date(board.publishedAt).toLocaleDateString()}
      </p>
      <div data-testid="shared-sketchboard">
        <!-- the pictures are read through the link too, as the reader can't read the owner's -->
        <SketchboardEditor
          initial={board.content.elements}
          background={board.content.background}
          images={{ base: `${PathPrefix}${path}/images/` }}
          fileName={board.name}
          readOnly
        />
      </div>
    {/if}
  </div>
</PageLayout>
