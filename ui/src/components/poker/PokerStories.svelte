<script lang="ts">
  import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME } from 'svelte-dnd-action';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { Ban, ChevronDown, CircleHelp, ChevronsDown, ChevronsUp, ChevronUp, EllipsisVertical, ExternalLink, Grip } from '@lucide/svelte';
  import SubMenu from '../global/SubMenu.svelte';
  import SubMenuItem from '../global/SubMenuItem.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Bars2 from '../icons/Bars2.svelte';
  import AddPlan from './AddStory.svelte';
  import ViewPlan from './ViewStory.svelte';
  import ImportModal from './ImportModal.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { PokerUser } from '../../types/poker';
  import Badge from '../global/Badge.svelte';
  import { sumPoints } from './consensus';
  import { getNextStory } from './storyProgress';
  import { onMount } from 'svelte';

  interface Props {
    plans?: any;
    isFacilitator?: boolean;
    sendSocketEvent?: any;
    notifications: NotificationService;
    xfetch: ApiClient;
    gameId?: string;
    gameOver?: boolean;
    users?: Array<PokerUser>;
    pointValues?: Array<string>;
    hideVoterIdentity?: boolean;
    /** whether stories are opened for voting from the list */
    canActivate?: boolean;
  }

  let {
    plans = $bindable([]),
    isFacilitator = false,
    sendSocketEvent = (event: string, value: string) => {},
    notifications,
    xfetch,
    gameId = '',
    gameOver = false,
    users = [],
    pointValues = [],
    hideVoterIdentity = false,
    canActivate = true,
  }: Props = $props();

  let nextStoryId = $derived(canActivate ? getNextStory(plans, plans.find(p => p.active)?.id)?.id : undefined);

  let defaultPlan = {
    id: '',
    name: '',
    type: $LL.planTypeStory(),
    referenceId: '',
    link: '',
    description: '',
    acceptanceCriteria: '',
    priority: 99,
  };

  let priorities = {
    99: {
      name: '',
      icon: false,
    },
    1: {
      name: $LL.planPriorityBlocker(),
      icon: Ban,
    },
    2: {
      name: $LL.planPriorityHighest(),
      icon: ChevronsUp,
    },
    3: {
      name: $LL.planPriorityHigh(),
      icon: ChevronUp,
    },
    4: {
      name: $LL.planPriorityMedium(),
      icon: Bars2,
    },
    5: {
      name: $LL.planPriorityLow(),
      icon: ChevronDown,
    },
    6: {
      name: $LL.planPriorityLowest(),
      icon: ChevronsDown,
    },
  };

  let showAddPlan = $state(false);
  let showViewPlan = $state(false);
  let selectedPlan = $state({ ...defaultPlan });
  let storysShow = $state('unpointed');
  // narrows the list, a game with a few stories needs none of it
  let query = $state('');
  let typeFilter = $state('');
  let priorityFilter = $state('');
  const FILTER_FROM = 6;
  let showImport = $state(false);

  $effect(() => {
    if (gameOver) {
      storysShow = 'all';
    }
  });

  onMount(() => {
    if (gameOver) {
      storysShow = 'all';
    }
  });

  /** opens the form for a new story */
  export function addStory() {
    if (!showAddPlan) {
      toggleAddPlan(null)();
    }
  }

  const toggleImport = () => {
    showImport = !showImport;
  };

  const toggleAddPlan = (planId: string | null) => () => {
    if (planId) {
      selectedPlan = plans.find(p => p.id === planId);
    } else {
      selectedPlan = { ...defaultPlan };
    }
    showAddPlan = !showAddPlan;
  };

  const togglePlanView = (planId: string | null) => () => {
    if (planId) {
      selectedPlan = plans.find(p => p.id === planId);
    } else {
      selectedPlan = { ...defaultPlan };
    }
    showViewPlan = !showViewPlan;
  };

  const handleWorkItems = (itemIds: string[]) => sendSocketEvent('add_work_items', JSON.stringify({ itemIds }));

  const handlePlanAdd = newPlan => {
    sendSocketEvent('add_plan', JSON.stringify(newPlan));
  };

  const activatePlan = (id: string) => () => {
    sendSocketEvent('activate_plan', id);
  };

  const handlePlanRevision = updatedPlan => {
    sendSocketEvent('revise_plan', JSON.stringify(updatedPlan));
  };

  const handlePlanDeletion = (planId: string) => () => {
    sendSocketEvent('burn_plan', planId);
  };

  const toggleShow = (show: string) => () => {
    storysShow = show;
  };

  let pointedPlans = $derived(plans.filter(p => p.points !== ''));
  let totalPoints = $derived(sumPoints(pointedPlans));
  let unpointedPlans = $derived(plans.filter(p => p.points === ''));

  // event handlers
  function handleDndConsider(e: CustomEvent) {
    plans = e.detail.items;
  }

  function handleDndFinalize(e: CustomEvent) {
    const storyId = e.detail.info.id;

    plans = e.detail.items;

    const matchedStory = plans.find(i => i.id === storyId);

    if (matchedStory) {
      // determine what story to place story before
      const matchedStoryIndex = plans.indexOf(matchedStory);
      const sibling = plans[matchedStoryIndex + 1];
      const placeBefore = sibling ? sibling.id : '';

      sendSocketEvent(
        'story_arrange',
        JSON.stringify({
          story_id: storyId,
          before_story_id: placeBefore,
        }),
      );
    }
  }

  let hasAnyLinks = $derived(plans.some(p => p.link !== ''));
  let showFilters = $derived(plans.length >= FILTER_FROM);
  let planTypes = $derived([...new Set(plans.map(p => p.type).filter(Boolean))]);
  let planPriorities = $derived(
    [...new Set(plans.map(p => p.priority))].filter(priority => priorities[priority]?.name).sort((a, b) => a - b),
  );
  let filtering = $derived(showFilters && (query.trim() !== '' || typeFilter !== '' || priorityFilter !== ''));
  const matchesFilters = (plan: any) => {
    if (!showFilters) {
      return true;
    }
    const text = query.trim().toLowerCase();

    return (
      (text === '' || `${plan.name} ${plan.referenceId}`.toLowerCase().includes(text)) &&
      (typeFilter === '' || plan.type === typeFilter) &&
      (priorityFilter === '' || String(plan.priority) === priorityFilter)
    );
  };
  const isShown = (plan: any) =>
    matchesFilters(plan) &&
    !((plan.points === '' && storysShow === 'pointed') || (plan.points !== '' && storysShow === 'unpointed'));
  let anyShown = $derived(plans.some(isShown));
