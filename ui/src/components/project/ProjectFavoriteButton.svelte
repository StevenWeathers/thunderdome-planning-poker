<script lang="ts">
  import { untrack } from 'svelte';
  import { Star } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    projectName: string;
    /** whether it is one, which a list already knows. Left out, it is asked for. */
    favorite?: boolean;
    /** after it was marked or unmarked */
    onChange?: (favorite: boolean) => void;
  }

  let { xfetch, notifications, projectId, projectName, favorite, onChange = () => {} }: Props = $props();

  const url = $derived(`/api/projects/${projectId}/favorite`);
  // undefined until known
  let current = $state<boolean | undefined>(untrack(() => favorite));
  let saving = $state(false);
  // only the answer to the latest request is used
  let latest = 0;

  $effect(() => {
    if (favorite !== undefined) {
      current = favorite;
    }
  });

  $effect(() => {
    url;
    if (untrack(() => favorite) === undefined) {
      untrack(load);
    }
  });

  function load() {
    const request = ++latest;

    xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          current = result.data.favorite;
        }
      })
      .catch(() => {
        notifications.danger($LL.projectFavoriteError());
      });
  }

  function toggle() {
    if (saving) {
      return;
    }
    saving = true;
    const next = !current;
    // an answer still on its way would undo this
    latest++;

    xfetch(url, { method: next ? 'PUT' : 'DELETE' })
      .then(() => {
        current = next;
        onChange(next);
      })
      .catch(() => {
        notifications.danger($LL.projectFavoriteError());
      })
      .finally(() => (saving = false));
  }
</script>

{#if current !== undefined}
  <button
    type="button"
    class="inline-flex shrink-0 items-center rounded p-1 hover:bg-gray-100 dark:hover:bg-gray-700 {current
      ? 'text-amber-500'
      : 'text-gray-400 hover:text-amber-500 dark:text-gray-500'}"
    aria-pressed={current}
    aria-label={current ? $LL.projectFavoriteRemove({ name: projectName }) : $LL.projectFavoriteAdd({ name: projectName })}
    data-testid="project-favorite"
    onclick={toggle}
  >
    <Star class="h-5 w-5" fill={current ? 'currentColor' : 'none'} aria-hidden="true" />
  </button>
{/if}
