<script lang="ts">
  import { untrack } from 'svelte';
  import { BookOpen } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import IncidentTimeline from './IncidentTimeline.svelte';
  import IncidentActions from './IncidentActions.svelte';
  import IncidentRunbooks from './IncidentRunbooks.svelte';
  import { apiErrorCode } from './itemLookups';
  import {
    formatIncidentDuration,
    fromLocalInput,
    incidentSeverityName,
    postmortemMarkdown,
    toLocalInput,
  } from './incident';
  import { wikiPagePath } from '../wiki/wikiPath';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { incidentSeverities } from '../../types/incident';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Incident, IncidentEvent, IncidentSeverity, IncidentService } from '../../types/incident';
  import type { ItemAssignee } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    itemId: string;
    itemKey: string;
    itemTitle: string;
    /** changes when the item does, which reads the incident again */
    version?: string;
    /** an archived item's incident stays as it is, and viewers read it */
    readOnly?: boolean;
    /** whether the project has a wiki to write a postmortem in */
    wikiEnabled?: boolean;
    /** after the incident changed */
    onChange?: () => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    projectId,
    itemId,
    itemKey,
    itemTitle,
    version = '',
    readOnly = false,
    wikiEnabled = false,
    onChange = () => {},
  }: Props = $props();

  let incident = $state<Incident | null>(null);
  let services = $state<IncidentService[]>([]);
  let people = $state<ItemAssignee[]>([]);
  let events = $state<IncidentEvent[]>([]);
  let creating = $state(false);
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/incident`);
  // the services that are affected may no longer be those the project is linked to
  const choices = $derived([
    ...services,
    ...(incident?.services.filter(entry => !services.some(choice => choice.id === entry.id)) ?? []),
  ]);

  function load() {
    const request = ++latest;

    Promise.all([
      xfetch(base).then(res => res.json()),
      xfetch(`${projectPrefix}/incident-services`).then(res => res.json()),
      xfetch(`${projectPrefix}/assignable-users`).then(res => res.json()),
    ])
      .then(([found, available, assignable]) => {
        if (request === latest) {
          incident = found.data;
          services = available.data ?? [];
          people = assignable.data ?? [];
        }
      })
      .catch(() => {
        notifications.danger($LL.incidentLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    INCIDENT_INVALID: () => $LL.incidentInvalid(),
    INCIDENT_LIMIT_REACHED: () => $LL.incidentLimit(),
    INCIDENT_POSTMORTEM_INVALID: () => $LL.incidentPostmortemInvalid(),
    INCIDENT_RUNBOOK_INVALID: () => $LL.incidentRunbookInvalid(),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  async function failed(error: unknown) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : $LL.incidentSaveError());
    load();
  }

  async function save(body: Record<string, unknown>) {
    try {
      const response = await xfetch(base, { method: 'PUT', body });
      incident = (await response.json()).data;
      onChange();
    } catch (error) {
      await failed(error);
    }
  }

  function handleTime(field: 'startedAt' | 'detectedAt' | 'resolvedAt', event: Event) {
    const value = fromLocalInput((event.target as HTMLInputElement).value);
    if (field === 'resolvedAt') {
      save(value ? { resolvedAt: value } : { clearResolvedAt: true });
    } else if (value) {
      save({ [field]: value });
    } else {
      load();
    }
  }

  function toggleService(id: string, on: boolean) {
    const chosen = new Set(incident?.services.map(entry => entry.id));
    if (on) {
      chosen.add(id);
    } else {
      chosen.delete(id);
    }
    save({ serviceIds: [...chosen] });
  }

  function dateText(iso: string) {
    return new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));
  }

  async function createPostmortem() {
    if (!incident || creating) {
      return;
    }
    creating = true;

    const current = incident;
    const markdown = postmortemMarkdown(
      {
        key: itemKey,
        title: itemTitle,
        severity: incidentSeverityName(current.severity, $LL),
        started: dateText(current.startedAt),
        detected: dateText(current.detectedAt),
        resolved: current.resolvedAt ? dateText(current.resolvedAt) : $LL.incidentOpen(),
        lead: current.leadName || $LL.incidentNoLead(),
        services: current.services.map(entry => entry.name),
        timeToDetect: formatIncidentDuration(current.timeToDetectSeconds, $LL),
        timeToResolve: current.timeToResolveSeconds === null ? $LL.incidentOpen() : formatIncidentDuration(current.timeToResolveSeconds, $LL),
        events: events.map(entry => ({ time: dateText(entry.occurredAt), note: entry.note })),
      },
      {
        title: $LL.incidentPostmortemTitle({ title: itemTitle }),
        summary: $LL.incidentPostmortemSummary(),
        impact: $LL.incidentPostmortemImpact(),
        details: $LL.incidentPostmortemDetails(),
        severity: $LL.incidentSeverity(),
        started: $LL.incidentStartedAt(),
        detected: $LL.incidentDetectedAt(),
        resolved: $LL.incidentResolvedAt(),
        lead: $LL.incidentLead(),
        services: $LL.incidentServices(),
        timeToDetect: $LL.incidentTimeToDetect(),
        timeToResolve: $LL.incidentTimeToResolve(),
        rootCause: $LL.incidentPostmortemRootCause(),
        timeline: $LL.incidentTimeline(),
        wentWell: $LL.incidentPostmortemWentWell(),
        wentWrong: $LL.incidentPostmortemWentWrong(),
        lucky: $LL.incidentPostmortemLucky(),
        actionItems: $LL.incidentActions(),
        blameless: $LL.incidentPostmortemBlameless(),
      },
    );

    try {
      const page = await xfetch(`${projectPrefix}/wiki/pages`, {
        method: 'POST',
        body: {
          title: $LL.incidentPostmortemTitle({ title: itemTitle }).slice(0, 255),
          format: 'markdown',
          markdown,
        },
      }).then(res => res.json());
      await save({ postmortemPageId: page.data.id });
    } catch (error) {
      notifications.danger($LL.incidentPostmortemError());
      load();
    } finally {
      creating = false;
    }
  }

  const rowClass = 'grid grid-cols-[8rem_minmax(0,1fr)] items-center gap-2';
  const termClass = 'text-sm font-semibold text-gray-500 dark:text-gray-400';
  const inputClass =
    'w-full rounded border border-gray-300 bg-white px-2 py-1 text-gray-800 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-200';
</script>

{#if incident}
  <section class="mt-8" aria-labelledby="item-incident" data-testid="item-incident">
    <h2 id="item-incident" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.incident()}
    </h2>

    <dl class="space-y-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      <div class={rowClass}>
        <dt class={termClass}><label for="incident-severity">{$LL.incidentSeverity()}</label></dt>
        <dd>
          <SelectInput
            id="incident-severity"
            value={incident.severity}
            disabled={readOnly}
            data-testid="incident-severity"
            onchange={(event: Event) => save({ severity: (event.target as HTMLSelectElement).value as IncidentSeverity })}
          >
            {#each incidentSeverities as severity (severity)}
              <option value={severity}>{incidentSeverityName(severity, $LL)}</option>
            {/each}
          </SelectInput>
        </dd>
      </div>

      {#each [{ field: 'startedAt', label: $LL.incidentStartedAt(), value: incident.startedAt }, { field: 'detectedAt', label: $LL.incidentDetectedAt(), value: incident.detectedAt }, { field: 'resolvedAt', label: $LL.incidentResolvedAt(), value: incident.resolvedAt }] as time (time.field)}
        <div class={rowClass}>
          <dt class={termClass}><label for="incident-{time.field}">{time.label}</label></dt>
          <dd>
            <input
              id="incident-{time.field}"
              type="datetime-local"
              class={inputClass}
              value={toLocalInput(time.value)}
              disabled={readOnly}
              data-testid="incident-{time.field}"
              onchange={event => handleTime(time.field as 'startedAt' | 'detectedAt' | 'resolvedAt', event)}
            />
          </dd>
        </div>
      {/each}

      <div class={rowClass}>
        <dt class={termClass}><label for="incident-lead">{$LL.incidentLead()}</label></dt>
        <dd>
          <SelectInput
            id="incident-lead"
            value={incident.leadId ?? ''}
            disabled={readOnly}
            data-testid="incident-lead"
            onchange={(event: Event) => save({ leadId: (event.target as HTMLSelectElement).value })}
          >
            <option value="">{$LL.incidentNoLead()}</option>
            <!-- a lead who can no longer be picked is still who leads it -->
            {#if incident.leadId && !people.some(person => person.id === incident?.leadId)}
              <option value={incident.leadId}>
                {incident.leadDisabled ? `${incident.leadName} (${$LL.memberDisabled()})` : incident.leadName}
              </option>
            {/if}
            {#each people as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </SelectInput>
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}>{$LL.incidentTimeToDetect()}</dt>
        <dd class="text-gray-800 dark:text-gray-200" data-testid="incident-time-to-detect">
          {formatIncidentDuration(incident.timeToDetectSeconds, $LL)}
        </dd>
      </div>
      <div class={rowClass}>
        <dt class={termClass}>{$LL.incidentTimeToResolve()}</dt>
        <dd class="text-gray-800 dark:text-gray-200" data-testid="incident-time-to-resolve">
          {incident.timeToResolveSeconds === null
            ? $LL.incidentOpen()
            : formatIncidentDuration(incident.timeToResolveSeconds, $LL)}
        </dd>
      </div>

      <div class="grid grid-cols-[8rem_minmax(0,1fr)] items-start gap-2">
        <dt class="pt-1 {termClass}">{$LL.incidentServices()}</dt>
        <dd>
          {#if choices.length}
            <ul class="space-y-1" data-testid="incident-services">
              {#each choices as service (service.id)}
                <li>
                  <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                    <input
                      type="checkbox"
                      class="h-4 w-4 rounded"
                      checked={incident.services.some(entry => entry.id === service.id)}
                      disabled={readOnly}
                      onchange={event => toggleService(service.id, (event.target as HTMLInputElement).checked)}
                    />
                    {service.name}
                  </label>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.incidentNoServices()}</p>
          {/if}
        </dd>
      </div>
    </dl>

    <IncidentTimeline
      {xfetch}
      {notifications}
      {base}
      {version}
      {readOnly}
      {onChange}
      onLoaded={list => (events = list)}
    />

    <div class="mt-6" data-testid="incident-postmortem">
      <h3 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.incidentPostmortem()}</h3>
      {#if incident.postmortem}
        <p class="flex items-center gap-2">
          <BookOpen class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          <a
            class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
            href={wikiPagePath({ projectId }, incident.postmortem.id)}
            data-testid="incident-postmortem-link"
          >
            {incident.postmortem.title}
          </a>
        </p>
      {:else if wikiEnabled && !readOnly}
        <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.incidentPostmortemDescription()}</p>
        <button
          type="button"
          class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 disabled:opacity-50 dark:bg-sky-700 dark:hover:bg-sky-600"
          disabled={creating}
          data-testid="incident-postmortem-create"
          onclick={createPostmortem}
        >
          {$LL.incidentPostmortemCreate()}
        </button>
      {:else}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.incidentPostmortemNone()}</p>
      {/if}
    </div>

    <IncidentRunbooks
      {xfetch}
      {notifications}
      {base}
      runbooks={incident.runbooks ?? []}
      {version}
      servicesKey={incident.services.map(entry => entry.id).join(',')}
      {readOnly}
      onSave={runbookIds => save({ runbookIds })}
    />

    <IncidentActions {xfetch} {notifications} {base} {version} {readOnly} {projectId} {onChange} />
  </section>
{/if}
