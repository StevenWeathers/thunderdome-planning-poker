<script lang="ts">
  import { untrack } from 'svelte';
  import ItemAssignees from '../workitem/ItemAssignees.svelte';
  import { loadItems } from '../workitem/loadItems';
  import { itemPath } from '../workitem/itemModal';
  import { itemLookupName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    scopes: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    projectPrefix: string;
    readOnly?: boolean;
    /** after a scope is marked or unmarked */
    onChanged: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { scopes, lookups, projectId, projectPrefix, readOnly = false, onChanged, xfetch, notifications }: Props =
    $props();

  // the tasks of each scope, by its ID
  let tasks = $state<Record<string, WorkItem[]>>({});
  let request = 0;

  $effect(() => {
    const ids = scopes.map(scope => scope.id);
    const current = ++request;
    untrack(() => {
      Promise.all(ids.map(id => loadItems(xfetch, projectPrefix, `parentId=${id}`, Infinity)))
        .then(lists => {
          if (current === request) {
            tasks = Object.fromEntries(ids.map((id, index) => [id, lists[index].items]));
          }
        })
        .catch(() => notifications.danger($LL.workItemError()));
    });
  });

  const statusOf = (item: WorkItem) => lookups.statuses.find(status => status.id === item.statusId);
  const statusName = (item: WorkItem) => {
    const status = statusOf(item);

    return status ? itemLookupName(status, 'statuses', $LL) : '';
  };

  function mark(scope: WorkItem, niceToHave: boolean) {
    xfetch(`${projectPrefix}/items/${scope.id}/nice-to-have`, { method: 'PUT', body: { niceToHave } })
      .then(onChanged)
      .catch(() => {
        notifications.danger($LL.workItemSaveError());
        onChanged();
      });
  }
</script>

{#snippet line(item: WorkItem)}
  <a
    class="min-w-0 flex-1 break-words text-blue-600 hover:underline dark:text-sky-400"
    href={itemPath({ projectId, itemId: item.id })}
  >
    <span class="font-semibold">{item.itemKey}</span>
    <bdi dir="auto" class={statusOf(item)?.category === 'done' ? 'line-through' : ''}>{item.title}</bdi>
  </a>
  <span class="text-sm text-gray-600 dark:text-gray-400">{statusName(item)}</span>
  <ItemAssignees assignees={item.assignees ?? []} />
{/snippet}

<ul class="divide-y divide-gray-200 dark:divide-gray-700" data-testid="bet-scopes">
  {#each scopes as scope (scope.id)}
    <li class="px-4 py-2" data-testid="bet-scope">
      <div class="flex flex-wrap items-center gap-3">
        {@render line(scope)}
        <label class="flex items-center gap-1 text-sm text-gray-700 dark:text-gray-300">
          <input
            type="checkbox"
            checked={scope.niceToHave}
            disabled={readOnly}
            onchange={event => mark(scope, event.currentTarget.checked)}
          />
          {$LL.niceToHave()}
        </label>
      </div>
      {#if tasks[scope.id]?.length}
        <ul class="mt-1 space-y-1 ps-6">
          {#each tasks[scope.id] as task (task.id)}
            <li class="flex flex-wrap items-center gap-3" data-testid="bet-task">{@render line(task)}</li>
          {/each}
        </ul>
      {/if}
    </li>
  {/each}
</ul>
