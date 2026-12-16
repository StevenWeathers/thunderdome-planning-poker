<script lang="ts">
  import { untrack } from 'svelte';
  import { BookOpenCheck, X } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import WikiVerifyBadge from '../wiki/WikiVerifyBadge.svelte';
  import { incidentSeverityClasses, incidentSeverityName } from './incident';
  import LL from '../../i18n/i18n-svelte';
  import { PathPrefix } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IncidentRunbook } from '../../types/incident';

  // The runbooks that were followed to respond to an incident, chosen from those of the project's wiki and those for
  // the services the project works on, the ones for the services the incident affects first.
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API of the incident */
    base: string;
    /** the runbooks used */
    runbooks: IncidentRunbook[];
    /** changes when the incident does, which reads the runbooks to choose from again */
    version?: string;
    /** changes when the services the incident affects do, which the runbooks offered first are for */
    servicesKey?: string;
    readOnly?: boolean;
    /** replaces the runbooks used with those of these wiki pages */
    onSave: (runbookIds: string[]) => void;
  }

  let { xfetch, notifications, base, runbooks, version = '', servicesKey = '', readOnly = false, onSave }: Props =
    $props();

  let options = $state.raw<IncidentRunbook[]>([]);
  let chosen = $state('');
  let latest = 0;

  function load() {
    const request = ++latest;
    xfetch(`${base}/runbooks`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          options = result.data ?? [];
        }
      })
      .catch(() => notifications.danger($LL.incidentRunbooksLoadError()));
  }

  $effect(() => {
    version;
    servicesKey;
    untrack(load);
  });

  const unused = $derived(options.filter(option => !runbooks.some(used => used.id === option.id)));
  const suggested = $derived(unused.filter(option => option.forServices));
  const others = $derived(unused.filter(option => !option.forServices));
  const day = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString();

  function add() {
    if (chosen) {
      onSave([...runbooks.map(used => used.id), chosen]);
      chosen = '';
    }
  }
</script>

<div class="mt-6" data-testid="incident-runbooks">
  <h3 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.incidentRunbooks()}</h3>
  <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.incidentRunbooksDescription()}</p>

  {#if runbooks.length}
    <ul class="mb-3 space-y-2">
      {#each runbooks as runbook (runbook.id)}
        <li class="flex flex-wrap items-center gap-x-2 gap-y-1" data-testid="incident-runbook">
          <BookOpenCheck class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          <a
            class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
            href="{PathPrefix}{runbook.wikiOwner}/wiki/{runbook.id}"
            data-testid="incident-runbook-link"
          >
            {runbook.title}
          </a>
          {#if runbook.severity}
            <span class="rounded-full px-2 py-0.5 text-xs font-semibold {incidentSeverityClasses[runbook.severity]}">
              {incidentSeverityName(runbook.severity, $LL)}
            </span>
          {/if}
          <span class="text-sm text-gray-600 dark:text-gray-400">
            {runbook.lastTestedOn
              ? $LL.wikiRunbookTestedOn({ date: day(runbook.lastTestedOn) })
              : $LL.wikiRunbookNeverTested()}
          </span>
          <WikiVerifyBadge status={runbook.verification} />
          {#if !readOnly}
            <button
              type="button"
              class="text-gray-500 hover:text-red-600"
              aria-label="{$LL.incidentRunbookRemove()} {runbook.title}"
              onclick={() => onSave(runbooks.filter(used => used.id !== runbook.id).map(used => used.id))}
              data-testid="incident-runbook-remove"
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {:else}
    <p class="mb-3 text-sm text-gray-600 dark:text-gray-400" data-testid="incident-runbooks-none">
      {$LL.incidentRunbooksNone()}
    </p>
  {/if}

  {#if !readOnly}
    {#if unused.length}
      <div class="flex flex-wrap items-center gap-2">
        <SelectInput
          bind:value={chosen}
          aria-label={$LL.incidentRunbooksAdd()}
          data-testid="incident-runbook-select"
          onchange={add}
        >
          <option value="">{$LL.incidentRunbooksAdd()}</option>
          {#if suggested.length}
            <optgroup label={$LL.incidentRunbooksSuggested()}>
              {#each suggested as option (option.id)}
                <option value={option.id}>{option.title}</option>
              {/each}
            </optgroup>
          {/if}
          {#if others.length}
            <optgroup label={$LL.incidentRunbooksOthers()}>
              {#each others as option (option.id)}
                <option value={option.id}>{option.title}</option>
              {/each}
            </optgroup>
          {/if}
        </SelectInput>
      </div>
    {:else if !runbooks.length}
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.incidentRunbooksNoChoices()}</p>
    {/if}
  {/if}
</div>
