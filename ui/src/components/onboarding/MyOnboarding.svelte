<script lang="ts">
  import { onMount } from 'svelte';

  import OnboardingChecklist from './OnboardingChecklist.svelte';
  import { teamApi } from './onboarding';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Onboarding } from '../../types/onboarding';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let list = $state<Onboarding[]>([]);

  function check(onboarding: Onboarding, stepId: string, done: boolean) {
    xfetch(`${teamApi(onboarding.teamId)}/onboarding/${onboarding.id}/steps/${stepId}`, {
      method: 'PUT',
      body: { done },
    })
      .then(res => res.json())
      .then(result => {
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

  onMount(() => {
    xfetch(`/api/users/${$user.id}/onboarding`)
      .then(res => res.json())
      .then(result => {
        list = result.data ?? [];
      })
      // the section is left out when it can't be had, as My Work is of the work items
      .catch(() => {});
  });
</script>

{#if list.length > 0}
  <section class="mb-8" aria-labelledby="my-onboarding-heading" data-testid="my-onboarding">
    <h2 id="my-onboarding-heading" class="mb-4 text-2xl font-bold text-slate-900 dark:text-white">
      {$LL.onboarding()}
    </h2>
    <div class="space-y-4">
      {#each list as onboarding (onboarding.id)}
        <OnboardingChecklist
          {onboarding}
          showTeam={true}
          canCheck={true}
          onCheck={(stepId, done) => check(onboarding, stepId, done)}
        />
      {/each}
    </div>
  </section>
{/if}
