<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { Ban, ChevronDown, ChevronsDown, ChevronsUp, ChevronUp, ExternalLink } from '@lucide/svelte';
  import Bars2 from '../icons/Bars2.svelte';
  import { linksInNewTab } from './linksInNewTab';
  import RoundHistory from './RoundHistory.svelte';
  import VoteReasons from './VoteReasons.svelte';
  import StoryDiscussion from './StoryDiscussion.svelte';
  import SessionAttachments from '../session/SessionAttachments.svelte';
  import { useStoryAttachments } from '../session/storyAttachments';
  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    togglePlanView?: any;
    planName?: string;
    planType?: string;
    referenceId?: string;
    planLink?: string;
    description?: string;
    acceptanceCriteria?: string;
    priority?: number;
    story?: Pick<PokerStory, 'id' | 'name' | 'votes' | 'previousRounds' | 'notes' | 'finalRationale' | 'needsInfo' | 'needsInfoNote'>;
    /** which story this is, where `story` isn't given */
    storyId?: string;
    users?: Array<PokerUser>;
    pointValues?: Array<string>;
    hideVoterIdentity?: boolean;
    /** facilitators can write the discussion notes and the reason for the points */
    editable?: boolean;
    onSaveNotes?: (notes: string) => void;
    onSaveRationale?: (rationale: string) => void;
    onSaveNeedsInfo?: (needsInfo: boolean, note: string) => void;
  }

  let {
    togglePlanView = () => {},
    planName = '',
    planType = '',
    referenceId = '',
    planLink = '',
    description = '',
    acceptanceCriteria = '',
    priority = 99,
    story = undefined,
    storyId = story?.id,
    users = [],
    pointValues = [],
    hideVoterIdentity = false,
    editable = false,
    onSaveNotes = () => {},
    onSaveRationale = () => {},
    onSaveNeedsInfo = () => {},
  }: Props = $props();

  const attachments = useStoryAttachments();

  const priorities = {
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
</script>

<Modal closeModal={togglePlanView} widthClasses="w-full md:w-11/12 max-w-screen-xl" ariaLabel={$LL.modalViewPokerStory()}>
  {@const SvelteComponent = priorities[priority].icon}
  <div class="grid grid-cols-1 gap-6 pt-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
    <div class="min-w-0 space-y-6">
      <h2 class="text-2xl font-semibold dark:text-white break-words">{planName}</h2>
      <div>
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
          {$LL.planDescription()}
        </div>
        <div class="unreset dark:text-white [&_img]:h-auto [&_img]:max-w-full" use:linksInNewTab>
          {@html description}
        </div>
      </div>
      <div>
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
          {$LL.planAcceptanceCriteria()}
        </div>
        <div class="unreset dark:text-white [&_img]:h-auto [&_img]:max-w-full" use:linksInNewTab>
          {@html acceptanceCriteria}
        </div>
      </div>
      {#if storyId && attachments}
        <SessionAttachments
          basePath={attachments.basePath(storyId)}
          canManage={attachments.canManage}
          version={attachments.version}
          xfetch={attachments.xfetch}
          notifications={attachments.notifications}
        />
      {/if}
      {#if story && (editable || story.notes || story.finalRationale || story.needsInfo)}
        <StoryDiscussion {story} {editable} {onSaveNotes} {onSaveRationale} {onSaveNeedsInfo} />
      {/if}
      {#if story?.votes?.length}
        <VoteReasons votes={story.votes} {users} {hideVoterIdentity} />
      {/if}
    </div>

    <aside
      class="flex flex-col gap-5 self-start rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
      aria-label={$LL.storyboardStoryDetails()}
    >
      <div class="dark:text-white">
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
          {$LL.planType()}
        </div>
        {planType}
      </div>
      <div class="dark:text-white">
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
          {$LL.planPriority()}
        </div>
        {#if SvelteComponent}<SvelteComponent class="inline-block w-6 h-6" />{/if}{priorities[priority].name}
      </div>
      {#if story?.previousRounds?.length}
        <div class="dark:text-white">
          <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
            {$LL.pokerRoundHistory()}
          </div>
          <RoundHistory {story} {users} {pointValues} />
        </div>
      {/if}
      <div class="dark:text-white">
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">
          {$LL.planReferenceId()}
        </div>
        {referenceId}
      </div>
      <div>
        <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">{$LL.planLink()}</div>
        {#if planLink !== ''}
          <a
            href={planLink}
            target="_blank"
            class="text-blue-800 hover:text-blue-600 dark:text-sky-400 dark:hover:text-sky-600 break-all"
          >
            <ExternalLink class="inline-block" />
            {planLink}
          </a>
        {/if}
      </div>
    </aside>
  </div>
</Modal>
