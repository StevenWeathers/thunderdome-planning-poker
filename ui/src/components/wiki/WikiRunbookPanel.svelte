<script lang="ts">
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { incidentSeverityClasses, incidentSeverityName } from '../workitem/incident';
  import { appRoutes, PathPrefix } from '../../config';
  import { WIKI_RUNBOOK_SEVERITIES } from '../../types/wiki';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiRunbook, WikiRunbookService, WikiRunbookSeverity } from '../../types/wiki';

  // A page that is a runbook: the worst incident it is for, when it was last followed through and the services of the
  // catalog it is for, which list it in turn. Those who can write the page change the runbook, or make a plain page one.
  interface Props {
    /** the API of the page's runbook, such as .../wiki/pages/{id}/runbook */
    path: string;
    /** the API of the services a runbook of the wiki can be for */
    servicesPath: string;
    runbook: WikiRunbook | null | undefined;
    canManage: boolean;
    /** the steps ticked off while it is followed, none when it has no steps */
    progress?: { done: number; total: number } | null;
    /** unticks the steps */
    onReset?: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** called once the runbook changed, for the page to be read again */
    onChange: () => void;
  }

  let { path, servicesPath, runbook, canManage, progress = null, onReset, xfetch, notifications, onChange }: Props =
    $props();

  let editing = $state(false);
  let severity = $state<WikiRunbookSeverity | ''>('');
  let lastTestedOn = $state('');
  let serviceIds = $state<string[]>([]);
  let choices = $state.raw<WikiRunbookService[]>([]);
  let busy = $state(false);

  const day = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString();
  // the services it is for may no longer be those the wiki offers
  const options = $derived([
    ...choices,
    ...(runbook?.services.filter(entry => !choices.some(choice => choice.id === entry.id)) ?? []),
  ]);

  function localToday() {
    const now = new Date();

    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
  }

  function open() {
    severity = runbook?.severity ?? '';
    lastTestedOn = runbook?.lastTestedOn ?? '';
    serviceIds = runbook?.services.map(entry => entry.id) ?? [];
    editing = true;
    xfetch(servicesPath)
      .then(res => res.json())
      .then(result => (choices = result.data ?? []))
      // the runbook is still changed, only without choosing its services
      .catch(() => {});
  }

  async function send(body: Record<string, unknown>, done: string) {
    busy = true;
    try {
      await xfetch(path, { method: 'PUT', body });
      notifications.success(done);
      editing = false;
      onChange();
    } catch (error: any) {
      notifications.danger(
        error?.[1]?.status === 409 ? $LL.wikiRunbookTooMany() : $LL.wikiRunbookError(),
      );
    } finally {
      busy = false;
    }
  }

  const save = () => send({ severity, lastTestedOn, serviceIds }, $LL.wikiRunbookSaved());
  // the services are left as they are
  const testedToday = () =>
    send({ severity: runbook?.severity ?? '', lastTestedOn: localToday() }, $LL.wikiRunbookTestedSaved());

  async function remove() {
    busy = true;
    try {
      await xfetch(path, { method: 'DELETE' });
      notifications.success($LL.wikiRunbookRemoved());
      editing = false;
      onChange();
    } catch {
      notifications.danger($LL.wikiRunbookError());
    } finally {
      busy = false;
    }
  }

  function toggle(id: string, on: boolean) {
    serviceIds = on ? [...serviceIds, id] : serviceIds.filter(other => other !== id);
  }

  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const labelClass = 'mb-1 block text-sm font-semibold';
</script>

