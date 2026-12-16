<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Plus, Trash2, Zap } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import OnboardingTemplateForm from './OnboardingTemplateForm.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OnboardingScope, OnboardingTemplate } from '../../types/onboarding';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner's onboarding */
    api: string;
    /** whose page it is, a template of another scope being the owner above's to change */
    scope: OnboardingScope;
    canManage?: boolean;
    /** told when the templates are loaded, for the page to offer starting one */
    onLoaded?: (templates: OnboardingTemplate[]) => void;
  }

  let { xfetch, notifications, api, scope, canManage = false, onLoaded }: Props = $props();

  let templates = $state<OnboardingTemplate[]>([]);
  let loaded = $state(false);
  let editing = $state<OnboardingTemplate | null>(null);
  let showForm = $state(false);
  let deleting = $state<OnboardingTemplate | null>(null);

  const scopeLabel = (value: OnboardingScope) =>
    ({ team: $LL.team(), department: $LL.department(), organization: $LL.organization() })[value];

  function load() {
    xfetch(`${api}/templates`)
      .then(res => res.json())
      .then(result => {
        templates = result.data ?? [];
        loaded = true;
        onLoaded?.(templates);
      })
      .catch(() => {
        notifications.danger($LL.onboardingTemplatesError());
      });
  }

  function remove() {
    const template = deleting;
    deleting = null;
    if (!template) {
      return;
    }

    xfetch(`${api}/templates/${template.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.onboardingTemplateDeleteSuccess());
        load();
      })
      .catch(() => {
        notifications.danger($LL.onboardingTemplateDeleteError());
      });
  }

  onMount(load);
</script>

<section aria-labelledby="onboarding-templates-heading" data-testid="onboarding-templates">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
    <h2 id="onboarding-templates-heading" class="text-2xl font-semibold text-gray-900 dark:text-white">
      {$LL.onboardingTemplates()}
    </h2>
    {#if canManage}
      <SolidButton
        onClick={() => {
          editing = null;
          showForm = true;
        }}
        testid="onboarding-template-add"
      >
        <Plus class="me-1 inline h-4 w-4" />
        {$LL.onboardingTemplateAdd()}
      </SolidButton>
    {/if}
  </div>

  {#if loaded && templates.length === 0}
    <p class="rounded-lg bg-white p-4 text-gray-600 shadow dark:bg-gray-800 dark:text-gray-400">
      {$LL.onboardingTemplatesEmpty()}
    </p>
  {:else}
    <ul class="space-y-3">
      {#each templates as template (template.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="onboarding-template">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <h3 class="break-words text-lg font-semibold text-gray-900 dark:text-white">{template.name}</h3>
              <p class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.onboardingStepsCount({ count: template.steps.length })}
                · {scopeLabel(template.scope)}
                {#if template.autoStart}
                  ·
                  <span class="inline-flex items-center gap-1 text-indigo-700 dark:text-yellow-300">
                    <Zap class="h-3 w-3" />
                    {$LL.onboardingTemplateStartsItself()}
                  </span>
                {/if}
              </p>
              {#if template.description}
                <p class="mt-1 break-words text-gray-700 dark:text-gray-300">{template.description}</p>
              {/if}
            </div>
            {#if canManage && template.scope === scope}
              <div class="flex shrink-0 gap-1">
                <button
                  type="button"
                  class="rounded p-1 text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
                  aria-label="{$LL.edit()} {template.name}"
                  data-testid="onboarding-template-edit"
                  onclick={() => {
                    editing = template;
                    showForm = true;
                  }}
                >
                  <Pencil class="h-5 w-5" />
                </button>
                <button
                  type="button"
                  class="rounded p-1 text-gray-600 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
                  aria-label="{$LL.delete()} {template.name}"
                  data-testid="onboarding-template-delete"
                  onclick={() => (deleting = template)}
                >
                  <Trash2 class="h-5 w-5" />
                </button>
              </div>
            {/if}
          </div>
          {#if template.steps.length}
            <ol class="mt-2 list-decimal space-y-1 ps-6 text-gray-800 dark:text-gray-200">
              {#each template.steps as step (step.id)}
                <li class="break-words">
                  {step.text}
                  {#if step.dueOffsetDays > 0}
                    <span class="text-sm text-gray-600 dark:text-gray-400">
                      ({$LL.onboardingStepDueOffset({ days: step.dueOffsetDays })})
                    </span>
                  {/if}
                </li>
              {/each}
            </ol>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>

{#if showForm}
  <OnboardingTemplateForm
    template={editing}
    {api}
    {xfetch}
    {notifications}
    toggleClose={() => (showForm = false)}
    handleSaved={() => {
      showForm = false;
      load();
    }}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    confirmText={$LL.onboardingTemplateDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
    permanent={false}
    handleDelete={remove}
    toggleDelete={() => (deleting = null)}
  />
{/if}
