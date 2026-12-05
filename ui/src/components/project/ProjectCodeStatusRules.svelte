<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { itemLookupName } from '../workitem/itemLookups';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CodeStatusEvent, CodeStatusRules, ItemLookup } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** a work item key of the project, shown in the example */
    projectKey?: string;
  }

  let { xfetch, notifications, projectId, projectKey = 'KEY' }: Props = $props();

  const events: CodeStatusEvent[] = ['opened', 'merged', 'closed'];

  let loaded = $state(false);
  let rules = $state<CodeStatusRules>({});
  let statuses = $state<ItemLookup[]>([]);
  let saving = $state(false);

  const url = $derived(`/api/projects/${projectId}/code-webhook/status-rules`);
  const labels = $derived<Record<CodeStatusEvent, string>>({
    opened: $LL.projectCodeRulesOpened(),
    merged: $LL.projectCodeRulesMerged(),
    closed: $LL.projectCodeRulesClosed(),
  });

  // statuses that are hidden are not offered, unless a rule still uses one
  const offered = (event: CodeStatusEvent) =>
    statuses.filter(status => !status.hidden || status.id === rules[event]);

  onMount(() => {
    Promise.all([xfetch(url).then(res => res.json()), xfetch(`/api/projects/${projectId}/item-options`).then(res => res.json())])
      .then(([ruleResult, options]) => {
        rules = ruleResult.data ?? {};
        statuses = options.data?.statuses ?? [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectCodeRulesLoadError()));
  });

  function choose(event: CodeStatusEvent, statusId: string) {
    if (saving) {
      return;
    }
    const before = rules;
    const next = { ...rules, [event]: statusId };
    if (statusId === '') {
      delete next[event];
    }
    rules = next;
    saving = true;

    xfetch(url, { method: 'PUT', body: next })
      .then(() => notifications.success($LL.projectCodeRulesSaved()))
      .catch(() => {
        rules = before;
        notifications.danger($LL.projectCodeRulesSaveError());
      })
      .finally(() => (saving = false));
  }
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-code-rules">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectCodeRulesTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectCodeRulesDescription({ example: `${projectKey}-12` })}</p>

  {#if loaded}
    <div class="grid gap-4 md:grid-cols-3">
      {#each events as event (event)}
        <div>
          <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="code-rule-{event}">
            {labels[event]}
          </label>
          <SelectInput
            id="code-rule-{event}"
            value={rules[event] ?? ''}
            disabled={saving}
            onchange={e => choose(event, (e.currentTarget as HTMLSelectElement).value)}
            data-testid="code-rule-{event}"
          >
            <option value="">{$LL.projectCodeRulesNone()}</option>
            {#each offered(event) as status (status.id)}
              <option value={status.id}>{itemLookupName(status, 'statuses', $LL)}</option>
            {/each}
          </SelectInput>
        </div>
      {/each}
    </div>
  {/if}
</div>
