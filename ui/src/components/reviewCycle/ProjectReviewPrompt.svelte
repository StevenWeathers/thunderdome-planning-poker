<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    projectId: string;
  }

  let { xfetch, projectId }: Props = $props();

  let none = $state(false);

  onMount(() => {
    // it is only a suggestion, so says nothing where the reviews can't be had
    xfetch(`/api/projects/${projectId}/reviews`)
      .then(res => res.json())
      .then(result => (none = result.data.length === 0))
      .catch(() => {});
  });
</script>

{#if none}
  <div class="mb-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800 dark:text-gray-200">
    {$LL.projectReviewPrompt()}
    <a
      class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
      href="{appRoutes.projects}/{projectId}/peer-reviews"
    >
      {$LL.projectReviewStart()}
    </a>
  </div>
{/if}
