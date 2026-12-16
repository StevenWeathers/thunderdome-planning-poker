<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import OnboardingChecklist from './OnboardingChecklist.svelte';
  import OnboardingStartForm from './OnboardingStartForm.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Onboarding, OnboardingTemplate } from '../../types/onboarding';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the team */
    teamApi: string;
    /** the templates the team can start */
    templates: OnboardingTemplate[];
    /** admins of the team start and remove checklists, and see everyone's */
    canManage?: boolean;
    /** viewers read what concerns them */
    canWrite?: boolean;
  }

  let { xfetch, notifications, teamApi, templates, canManage = false, canWrite = true }: Props = $props();

  let list = $state<Onboarding[]>([]);
  let loaded = $state(false);
  let starting = $state(false);
  let removing = $state<Onboarding | null>(null);

  const overdue = $derived(list.reduce((total, onboarding) => total + onboarding.stepsOverdue, 0));

  const mayCheck = (onboarding: Onboarding) =>
    canWrite && (canManage || onboarding.member.id === $user.id || onboarding.buddy?.id === $user.id);

  function load() {
    xfetch(`${teamApi}/onboarding`)
      .then(res => res.json())
      .then(result => {
        list = result.data ?? [];
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.onboardingError());
      });
  }

  function check(onboarding: Onboarding, stepId: string, done: boolean) {
    xfetch(`${teamApi}/onboarding/${onboarding.id}/steps/${stepId}`, { method: 'PUT', body: { done } })
      .then(res => res.json())
      .then(result => {
        // a checklist that is complete is no longer in progress
        list = result.data.completedAt
          ? list.filter(other => other.id !== onboarding.id)
          : list.map(other => (other.id === onboarding.id ? result.data : other));
        if (result.data.completedAt) {
          notifications.success($LL.onboardingComplete({ name: result.data.member.name }));
        }
      })
      .catch(() => {
        notifications.danger($LL.onboardingStepError());
      });
  }

  function remove() {
    const onboarding = removing;
    removing = null;
    if (!onboarding) {
      return;
    }

    xfetch(`${teamApi}/onboarding/${onboarding.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.onboardingRemoveSuccess());
        list = list.filter(other => other.id !== onboarding.id);
      })
      .catch(() => {
        notifications.danger($LL.onboardingRemoveError());
      });
  }

  onMount(load);
</script>

<section aria-labelledby="onboarding-progress-heading" data-testid="onboarding-in-progress">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
    <div>
      <h2 id="onboarding-progress-heading" class="text-2xl font-semibold text-gray-900 dark:text-white">
        {$LL.onboardingInProgress()}
      </h2>
      {#if loaded && list.length > 0}
        <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="onboarding-summary">
          {$LL.onboardingSummary({ count: list.length, overdue })}
        </p>
      {/if}
    </div>
    {#if canManage && canWrite}
      <SolidButton onClick={() => (starting = true)} disabled={templates.length === 0} testid="onboarding-start">
        <Plus class="me-1 inline h-4 w-4" />
        {$LL.onboardingStart()}
      </SolidButton>
    {/if}
  </div>

  {#if loaded && list.length === 0}
    <p class="rounded-lg bg-white p-4 text-gray-600 shadow dark:bg-gray-800 dark:text-gray-400">
      {canManage && templates.length === 0 ? $LL.onboardingNeedsTemplate() : $LL.onboardingNoneInProgress()}
    </p>
  {:else}
    <div class="space-y-4">
      {#each list as onboarding (onboarding.id)}
        <OnboardingChecklist
          {onboarding}
          canCheck={mayCheck(onboarding)}
          canRemove={canManage && canWrite}
          onCheck={(stepId, done) => check(onboarding, stepId, done)}
          onRemove={() => (removing = onboarding)}
        />
      {/each}
    </div>
  {/if}
</section>

{#if starting}
  <OnboardingStartForm
    {xfetch}
    {notifications}
    {teamApi}
    {templates}
    toggleClose={() => (starting = false)}
    handleStarted={() => {
      starting = false;
      load();
    }}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.onboardingRemoveConfirm({ name: removing.member.name })}
    confirmBtnText={$LL.remove()}
    permanent={false}
    handleDelete={remove}
    toggleDelete={() => (removing = null)}
  />
{/if}
