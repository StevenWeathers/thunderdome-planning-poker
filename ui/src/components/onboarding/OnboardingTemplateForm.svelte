<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { ArrowDown, ArrowUp, Plus, X } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { maxDescription, maxDueDays, maxName, maxStepLink, maxStepText, maxSteps } from './onboarding';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OnboardingTemplate, OnboardingTemplateStep } from '../../types/onboarding';

  interface Props {
    template?: OnboardingTemplate | null;
    /** the API path of the owner's onboarding */
    api: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    toggleClose?: () => void;
    handleSaved?: () => void;
  }

  let { template = null, api, xfetch, notifications, toggleClose = () => {}, handleSaved = () => {} }: Props = $props();

  // a step being edited has a key of its own, as a new one has no ID yet
  let nextKey = 0;
  type Draft = OnboardingTemplateStep & { key: number };
  const draft = (step?: Partial<OnboardingTemplateStep>): Draft => ({
    id: '',
    text: '',
    link: '',
    dueOffsetDays: 0,
    ...step,
    key: nextKey++,
  });

  let name = $state(untrack(() => template?.name ?? ''));
  let description = $state(untrack(() => template?.description ?? ''));
  let autoStart = $state(untrack(() => template?.autoStart ?? false));
  let steps = $state<Draft[]>(untrack(() => (template?.steps ?? []).map(step => draft(step))));
  let saving = $state(false);
  let nameInput: any;

  const heading = $derived(template ? $LL.onboardingTemplateEdit() : $LL.onboardingTemplateAdd());
  const valid = $derived(name.trim() !== '' && steps.every(step => step.text.trim() !== ''));

  function move(index: number, by: number) {
    const to = index + by;
    if (to < 0 || to >= steps.length) {
      return;
    }
    const next = [...steps];
    [next[index], next[to]] = [next[to], next[index]];
    steps = next;
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    if (!valid || saving) {
      return;
    }
    saving = true;

    xfetch(template ? `${api}/templates/${template.id}` : `${api}/templates`, {
      method: template ? 'PUT' : 'POST',
      body: {
        name,
        description,
        autoStart,
        steps: steps.map(({ id, text, link, dueOffsetDays }) => ({
          id,
          text,
          link,
          dueOffsetDays: Number(dueOffsetDays) || 0,
        })),
      },
    })
      .then(() => {
        notifications.success($LL.onboardingTemplateSaveSuccess());
        handleSaved();
      })
      .catch(error => {
        saving = false;
        const status = error?.[1]?.status;
        notifications.danger(
          status === 409 ? $LL.onboardingTemplateLimitError() : $LL.onboardingTemplateSaveError(),
        );
      });
  }

  onMount(() => nameInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={heading} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4" data-testid="onboarding-template-form">
    <h2 class="text-xl font-semibold text-gray-900 dark:text-white">{heading}</h2>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingTemplateName">
        {$LL.name()}
      </label>
      <TextInput
        bind:value={name}
        bind:this={nameInput}
        id="onboardingTemplateName"
        name="onboardingTemplateName"
        maxlength={maxName}
        autocomplete="off"
        required
      />
    </div>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="onboardingTemplateDescription">
        {$LL.description()}
      </label>
      <TextInput
        bind:value={description}
        id="onboardingTemplateDescription"
        name="onboardingTemplateDescription"
        maxlength={maxDescription}
        autocomplete="off"
      />
    </div>

    <div>
      <Checkbox bind:checked={autoStart} id="onboardingTemplateAutoStart" label={$LL.onboardingTemplateAutoStart()} />
      <p class="ms-8 text-sm text-gray-600 dark:text-gray-400">{$LL.onboardingTemplateAutoStartHelp()}</p>
    </div>

    <fieldset>
      <legend class="mb-2 font-bold text-gray-700 dark:text-gray-400">{$LL.onboardingSteps()}</legend>
      <ol class="space-y-3">
        {#each steps as step, index (step.key)}
          <li class="rounded border border-gray-300 p-3 dark:border-gray-700" data-testid="onboarding-template-step">
            <div class="flex items-start gap-2">
              <div class="min-w-0 flex-1 space-y-2">
                <TextInput
                  bind:value={step.text}
                  aria-label={$LL.onboardingStepText({ number: index + 1 })}
                  placeholder={$LL.onboardingStepTextPlaceholder()}
                  maxlength={maxStepText}
                  autocomplete="off"
                  required
                />
                <div class="flex flex-wrap gap-2">
                  <div class="min-w-0 flex-1">
                    <TextInput
                      bind:value={step.link}
                      aria-label={$LL.onboardingStepLink({ number: index + 1 })}
                      placeholder={$LL.onboardingStepLinkPlaceholder()}
                      maxlength={maxStepLink}
                      autocomplete="off"
                    />
                  </div>
                  <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
                    {$LL.onboardingStepDueAfter()}
                    <input
                      type="number"
                      min="0"
                      max={maxDueDays}
                      bind:value={step.dueOffsetDays}
                      aria-label={$LL.onboardingStepDueDays({ number: index + 1 })}
                      class="w-20 rounded border border-gray-300 px-2 py-1 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
                    />
                  </label>
                </div>
              </div>
              <div class="flex shrink-0 flex-col">
                <button
                  type="button"
                  class="rounded p-1 text-gray-600 hover:text-gray-900 disabled:opacity-30 dark:text-gray-400 dark:hover:text-white"
                  aria-label={$LL.onboardingStepMoveUp({ number: index + 1 })}
                  disabled={index === 0}
                  onclick={() => move(index, -1)}
                >
                  <ArrowUp class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class="rounded p-1 text-gray-600 hover:text-gray-900 disabled:opacity-30 dark:text-gray-400 dark:hover:text-white"
                  aria-label={$LL.onboardingStepMoveDown({ number: index + 1 })}
                  disabled={index === steps.length - 1}
                  onclick={() => move(index, 1)}
                >
                  <ArrowDown class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class="rounded p-1 text-gray-600 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
                  aria-label={$LL.onboardingStepRemove({ number: index + 1 })}
                  onclick={() => (steps = steps.filter(other => other !== step))}
                >
                  <X class="h-4 w-4" />
                </button>
              </div>
            </div>
          </li>
        {/each}
      </ol>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">{$LL.onboardingStepHelp()}</p>
      <div class="mt-2">
        <HollowButton
          onClick={() => (steps = [...steps, draft()])}
          disabled={steps.length >= maxSteps}
          testid="onboarding-step-add"
        >
          <Plus class="me-1 inline h-4 w-4" />
          {$LL.onboardingStepAdd()}
        </HollowButton>
      </div>
    </fieldset>

    <div class="text-right">
      <SolidButton type="submit" disabled={!valid || saving} testid="onboarding-template-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
