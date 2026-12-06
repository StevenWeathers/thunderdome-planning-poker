<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { AppConfig } from '../../config';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    storyboardId: string;
    teamId?: string;
    journeyEnabled: boolean;
    storyTemplate: boolean;
    sendSocketEvent: (type: string, value: string) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    closeModal: () => void;
  }

  let {
    storyboardId,
    teamId = '',
    journeyEnabled,
    storyTemplate,
    sendSocketEvent,
    xfetch,
    notifications,
    closeModal,
  }: Props = $props();

  type Scope = 'team' | 'organization' | 'global';

  let organizationId = $state('');
  // team and organization templates need a subscription when subscriptions are on
  let subscribed = $state(!AppConfig.SubscriptionsEnabled);
  let name = $state('');
  let description = $state('');
  let scope = $state<Scope | ''>('');
  let saving = $state(false);
  let saved = $state(false);

  const isAdmin = $derived($user.rank === 'ADMIN');
  const scopes = $derived.by(() => {
    const options: Array<{ value: Scope; label: string }> = [];
    if (teamId && subscribed) {
      options.push({ value: 'team', label: $LL.storyboardTemplateScopeTeam() });
      if (organizationId) {
        options.push({ value: 'organization', label: $LL.storyboardTemplateScopeOrganization() });
      }
    }
    if (isAdmin) {
      options.push({ value: 'global', label: $LL.storyboardTemplateScopeGlobal() });
    }

    return options;
  });

  $effect(() => {
    if (scope === '' || !scopes.some(option => option.value === scope)) {
      scope = scopes[0]?.value ?? '';
    }
  });

  onMount(() => {
    if (!teamId) {
      return;
    }
    xfetch(`/api/teams/${teamId}`)
      .then(res => res.json())
      .then(result => {
        organizationId = result.data.team?.organization_id ?? '';
        subscribed = !AppConfig.SubscriptionsEnabled || Boolean(result.data.team?.subscribed);
      })
      .catch(() => {
        notifications.danger($LL.storyboardTemplateScopesFailed());
      });
  });

  const endpoint = (value: Scope) => {
    switch (value) {
      case 'team':
        return `/api/teams/${teamId}/storyboard-templates`;
      case 'organization':
        return `/api/organizations/${organizationId}/storyboard-templates`;
      default:
        return '/api/admin/storyboard-templates';
    }
  };

  async function saveTemplate(event: Event) {
    event.preventDefault();
    if (scope === '' || name.trim() === '') {
      return;
    }
    saving = true;
    saved = false;
    try {
      await xfetch(endpoint(scope), {
        method: 'POST',
        body: { storyboardId, name: name.trim(), description: description.trim() },
      });
      saved = true;
      name = '';
      description = '';
      notifications.success($LL.storyboardTemplateSaved());
    } catch (error: any) {
      notifications.danger(
        error?.[1]?.status === 403 ? $LL.storyboardTemplateSaveForbidden() : $LL.storyboardTemplateSaveFailed(),
      );
    } finally {
      saving = false;
    }
  }

  const section = 'rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30';
  const heading = 'mb-2 text-lg font-bold text-gray-900 dark:text-gray-100';
  const help = 'mb-3 text-sm text-gray-600 dark:text-gray-400';
</script>

<Modal {closeModal} widthClasses="w-full md:w-2/3 max-w-2xl" ariaLabel={$LL.storyboardBoardSetup()}>
  <div class="flex flex-col gap-5 pt-6" data-testid="board-setup-modal">
    <section class={section} aria-labelledby="setup-journey-heading">
      <h2 id="setup-journey-heading" class={heading}>{$LL.storyboardJourney()}</h2>
      <p class={help}>{$LL.storyboardJourneyHelp()}</p>
      <label class="inline-flex items-center gap-2 text-gray-800 dark:text-gray-200">
        <input
          type="checkbox"
          checked={journeyEnabled}
          onchange={event =>
            sendSocketEvent('set_journey_enabled', JSON.stringify({ enabled: (event.target as HTMLInputElement).checked }))}
          data-testid="journey-toggle"
        />
        {$LL.storyboardJourneyShow()}
      </label>
    </section>

    <section class={section} aria-labelledby="setup-story-template-heading">
      <h2 id="setup-story-template-heading" class={heading}>{$LL.storyboardStoryTemplate()}</h2>
      <p class={help}>{$LL.storyboardStoryTemplateHelp()}</p>
      <label class="inline-flex items-center gap-2 text-gray-800 dark:text-gray-200">
        <input
          type="checkbox"
          checked={storyTemplate}
          onchange={event =>
            sendSocketEvent('set_story_template', JSON.stringify({ enabled: (event.target as HTMLInputElement).checked }))}
          data-testid="story-template-toggle"
        />
        {$LL.storyboardStoryTemplateDefault()}
      </label>
    </section>

    <section class={section} aria-labelledby="setup-template-heading">
      <h2 id="setup-template-heading" class={heading}>{$LL.storyboardSaveAsTemplate()}</h2>
      <p class={help}>{$LL.storyboardSaveAsTemplateHelp()}</p>
      {#if scopes.length === 0}
        <p class="text-sm text-gray-700 dark:text-gray-300" data-testid="template-no-scope">
          {$LL.storyboardTemplateNoScope()}
        </p>
      {:else}
        <form class="flex flex-col gap-3" onsubmit={saveTemplate}>
          <div>
            <label class="mb-1 block text-sm text-gray-700 dark:text-gray-300" for="templateName">
              {$LL.storyboardTemplateName()}
            </label>
            <TextInput id="templateName" name="templateName" bind:value={name} maxlength="255" required />
          </div>
          <div>
            <label class="mb-1 block text-sm text-gray-700 dark:text-gray-300" for="templateDescription">
              {$LL.storyboardTemplateDescription()}
            </label>
            <TextInput id="templateDescription" name="templateDescription" bind:value={description} maxlength="2000" />
          </div>
          <div>
            <label class="mb-1 block text-sm text-gray-700 dark:text-gray-300" for="templateScope">
              {$LL.storyboardTemplateScope()}
            </label>
            <select
              id="templateScope"
              class="w-full rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-800 dark:text-gray-100 p-2"
              bind:value={scope}
              data-testid="template-scope"
            >
              {#each scopes as option (option.value)}
                <option value={option.value}>{option.label}</option>
              {/each}
            </select>
          </div>
          <div class="flex items-center gap-3">
            <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="template-save">
              {$LL.storyboardSaveAsTemplate()}
            </SolidButton>
            {#if saved}
              <span class="text-sm text-green-700 dark:text-lime-400" role="status" data-testid="template-saved">
                {$LL.storyboardTemplateSaved()}
              </span>
            {/if}
          </div>
        </form>
      {/if}
    </section>
  </div>
</Modal>
