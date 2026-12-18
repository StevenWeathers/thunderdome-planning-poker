<script lang="ts">
  import { untrack } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import { anonymousMinimum, askedTypes, cycleTypes, periodName, periods } from './reviewCycles';

  import type { ReviewPeriod, ReviewStarter } from '../../types/reviewCycle';
  import type { ReviewTemplate, ReviewType } from '../../types/reviewTemplate';

  interface Props {
    starters: ReviewStarter[];
    templates: ReviewTemplate[];
    /** saved templates take a subscription on the hosted service */
    canUseSaved: boolean;
    onCreate: (body: Record<string, unknown>) => Promise<unknown>;
    onCancel: () => void;
    /** a project peer review asks only for its name, template, due date and whether it is anonymous */
    project?: boolean;
    initialName?: string;
    /** how many a project review would include, when known */
    participants?: number;
  }

  let { starters, templates, canUseSaved, onCreate, onCancel, project = false, initialName = '', participants }: Props = $props();

  // only where the name starts, which is then the reader's to change
  let name = $state(untrack(() => initialName));
  let dueDate = $state('');
  let anonymous = $state(false);
  let periodKind = $state<ReviewPeriod>('quarter');
  let startDate = $state('');
  let endDate = $state('');
  /** starter:key or template:id */
  let chosen = $state('');
  let types = $state<Partial<Record<ReviewType, boolean>>>({});
  let due = $state<Partial<Record<ReviewType, string>>>({});
  let peerCount = $state('3');
  let peerCap = $state('5');
  let problem = $state('');
  let saving = $state(false);

  const content = $derived(
    chosen.startsWith('starter:')
      ? starters.find(s => `starter:${s.key}` === chosen)?.content
      : templates.find(t => `template:${t.id}` === chosen),
  );
  /** a starter that asks nothing upward takes the upward starter's questions for it */
  const addsUpward = $derived(chosen.startsWith('starter:') && !!content && !askedTypes(content).includes('upward'));
  const asked = $derived<ReviewType[]>(content ? [...askedTypes(content), ...(addsUpward ? (['upward'] as const) : [])] : []);
  const running = $derived(cycleTypes.filter(type => types[type] && asked.includes(type)));

  const usable = $derived(
    project ? starters.filter(s => ['self', 'peer'].every(t => askedTypes(s.content).includes(t as ReviewType))) : starters,
  );

  function submitProject() {
    if (!name.trim() || !chosen || !dueDate) {
      problem = $LL.reviewCycleIncomplete();
      return;
    }
    problem = '';
    saving = true;
    const [source, key] = chosen.split(':');
    onCreate({ name, dueDate, anonymous, ...(source === 'starter' ? { starter: key } : { templateId: key }) }).finally(
      () => (saving = false),
    );
  }

  function submit(e: Event) {
    e.preventDefault();
    if (project) return submitProject();
    if (!name.trim() || !startDate || !endDate || !running.length || running.some(type => !due[type])) {
      problem = $LL.reviewCycleIncomplete();
      return;
    }
    if (endDate < startDate || running.some(type => due[type]! < startDate)) {
      problem = $LL.reviewCycleDatesWrong();
      return;
    }
    const limits = { peerCount: Number(peerCount), peerCap: Number(peerCap) };
    if (running.includes('peer') && !Object.values(limits).every(n => Number.isInteger(n) && n >= 1 && n <= 20)) {
      problem = $LL.reviewCyclePeerLimitsWrong();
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
      ...(running.includes('peer') ? limits : {}),
      ...(source === 'starter' ? { starter: key } : { templateId: key }),
    }).finally(() => (saving = false));
  }

  const label = 'mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<form class="space-y-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800" onsubmit={submit} novalidate>
  <h2 class="text-xl font-semibold text-gray-900 dark:text-white">
    {project ? $LL.projectReviewNew() : $LL.reviewCycleNew()}
  </h2>

  <div>
    <label class={label} for="cycle-name">{$LL.reviewCycleName()}</label>
    <TextInput id="cycle-name" bind:value={name} maxlength="100" />
  </div>

  {#if !project}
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
  {/if}

  <div>
    <label class={label} for="cycle-template">{$LL.reviewCycleTemplate()}</label>
    <SelectInput id="cycle-template" bind:value={chosen}>
      <option value="">{$LL.reviewCycleChooseTemplate()}</option>
      <optgroup label={$LL.reviewCycleStarters()}>
        {#each usable as starter (starter.key)}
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

  {#if project}
    <div>
      <label class={label} for="cycle-due">{$LL.projectReviewDue()}</label>
      <TextInput id="cycle-due" type="date" bind:value={dueDate} />
    </div>
    <div>
      <Checkbox bind:checked={anonymous} label={$LL.projectReviewAnonymous()} />
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectReviewAnonymousAbout()}</p>
      {#if anonymous && participants !== undefined && participants <= anonymousMinimum}
        <p class="mt-1 text-sm font-semibold text-amber-700 dark:text-amber-300" role="status">
          {$LL.projectReviewFewParticipants()}
        </p>
      {/if}
    </div>
  {:else}
    <fieldset>
      <legend class={label}>{$LL.reviewCycleTypes()}</legend>
      <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.reviewCycleTypesAbout()}</p>
      <ul class="space-y-2">
        {#each cycleTypes as type (type)}
          <li class="flex flex-wrap items-center gap-3">
            <div class="w-40">
              <Checkbox bind:checked={types[type]} disabled={!asked.includes(type)} label={reviewTypeName($LL, type)} />
            </div>
            {#if running.includes(type)}
              <div class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
                <span aria-hidden="true">{$LL.reviewCycleDue()}</span>
                <TextInput
                  type="date"
                  aria-label={$LL.reviewCycleDueFor({ type: reviewTypeName($LL, type) })}
                  bind:value={due[type]}
                />
              </div>
            {/if}
          </li>
        {/each}
      </ul>
      {#if running.includes('peer')}
        <div class="mt-3 grid gap-4 sm:grid-cols-2">
          <div>
            <label class={label} for="cycle-peer-count">{$LL.reviewPeerCount()}</label>
            <TextInput id="cycle-peer-count" type="number" min="1" max="20" bind:value={peerCount} />
          </div>
          <div>
            <label class={label} for="cycle-peer-cap">{$LL.reviewPeerCap()}</label>
            <TextInput id="cycle-peer-cap" type="number" min="1" max="20" bind:value={peerCap} />
          </div>
        </div>
      {/if}
      {#if addsUpward && running.includes('upward')}
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">{$LL.reviewCycleUpwardStarter()}</p>
      {/if}
    </fieldset>
  {/if}

  <p class="text-sm text-red-600 dark:text-red-400" role="status">{problem}</p>

  <div class="flex justify-end gap-2">
    <HollowButton onClick={onCancel}>{$LL.cancel()}</HollowButton>
    <SolidButton type="submit" disabled={saving}>{$LL.reviewCycleCreate()}</SolidButton>
  </div>
</form>
