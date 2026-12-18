<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import { askedTypes, cycleTypes, periodName, periods } from './reviewCycles';

  import type { ReviewPeriod, ReviewStarter } from '../../types/reviewCycle';
  import type { ReviewTemplate, ReviewType } from '../../types/reviewTemplate';

  interface Props {
    starters: ReviewStarter[];
    templates: ReviewTemplate[];
    /** saved templates take a subscription on the hosted service */
    canUseSaved: boolean;
    onCreate: (body: Record<string, unknown>) => Promise<unknown>;
    onCancel: () => void;
  }

  let { starters, templates, canUseSaved, onCreate, onCancel }: Props = $props();

  let name = $state('');
  let periodKind = $state<ReviewPeriod>('quarter');
  let startDate = $state('');
  let endDate = $state('');
  /** starter:key or template:id */
  let chosen = $state('');
  let types = $state<Partial<Record<ReviewType, boolean>>>({});
  let due = $state<Partial<Record<ReviewType, string>>>({});
  let problem = $state('');
  let saving = $state(false);

  const content = $derived(
    chosen.startsWith('starter:')
      ? starters.find(s => `starter:${s.key}` === chosen)?.content
      : templates.find(t => `template:${t.id}` === chosen),
  );
  const asked = $derived(content ? askedTypes(content) : []);
  const running = $derived(cycleTypes.filter(type => types[type] && asked.includes(type)));

  function submit(e: Event) {
    e.preventDefault();
    if (!name.trim() || !startDate || !endDate || !running.length || running.some(type => !due[type])) {
      problem = $LL.reviewCycleIncomplete();
      return;
    }
    if (endDate < startDate || running.some(type => due[type]! < startDate)) {
      problem = $LL.reviewCycleDatesWrong();
      return;
    }
    problem = '';
    saving = true;
    const [source, key] = chosen.split(':');
    onCreate({
      name,
      periodKind,
      startDate,
      endDate,
      dueDates: Object.fromEntries(running.map(type => [type, due[type]])),
      ...(source === 'starter' ? { starter: key } : { templateId: key }),
    }).finally(() => (saving = false));
  }

  const label = 'mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<form class="space-y-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800" onsubmit={submit} novalidate>
  <h2 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.reviewCycleNew()}</h2>

  <div>
    <label class={label} for="cycle-name">{$LL.reviewCycleName()}</label>
    <TextInput id="cycle-name" bind:value={name} maxlength="100" />
  </div>

  <div class="grid gap-4 sm:grid-cols-3">
    <div>
      <label class={label} for="cycle-period">{$LL.reviewCyclePeriod()}</label>
      <SelectInput id="cycle-period" bind:value={periodKind}>
        {#each periods as period (period)}
          <option value={period}>{periodName($LL, period)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={label} for="cycle-start">{$LL.reviewCycleStart()}</label>
      <TextInput id="cycle-start" type="date" bind:value={startDate} />
    </div>
    <div>
      <label class={label} for="cycle-end">{$LL.reviewCycleEnd()}</label>
      <TextInput id="cycle-end" type="date" bind:value={endDate} />
    </div>
  </div>

  <div>
    <label class={label} for="cycle-template">{$LL.reviewCycleTemplate()}</label>
    <SelectInput id="cycle-template" bind:value={chosen}>
      <option value="">{$LL.reviewCycleChooseTemplate()}</option>
      <optgroup label={$LL.reviewCycleStarters()}>
        {#each starters as starter (starter.key)}
          <option value="starter:{starter.key}">{starter.content.name}</option>
        {/each}
      </optgroup>
      {#if canUseSaved && templates.length}
        <optgroup label={$LL.reviewTemplates()}>
          {#each templates as template (template.id)}
            <option value="template:{template.id}">{template.name}</option>
          {/each}
        </optgroup>
      {/if}
    </SelectInput>
  </div>

  <fieldset>
    <legend class={label}>{$LL.reviewCycleTypes()}</legend>
    <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.reviewCycleTypesAbout()}</p>
    <ul class="space-y-2">
      {#each cycleTypes as type (type)}
        <li class="flex flex-wrap items-center gap-3">
          <label class="flex w-40 items-center gap-2 text-gray-800 dark:text-gray-200">
            <input type="checkbox" bind:checked={types[type]} disabled={!asked.includes(type)} />
            {reviewTypeName($LL, type)}
          </label>
          {#if running.includes(type)}
            <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              {$LL.reviewCycleDue()}
              <input
                type="date"
                class="rounded border border-gray-300 px-2 py-1 dark:border-gray-700 dark:bg-gray-900"
                aria-label={$LL.reviewCycleDueFor({ type: reviewTypeName($LL, type) })}
                bind:value={due[type]}
              />
            </label>
          {/if}
        </li>
      {/each}
    </ul>
  </fieldset>

  <p class="text-sm text-red-600 dark:text-red-400" role="status">{problem}</p>

  <div class="flex justify-end gap-2">
    <HollowButton onClick={onCancel}>{$LL.cancel()}</HollowButton>
    <SolidButton type="submit" disabled={saving}>{$LL.reviewCycleCreate()}</SolidButton>
  </div>
</form>
