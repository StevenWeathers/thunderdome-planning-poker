<script lang="ts">
  import { onMount } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import ObjectiveProgress from '../objective/ObjectiveProgress.svelte';
  import ObjectiveCheckIn from '../objective/ObjectiveCheckIn.svelte';
  import KeyResultForm from '../objective/KeyResultForm.svelte';
  import { statusKey } from '../objective/objectiveLabels';
  import { formatValue } from '../objective/objectiveScope';
  import { formatDay } from '../reviewCycle/reviewCycles';
  import GoalForm from './GoalForm.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Goal, GoalDetail } from '../../types/goal';
  import type { KeyResult, ObjectiveDetail } from '../../types/objective';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    /** whose goals, the person signed in when left out */
    userId?: string;
    /** the person is looking at their own goals, and may add to them */
    own?: boolean;
    /** show nothing at all where there is nothing to see */
    hideWhenEmpty?: boolean;
  }

  let { xfetch, notifications, organizationId, userId = '', own = false, hideWhenEmpty = false }: Props = $props();

  let goals = $state.raw<Goal[] | null>(null);
  const details = new SvelteMap<string, GoalDetail>();
  let editing = $state.raw<Goal | null | undefined>(undefined);
  let removing = $state.raw<Goal | null>(null);
  let checkingIn = $state.raw<GoalDetail | null>(null);
  let keyResultOf = $state.raw<{ goal: GoalDetail; keyResult: KeyResult | null } | null>(null);

  let removingResult = $state.raw<{ goalId: string; keyResult: KeyResult } | null>(null);

  const path = $derived(`/api/organizations/${organizationId}/goals`);

  function load() {
    return xfetch(userId ? `${path}?userId=${userId}` : path)
      .then(res => res.json())
      .then(result => (goals = result.data))
      .catch(() => {
        goals = [];
        if (!hideWhenEmpty) notifications.danger($LL.goalLoadError());
      });
  }

  function open(id: string) {
    return xfetch(`${path}/${id}`)
      .then(res => res.json())
      .then(result => details.set(id, result.data))
      .catch(() => notifications.danger($LL.goalLoadError()));
  }

  function toggle(id: string) {
    if (details.has(id)) details.delete(id);
    else open(id);
  }

  function changed(id?: string) {
    load();
    if (id) open(id);
  }

  function remove(url: string, then: () => void) {
    xfetch(url, { method: 'DELETE' })
      .then(then)
      .catch(() => notifications.danger($LL.goalSaveError()));
  }

  const muted = 'text-sm text-gray-600 dark:text-gray-400';

  onMount(load);
</script>