{#if runbook}
  <div class="mb-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm" data-testid="wiki-runbook">
    <span class="rounded-full bg-indigo-100 px-2 py-0.5 font-semibold text-indigo-800 dark:bg-indigo-900 dark:text-indigo-100">
      {$LL.wikiRunbookBadge()}
    </span>
    {#if runbook.severity}
      <span
        class="rounded-full px-2 py-0.5 font-semibold whitespace-nowrap {incidentSeverityClasses[runbook.severity]}"
        data-testid="wiki-runbook-severity"
      >
        {incidentSeverityName(runbook.severity, $LL)}
      </span>
    {/if}
    {#if runbook.lastTestedOn}
      <span class="text-gray-600 dark:text-gray-400" data-testid="wiki-runbook-tested">
        {$LL.wikiRunbookTestedOn({ date: day(runbook.lastTestedOn) })}
      </span>
    {:else}
      <span class="font-medium text-amber-700 dark:text-amber-400" data-testid="wiki-runbook-tested">
        {$LL.wikiRunbookNeverTested()}
      </span>
    {/if}
    {#if runbook.services.length}
      <span class="text-gray-600 dark:text-gray-400">
        {$LL.wikiRunbookServices()}:
        {#each runbook.services as service, index (service.id)}
          <a class={linkClass} href="{PathPrefix}{service.path}" data-testid="wiki-runbook-service"
            >{service.name}</a
          >{index < runbook.services.length - 1 ? ', ' : ''}
        {/each}
      </span>
    {/if}
    {#if canManage && !editing}
      <button type="button" class={linkClass} onclick={testedToday} disabled={busy} data-testid="wiki-runbook-tested-today">
        {$LL.wikiRunbookTestedToday()}
      </button>
      <button type="button" class={linkClass} onclick={open} data-testid="wiki-runbook-edit">
        {$LL.wikiRunbookPanel()}
      </button>
    {/if}
  </div>
  {#if progress && progress.total > 0}
    <div class="mb-2 flex flex-wrap items-center gap-2 text-sm" data-testid="wiki-runbook-progress">
      <span class="font-medium dark:text-white">
        {$LL.wikiRunbookProgress({ done: progress.done, total: progress.total })}
      </span>
      <span class="text-gray-500 dark:text-gray-400">{$LL.wikiRunbookProgressHint()}</span>
      {#if progress.done > 0}
        <button type="button" class={linkClass} onclick={() => onReset?.()} data-testid="wiki-runbook-reset">
          {$LL.wikiRunbookReset()}
        </button>
      {/if}
    </div>
  {/if}
  {#if runbook.incidents.length}
    <p class="mb-2 text-sm text-gray-600 dark:text-gray-400" data-testid="wiki-runbook-incidents">
      {$LL.wikiRunbookUsedIn()}:
      {#each runbook.incidents as incident, index (incident.itemId)}
        <a class={linkClass} href="{appRoutes.projects}/{incident.projectId}/items/{incident.itemId}"
          >{incident.key} {incident.title}</a
        >{index < runbook.incidents.length - 1 ? ', ' : ''}
      {/each}
    </p>
  {/if}
{:else if canManage && !editing}
  <div class="mb-2">
    <button type="button" class="text-sm {linkClass}" onclick={open} data-testid="wiki-runbook-make">
      {$LL.wikiRunbookMake()}
    </button>
  </div>
{/if}

{#if editing}
  <form
    class="mb-3 grid gap-3 rounded-lg border border-gray-300 p-3 dark:border-gray-700 md:grid-cols-2"
    onsubmit={event => {
      event.preventDefault();
      save();
    }}
    data-testid="wiki-runbook-form"
  >
    <div>
      <label class={labelClass} for="wikiRunbookSeverity">{$LL.wikiRunbookSeverity()}</label>
      <SelectInput id="wikiRunbookSeverity" bind:value={severity} data-testid="wiki-runbook-severity-input">
        <option value="">{$LL.wikiRunbookAnySeverity()}</option>
        {#each WIKI_RUNBOOK_SEVERITIES as option (option)}
          <option value={option}>{incidentSeverityName(option, $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="wikiRunbookTested">{$LL.wikiRunbookLastTested()}</label>
      <TextInput id="wikiRunbookTested" type="date" bind:value={lastTestedOn} data-testid="wiki-runbook-tested-input" />
    </div>
    <fieldset class="md:col-span-2">
      <legend class={labelClass}>{$LL.wikiRunbookServices()}</legend>
      {#if options.length}
        <ul class="grid gap-1 sm:grid-cols-2" data-testid="wiki-runbook-services">
          {#each options as service (service.id)}
            <li>
              <label class="flex items-center gap-2 dark:text-gray-200">
                <input
                  type="checkbox"
                  class="h-4 w-4 rounded"
                  checked={serviceIds.includes(service.id)}
                  onchange={event => toggle(service.id, (event.target as HTMLInputElement).checked)}
                />
                {service.name}
              </label>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiRunbookNoServiceChoices()}</p>
      {/if}
    </fieldset>
    <div class="flex flex-wrap justify-end gap-2 md:col-span-2">
      {#if runbook}
        <HollowButton onClick={remove} disabled={busy} testid="wiki-runbook-remove">
          {$LL.wikiRunbookRemove()}
        </HollowButton>
      {/if}
      <HollowButton onClick={() => (editing = false)} testid="wiki-runbook-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={busy} testid="wiki-runbook-save">{$LL.save()}</SolidButton>
    </div>
  </form>
{/if}
