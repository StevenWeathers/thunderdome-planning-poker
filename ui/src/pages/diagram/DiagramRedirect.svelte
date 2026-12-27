<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import { diagramsRoute } from '../../components/diagram/diagramScope';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';

  // a diagram linked to by its ID alone, sent on to wherever it now is
  interface Props {
    xfetch: ApiClient;
    router: any;
    diagramId: string;
  }

  let { xfetch, router, diagramId }: Props = $props();

  let missing = $state(false);

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    xfetch(`/api/diagrams/${encodeURIComponent(diagramId)}/location`)
      .then(res => res.json())
      // in place of this address, so that going back doesn't come here again
      .then(result => router.route(`${diagramsRoute(result.data)}/${diagramId}${window.location.search}`, true))
      .catch(() => (missing = true));
  });
</script>

<PageLayout>
  {#if missing}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.diagramLoadError()}</p>
  {/if}
</PageLayout>