{#if goals && !(hideWhenEmpty && goals.length === 0)}
  <section class="my-4" data-testid="personal-goals">
    <div class="mb-2 flex flex-wrap items-center gap-2">
      <h2 class="grow text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.goals()}</h2>
      {#if own}
        <SolidButton onClick={() => (editing = null)} testid="goal-add">{$LL.goalAdd()}</SolidButton>
      {/if}
    </div>
    {#if goals.length === 0}
      <p class={muted}>{$LL.goalsEmpty()}</p>
    {/if}
    <ul class="space-y-3">
      {#each goals as goal (goal.id)}
        {@const detail = details.get(goal.id)}
        <li class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="personal-goal">
          <div class="flex flex-wrap items-center gap-3">
            <button
              type="button"
              class="grow break-words text-start text-lg font-semibold text-gray-900 hover:underline dark:text-white"
              aria-expanded={Boolean(detail)}
              onclick={() => toggle(goal.id)}
              dir="auto">{goal.title}</button
            >
            <ObjectiveProgress progress={goal.progress} status={goal.status} label={goal.title} />
          </div>
          <p class={muted}>
            {formatDay($locale, goal.periodStart)} – {formatDay($locale, goal.periodEnd)}
            {#if goal.objectiveTitle}· {$LL.objectiveParent()}: <bdi>{goal.objectiveTitle}</bdi>{/if}
          </p>
          {#if detail}
            {#if detail.description}
              <p class="mt-2 whitespace-pre-wrap break-words text-gray-700 dark:text-gray-300" dir="auto">
                {detail.description}
              </p>
            {/if}
            {#if detail.keyResults.length > 0}
              <ul class="mt-2 space-y-1">
                {#each detail.keyResults as keyResult (keyResult.id)}
                  <li class="flex flex-wrap items-center gap-3 text-gray-800 dark:text-gray-200">
                    <span class="grow break-words" dir="auto">
                      {keyResult.title}
                      <span class={muted}>
                        {formatValue(keyResult.currentValue)} / {formatValue(keyResult.targetValue)}
                        {keyResult.unit}
                      </span>
                    </span>
                    <ObjectiveProgress progress={keyResult.progress} label={keyResult.title} />
                    {#if detail.canEdit}
                      <HollowButton
                        onClick={() => (keyResultOf = { goal: detail, keyResult })}
                        options={{ 'aria-label': `${$LL.edit()} ${keyResult.title}` }}>{$LL.edit()}</HollowButton
                      >
                      <HollowButton
                        color="red"
                        onClick={() => (removingResult = { goalId: goal.id, keyResult })}
                        options={{ 'aria-label': `${$LL.delete()} ${keyResult.title}` }}>{$LL.delete()}</HollowButton
                      >
                    {/if}
                  </li>
                {/each}
              </ul>
            {/if}
            {#if detail.updates.length > 0}
              <h3 class="mt-3 font-semibold text-gray-700 dark:text-gray-300">{$LL.goalCheckIns()}</h3>
              <ul class="space-y-1">
                {#each detail.updates as update (update.id)}
                  <li class={muted}>
                    {new Date(update.createdAt).toLocaleDateString($locale)} · {$LL[statusKey(update.status)]()}
                    {#if update.note}· <bdi>{update.note}</bdi>{/if}
                  </li>
                {/each}
              </ul>
            {/if}
            {#if detail.canEdit}
              <div class="mt-3 flex flex-wrap justify-end gap-2">
                <HollowButton color="red" onClick={() => (removing = goal)}>{$LL.delete()}</HollowButton>
                <HollowButton onClick={() => (editing = goal)}>{$LL.goalEdit()}</HollowButton>
                <HollowButton
                  onClick={() => (keyResultOf = { goal: detail, keyResult: null })}
                  testid="goal-key-result-add">{$LL.keyResultAdd()}</HollowButton
                >
                <SolidButton onClick={() => (checkingIn = detail)} testid="goal-check-in">
                  {$LL.objectiveCheckIn()}
                </SolidButton>
              </div>
            {/if}
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}

{#if editing !== undefined}
  <GoalForm
    {xfetch}
    {notifications}
    {organizationId}
    goal={editing}
    toggleClose={() => (editing = undefined)}
    handleSaved={() => {
      const id = editing?.id;
      editing = undefined;
      changed(id);
    }}
  />
{/if}

{#if checkingIn}
  <ObjectiveCheckIn
    {xfetch}
    {notifications}
    objective={checkingIn as GoalDetail & Pick<ObjectiveDetail, 'keyResults'>}
    objectivePrefix="{path}/{checkingIn.id}"
    toggleClose={() => (checkingIn = null)}
    handleSaved={() => {
      const id = checkingIn?.id;
      checkingIn = null;
      changed(id);
    }}
  />
{/if}

{#if keyResultOf}
  <KeyResultForm
    {xfetch}
    {notifications}
    manualOnly
    keyResult={keyResultOf.keyResult}
    objectivePrefix="{path}/{keyResultOf.goal.id}"
    toggleClose={() => (keyResultOf = null)}
    handleSaved={() => {
      const id = keyResultOf?.goal.id;
      keyResultOf = null;
      changed(id);
    }}
  />
{/if}

{#if removingResult}
  <DeleteConfirmation
    confirmText={$LL.goalKeyResultDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (removingResult = null)}
    handleDelete={() => {
      const { goalId, keyResult } = removingResult!;
      removingResult = null;
      remove(`${path}/${goalId}/key-results/${keyResult.id}`, () => changed(goalId));
    }}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.goalDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => {
      const id = removing!.id;
      removing = null;
      remove(`${path}/${id}`, () => {
        details.delete(id);
        load();
      });
    }}
  />
{/if}
