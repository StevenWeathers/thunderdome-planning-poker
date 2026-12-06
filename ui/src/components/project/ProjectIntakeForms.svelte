<script lang="ts">
  import { onMount } from 'svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemTemplate } from '../../types/workitem';

  interface Props {
    projectId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, xfetch, notifications }: Props = $props();

  let forms = $state<ItemTemplate[]>([]);

  onMount(() => {
    xfetch(`/api/projects/${projectId}/item-templates`)
      .then(res => res.json())
      .then(result => {
        forms = (Array.isArray(result.data) ? (result.data as ItemTemplate[]) : []).filter(entry => entry.isForm);
      })
      .catch(() => notifications.danger($LL.itemFormLoadError()));
  });
</script>

{#if forms.length}
  <section class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="item-forms">
    <h2 class="font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.itemFormsTitle()}</h2>
    <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.itemFormsDescription()}</p>
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each forms as form (form.id)}
        <li class="py-2">
          <a
            class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.projects}/{projectId}/forms/{form.id}"
            data-testid="item-form-entry">{form.name}</a
          >
        </li>
      {/each}
    </ul>
  </section>
{/if}
