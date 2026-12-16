<script lang="ts">
  import { Check, ExternalLink, Trash2 } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import { user } from '../../stores';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { dayLabel, teamOnboardingPath } from './onboarding';

  import type { Onboarding } from '../../types/onboarding';

  interface Props {
    onboarding: Onboarding;
    /** the new member, the buddy and the team's admins check steps off */
    canCheck?: boolean;
    canRemove?: boolean;
    /** names the team the checklist is of, for lists across teams */
    showTeam?: boolean;
    onCheck?: (stepId: string, done: boolean) => void;
    onRemove?: () => void;
  }

  let { onboarding, canCheck = false, canRemove = false, showTeam = false, onCheck, onRemove }: Props = $props();

  const percent = $derived(onboarding.stepsTotal ? Math.round((onboarding.stepsDone / onboarding.stepsTotal) * 100) : 0);
  const isBuddy = $derived(onboarding.buddy?.id === $user.id && onboarding.member.id !== $user.id);
</script>

<article
  class="rounded-lg bg-white p-4 shadow dark:bg-gray-800"
  aria-label="{onboarding.member.name} · {onboarding.title}"
  data-testid="onboarding-checklist"
>
  <header class="flex flex-wrap items-start justify-between gap-3">
    <div class="flex min-w-0 items-center gap-3">
      <UserAvatar
        warriorId={onboarding.member.id}
        avatar={onboarding.member.avatar}
        gravatarHash={onboarding.member.gravatarHash}
        pictureUrl={onboarding.member.pictureUrl}
        userName={onboarding.member.name}
        width={40}
        class="h-10 w-10 shrink-0 rounded-full"
      />
      <div class="min-w-0">
        <h3 class="truncate text-lg font-semibold text-gray-900 dark:text-white">{onboarding.member.name}</h3>
        <p class="truncate text-sm text-gray-600 dark:text-gray-400">
          {onboarding.title}
          {#if showTeam}
            ·
            <a
              class="text-blue-600 hover:underline dark:text-sky-400"
              href={teamOnboardingPath(onboarding.teamId, onboarding.organizationId, onboarding.departmentId)}
            >
              {onboarding.teamName}
            </a>
          {/if}
        </p>
        {#if onboarding.buddy}
          <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="onboarding-buddy">
            {isBuddy ? $LL.onboardingYouAreBuddy() : $LL.onboardingBuddyName({ name: onboarding.buddy.name })}
          </p>
        {/if}
      </div>
    </div>
    {#if canRemove}
      <button
        type="button"
        class="rounded p-1 text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
        aria-label={$LL.onboardingRemove()}
        title={$LL.onboardingRemove()}
        data-testid="onboarding-remove"
        onclick={() => onRemove?.()}
      >
        <Trash2 class="h-5 w-5" />
      </button>
    {/if}
  </header>

  <div class="mt-3">
    <div class="mb-1 flex flex-wrap items-center justify-between gap-2 text-sm text-gray-700 dark:text-gray-300">
      <span data-testid="onboarding-progress">
        {$LL.onboardingProgress({ done: onboarding.stepsDone, total: onboarding.stepsTotal })}
      </span>
      {#if onboarding.stepsOverdue > 0}
        <span
          class="rounded bg-red-100 px-2 py-0.5 text-xs font-semibold text-red-800 dark:bg-red-900/40 dark:text-red-200"
          data-testid="onboarding-overdue-count"
        >
          {$LL.onboardingOverdueCount({ count: onboarding.stepsOverdue })}
        </span>
      {/if}
    </div>
    <div
      class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"
      role="progressbar"
      aria-label={$LL.onboardingProgress({ done: onboarding.stepsDone, total: onboarding.stepsTotal })}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
    >
      <div class="h-full bg-green-500" style="width: {percent}%"></div>
    </div>
  </div>

  <ul class="mt-3 divide-y divide-gray-200 dark:divide-gray-700">
    {#each onboarding.steps as step (step.id)}
      <li class="flex items-start gap-3 py-2" data-testid="onboarding-step">
        <button
          type="button"
          role="checkbox"
          aria-checked={step.done}
          aria-label={step.text}
          disabled={!canCheck}
          class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-md border-2 border-indigo-400 bg-white disabled:cursor-default disabled:opacity-60 dark:bg-gray-800"
          onclick={() => onCheck?.(step.id, !step.done)}
        >
          {#if step.done}
            <Check class="h-4 w-4 text-green-500 dark:text-lime-300" />
          {/if}
        </button>
        <div class="min-w-0 flex-1">
          <span class="break-words text-gray-900 dark:text-gray-100 {step.done ? 'line-through opacity-60' : ''}">
            {step.text}
          </span>
          {#if step.link}
            <a
              class="ms-2 inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
              href={step.link}
              target={step.link.startsWith('/') ? undefined : '_blank'}
              rel="noopener noreferrer"
            >
              <ExternalLink class="h-4 w-4" />
              {$LL.onboardingOpenLink()}
            </a>
          {/if}
        </div>
        {#if step.dueOn && !step.done}
          <span
            class="shrink-0 text-sm {step.overdue
              ? 'font-semibold text-red-600 dark:text-red-400'
              : 'text-gray-600 dark:text-gray-400'}"
            data-testid={step.overdue ? 'onboarding-step-overdue' : undefined}
          >
            {step.overdue ? $LL.onboardingStepOverdue() : $LL.onboardingStepDue()}
            {dayLabel(step.dueOn, $locale)}
          </span>
        {/if}
      </li>
    {/each}
  </ul>
</article>
