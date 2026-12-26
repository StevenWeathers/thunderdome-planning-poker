<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import { appRoutes, PathPrefix } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';

  // a board linked to by its ID alone, sent on to wherever it now is
  interface Props {
    xfetch: ApiClient;
    router: any;
    sketchboardId: string;
  }

  let { xfetch, router, sketchboardId }: Props = $props();

  let missing = $state(false);

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    xfetch(`/api/sketchboards/${encodeURIComponent(sketchboardId)}/location`)
      .then(res => res.json())
      // in place of this address, so that going back doesn't come here again
      .then(result => router.route(`${PathPrefix}${result.data.path}`, true))
      .catch(() => (missing = true));
  });
</script>

<PageLayout>
  {#if missing}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.sketchboardLoadError()}</p>
  {/if}
</PageLayout>
