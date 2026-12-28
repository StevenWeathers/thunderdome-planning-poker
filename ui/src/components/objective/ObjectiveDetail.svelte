<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Badge from '../global/Badge.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import ObjectiveForm from './ObjectiveForm.svelte';
  import ObjectiveProgress from './ObjectiveProgress.svelte';
  import ObjectiveCheckIn from './ObjectiveCheckIn.svelte';
  import RiskRefLink from '../risk/RiskRefLink.svelte';
  import KeyResultForm from './KeyResultForm.svelte';
  import KeyResultWork from './KeyResultWork.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { sourceKey, statusColor, statusKey } from './objectiveLabels';
  import { formatValue, objectiveHref, percent } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { KeyResultDetail, ObjectiveDetail } from '../../types/objective';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the objective */
    apiPrefix: string;
    objectiveId: string;
    /** may change the objective and its key results, which the admins of the owner can */
    canManage: boolean;
    onLoaded?: (objective: ObjectiveDetail) => void;
  }

  let { xfetch, notifications, apiPrefix, objectiveId, canManage, onLoaded }: Props = $props();

  const objectivePrefix = $derived(`${apiPrefix}/objectives/${objectiveId}`);
  let objective = $state<ObjectiveDetail | null>(null);
  let editing = $state(false);
  let checkingIn = $state(false);
  let keyResultForm = $state<{ keyResult: KeyResultDetail | null } | null>(null);
  let deletingKeyResult = $state<KeyResultDetail | null>(null);

  function load() {
    xfetch(objectivePrefix)
      .then(res => res.json())
      .then(result => {
        objective = result.data;
        onLoaded?.(result.data);
      })
      .catch(() => notifications.danger($LL.objectiveError()));
  }

  function handleDeleteKeyResult() {
    const keyResult = deletingKeyResult;
    deletingKeyResult = null;
    if (!keyResult) return;

    xfetch(`${objectivePrefix}/key-results/${keyResult.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.keyResultDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.keyResultDeleteError()));
  }

  function saved() {
    editing = false;
    checkingIn = false;
    keyResultForm = null;
    load();
  }

  const dateTime = (value: string) => new Date(value).toLocaleString($locale);
  const valueText = (keyResult: KeyResultDetail) =>
    `${formatValue(keyResult.currentValue)} / ${formatValue(keyResult.targetValue)}${keyResult.unit ? ` ${keyResult.unit}` : ''}`;

  onMount(load);
</script>

{#if objective}
  <div class="space-y-8 text-gray-800 dark:text-gray-200" data-testid="objective-detail">
    <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h2 class="break-words text-2xl font-semibold dark:text-white" data-testid="objective-title">
            {objective.title}
          </h2>
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
            {objective.scopeName}
            · {objective.periodStart} – {objective.periodEnd}
            {#if objective.ownerName}· {$LL.objectiveOwner()}: {objective.ownerName}{/if}
            {#if objective.parentTitle}
              · {$LL.objectiveParent()}: <span data-testid="objective-parent">{objective.parentTitle}</span>
            {/if}
          </p>
        </div>
        <div class="flex items-center gap-2">
          {#if objective.canCheckIn}
            <SolidButton onClick={() => (checkingIn = true)} testid="objective-check-in">
              {$LL.objectiveCheckIn()}
            </SolidButton>
          {/if}
          {#if canManage}
            <HollowButton onClick={() => (editing = true)} testid="objective-edit">{$LL.edit()}</HollowButton>
          {/if}
        </div>
      </div>
      <div class="mt-3">
        <ObjectiveProgress progress={objective.progress} status={objective.status} label={objective.title} />
        {#if objective.statusNote}
          <p class="mt-2 whitespace-pre-line break-words text-sm" data-testid="objective-status-note">
            {objective.statusNote}
          </p>
        {/if}
      </div>
      {#if objective.description}
        <p class="mt-3 whitespace-pre-line break-words text-gray-700 dark:text-gray-300">{objective.description}</p>
      {/if}
    </section>

    <section aria-labelledby="key-results-heading">
      <div class="mb-2 flex items-center justify-between">
        <h3 id="key-results-heading" class="text-xl font-semibold font-rajdhani uppercase dark:text-white">
          {$LL.keyResults()}
        </h3>
        {#if canManage}
          <SolidButton onClick={() => (keyResultForm = { keyResult: null })} testid="key-result-add">
            {$LL.keyResultAdd()}
          </SolidButton>
        {/if}
      </div>
      {#if objective.keyResults.length === 0}
        <p class="text-gray-600 dark:text-gray-400" data-testid="key-results-none">{$LL.keyResultsNone()}</p>
      {:else}
        <ul class="space-y-3">
          {#each objective.keyResults as keyResult (keyResult.id)}
            <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="key-result">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="min-w-0">
                  <span class="break-words font-semibold" data-testid="key-result-title">{keyResult.title}</span>
                  <Badge label={$LL[sourceKey(keyResult.source)]()} class="ms-2 !px-2 !py-0.5 text-xs" />
                </div>
                <div class="flex items-center gap-3">
                  <span class="text-sm tabular-nums text-gray-700 dark:text-gray-300" data-testid="key-result-value">
                    {keyResult.source === 'manual'
                      ? valueText(keyResult)
                      : $LL.keyResultWorkDone({ done: keyResult.workDone, total: keyResult.workTotal })}
                  </span>
                  <div
                    class="h-2 w-32 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
                    role="progressbar"
                    aria-label={keyResult.title}
                    aria-valuemin="0"
                    aria-valuemax="100"
                    aria-valuenow={percent(keyResult.progress)}
                  >
                    <div class="h-full bg-blue-500" style="width: {percent(keyResult.progress)}%"></div>
                  </div>
                  <span class="w-10 text-sm tabular-nums" data-testid="key-result-percent">
                    {percent(keyResult.progress)}%
                  </span>
                  {#if canManage}
                    <button
                      type="button"
                      class="text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
                      aria-label="{$LL.edit()} {keyResult.title}"
                      onclick={() => (keyResultForm = { keyResult })}
                      data-testid="key-result-edit"
                    >
                      <Pencil class="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      class="text-gray-600 hover:text-red-600 dark:text-gray-400"
                      aria-label="{$LL.delete()} {keyResult.title}"
                      onclick={() => (deletingKeyResult = keyResult)}
                      data-testid="key-result-delete"
                    >
                      <Trash2 class="h-4 w-4" />
                    </button>
                  {/if}
                </div>
              </div>
              {#if keyResult.source !== 'manual'}
                <KeyResultWork {xfetch} {notifications} {objectivePrefix} {keyResult} {canManage} changed={load} />
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </section>

    {#if objective.childCount > 0}
      <section aria-labelledby="children-heading">
        <h3 id="children-heading" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
          {$LL.objectiveChildren()}
        </h3>
        <ul class="space-y-2">
          {#each objective.children as child (child.id)}
            <li
              class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-white p-3 shadow dark:bg-gray-800"
              data-testid="objective-child"
            >
              <span class="min-w-0 break-words">
                <a
                  class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={objectiveHref(child)}
                >
                  {child.title}
                </a>
                <span class="ms-2 text-sm text-gray-600 dark:text-gray-400">{child.scopeName}</span>
              </span>
              <ObjectiveProgress progress={child.progress} status={child.status} label={child.title} />
            </li>
          {/each}
        </ul>
        {#if objective.children.length < objective.childCount}
          <p class="mt-2 text-sm italic text-gray-600 dark:text-gray-400" data-testid="objective-children-hidden">
            {$LL.objectiveChildrenHidden({ count: objective.childCount - objective.children.length })}
          </p>
        {/if}
      </section>
    {/if}

    <section aria-labelledby="history-heading">
      <h3 id="history-heading" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.objectiveHistory()}
      </h3>
      {#if objective.updates.length === 0}
        <p class="text-gray-600 dark:text-gray-400" data-testid="objective-history-none">
          {$LL.objectiveHistoryNone()}
        </p>
      {:else}
        <ol class="space-y-3">
          {#each objective.updates as update (update.id)}
            <li class="rounded-lg bg-white p-3 shadow dark:bg-gray-800" data-testid="objective-update">
              <div class="flex flex-wrap items-center gap-2 text-sm text-gray-600 dark:text-gray-400">
                <Badge
                  label={$LL[statusKey(update.status)]()}
                  color={statusColor(update.status)}
                  class="!px-2 !py-0.5 text-xs"
                />
                <span>{percent(update.progress)}%</span>
                <span>· {update.userName || $LL.objectiveUnknownUser()}</span>
                <time datetime={update.createdAt}>· {dateTime(update.createdAt)}</time>
              </div>
              {#if update.note}
                <p class="mt-1 whitespace-pre-line break-words">{update.note}</p>
              {/if}
              {#if update.risks?.length}
                <ul class="mt-1 space-y-1">
                  {#each update.risks as risk (risk.id)}
                    <li><RiskRefLink {risk} /></li>
                  {/each}
                </ul>
              {/if}
              {#if update.keyResults.length}
                <ul class="mt-1 text-sm text-gray-600 dark:text-gray-400">
                  {#each update.keyResults as value (value.keyResultId)}
                    <li>{value.title}: {formatValue(value.value)}</li>
                  {/each}
                </ul>
              {/if}
            </li>
          {/each}
        </ol>
      {/if}
    </section>
  </div>

  {#if editing}
    <ObjectiveForm
      {objective}
      {apiPrefix}
      toggleClose={() => (editing = false)}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if checkingIn}
    <ObjectiveCheckIn
      {objective}
      {objectivePrefix}
      toggleClose={() => (checkingIn = false)}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if keyResultForm}
    <KeyResultForm
      keyResult={keyResultForm.keyResult}
      {objectivePrefix}
      toggleClose={() => (keyResultForm = null)}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if deletingKeyResult}
    <DeleteConfirmation
      toggleDelete={() => (deletingKeyResult = null)}
      handleDelete={handleDeleteKeyResult}
      confirmText={$LL.keyResultDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
{/if}
