<script lang="ts">
  import { onMount } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TeamUser } from '../../types/team';
  import type { Onboarding, OnboardingTemplate } from '../../types/onboarding';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the team */
    teamApi: string;
    templates: OnboardingTemplate[];
    toggleClose?: () => void;
    handleStarted?: (onboarding: Onboarding) => void;
  }

  let { xfetch, notifications, teamApi, templates, toggleClose = () => {}, handleStarted = () => {} }: Props = $props();

  type ProjectOption = { id: string; name: string };

  let members = $state<TeamUser[]>([]);
  let projects = $state<ProjectOption[]>([]);
  let templateId = $state('');
  let userId = $state('');
  let buddyId = $state('');
  let projectId = $state('');
  let saving = $state(false);

  $effect(() => {
    if (!templateId && templates.length) {
      templateId = templates[0].id;
    }
  });

  const chosen = $derived(templates.find(template => template.id === templateId));

  function onSubmit(event: Event) {
    event.preventDefault();
    if (!templateId || !userId || saving) {
      return;
    }
    saving = true;

    xfetch(`${teamApi}/onboarding`, {
      method: 'POST',
      body: { templateId, userId, buddyId, projectId },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.onboardingStartSuccess());
        handleStarted(result.data);
      })
      .catch(error => {
        saving = false;
        notifications.danger(
          error?.[1]?.status === 409 ? $LL.onboardingStartAlreadyError() : $LL.onboardingStartError(),
        );
      });
  }

  onMount(() => {
    xfetch(`${teamApi}/users?limit=100&offset=0`)
      .then(res => res.json())
      .then(result => {
        members = (result.data ?? []).filter((member: TeamUser) => !member.disabled);
      })
      .catch(() => {
        notifications.danger($LL.onboardingMembersError());
      });

    if (AppConfig.FeatureProject) {
      xfetch(`${teamApi}/projects?limit=100&offset=0`)
        .then(res => res.json())
        .then(result => {
          projects = result.data ?? [];
        })
        // making work items is optional, so what is left is a form without it
        .catch(() => {});
    }
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.onboardingStart()}>
  <form onsubmit={onSubmit} class="space-y-4" data-testid="onboarding-start-form">
    <h2 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.onboardingStart()}</h2>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingStartTemplate">
        {$LL.onboardingStartTemplate()}
      </label>
      <SelectInput bind:value={templateId} id="onboardingStartTemplate" name="onboardingStartTemplate" required>
        {#each templates as template (template.id)}
          <option value={template.id}>{template.name}</option>
        {/each}
      </SelectInput>
      {#if chosen}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {$LL.onboardingStepsCount({ count: chosen.steps.length })}
        </p>
      {/if}
    </div>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingStartMember">
        {$LL.onboardingStartMember()}
      </label>
      <SelectInput bind:value={userId} id="onboardingStartMember" name="onboardingStartMember" required>
        <option value="" disabled>{$LL.onboardingStartChoose()}</option>
        {#each members as member (member.id)}
          <option value={member.id}>{member.name}</option>
        {/each}
      </SelectInput>
    </div>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingStartBuddy">
        {$LL.onboardingStartBuddy()}
      </label>
      <SelectInput bind:value={buddyId} id="onboardingStartBuddy" name="onboardingStartBuddy">
        <option value="">{$LL.onboardingStartNoBuddy()}</option>
        {#each members.filter(member => member.id !== userId) as member (member.id)}
          <option value={member.id}>{member.name}</option>
        {/each}
      </SelectInput>
    </div>

    {#if projects.length}
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingStartProject">
          {$LL.onboardingStartProject()}
        </label>
        <SelectInput bind:value={projectId} id="onboardingStartProject" name="onboardingStartProject">
          <option value="">{$LL.onboardingStartNoProject()}</option>
          {#each projects as project (project.id)}
            <option value={project.id}>{project.name}</option>
          {/each}
        </SelectInput>
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.onboardingStartProjectHelp()}</p>
      </div>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={!templateId || !userId || saving} testid="onboarding-start-submit">
        {$LL.onboardingStart()}
      </SolidButton>
    </div>
  </form>
</Modal>
