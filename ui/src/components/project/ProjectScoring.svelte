<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { scoringMaxInputs, scoringModels, scoringRoles } from '../workitem/scoring';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CustomField, ScoringInput, ScoringModel, ScoringModelName } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  const url = $derived(`/api/projects/${projectId}/scoring`);
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  let loaded = $state(false);
  let saving = $state(false);
  let fields = $state<CustomField[]>([]);
  let current = $state<ScoringModel>({ model: '', inputs: [] });
  let model = $state<ScoringModelName | ''>('');
  // the field each role reads by its ID, empty for one that is made, or found by its name
  let assigned = $state<Record<string, string>>({});
  let weighted = $state<{ fieldId: string; weight: string }[]>([]);

  const roleNames = $derived<Record<string, string>>({
    reach: $LL.scoringInputReach(),
    impact: $LL.scoringInputImpact(),
    confidence: $LL.scoringInputConfidence(),
    effort: $LL.scoringInputEffort(),
    ease: $LL.scoringInputEase(),
    businessValue: $LL.scoringInputBusinessValue(),
    timeCriticality: $LL.scoringInputTimeCriticality(),
    riskReduction: $LL.scoringInputRiskReduction(),
    jobSize: $LL.scoringInputJobSize(),
    priority: $LL.scoringInputPriority(),
  });
  const modelNames = $derived<Record<ScoringModelName, string>>({
    rice: $LL.scoringModelRice(),
    ice: $LL.scoringModelIce(),
    wsjf: $LL.scoringModelWsjf(),
    moscow: $LL.scoringModelMoscow(),
    custom: $LL.scoringModelCustom(),
  });
  const modelHints = $derived<Record<ScoringModelName, string>>({
    rice: $LL.scoringHintRice(),
    ice: $LL.scoringHintIce(),
    wsjf: $LL.scoringHintWsjf(),
    moscow: $LL.scoringHintMoscow(),
    custom: $LL.scoringHintCustom(),
  });

  const kind = $derived(model === 'moscow' ? 'select' : 'number');
  const choices = $derived(fields.filter(field => field.type === kind));
  const roles = $derived(model && model !== 'custom' ? scoringRoles[model] : []);

  /** the assignment a model has, falling back on the field that is named as the role is */
  function assignmentsFor(next: ScoringModelName | '', saved: ScoringModel) {
    const out: Record<string, string> = {};
    if (next && next !== 'custom') {
      for (const role of scoringRoles[next]) {
        const known = saved.model === next ? saved.inputs.find(input => input.role === role) : undefined;
        const wanted = next === 'moscow' ? 'select' : 'number';
        const named = fields.find(
          field => field.type === wanted && field.name.toLowerCase() === (roleNames[role] ?? '').toLowerCase(),
        );
        out[role] = known?.fieldId ?? named?.id ?? '';
      }
    }

    return out;
  }

  function useSaved(saved: ScoringModel) {
    current = saved;
    model = saved.model;
    assigned = assignmentsFor(saved.model, saved);
    weighted =
      saved.model === 'custom' ? saved.inputs.map(input => ({ fieldId: input.fieldId, weight: String(input.weight) })) : [];
  }

  onMount(() => {
    Promise.all([xfetch(url).then(res => res.json()), xfetch(`/api/projects/${projectId}/custom-fields`).then(res => res.json())])
      .then(([scoring, customFields]) => {
        fields = customFields.data ?? [];
        useSaved(scoring.data as ScoringModel);
        loaded = true;
      })
      .catch(() => notifications.danger($LL.scoringLoadError()));
  });

  function changeModel(next: ScoringModelName | '') {
    model = next;
    assigned = assignmentsFor(next, current);
    if (next === 'custom' && weighted.length === 0) {
      weighted = [{ fieldId: '', weight: '1' }];
    }
  }

  const customValid = $derived(
    weighted.length > 0 &&
      weighted.every(row => row.fieldId !== '' && Number.isFinite(Number(row.weight)) && String(row.weight).trim() !== '') &&
      new Set(weighted.map(row => row.fieldId)).size === weighted.length,
  );
  const canSave = $derived(!saving && model !== '' && (model !== 'custom' || customValid));

  const messages: Record<string, () => string> = {
    CUSTOM_FIELD_LIMIT_REACHED: () => $LL.customFieldLimit({ max: 50 }),
    CUSTOM_FIELD_EXISTS: () => $LL.scoringFieldExists(),
  };

  async function failed(error: unknown, fallback: string) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : fallback);
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!canSave || model === '') {
      return;
    }
    saving = true;

    const inputs: Partial<ScoringInput>[] =
      model === 'custom'
        ? weighted.map(row => ({ fieldId: row.fieldId, weight: Number(row.weight) }))
        : roles.filter(role => assigned[role]).map(role => ({ role, fieldId: assigned[role], weight: 1 }));
    const names = Object.fromEntries(roles.map(role => [role, roleNames[role]]));

    xfetch(url, {
      method: 'PUT',
      body: {
        model,
        inputs,
        names,
        choices: model === 'moscow' ? [$LL.scoringChoiceMust(), $LL.scoringChoiceShould(), $LL.scoringChoiceCould(), $LL.scoringChoiceWont()] : [],
      },
    })
      .then(res => res.json())
      .then(async result => {
        // the fields it made are offered at once
        fields = (await xfetch(`/api/projects/${projectId}/custom-fields`).then(res => res.json())).data ?? fields;
        useSaved(result.data as ScoringModel);
        notifications.success($LL.scoringSaved());
      })
      .catch(error => failed(error, $LL.scoringSaveError()))
      .finally(() => (saving = false));
  }

  function remove() {
    xfetch(url, { method: 'DELETE' })
      .then(() => {
        useSaved({ model: '', inputs: [] });
        notifications.success($LL.scoringRemoved());
      })
      .catch(error => failed(error, $LL.scoringSaveError()));
  }

  const fieldName = (id: string) => fields.find(field => field.id === id)?.name ?? '';
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="project-scoring">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scoringTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.scoringDescription()}</p>

  {#if loaded}
    <form class="grid max-w-2xl gap-4" onsubmit={save}>
      <div>
        <label class={labelClass} for="scoring-model">{$LL.scoringModel()}</label>
        <SelectInput
          id="scoring-model"
          value={model}
          onchange={(event: Event) => changeModel((event.target as HTMLSelectElement).value as ScoringModelName | '')}
          data-testid="scoring-model"
        >
          <option value="">{$LL.scoringModelNone()}</option>
          {#each scoringModels as name (name)}
            <option value={name}>{modelNames[name]}</option>
          {/each}
        </SelectInput>
        {#if model}
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400" data-testid="scoring-hint">{modelHints[model]}</p>
        {/if}
      </div>

      {#if model && model !== 'custom'}
        <fieldset class="grid gap-3">
          <legend class={labelClass}>{$LL.scoringInputs()}</legend>
          {#each roles as role (role)}
            <div class="flex flex-wrap items-center justify-between gap-3">
              <label class="font-bold text-gray-700 dark:text-gray-300" for="scoring-input-{role}">{roleNames[role]}</label>
              <div class="min-w-64">
                <SelectInput id="scoring-input-{role}" bind:value={assigned[role]} data-testid="scoring-input-{role}">
                  <option value="">{$LL.scoringFieldMake({ name: roleNames[role] })}</option>
                  {#each choices as field (field.id)}
                    <option value={field.id}>{field.name}</option>
                  {/each}
                </SelectInput>
              </div>
            </div>
          {/each}
        </fieldset>
      {:else if model === 'custom'}
        <fieldset class="grid gap-3">
          <legend class={labelClass}>{$LL.scoringInputs()}</legend>
          {#each weighted as row, index (index)}
            <div class="flex flex-wrap items-end gap-3" data-testid="scoring-weighted">
              <div class="min-w-48 flex-1">
                <label class="sr-only" for="scoring-weighted-{index}">{$LL.scoringField()}</label>
                <SelectInput id="scoring-weighted-{index}" bind:value={row.fieldId}>
                  <option value="">{$LL.scoringField()}</option>
                  {#each choices as field (field.id)}
                    <option value={field.id}>{field.name}</option>
                  {/each}
                </SelectInput>
              </div>
              <div class="w-28">
                <label class="sr-only" for="scoring-weight-{index}">{$LL.scoringWeight()}</label>
                <TextInput
                  id="scoring-weight-{index}"
                  type="number"
                  step="any"
                  bind:value={row.weight}
                  placeholder={$LL.scoringWeight()}
                />
              </div>
              <button
                type="button"
                class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                aria-label={$LL.scoringRemoveField({ name: fieldName(row.fieldId) || String(index + 1) })}
                onclick={() => (weighted = weighted.filter((_, other) => other !== index))}
              >
                <X class="h-4 w-4" aria-hidden="true" />
              </button>
            </div>
          {/each}
          {#if weighted.length < scoringMaxInputs}
            <div>
              <HollowButton onClick={() => (weighted = [...weighted, { fieldId: '', weight: '1' }])} testid="scoring-add-field">
                {$LL.scoringAddField()}
              </HollowButton>
            </div>
          {/if}
        </fieldset>
      {/if}

      <div class="flex flex-wrap items-center gap-3">
        <SolidButton type="submit" disabled={!canSave} testid="scoring-save">{$LL.save()}</SolidButton>
        {#if current.model}
          <HollowButton color="red" onClick={remove} testid="scoring-remove">{$LL.scoringRemove()}</HollowButton>
        {/if}
      </div>
    </form>
  {/if}
</div>