</script>

<div class="shadow-lg mb-4">
  <div class="flex items-center bg-gray-200 dark:bg-gray-700 p-4 rounded-t-lg">
    <div class="w-1/3">
      <h3 class="text-3xl leading-tight font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.plans()}
      </h3>
    </div>
    <div class="w-2/3 text-right">
      {#if isFacilitator && !gameOver}
        <HollowButton onClick={toggleImport} color="blue">
          {$LL.importPlans()}
        </HollowButton>
        <HollowButton onClick={toggleAddPlan(null)} testid="plans-add" options={{ 'aria-keyshortcuts': 'n' }}>
          {$LL.planAdd()}
        </HollowButton>
      {/if}
    </div>
  </div>

  <ul class="flex border-b border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800">
    <li class="-mb-px me-1">
      <button
        class="{storysShow === 'unpointed'
          ? 'border-b border-blue-500 dark:border-sky-300 text-blue-600 dark:text-sky-300 hover:text-blue-800 dark:hover:text-sky-600'
          : 'hover:text-blue-600 dark:hover:text-sky-300 text-blue-400 dark:text-sky-600'}
                bg-white dark:bg-gray-800 inline-block py-4 px-4 font-semibold"
        onclick={toggleShow('unpointed')}
        data-testid="plans-unpointed"
      >
        {$LL.unpointed({ count: unpointedPlans.length })}
      </button>
    </li>
    <li class="me-1">
      <button
        class="{storysShow === 'pointed'
          ? 'border-b border-blue-500 dark:border-sky-300 text-blue-600 dark:text-sky-300 hover:text-blue-800 dark:hover:text-sky-600'
          : 'hover:text-blue-600 dark:hover:text-sky-300 text-blue-400 dark:text-sky-600'}
                bg-white dark:bg-gray-800 inline-block py-4 px-4 font-semibold"
        onclick={toggleShow('pointed')}
        data-testid="plans-pointed"
      >
        {$LL.pointed({ count: pointedPlans.length })}
      </button>
    </li>
    <li class="me-1">
      <button
        class="{storysShow === 'all'
          ? 'border-b border-blue-500 dark:border-sky-300 text-blue-600 dark:text-sky-300 hover:text-blue-800 dark:hover:text-sky-600'
          : 'hover:text-blue-600 dark:hover:text-sky-300 text-blue-400 dark:text-sky-600'}
                  bg-white dark:bg-gray-800 inline-block py-4 px-4 font-semibold"
        onclick={toggleShow('all')}
        data-testid="plans-all"
      >
        {$LL.allStoryWithCount({ count: plans.length })}
      </button>
    </li>
  </ul>

  {#if showFilters}
    <div class="flex flex-wrap gap-2 p-4 bg-white dark:bg-gray-800 border-b border-gray-300 dark:border-gray-600" data-testid="plan-filters">
      <div class="min-w-48 flex-1">
        <TextInput
          bind:value={query}
          type="search"
          placeholder={$LL.pokerSearchStories()}
          aria-label={$LL.pokerSearchStories()}
          class="!py-2 !text-base"
          data-testid="plan-search"
        />
      </div>
      <div class="w-40">
        <SelectInput bind:value={typeFilter} aria-label={$LL.planType()} data-testid="plan-filter-type">
          <option value="">{$LL.pokerAllTypes()}</option>
          {#each planTypes as type (type)}
            <option value={type}>{type}</option>
          {/each}
        </SelectInput>
      </div>
      <div class="w-44">
        <SelectInput bind:value={priorityFilter} aria-label={$LL.planPriority()} data-testid="plan-filter-priority">
          <option value="">{$LL.pokerAllPriorities()}</option>
          {#each planPriorities as priority (priority)}
            <option value={String(priority)}>{priorities[priority].name}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
  {/if}

  <div
    class="relative"
    use:dndzone={{
      items: plans,
      type: 'story',
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'],
      dragDisabled: !isFacilitator || gameOver || filtering,
    }}
    onconsider={handleDndConsider}
    onfinalize={handleDndFinalize}
  >
    {#each plans as plan (plan.id)}
      <!-- the story being pointed, and the one to point next, stand out with a coloured outline and a tab in its top border -->
      {@const mark = gameOver ? '' : plan.active ? 'active' : plan.id === nextStoryId ? 'next' : ''}
      <div
        class="relative flex items-center border-b border-gray-300 dark:border-gray-700 p-4 bg-white dark:bg-gray-800 {mark ===
        'active'
          ? 'pt-7 ring-2 ring-inset ring-green-500 dark:ring-lime-400 bg-green-50 dark:bg-lime-400/10'
          : mark === 'next'
            ? 'pt-7 ring-2 ring-inset ring-amber-500 dark:ring-amber-400 bg-amber-50 dark:bg-amber-400/10'
            : ''} {isShown(plan) ? '' : ' hidden'}"
        data-testid="plan"
        data-storyid={plan.id}
        draggable={isFacilitator && !gameOver}
      >
        {#if mark === 'active'}
          <span
            class="absolute start-3 top-0 rounded-b bg-green-500 px-2 text-xs font-semibold uppercase leading-5 text-white dark:bg-lime-400 dark:text-gray-900"
            data-testid="plan-active"
          >
            {$LL.active()}
          </span>
        {:else if mark === 'next'}
          <span
            class="absolute start-3 top-0 rounded-b bg-amber-500 px-2 text-xs font-semibold uppercase leading-5 text-amber-950 dark:bg-amber-400"
            data-testid="plan-next"
          >
            {$LL.nextStory()}
          </span>
        {/if}
        <div class="flex-grow font-bold align-middle dark:text-white me-1">
          <div class="flex items-center gap-2">
            {#if isFacilitator && !gameOver}
              <span><Grip class="inline-block text-gray-400 dark:text-gray-500" /></span>
            {/if}

            {#if hasAnyLinks}
              <div class="w-5 flex-shrink-0 flex justify-center">
                {#if plan.link !== ''}
                  <a href={plan.link} target="_blank" class="text-blue-800 dark:text-sky-400">
                    <ExternalLink class="inline-block" />
                  </a>
                {/if}
              </div>
            {/if}

            <Badge label={plan.type} testId="plan-type" />

            <div class="flex items-center gap-1">
              {#if plan.referenceId}[{plan.referenceId}]{/if}
              {#if priorities[plan.priority]}
                {@const SvelteComponent = priorities[plan.priority].icon}
                <SvelteComponent class="inline-block w-6 h-6" />
              {/if}
            </div>

            <span data-testid="plan-name" class="flex-1">{plan.name}</span>
            {@render needsInfoBadge(plan)}
          </div>
        </div>

        <div class="lg:flex-none text-right">
          {#if plan.points !== ''}
            <div
              class="inline-block font-bold text-green-600 dark:text-lime-400
                        border-green-500 dark:border-lime-400 border px-2 py-1 rounded me-1"
              data-testid="plan-points"
            >
              {plan.points}
            </div>
          {/if}
          <HollowButton color="blue" onClick={togglePlanView(plan.id)} testid="plan-view">
            {$LL.view()}
          </HollowButton>
          {#if isFacilitator && !gameOver}
            <!-- on a phone the row actions go in a menu, they wrap over the name otherwise -->
            <div class="hidden md:inline">
              {#if !plan.active}
                <HollowButton color="red" onClick={handlePlanDeletion(plan.id)} testid="plan-delete">
                  {$LL.delete()}
                </HollowButton>
              {/if}
              <HollowButton color="purple" onClick={toggleAddPlan(plan.id)} testid="plan-edit">
                {$LL.edit()}
              </HollowButton>
              {#if canActivate && !plan.active}
                <HollowButton onClick={activatePlan(plan.id)} testid="plan-activate">
                  {$LL.activate()}
                </HollowButton>
              {/if}
            </div>
            <div class="inline-block md:hidden align-middle">
              <SubMenu class="w-40" relativeClass="z-20">
                {#snippet button({ toggleSubmenu })}
                  <button
                    type="button"
                    class="p-2 rounded text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700"
                    aria-haspopup="true"
                    aria-label={$LL.pokerMoreActions()}
                    onclick={toggleSubmenu}
                    data-testid="plan-menu"
                  >
                    <EllipsisVertical class="w-5 h-5" />
                  </button>
                {/snippet}
                {#snippet children({ toggleSubmenu })}
                  {#if canActivate && !plan.active}
                    <SubMenuItem
                      onClickHandler={() => {
                        activatePlan(plan.id)();
                        toggleSubmenu();
                      }}
                      testId="plan-menu-activate"
                      label={$LL.activate()}
                    />
                  {/if}
                  <SubMenuItem
                    onClickHandler={() => {
                      toggleAddPlan(plan.id)();
                      toggleSubmenu();
                    }}
                    testId="plan-menu-edit"
                    label={$LL.edit()}
                  />
                  {#if !plan.active}
                    <SubMenuItem
                      onClickHandler={() => {
                        handlePlanDeletion(plan.id)();
                        toggleSubmenu();
                      }}
                      testId="plan-menu-delete"
                      label={$LL.delete()}
                    />
                  {/if}
                {/snippet}
              </SubMenu>
            </div>
          {/if}
        </div>
      </div>
      {#if plan[SHADOW_ITEM_MARKER_PROPERTY_NAME]}
        {@const PriorityIcon = priorities[plan.priority].icon}
        <div
          class="opacity-50 absolute top-0 left-0 right-0 bottom-0 visible opacity-50 cursor-pointer flex items-center border-b border-gray-300 dark:border-gray-700 p-4 bg-white dark:bg-gray-800"
          data-testid="plan"
          data-storyid={plan.id}
        >
          <div class="flex-grow font-bold align-middle dark:text-white">
            {#if plan.link !== ''}
              <a href={plan.link} target="_blank" class="text-blue-800 dark:text-sky-400">
                <ExternalLink class="inline-block" />
              </a>
              &nbsp;
            {/if}
            <div
              class="inline-block text-sm text-gray-500 dark:text-gray-300
                        border-gray-300 border px-1 rounded"
              data-testid="plan-type"
            >
              {plan.type}
            </div>
            &nbsp;
            {#if plan.referenceId}[{plan.referenceId}]&nbsp;{/if}
            <PriorityIcon class="inline-block w-6 h-6" />
            <span data-testid="plan-name">{plan.name}</span>
            {@render needsInfoBadge(plan)}
          </div>
          <div class="lg:flex-none text-right">
            {#if plan.points !== ''}
              <div
                class="inline-block font-bold text-green-600 dark:text-lime-400
                        border-green-500 dark:border-lime-400 border px-2 py-1 rounded me-1"
                data-testid="plan-points"
              >
                {plan.points}
              </div>
            {/if}
            <HollowButton color="blue" onClick={togglePlanView(plan.id)} testid="plan-view">
              {$LL.view()}
            </HollowButton>
            {#if isFacilitator}
              {#if !plan.active}
                <HollowButton color="red" onClick={handlePlanDeletion(plan.id)} testid="plan-delete">
                  {$LL.delete()}
                </HollowButton>
              {/if}
              <HollowButton color="purple" onClick={toggleAddPlan(plan.id)} testid="plan-edit">
                {$LL.edit()}
              </HollowButton>
              {#if canActivate && !plan.active}
                <HollowButton onClick={activatePlan(plan.id)} testid="plan-activate">
                  {$LL.activate()}
                </HollowButton>
              {/if}
            {/if}
          </div>
        </div>
      {/if}
    {/each}
  </div>
  {#if filtering && !anyShown}
    <p class="p-4 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300" data-testid="plans-no-match">
      {$LL.pokerNoStoriesMatch()}
    </p>
  {/if}
  {#if storysShow === 'pointed' || storysShow === 'all'}
    <div
      class="flex flex-wrap items-center border-b border-gray-300 dark:border-gray-700 p-4 bg-white dark:bg-gray-800"
    >
      <div class="w-full lg:w-2/3 mb-4 lg:mb-0">
        <div class="inline-block font-bold align-middle dark:text-gray-300">
          {$LL.totalPoints()}:
        </div>
        &nbsp;
        <div
          class="inline-block font-bold text-green-600 dark:text-lime-400
                        border-green-500 dark:border-lime-400 border px-2 py-1 rounded ms-2"
        >
          {totalPoints}
        </div>
      </div>
    </div>
  {/if}
</div>

{#if showAddPlan}
  <AddPlan
    {handlePlanAdd}
    toggleAddPlan={toggleAddPlan(null)}
    {handlePlanRevision}
    planId={selectedPlan.id}
    planName={selectedPlan.name}
    planType={selectedPlan.type}
    referenceId={selectedPlan.referenceId}
    planLink={selectedPlan.link}
    description={selectedPlan.description}
    acceptanceCriteria={selectedPlan.acceptanceCriteria}
    priority={selectedPlan.priority}
    {notifications}
  />
{/if}

{#snippet needsInfoBadge(plan)}
  {#if plan.needsInfo}
    <span
      class="inline-flex items-center gap-1 rounded border border-yellow-500 px-2 text-sm font-semibold text-yellow-800 dark:text-yellow-400"
      title={plan.needsInfoNote}
      data-testid="plan-needs-info"
    >
      <CircleHelp class="h-4 w-4" aria-hidden="true" />
      {$LL.pokerNeedsInfo()}{plan.needsInfoNote ? `: ${plan.needsInfoNote}` : ''}
    </span>
  {/if}
{/snippet}

{#if showViewPlan}
  <ViewPlan
    togglePlanView={togglePlanView(null)}
    planName={selectedPlan.name}
    planType={selectedPlan.type}
    referenceId={selectedPlan.referenceId}
    planLink={selectedPlan.link}
    description={selectedPlan.description}
    acceptanceCriteria={selectedPlan.acceptanceCriteria}
    priority={selectedPlan.priority}
    story={selectedPlan}
    {users}
    {pointValues}
    {hideVoterIdentity}
    editable={isFacilitator}
    onSaveNotes={notes => sendSocketEvent('story_notes', JSON.stringify({ planId: selectedPlan.id, notes }))}
    onSaveRationale={rationale =>
      sendSocketEvent('story_rationale', JSON.stringify({ planId: selectedPlan.id, rationale }))}
    onSaveNeedsInfo={(needsInfo, note) =>
      sendSocketEvent('story_needs_info', JSON.stringify({ planId: selectedPlan.id, needsInfo, note }))}
  />
{/if}

{#if showImport}
  <ImportModal {notifications} {toggleImport} {handlePlanAdd} {handleWorkItems} {xfetch} {gameId} />
{/if}
