<script lang="ts">
  import { untrack } from 'svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ItemBadge from './ItemBadge.svelte';
  import { apiErrorCode } from './itemLookups';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IncidentAction } from '../../types/incident';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the incident's address, which its action items are under */
    base: string;
    projectId: string;
    /** changes when the item does, which reads the action items again */
    version?: string;
    readOnly?: boolean;
    /** after an action item was made */
    onChange?: () => void;
  }

  let { xfetch, notifications, base, projectId, version = '', readOnly = false, onChange = () => {} }: Props = $props();

  // as the server holds it to
  const maxActions = 50;
  const maxLength = 255;

  let actions = $state<IncidentAction[]>([]);
  let title = $state('');
  let saving = $state(false);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${base}/actions`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          actions = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.incidentActionsLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    ITEM_INVALID: () => $LL.incidentActionInvalid({ max: maxLength }),
    INCIDENT_LIMIT_REACHED: () => $LL.incidentActionLimit({ max: maxActions }),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  function add(event: SubmitEvent) {
    event.preventDefault();
    if (saving || readOnly || title.trim() === '') {
      return;
    }
    saving = true;

    xfetch(`${base}/actions`, { method: 'POST', body: { title } })
      .then(() => {
        title = '';
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.incidentActionError());
      })
      .finally(() => (saving = false));
  }

  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
</script>

<div class="mt-6" data-testid="incident-actions">
  <h3 class="mb-1 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.incidentActions()}</h3>
  <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.incidentActionsDescription()}</p>

  {#if actions.length}
    <ul class="divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
      {#each actions as action (action.item.id ?? action.item.itemKey)}
        <li class="flex items-center gap-3 py-2" data-testid="incident-action">
          {#if action.item.restricted}
            <span class="font-mono text-sm" dir="ltr">{action.item.itemKey}</span>
          {:else}
            <a
              class="min-w-0 flex-1 break-words font-medium {linkClass}"
              href="{appRoutes.projects}/{action.item.projectId || projectId}/items/{action.item.id}"
            >
              <span class="me-1 font-mono text-sm" dir="ltr">{action.item.itemKey}</span>
              {action.item.title}
            </a>
            <ItemBadge entry={action.item.status as any} kind="statuses" />
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if !readOnly}
    <form class="mt-2 flex gap-2" onsubmit={add}>
      <div class="min-w-0 flex-1">
        <label for="incident-action-title" class="sr-only">{$LL.incidentActionAdd()}</label>
        <TextInput
          bind:value={title}
          id="incident-action-title"
          dir="auto"
          maxlength={maxLength}
          placeholder={$LL.incidentActionPlaceholder()}
        />
      </div>
      <button
        type="submit"
        class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 disabled:opacity-50 dark:bg-sky-700 dark:hover:bg-sky-600"
        disabled={saving || title.trim() === ''}
        data-testid="incident-action-add"
      >
        {$LL.incidentActionAdd()}
      </button>
    </form>
  {/if}
</div>
