<script lang="ts">
  import { untrack } from 'svelte';
  import { ArrowDown, ArrowUp, Pencil, X } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from './itemLookups';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemAcceptanceCriterion } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the criteria again */
    version?: string;
    /** an archived item's criteria stay as they are, and viewers read them */
    readOnly?: boolean;
    /** after the criteria changed */
    onChange?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '', readOnly = false, onChange = () => {} }: Props =
    $props();

  // as the server holds it to
  const maxCriteria = 50;
  const maxLength = 255;
  const maxStep = 500;

  let criteria = $state<ItemAcceptanceCriterion[]>([]);
  let loaded = $state(false);
  let text = $state('');
  let saving = $state(false);
  let editingId = $state<string | null>(null);
  let edit = $state({ text: '', given: '', when: '', then: '' });
  // the steps of a new criterion are asked for on request
  let showSteps = $state(false);
  let steps = $state({ given: '', when: '', then: '' });
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/acceptance-criteria`);
  const met = $derived(criteria.filter(criterion => criterion.met).length);

  function load() {
    const request = ++latest;

    xfetch(base)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          criteria = result.data;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemAcceptanceLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    ACCEPTANCE_CRITERION_INVALID: () => $LL.workItemAcceptanceTooLong({ max: maxLength, stepMax: maxStep }),
    ACCEPTANCE_LIMIT_REACHED: () => $LL.workItemAcceptanceLimit({ max: maxCriteria }),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  async function failed(error: unknown) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : $LL.workItemAcceptanceError());
    load();
  }

  function add(event: SubmitEvent) {
    event.preventDefault();
    if (saving || readOnly || text.trim() === '') {
      return;
    }
    saving = true;

    xfetch(base, { method: 'POST', body: { text, ...(showSteps ? steps : {}) } })
      .then(() => {
        text = '';
        steps = { given: '', when: '', then: '' };
        showSteps = false;
        onChange();
        load();
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function update(criterion: ItemAcceptanceCriterion, body: Record<string, unknown>) {
    return xfetch(`${base}/${criterion.id}`, { method: 'PUT', body })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  function toggle(criterion: ItemAcceptanceCriterion) {
    if (readOnly) {
      return;
    }
    // shown at once, the answer sets it right again if it failed
    const next = !criterion.met;
    criteria = criteria.map(c => (c.id === criterion.id ? { ...c, met: next } : c));
    update(criterion, { met: next });
  }

  function startEdit(criterion: ItemAcceptanceCriterion) {
    if (readOnly) {
      return;
    }
    editingId = criterion.id;
    edit = { text: criterion.text, given: criterion.given, when: criterion.when, then: criterion.then };
  }

  function saveEdit(event: SubmitEvent, criterion: ItemAcceptanceCriterion) {
    event.preventDefault();
    if (edit.text.trim() === '') {
      return;
    }
    editingId = null;
    update(criterion, { ...edit });
  }

  function move(criterion: ItemAcceptanceCriterion, position: number) {
    if (readOnly || position < 0 || position >= criteria.length) {
      return;
    }
    const rest = criteria.filter(c => c.id !== criterion.id);
    rest.splice(position, 0, criterion);
    criteria = rest;
    update(criterion, { position });
  }

  function remove(criterion: ItemAcceptanceCriterion) {
    xfetch(`${base}/${criterion.id}`, { method: 'DELETE' })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  function metText(criterion: ItemAcceptanceCriterion) {
    if (!criterion.met || !criterion.metAt) {
      return '';
    }
    const date = new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeStyle: 'short' }).format(
      new Date(criterion.metAt),
    );

    return $LL.workItemAcceptanceMetBy({ name: criterion.metByName, date });
  }

  const buttonClass =
    'rounded p-1 text-gray-500 hover:bg-gray-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 disabled:opacity-30 dark:hover:bg-gray-700';
  const areaClass =
    'w-full rounded border border-gray-300 px-2 py-1 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

{#if loaded && (!readOnly || criteria.length)}
  <section class="mt-8" aria-labelledby="item-acceptance" data-testid="item-acceptance">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-acceptance" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.workItemAcceptance()}
        {#if criteria.length}
          <span class="ms-2 text-base font-normal text-gray-600 dark:text-gray-300" dir="ltr" data-testid="acceptance-count">
            {met}/{criteria.length}
          </span>
        {/if}
      </h2>
    </div>

    {#if criteria.length}
      <div
        class="mb-2 h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
        role="progressbar"
        aria-label={$LL.workItemAcceptanceProgress({ met, total: criteria.length })}
        aria-valuemin={0}
        aria-valuemax={criteria.length}
        aria-valuenow={met}
      >
        <div class="h-full bg-green-600" style="width: {(met / criteria.length) * 100}%"></div>
      </div>

      <ul class="divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
        {#each criteria as criterion, index (criterion.id)}
          <li class="py-2" data-testid="acceptance-criterion">
            {#if editingId === criterion.id}
              <form class="space-y-2" onsubmit={event => saveEdit(event, criterion)}>
                <input
                  class={areaClass}
                  bind:value={edit.text}
                  maxlength={maxLength}
                  dir="auto"
                  aria-label={$LL.workItemAcceptance()}
                  data-testid="acceptance-edit-text"
                />
                {#each [['given', $LL.workItemAcceptanceGiven()], ['when', $LL.workItemAcceptanceWhen()], ['then', $LL.workItemAcceptanceThen()]] as [step, label] (step)}
                  <label class="flex items-start gap-2 text-sm dark:text-gray-200">
                    <span class="mt-1 w-16 shrink-0 font-semibold">{label}</span>
                    <textarea
                      class={areaClass}
                      rows="2"
                      maxlength={maxStep}
                      dir="auto"
                      bind:value={edit[step as 'given' | 'when' | 'then']}
                    ></textarea>
                  </label>
                {/each}
                <div class="flex gap-2">
                  <button
                    type="submit"
                    class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 dark:bg-sky-700 dark:hover:bg-sky-600"
                    >{$LL.save()}</button
                  >
                  <button
                    type="button"
                    class="rounded border border-gray-300 px-3 py-1 dark:border-gray-600 dark:text-white"
                    onclick={() => (editingId = null)}>{$LL.cancel()}</button
                  >
                </div>
              </form>
            {:else}
              <div class="flex items-start gap-2">
                <input
                  type="checkbox"
                  class="mt-1 h-4 w-4 shrink-0 rounded"
                  checked={criterion.met}
                  disabled={readOnly}
                  aria-label={$LL.workItemAcceptanceToggle({ text: criterion.text })}
                  onchange={() => toggle(criterion)}
                />
                <div class="min-w-0 flex-1 break-words dark:text-white" dir="auto">
                  <span class={criterion.met ? 'text-gray-500 line-through dark:text-gray-400' : ''}>{criterion.text}</span>
                  {#if criterion.given || criterion.when || criterion.then}
                    <dl class="mt-1 space-y-0.5 text-sm text-gray-700 dark:text-gray-300" data-testid="acceptance-steps">
                      {#each [[$LL.workItemAcceptanceGiven(), criterion.given], [$LL.workItemAcceptanceWhen(), criterion.when], [$LL.workItemAcceptanceThen(), criterion.then]] as [label, value] (label)}
                        {#if value}
                          <div class="flex gap-2">
                            <dt class="w-16 shrink-0 font-semibold">{label}</dt>
                            <dd class="whitespace-pre-line">{value}</dd>
                          </div>
                        {/if}
                      {/each}
                    </dl>
                  {/if}
                  {#if criterion.met && criterion.metAt}
                    <p class="mt-1 text-xs text-gray-600 dark:text-gray-400" data-testid="acceptance-met-by">
                      {metText(criterion)}
                    </p>
                  {/if}
                </div>
                {#if !readOnly}
                  <button
                    type="button"
                    class={buttonClass}
                    aria-label={$LL.workItemAcceptanceEdit({ text: criterion.text })}
                    title={$LL.workItemAcceptanceEdit({ text: criterion.text })}
                    data-testid="acceptance-edit"
                    onclick={() => startEdit(criterion)}
                  >
                    <Pencil class="h-4 w-4" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    class={buttonClass}
                    aria-label={$LL.workItemAcceptanceMoveUp({ text: criterion.text })}
                    title={$LL.workItemAcceptanceMoveUp({ text: criterion.text })}
                    disabled={index === 0}
                    onclick={() => move(criterion, index - 1)}
                  >
                    <ArrowUp class="h-4 w-4" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    class={buttonClass}
                    aria-label={$LL.workItemAcceptanceMoveDown({ text: criterion.text })}
                    title={$LL.workItemAcceptanceMoveDown({ text: criterion.text })}
                    disabled={index === criteria.length - 1}
                    onclick={() => move(criterion, index + 1)}
                  >
                    <ArrowDown class="h-4 w-4" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    class="{buttonClass} hover:text-red-700 dark:hover:text-red-300"
                    aria-label={$LL.workItemAcceptanceRemove({ text: criterion.text })}
                    title={$LL.workItemAcceptanceRemove({ text: criterion.text })}
                    data-testid="acceptance-remove"
                    onclick={() => remove(criterion)}
                  >
                    <X class="h-4 w-4" aria-hidden="true" />
                  </button>
                {/if}
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if !readOnly}
      <form class="mt-2 space-y-2" onsubmit={add}>
        <label for="item-acceptance-add" class="sr-only">{$LL.workItemAcceptanceAdd()}</label>
        <TextInput
          bind:value={text}
          id="item-acceptance-add"
          dir="auto"
          maxlength={maxLength}
          placeholder={$LL.workItemAcceptancePlaceholder()}
        />
        <label class="flex items-center gap-2 text-sm dark:text-gray-200">
          <input type="checkbox" class="h-4 w-4 rounded" bind:checked={showSteps} data-testid="acceptance-steps-toggle" />
          {$LL.workItemAcceptanceSteps()}
        </label>
        {#if showSteps}
          {#each [['given', $LL.workItemAcceptanceGiven()], ['when', $LL.workItemAcceptanceWhen()], ['then', $LL.workItemAcceptanceThen()]] as [step, label] (step)}
            <label class="flex items-start gap-2 text-sm dark:text-gray-200">
              <span class="mt-1 w-16 shrink-0 font-semibold">{label}</span>
              <textarea
                class={areaClass}
                rows="2"
                maxlength={maxStep}
                dir="auto"
                data-testid="acceptance-new-{step}"
                bind:value={steps[step as 'given' | 'when' | 'then']}
              ></textarea>
            </label>
          {/each}
        {/if}
        <button
          type="submit"
          class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 disabled:opacity-50 dark:bg-sky-700 dark:hover:bg-sky-600"
          disabled={saving || text.trim() === ''}
          data-testid="acceptance-add"
        >
          {$LL.workItemAcceptanceAdd()}
        </button>
      </form>
    {/if}
  </section>
{/if}
