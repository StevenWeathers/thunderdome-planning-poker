<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode, itemLookupName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    DefinitionCriterion,
    DefinitionKind,
    DefinitionMode,
    DefinitionRule,
    ItemLookup,
    ProjectDefinition,
  } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  // as the server holds it to
  const maxCriteria = 50;
  const maxLength = 255;
  const kinds: DefinitionKind[] = ['done', 'ready'];

  let loaded = $state(false);
  let criteria = $state<DefinitionCriterion[]>([]);
  let rules = $state<DefinitionRule[]>([]);
  let types = $state<ItemLookup[]>([]);
  let statuses = $state<ItemLookup[]>([]);
  let texts = $state<Record<DefinitionKind, string>>({ done: '', ready: '' });
  let typeIds = $state<Record<DefinitionKind, string>>({ done: '', ready: '' });
  let saving = $state(false);

  const url = $derived(`/api/projects/${projectId}/definition`);
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const visibleStatuses = $derived(statuses.filter(status => !status.hidden));

  onMount(() => {
    Promise.all([
      xfetch(url).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/item-options`).then(res => res.json()),
    ])
      .then(([definition, lookups]) => {
        criteria = (definition.data as ProjectDefinition).criteria;
        rules = (definition.data as ProjectDefinition).rules;
        types = lookups.data.types.filter((type: ItemLookup) => !type.hidden);
        statuses = lookups.data.statuses;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.definitionLoadError()));
  });

  const messages: Record<string, () => string> = {
    DEFINITION_LIMIT_REACHED: () => $LL.definitionLimit({ max: maxCriteria }),
  };

  async function failed(error: unknown) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : $LL.definitionSaveError());
  }

  const ofKind = (kind: DefinitionKind) => criteria.filter(criterion => criterion.kind === kind);
  const typeName = (typeId: string) => {
    const type = types.find(entry => entry.id === typeId);

    return type ? itemLookupName(type, 'types', $LL) : $LL.definitionAllTypes();
  };

  function add(event: SubmitEvent, kind: DefinitionKind) {
    event.preventDefault();
    const text = texts[kind].trim();
    if (saving || text === '') {
      return;
    }
    saving = true;

    xfetch(`${url}/criteria`, { method: 'POST', body: { kind, typeId: typeIds[kind], text } })
      .then(res => res.json())
      .then(result => {
        criteria = [...criteria, result.data];
        texts[kind] = '';
        notifications.success($LL.definitionSaved());
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function remove(criterion: DefinitionCriterion) {
    xfetch(`${url}/criteria/${criterion.id}`, { method: 'DELETE' })
      .then(() => {
        criteria = criteria.filter(other => other.id !== criterion.id);
      })
      .catch(failed);
  }

  function modeOf(kind: DefinitionKind, statusId: string): '' | DefinitionMode {
    return rules.find(rule => rule.kind === kind && rule.statusId === statusId)?.mode ?? '';
  }

  function setMode(kind: DefinitionKind, statusId: string, mode: '' | DefinitionMode) {
    const others = rules.filter(rule => !(rule.kind === kind && rule.statusId === statusId));
    const next = mode ? [...others, { kind, statusId, mode }] : others;

    xfetch(`${url}/rules`, { method: 'PUT', body: { rules: next } })
      .then(() => {
        rules = next;
        notifications.success($LL.definitionSaved());
      })
      .catch(failed);
  }

  const modeOptions = $derived([
    { value: '', label: $LL.definitionRuleNone() },
    { value: 'warn', label: $LL.definitionRuleWarn() },
    { value: 'block', label: $LL.definitionRuleBlock() },
  ]);
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="project-definition">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.definitionTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.definitionDescription()}</p>

  {#if loaded}
    <div class="space-y-8">
      {#each kinds as kind (kind)}
        <section aria-labelledby="definition-{kind}" data-testid="definition-{kind}">
          <h3 id="definition-{kind}" class="text-lg font-semibold dark:text-white">
            {kind === 'done' ? $LL.definitionDoneTitle() : $LL.definitionReadyTitle()}
          </h3>
          <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">
            {kind === 'done' ? $LL.definitionDoneHint() : $PL.definitionReadyHint()}
          </p>

          {#if ofKind(kind).length}
            <ul class="mb-3 divide-y divide-gray-200 rounded border border-gray-200 dark:divide-gray-700 dark:border-gray-700">
              {#each ofKind(kind) as criterion (criterion.id)}
                <li class="flex items-center gap-2 px-3 py-2" data-testid="definition-criterion">
                  <span class="min-w-0 flex-1 break-words dark:text-white" dir="auto">{criterion.text}</span>
                  <span class="shrink-0 text-sm text-gray-600 dark:text-gray-400">{typeName(criterion.typeId)}</span>
                  <button
                    type="button"
                    class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                    aria-label={$LL.definitionRemove({ text: criterion.text })}
                    title={$LL.definitionRemove({ text: criterion.text })}
                    onclick={() => remove(criterion)}
                  >
                    <X class="h-4 w-4" aria-hidden="true" />
                  </button>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.definitionNone()}</p>
          {/if}

          <form class="flex flex-wrap items-end gap-3" onsubmit={event => add(event, kind)}>
            <div class="min-w-[16rem] flex-1">
              <label class="sr-only" for="definition-{kind}-text">{$LL.definitionAdd()}</label>
              <TextInput
                bind:value={texts[kind]}
                id="definition-{kind}-text"
                dir="auto"
                maxlength={maxLength}
                placeholder={$LL.definitionPlaceholder()}
                data-testid="definition-{kind}-text"
              />
            </div>
            <div>
              <label class="sr-only" for="definition-{kind}-type">{$LL.definitionType()}</label>
              <SelectInput bind:value={typeIds[kind]} id="definition-{kind}-type">
                <option value="">{$LL.definitionAllTypes()}</option>
                {#each types as type (type.id)}
                  <option value={type.id}>{itemLookupName(type, 'types', $LL)}</option>
                {/each}
              </SelectInput>
            </div>
            <SolidButton type="submit" disabled={saving || texts[kind].trim() === ''} testid="definition-{kind}-add">
              {$LL.definitionAdd()}
            </SolidButton>
          </form>
        </section>
      {/each}

      <section aria-labelledby="definition-rules" data-testid="definition-rules">
        <h3 id="definition-rules" class="text-lg font-semibold dark:text-white">{$LL.definitionRulesTitle()}</h3>
        <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.definitionRulesHint()}</p>

        <div class="grid max-w-xl gap-3">
          <div class="flex items-center justify-between gap-3">
            <label class="font-bold text-gray-700 dark:text-gray-300" for="definition-rule-ready">
              {$LL.definitionReadyTitle()}: {$PL.definitionReadyRule()}
            </label>
            <SelectInput
              id="definition-rule-ready"
              value={modeOf('ready', '')}
              onchange={(event: Event) => setMode('ready', '', (event.target as HTMLSelectElement).value as '' | DefinitionMode)}
              data-testid="definition-rule-ready"
            >
              {#each modeOptions as option (option.value)}
                <option value={option.value}>{option.label}</option>
              {/each}
            </SelectInput>
          </div>

          {#each visibleStatuses as status (status.id)}
            <div class="flex items-center justify-between gap-3">
              <label class={`${labelClass} mb-0`} for="definition-rule-{status.id}">
                {$LL.definitionDoneTitle()}: {itemLookupName(status, 'statuses', $LL)}
              </label>
              <SelectInput
                id="definition-rule-{status.id}"
                value={modeOf('done', status.id)}
                onchange={(event: Event) =>
                  setMode('done', status.id, (event.target as HTMLSelectElement).value as '' | DefinitionMode)}
                data-testid="definition-rule-{status.id}"
              >
                {#each modeOptions as option (option.value)}
                  <option value={option.value}>{option.label}</option>
                {/each}
              </SelectInput>
            </div>
          {/each}
        </div>
      </section>
    </div>
  {/if}
</div>
