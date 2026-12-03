<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import { Ban, ChevronDown, ChevronsDown, ChevronsUp, ChevronUp } from '@lucide/svelte';
  import Bars2 from '../icons/Bars2.svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import { onMount } from 'svelte';

  import type { NotificationService } from '../../types/notifications';

  // going by common Jira issue types for now
  const planTypes = [
    $LL.planTypeStory(),
    $LL.planTypeBug(),
    $LL.planTypeSpike(),
    $LL.planTypeEpic(),
    $LL.planTypeTask(),
    $LL.planTypeSubtask(),
  ];

  // going by common Jira issue priorities for now
  const priorities = [
    { name: $LL.planPriorityBlocker(), value: 1, icon: Ban },
    {
      name: $LL.planPriorityHighest(),
      value: 2,
      icon: ChevronsUp,
    },
    { name: $LL.planPriorityHigh(), value: 3, icon: ChevronUp },
    { name: $LL.planPriorityMedium(), value: 4, icon: Bars2 },
    { name: $LL.planPriorityLow(), value: 5, icon: ChevronDown },
    {
      name: $LL.planPriorityLowest(),
      value: 6,
      icon: ChevronsDown,
    },
  ];

  interface Props {
    handlePlanAdd?: any;
    toggleAddPlan?: any;
    handlePlanRevision?: any;
    notifications: NotificationService;
    planId?: string;
    planName?: string;
    planType?: any;
    referenceId?: string;
    planLink?: string;
    description?: string;
    acceptanceCriteria?: string;
    priority?: number;
  }

  let {
    handlePlanAdd = () => {},
    toggleAddPlan = () => {},
    handlePlanRevision = () => {},
    notifications,
    planId = '',
    planName = $bindable(''),
    planType = $bindable($LL.planTypeStory()),
    referenceId = $bindable(''),
    planLink = $bindable(''),
    description = $bindable(''),
    acceptanceCriteria = $bindable(''),
    priority = $bindable(99),
  }: Props = $props();

  let planNameTextInput: TextInput | null = $state(null);

  const isAbsolute = new RegExp('^([a-z]+://|//)', 'i');

  function handleSubmit(event: Event) {
    event.preventDefault();
    let invalidPlan = false;

    if (planLink !== '' && !isAbsolute.test(planLink)) {
      invalidPlan = true;
      notifications.danger($LL.planLinkInvalid());
    }

    const plan = {
      planName,
      type: planType,
      referenceId,
      link: planLink,
      description,
      acceptanceCriteria,
      priority,
    };

    if (!invalidPlan) {
      if (planId === '') {
        handlePlanAdd(plan);
      } else {
        plan.planId = planId;
        handlePlanRevision(plan);
      }

      toggleAddPlan();
    }
  }

  // Focus the plan name input field when the modal is opened
  onMount(() => {
    planNameTextInput?.focus();
  });
</script>

<Modal closeModal={toggleAddPlan} widthClasses="w-full md:w-11/12 max-w-screen-xl" ariaLabel={$LL.modalAddPokerStory()}>
  <form onsubmit={handleSubmit} name="addPlan">
    <div class="grid grid-cols-1 gap-6 pt-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div class="min-w-0 space-y-6">
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="planName">
            {$LL.planName()}
          </label>
          <TextInput
            id="planName"
            name="planName"
            bind:this={planNameTextInput}
            bind:value={planName}
            placeholder={$LL.planNamePlaceholder()}
          />
        </div>
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="storyDescription">
            {$LL.planDescription()}
          </label>
          <RichTextEditor
            content={description}
            label={$LL.planDescriptionPlaceholder()}
            id="storyDescription"
            onChange={(c: string) => (description = c)}
          />
        </div>
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="acceptanceCriteria">
            {$LL.planAcceptanceCriteria()}
          </label>
          <RichTextEditor
            content={acceptanceCriteria}
            label={$LL.planAcceptanceCriteriaPlaceholder()}
            id="acceptanceCriteria"
            onChange={(c: string) => (acceptanceCriteria = c)}
          />
        </div>
      </div>

      <aside
        class="flex flex-col gap-5 self-start rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
        aria-label={$LL.storyboardStoryDetails()}
      >
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="planType">
            {$LL.planType()}
          </label>
          <SelectInput name="planType" id="planType" bind:value={planType} required>
            <option value="" disabled>
              {$LL.planTypePlaceholder()}
            </option>
            {#each planTypes as pType}
              <option value={pType}>{pType}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="priority">
            {$LL.planPriority()}
          </label>
          <SelectInput name="priority" id="priority" bind:value={priority}>
            <option value={99} disabled>
              {$LL.planPriorityPlaceholder()}
            </option>
            {#each priorities as p}
              <option value={p.value}> <p.icon class="inline-block w-6 h-6" />{p.name}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="referenceId">
            {$LL.planReferenceId()}
          </label>
          <TextInput
            id="referenceId"
            name="referenceId"
            bind:value={referenceId}
            placeholder={$LL.planReferenceIdPlaceholder()}
          />
        </div>
        <div>
          <label class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" for="planLink">
            {$LL.planLink()}
          </label>
          <TextInput id="planLink" name="planLink" bind:value={planLink} placeholder={$LL.planLinkPlaceholder()} />
        </div>
        <div class="text-right">
          <SolidButton type="submit" testid="plan-save">{$LL.save()}</SolidButton>
        </div>
      </aside>
    </div>
  </form>
</Modal>
