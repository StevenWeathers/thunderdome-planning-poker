<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte';
  import Sockette from '../../lib/sockette';

  import PageLayout from '../../components/PageLayout.svelte';
  import PointCardGroup from '../../components/poker/PointCardGroup.svelte';
  import PokerStories from '../../components/poker/PokerStories.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import EditPokerGame from '../../components/poker/EditPokerGame.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import UserCard from '../../components/poker/UserCard.svelte';
  import VotingControls from '../../components/poker/VotingControls.svelte';
  import { getNextStory, getStoryProgress, isReadyToComplete } from '../../components/poker/storyProgress';
  import EstimateSync from '../../components/poker/EstimateSync.svelte';
  import InviteUser from '../../components/poker/InviteUser.svelte';
  import VoteTimer from '../../components/poker/VoteTimer.svelte';
  import { chimeIfAway, setVotingSound, unlockChime, votingSoundEnabled } from '../../components/poker/votingChime';
  import type { PokerGame, PokerStory } from '../../types/poker';
  import { Bell, BellOff, ClipboardCopy, Copy, Download, ExternalLink, Pencil, Settings, TimerOff, Trash } from '@lucide/svelte';
  import SubMenu from '../../components/global/SubMenu.svelte';
  import SubMenuItem from '../../components/global/SubMenuItem.svelte';
  import VotingMetrics from '../../components/poker/VotingMetrics.svelte';
  import RoundHistory from '../../components/poker/RoundHistory.svelte';
  import { getConsensus } from '../../components/poker/consensus';
  import FullpageLoader from '../../components/global/FullpageLoader.svelte';
  import JoinCodeForm from '../../components/global/JoinCodeForm.svelte';
  import { getWebsocketAddress } from '../../websocketUtil';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import Badge from '../../components/global/Badge.svelte';
  import EndStatusBadge from '../../components/global/EndStatusBadge.svelte';
  import EndGameModal from '../../components/poker/EndGameModal.svelte';
  import CompleteGamePrompt from '../../components/poker/CompleteGamePrompt.svelte';
  import CopyGameModal from '../../components/poker/CopyGameModal.svelte';
  import AsyncControls from '../../components/poker/AsyncControls.svelte';
  import AsyncStories from '../../components/poker/AsyncStories.svelte';
  import { syncOwnVotes, type OwnVotes } from '../../components/poker/asyncVoting';
  import AffinityBoard from '../../components/poker/AffinityBoard.svelte';
  import AffinityControls from '../../components/poker/AffinityControls.svelte';
  import AffinityTurn from '../../components/poker/AffinityTurn.svelte';
  import AffinityVote from '../../components/poker/AffinityVote.svelte';
  import { affinityErrorMessage } from '../../components/poker/affinityErrors';
  import { ClaimStore } from '../../claims.svelte';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import Watchers from '../../components/global/Watchers.svelte';
  import ShortcutsModal from '../../components/poker/ShortcutsModal.svelte';
  import ViewStory from '../../components/poker/ViewStory.svelte';
  import SessionLinks from '../../components/session/SessionLinks.svelte';
  import { provideStoryLinks } from '../../components/session/storyLinks';
  import VoteReasons from '../../components/poker/VoteReasons.svelte';
  import VoteReasonInput from '../../components/poker/VoteReasonInput.svelte';
  import StoryDiscussion from '../../components/poker/StoryDiscussion.svelte';
  import GameSummary from '../../components/poker/GameSummary.svelte';
  import { buildResults, summarize, toCsv, toMarkdown, type ExportLabels } from '../../components/poker/gameResults';
  import { downloadText, exportFileName } from '../../components/poker/gameExport';
  import { resolveShortcut, type PokerShortcut } from '../../components/poker/pokerShortcuts';
  import { dialogOpen, isShortcutPress, registerAction, shortcutKey } from '../../components/work/shortcuts';
  import type { Watcher } from '../../types/user';

  interface Props {
    battleId: string;
    notifications: NotificationService;
    router: any;
    xfetch: ApiClient;
  }

  let { battleId, notifications, router, xfetch }: Props = $props();

  const { AllowGuests } = AppConfig;
  const loginOrRegister: string = AllowGuests ? appRoutes.register : appRoutes.login;

  const hostname: string = window.location.origin;

  const defaultStory: PokerStory = {
    id: '',
    active: false,
    points: '',
    priority: 0,
    skipped: false,
    voteEndTime: undefined,
    voteStartTime: undefined,
    votes: [],
    name: '',
    type: '',
    referenceId: '',
    link: '',
    description: '',
    acceptanceCriteria: '',
    position: 0,
  };

  let isLoading: boolean = $state(true);
  let JoinPassRequired: boolean = $state(false);
  let socketError: boolean = $state(false);
  let socketReconnecting: boolean = $state(false);
  let points: Array<string> = $state(['1', '2', '3', '5', '8', '13', '?']);
  let vote: string = $state('');
  // why the user voted as they did, sent with the vote
  let voteReason: string = $state('');
  // the reason the server last had, so leaving the box unchanged sends nothing
  let sentReason = '';
  let pokerGame: PokerGame = $state({
    leaders: [],
    autoFinishVoting: false,
    createdDate: undefined,
    hideVoterIdentity: false,
    id: '',
    name: '',
    plans: [],
    pointAverageRounding: '',
    pointValuesAllowed: [],
    updatedDate: undefined,
    users: [],
    votingLocked: false,
    teamId: '',
  });
  let currentStory = $state({ ...defaultStory });
  let showEditGame: boolean = $state(false);
  let showDeleteGame: boolean = $state(false);
  let isSpectator: boolean = $state(false);
  // viewers watch without taking part, they are never among the game's users
  let viewOnly: boolean = $state(false);
  let watchers: Watcher[] = $state([]);
  let voteStartTime: Date = $state(new Date());
  let showEndGameModal: boolean = $state(false);
  let endGameInitialReason = $state('');
  // dismissed for the rest of the visit, stories can be added or re-voted and the facilitator carry on
  let completePromptDismissed = $state(false);
  let showCopyGame: boolean = $state(false);
  let pointCards: PointCardGroup | undefined = $state();
  let showCurrentStory = $state(false);
  // with its votes and rounds, as the list of stories shows it
  const activeStory = $derived(pokerGame.plans.find(p => p.id === pokerGame.activePlanId) ?? currentStory);
  let votingControls: VotingControls | undefined = $state();
  let pokerStories: PokerStories | undefined = $state();
  let asyncStories: AsyncStories | undefined = $state();
  let showShortcuts = $state(false);
  let votingSound = $state(votingSoundEnabled());

  function toggleVotingSound() {
    votingSound = !votingSound;
    setVotingSound(votingSound);
  }

  // after a reload the chime stays silent until the page has been interacted with
  function readyChime() {
    if (votingSound) {
      unlockChime();
    }
  }
  // read out by screen readers through the live region, whatever the toast setting
  let liveMessage: string = $state('');
  let gameOver: boolean = $derived(typeof pokerGame.endTime !== 'undefined' && pokerGame.endTime !== null);
  let isAsync = $derived(pokerGame.votingMode === 'async');
  let isAffinity = $derived(pokerGame.votingMode === 'affinity');
  // setup and voting of an async game, when votes are hidden and stories can't be opened live
  let collectingVotes = $derived(isAsync && pokerGame.asyncPhase !== 'review');
  let affinityPhaseLabels = $derived({
    setup: $LL.asyncPhaseSetup,
    sorting: $LL.affinityPhaseSorting,
    review: $LL.asyncPhaseReview,
    confirmed: $LL.affinityPhaseConfirmed,
  });
  // cards others are moving
  const heldCards = new ClaimStore();
  let refusedStyles = $state(0);
  // the card this person is dragging, whose hold isn't shown back to them
  let holding = '';
  // columns cards were in before moves the server hasn't confirmed, to put back a rejected one
  let pendingMoves: Record<string, string> = {};
  let ownVotes: OwnVotes = $state({});
  // async votes sent but not yet confirmed, so a vote the server rejects is never shown as cast
  let pendingVotes: OwnVotes = {};

  // the default toast is too brief to read while busy voting
  const timerToastMs = Math.max(AppConfig.ToastTimeout || 0, 5000);

  const updatePlans = (plans: Array<PokerStory>, confirmPending = false) => {
    pokerGame.plans = plans;
    ownVotes = syncOwnVotes(plans, $user.id, ownVotes, confirmPending ? pendingVotes : {});
    if (confirmPending) {
      for (const story of plans) {
        if (story.votes.some(v => v.warriorId === $user.id)) {
          delete pendingVotes[story.id];
        }
      }
    }
  };

  let ws: any;

  const onSocketMessage = function (evt: MessageEvent) {
    isLoading = false;
    const parsedEvent = JSON.parse(evt.data);

    switch (parsedEvent.type) {
      case 'join_code_required':
        JoinPassRequired = true;
        break;
      case 'join_code_incorrect':
        notifications.danger($LL.incorrectPassCode());
        break;
      case 'watchers_updated':
        watchers = JSON.parse(parsedEvent.value);
        break;
      case 'view_only':
        viewOnly = true;
        break;
      case 'links_changed':
        linksVersion++;
        break;
      case 'init': {
        // they may have changed while the connection was down
        linksVersion++;
        viewOnly = false;
        watchers = [];
        JoinPassRequired = false;
        pokerGame = JSON.parse(parsedEvent.value);
        points = pokerGame.pointValuesAllowed;
        pendingVotes = {};
        pendingMoves = {};
        heldCards.clear();
        ownVotes = syncOwnVotes(pokerGame.plans, $user.id, {});
        const { spectator = false } = pokerGame.users.find(w => w.id === $user.id) || {};
        isSpectator = spectator;

        if (pokerGame.activePlanId !== '') {
          const activePlan = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
          const warriorVote = activePlan.votes.find(v => v.warriorId === $user.id) || {
            vote: '',
          };
          currentStory = activePlan;
          voteStartTime = new Date(activePlan.voteStartTime);
          vote = warriorVote.vote;
          voteReason = warriorVote.comment ?? '';
          sentReason = voteReason;
        }

        break;
      }
      case 'user_joined': {
        pokerGame.users = JSON.parse(parsedEvent.value);
        const joinedWarrior = pokerGame.users.find(w => w.id === parsedEvent.userId);
        if (joinedWarrior.id === $user.id) {
          isSpectator = joinedWarrior.spectator;
        }
        if ($user.notificationsEnabled) {
          notifications.success(
            `${$LL.warriorJoined({
              name: joinedWarrior.name,
            })}
    `,
          );
        }
        break;
      }
      case 'user_left':
        const leftWarrior = pokerGame.users.find(w => w.id === parsedEvent.userId);
        heldCards.dropUser(parsedEvent.userId);
        pokerGame.users = JSON.parse(parsedEvent.value);

        if ($user.notificationsEnabled) {
          notifications.danger(
            `${$LL.warriorRetreated({
              name: leftWarrior.name,
            })}
    `,
          );
        }
        break;
      case 'users_updated':
        pokerGame.users = JSON.parse(parsedEvent.value);
        const updatedWarrior = pokerGame.users.find(w => w.id === $user.id);
        isSpectator = updatedWarrior?.spectator ?? false;
        break;
      case 'plan_added':
        updatePlans(JSON.parse(parsedEvent.value));
        break;
      case 'story_arranged':
        updatePlans(JSON.parse(parsedEvent.value));
        break;
      case 'plan_activated':
        const updatedPlans = JSON.parse(parsedEvent.value);
        const activePlan = updatedPlans.find(p => p.active);
        currentStory = activePlan;
        voteStartTime = new Date(activePlan.voteStartTime);

        pendingVotes = {};
        updatePlans(updatedPlans);
        pokerGame.activePlanId = activePlan.id;
        pokerGame.votingLocked = false;
        vote = '';
        voteReason = '';
        liveMessage = $LL.votingStartedAnnouncement({ name: activePlan.name });
        tick().then(() => pointCards?.focusFirst());
        break;
      case 'plan_skipped':
        const updatedPlans2 = JSON.parse(parsedEvent.value);
        currentStory = { ...defaultStory };
        updatePlans(updatedPlans2);
        pokerGame.activePlanId = '';
        pokerGame.votingLocked = true;
        vote = '';
        voteReason = '';
        if ($user.notificationsEnabled) {
          notifications.warning($LL.planSkipped());
        }
        break;
      case 'vote_activity':
        // the checkmarks beside the players already show who voted, a toast for each vote only adds noise
        updatePlans(JSON.parse(parsedEvent.value), parsedEvent.userId === $user.id);
        break;
      case 'vote_retracted':
        updatePlans(JSON.parse(parsedEvent.value));
        break;
      case 'vote_time_extended': {
        updatePlans(JSON.parse(parsedEvent.value));
        const extended = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
        if (extended) {
          currentStory = extended;
        }
        break;
      }
      case 'voting_ended':
        pendingVotes = {};
        updatePlans(JSON.parse(parsedEvent.value));
        pokerGame.votingLocked = true;
        liveMessage = $LL.votingRevealedAnnouncement({ points: getHighestVote() || '-' });
        chimeIfAway();
        break;
      case 'plan_finalized': {
        updatePlans(JSON.parse(parsedEvent.value));
        // async review can point any story, which leaves a revote of another one running
        const revoting = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
        if (isAsync && revoting && revoting.points === '') {
          break;
        }
        pokerGame.activePlanId = '';
        pokerGame.votingLocked = pokerGame.votingLocked || isAsync;
        currentStory = { ...defaultStory };
        vote = '';
        voteReason = '';
        break;
      }
      case 'voting_phase_updated': {
        const phase = JSON.parse(parsedEvent.value);
        pokerGame.asyncPhase = phase.asyncPhase;
        pokerGame.votingDeadline = phase.votingDeadline;
        pokerGame.votingLocked = phase.votingLocked;
        pokerGame.activePlanId = phase.activePlanId;
        pendingVotes = {};
        updatePlans(phase.plans);
        if (phase.activePlanId === '') {
          currentStory = { ...defaultStory };
          vote = '';
          voteReason = '';
        voteReason = '';
        }
        break;
      }
      case 'affinity_turn':
        applyTurn(JSON.parse(parsedEvent.value));
        break;
      case 'affinity_updated': {
        const updated = JSON.parse(parsedEvent.value);
        pokerGame.affinityPhase = updated.affinityPhase;
        pokerGame.affinityConfirmed = updated.affinityConfirmed;
        applyTurn(updated.affinityTurn);
        pokerGame.activePlanId = updated.activePlanId;
        pokerGame.votingLocked = updated.votingLocked;
        if (updated.activePlanId === '') {
          currentStory = { ...defaultStory };
          vote = '';
          voteReason = '';
        }
        pendingMoves = {};
        heldCards.clear();
        updatePlans(updated.plans);
        break;
      }
      case 'card_moved': {
        const card = JSON.parse(parsedEvent.value);
        delete pendingMoves[card.planId];
        applyTurn(card.turn);
        heldCards.forget(card.planId);
        updatePlans(
          pokerGame.plans.map(p =>
            p.id === card.planId ? { ...p, affinityColumn: card.column, contested: card.contested } : p,
          ),
        );
        break;
      }
      case 'card_held': {
        const { planId } = JSON.parse(parsedEvent.value);
        if (planId !== holding) {
          heldCards.set(planId, { userId: parsedEvent.userId });
        }
        break;
      }
      case 'card_released':
        heldCards.forget(JSON.parse(parsedEvent.value).planId);
        break;
      case 'event_error': {
        const { event, code } = JSON.parse(parsedEvent.value);
        if (event === 'affinity_style') {
          refusedStyles++;
        }
        const message = affinityErrorMessage($LL, event, code);
        if (!message) {
          break;
        }
        notifications.danger(message);
        if (event === 'move_card') {
          updatePlans(
            pokerGame.plans.map(p => (p.id in pendingMoves ? { ...p, affinityColumn: pendingMoves[p.id] } : p)),
          );
          pendingMoves = {};
        }
        break;
      }
      case 'plan_revised':
        updatePlans(JSON.parse(parsedEvent.value));
        if (pokerGame.activePlanId !== '') {
          const activePlan = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
          currentStory = activePlan;
        }
        break;
      case 'plan_burned':
        const postBurnPlans = JSON.parse(parsedEvent.value);

        if (pokerGame.activePlanId !== '' && postBurnPlans.filter(p => p.id === pokerGame.activePlanId).length === 0) {
          pokerGame.activePlanId = '';
          currentStory = { ...defaultStory };
        }

        updatePlans(postBurnPlans);

        break;
      case 'leaders_updated':
        pokerGame.leaders = parsedEvent.value;
        break;
      case 'battle_revised':
        const revisedBattle = JSON.parse(parsedEvent.value);
        pokerGame.name = revisedBattle.battleName;
        points = revisedBattle.pointValuesAllowed;
        pokerGame.autoFinishVoting = revisedBattle.autoFinishVoting;
        pokerGame.voteTimeLimitSec = revisedBattle.voteTimeLimitSec;
        pokerGame.voteTimeAutoEnd = revisedBattle.voteTimeAutoEnd;
        pokerGame.pointAverageRounding = revisedBattle.pointAverageRounding;
        pokerGame.joinCode = revisedBattle.joinCode;
        pokerGame.hideVoterIdentity = revisedBattle.hideVoterIdentity;
        pokerGame.teamId = revisedBattle.teamId;
        break;
      case 'game_ended':
        const parsed = JSON.parse(parsedEvent.value);
        pokerGame.endTime = new Date(parsed.endTime);
        pokerGame.endReason = parsed.endReason;
        break;
      case 'battle_conceded':
        // poker over, goodbye.
        notifications.warning($LL.battleDeleted());
        router.route(appRoutes.games);
        break;
      case 'jab_warrior':
        const userToNudge = pokerGame.users.find(w => w.id === parsedEvent.value);
        notifications.info(
          `${$LL.warriorNudgeMessage({
            name: userToNudge.name,
          })}
    `,
        );

        // msn wizz animation and sound
        if (userToNudge.id === $user.id) {
          document.querySelector('body').classList.toggle('shake');

          setTimeout(() => {
            document.querySelector('body').classList.toggle('shake');
          }, 700);
        }
        break;
      default:
        break;
    }
  };

  onMount(() => {
    if (!$user.id) {
      router.route(`${loginOrRegister}/battle/${battleId}`);
      return;
    }

    ws = new Sockette(`${getWebsocketAddress()}/api/arena/${battleId}`, {
      timeout: 2e3,
      maxAttempts: 15,
      onmessage: onSocketMessage,
      onerror: err => {
        socketError = true;
      },
      onclose: e => {
        if (e.code === 4004) {
          router.route(appRoutes.games);
        } else if (e.code === 4001) {
          user.delete();
          router.route(`${loginOrRegister}/battle/${battleId}`);
        } else if (e.code === 4003) {
          notifications.danger($LL.sessionDuplicate());
          router.route(`${appRoutes.games}`);
        } else if (e.code === 4002) {
          router.route(appRoutes.games);
        } else {
          socketReconnecting = true;
        }
      },
      onopen: () => {
        socketError = false;
        socketReconnecting = false;
        isLoading = false;
      },
      onmaximum: () => {
        socketReconnecting = false;
      },
    });
  });

  onDestroy(() => {
    heldCards.clear();
    if (ws) {
      ws.close();
    }
  });

  const sendSocketEvent = (type: string, value: any) => {
    ws.send(
      JSON.stringify({
        type,
        value,
      }),
    );
  };

  const handleVote = (point: string) => {
    vote = point;
    const voteValue = {
      planId: pokerGame.activePlanId,
      voteValue: vote,
      autoFinishVoting: pokerGame.autoFinishVoting,
      comment: voteReason.trim(),
    };
    sentReason = voteReason.trim();

    sendSocketEvent('vote', JSON.stringify(voteValue));
  };

  // a reason given or changed after voting is sent with the same vote
  const commitVoteReason = (reason: string) => {
    if (vote === '' || pokerGame.votingLocked || reason === sentReason) {
      return;
    }
    sentReason = reason;
    sendSocketEvent(
      'vote',
      JSON.stringify({
        planId: pokerGame.activePlanId,
        voteValue: vote,
        autoFinishVoting: pokerGame.autoFinishVoting,
        comment: reason,
      }),
    );
  };

  let exportLabels: ExportLabels = $derived({
    story: $LL.pokerExportStory(),
    type: $LL.planType(),
    referenceId: $LL.planReferenceId(),
    link: $LL.planLink(),
    status: $LL.pokerExportStatus(),
    points: $LL.points(),
    distribution: $LL.pokerExportVotes(),
    agreement: $LL.pokerExportAgreement(),
    rounds: $LL.pokerExportRounds(),
    timeSpent: $LL.pokerExportTime(),
    timeSpentSeconds: $LL.pokerExportTimeSeconds(),
    rationale: $LL.pokerFinalRationaleShown(),
    needsInfo: $LL.pokerNeedsInfo(),
    column: $LL.affinityColumn(),
    contested: $LL.affinityContested(),
    unsized: $LL.affinityUnsized(),
    yes: $LL.yes(),
    statuses: {
      pointed: $LL.pokerSummaryPointed(),
      skipped: $LL.skipped(),
      unpointed: $LL.pokerSummaryUnpointed(),
    },
    summary: $LL.pokerSummary(),
    pointed: $LL.pokerSummaryPointed(),
    skipped: $LL.skipped(),
    unpointed: $LL.pokerSummaryUnpointed(),
    totalPoints: $LL.pokerSummaryTotalPoints(),
    lowestAgreement: $LL.pokerSummaryLowestAgreement(),
    longest: $LL.pokerSummaryLongest(),
  });
  // only totals leave the page, so hidden voter identities stay hidden
  let storyResults = $derived(buildResults(pokerGame.plans, pokerGame.users, points, isAsync, isAffinity));
  let gameSummary = $derived(summarize(storyResults));

  const downloadCsv = () =>
    downloadText(exportFileName(pokerGame.name, 'csv'), toCsv(storyResults, exportLabels, isAffinity), 'text/csv');
  const copyMarkdown = () => {
    navigator.clipboard
      .writeText(toMarkdown(pokerGame.name, storyResults, gameSummary, exportLabels, isAffinity))
      .then(() => notifications.success($LL.pokerMarkdownCopied()))
      .catch(() => notifications.danger($LL.pokerCopyFailed()));
  };

  const saveStoryNotes = (notes: string) =>
    sendSocketEvent('story_notes', JSON.stringify({ planId: pokerGame.activePlanId, notes }));
  const saveStoryRationale = (rationale: string) =>
    sendSocketEvent('story_rationale', JSON.stringify({ planId: pokerGame.activePlanId, rationale }));

  const saveStoryNeedsInfo = (needsInfo: boolean, note: string) =>
    sendSocketEvent('story_needs_info', JSON.stringify({ planId: pokerGame.activePlanId, needsInfo, note }));

  const handleUnvote = () => {
    vote = '';
    voteReason = '';

    sendSocketEvent('retract_vote', pokerGame.activePlanId);
  };

  // turns are told of by whoever changed them, so an older one can arrive after a newer one
  function applyTurn(turn: PokerGame['affinityTurn']) {
    if (turn && (turn.seq ?? 0) >= (pokerGame.affinityTurn?.seq ?? 0)) {
      pokerGame.affinityTurn = turn;
    }
  }

  const moveCard = (planId: string, column: string) => {
    const story = pokerGame.plans.find(p => p.id === planId);
    pendingMoves[planId] ??= story?.affinityColumn ?? '';
    // shown straight away, the server has the last word
    updatePlans(pokerGame.plans.map(p => (p.id === planId ? { ...p, affinityColumn: column } : p)));
    sendSocketEvent('move_card', JSON.stringify({ planId, column }));
  };

  const holdCard = (planId: string, hold: boolean) => {
    holding = hold ? planId : '';
    sendSocketEvent(hold ? 'card_hold' : 'card_release', JSON.stringify({ planId }));
  };

  const handleAsyncVote = (planId: string, voteValue: string, comment?: string) => {
    pendingVotes[planId] = voteValue;
    // only a live revote can finish on its own
    const autoFinishVoting = pokerGame.asyncPhase === 'review' && pokerGame.autoFinishVoting;
    sendSocketEvent('vote', JSON.stringify({ planId, voteValue, autoFinishVoting, comment }));
  };

  const handleAsyncUnvote = (planId: string) => {
    delete pendingVotes[planId];
    sendSocketEvent('retract_vote', planId);
  };

  // the participants fold away below lg, the count says who is left to vote
  let showWarriors = $state(false);
  let activeCount = $derived(pokerGame.users.filter(u => u.active).length);
  let votedCount = $derived(pokerGame.users.filter(u => u.active && didVote(u.id)).length);

  // Determine if the warrior has voted on active Plan yet
  function didVote(warriorId: string) {
    if (pokerGame.activePlanId === '' || (pokerGame.votingLocked && pokerGame.hideVoterIdentity)) {
      return false;
    }
    const plan = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
    const voted = plan.votes.find(w => w.warriorId === warriorId);

    return voted !== undefined;
  }

  // Determine if we are showing users vote
  function showVote(warriorId: string) {
    if (pokerGame.hideVoterIdentity || pokerGame.activePlanId === '' || pokerGame.votingLocked === false) {
      return '';
    }
    const story = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
    const voted = story.votes.find(w => w.warriorId === warriorId);

    return voted !== undefined ? voted.vote : '';
  }

  // suggested final value; shares the tie rule with the results metrics
  function getHighestVote() {
    const activePlan = pokerGame.plans.find(p => p.id === pokerGame.activePlanId);
    return getConsensus(activePlan?.votes ?? [], points, pokerGame.users).value;
  }

  let highestVoteCount = $derived(
    pokerGame.activePlanId !== '' && pokerGame.votingLocked === true ? getHighestVote() : '',
  );
  let storyProgress = $derived(getStoryProgress(pokerGame.plans));
  let nextStory = $derived(getNextStory(pokerGame.plans, pokerGame.activePlanId));
  let showVotingResults = $derived(pokerGame.activePlanId !== '' && pokerGame.votingLocked === true);

  let isFacilitator = $derived(!viewOnly && pokerGame.leaders.includes($user.id));

  // goes up when the stories' links are to be read again
  let linksVersion = $state(0);
  const storyLinks =
    AppConfig.FeatureWiki || AppConfig.FeatureDiagram || AppConfig.FeatureSketchboard
      ? {
          basePath: (storyId: string) => `/api/battles/${battleId}/plans/${storyId}`,
          get canManage() {
            return isFacilitator;
          },
          get version() {
            return linksVersion;
          },
          get xfetch() {
            return xfetch;
          },
          get notifications() {
            return notifications;
          },
        }
      : undefined;
  provideStoryLinks(storyLinks);
  // everyone but spectators moves cards while sorting, only the facilitator in review
  let inTurns = $derived(pokerGame.affinityPhase === 'sorting' && pokerGame.affinityTurn?.style === 'turns');
  let canMoveCards = $derived(
    // the board is frozen while a card is voted on
    pokerGame.activePlanId === '' &&
      !gameOver &&
      !viewOnly &&
      ((pokerGame.affinityPhase === 'sorting' &&
        !isSpectator &&
        (!inTurns || pokerGame.affinityTurn?.userId === $user.id)) ||
        (pokerGame.affinityPhase === 'review' && isFacilitator)),
  );

  // what the keys can do right now
  const shortcutContext = () => ({
    isFacilitator,
    isAsync,
    isAffinity,
    gameOver,
    canVote: !viewOnly && !isSpectator && (isAsync || (pokerGame.activePlanId !== '' && !pokerGame.votingLocked)),
    hasActiveStory: pokerGame.activePlanId !== '',
    votingLocked: pokerGame.votingLocked,
  });

  // the command palette offers what this game allows its player to do, as it changes with the round
  const paletteCommands = $derived.by(() => {
    const context = shortcutContext();
    const commands = [
      { id: 'poker-cards', key: 'c', label: $LL.pokerShortcutFocusCards() },
      { id: 'poker-reveal', key: 'r', label: $LL.pokerShortcutReveal() },
      { id: 'poker-restart', key: 'v', label: $LL.pokerShortcutRestart() },
      { id: 'poker-final-points', key: 'f', label: $LL.pokerShortcutFinalPoints() },
      { id: 'poker-skip', key: 's', label: $LL.pokerShortcutSkip() },
      { id: 'poker-add-story', key: 'n', label: $LL.pokerShortcutAddStory() },
      { id: 'poker-retract', key: 'Backspace', label: $LL.pokerShortcutRetract() },
      { id: 'poker-help', key: '?', label: $LL.pokerShortcutHelp() },
    ];

    return commands.filter(command => resolveShortcut(command.key, context) !== null);
  });

  $effect(() => {
    const removers = paletteCommands.map(command =>
      registerAction({
        id: command.id,
        label: command.label,
        // Backspace is left to the page's own handler, so the palette never takes it from a field
        key: command.key === 'Backspace' ? undefined : command.key,
        run: () => {
          const shortcut = resolveShortcut(command.key, shortcutContext());
          if (shortcut) {
            perform(shortcut, document.activeElement);
          }
        },
      }),
    );

    return () => removers.forEach(remove => remove());
  });

  // the story the keyboard is in, for voting in an async game
  function focusedStory(target: EventTarget | null): HTMLElement | null {
    const element = target instanceof HTMLElement ? target : null;

    return element?.closest<HTMLElement>('[data-testid="async-story"]') ?? null;
  }

  function moveStoryFocus(direction: 1 | -1) {
    const toggles = Array.from(document.querySelectorAll<HTMLElement>('[data-testid="async-story-toggle"]'));
    if (toggles.length === 0) {
      return;
    }
    const current = toggles.findIndex(toggle => toggle.closest('[data-testid="async-story"]') === focusedStory(document.activeElement));
    const next = current === -1 ? 0 : Math.min(Math.max(current + direction, 0), toggles.length - 1);
    toggles[next].focus();
  }

  function perform(shortcut: PokerShortcut, target: EventTarget | null) {
    switch (shortcut.type) {
      case 'focusCards':
        if (isAsync) {
          focusedStory(target)?.querySelector<HTMLButtonElement>('[data-testid="async-point"]')?.focus();
        } else {
          pointCards?.focusFirst();
        }
        break;
      case 'retract':
        if (isAsync) {
          focusedStory(target)?.querySelector<HTMLButtonElement>('[aria-pressed="true"]')?.click();
        } else if (vote !== '') {
          handleUnvote();
        }
        break;
      case 'reveal':
        sendSocketEvent('end_voting', pokerGame.activePlanId);
        break;
      case 'restart':
        sendSocketEvent('activate_plan', pokerGame.activePlanId);
        break;
      case 'finalPoints':
        votingControls?.focusFinalPoints();
        break;
      case 'skip':
        sendSocketEvent('skip_plan', pokerGame.activePlanId);
        break;
      case 'addStory':
        if (isAsync) {
          asyncStories?.openAddStory();
        } else {
          pokerStories?.addStory();
        }
        break;
      case 'nextStory':
        moveStoryFocus(1);
        break;
      case 'previousStory':
        moveStoryFocus(-1);
        break;
      case 'help':
        showShortcuts = !showShortcuts;
        break;
    }
  }

  // single keys for the round, left alone while typing, with a dialog open, or with a modifier held.
  // A card that has the focus handles its own keys first and prevents the default.
  function handleShortcut(e: KeyboardEvent) {
    if (!isShortcutPress(e) || dialogOpen() || isLoading || JoinPassRequired) {
      return;
    }

    const shortcut = resolveShortcut(shortcutKey(e), shortcutContext());
    if (!shortcut) {
      return;
    }
    // Escape also closes menus, so it only retracts from the cards or with nothing focused
    const target = e.target as HTMLElement | null;
    if (
      e.key === 'Escape' &&
      target !== document.body &&
      !target?.closest('[role="radiogroup"]') &&
      !focusedStory(target)
    ) {
      return;
    }

    e.preventDefault();
    perform(shortcut, e.target);
  }

  function voteTimeAlmostUp() {
    liveMessage = $LL.phaseTimerAlmostUp();
    if ($user.notificationsEnabled) {
      notifications.warning($LL.phaseTimerAlmostUp(), timerToastMs);
    }
  }

  function voteTimeRanOut() {
    liveMessage = $LL.phaseTimerUp();
    if ($user.notificationsEnabled) {
      notifications.warning($LL.phaseTimerUp(), timerToastMs);
    }

    if (isFacilitator && pokerGame.voteTimeAutoEnd) {
      sendSocketEvent('vote_time_ran_out', currentStory.id);
    }
  }

  function extendVoteTime(seconds: number) {
    sendSocketEvent('extend_vote_time', JSON.stringify({ planId: currentStory.id, seconds }));
  }

  function concedeGame() {
    sendSocketEvent('concede_battle', '');
  }

  function abandonBattle() {
    sendSocketEvent('abandon_battle', '');
  }

  function toggleEditGame() {
    showEditGame = !showEditGame;
  }

  const toggleDeleteGame = () => {
    showDeleteGame = !showDeleteGame;
  };

  function handleGameEdit(revisedBattle: any) {
    sendSocketEvent('revise_battle', JSON.stringify(revisedBattle));
    toggleEditGame();
    pokerGame.leaderCode = revisedBattle.leaderCode;
  }

  function authBattle(joinPasscode: string) {
    sendSocketEvent('auth_game', joinPasscode);
  }

  let showCompletePrompt = $derived(
    isFacilitator && !gameOver && !completePromptDismissed && isReadyToComplete(
      storyProgress,
      collectingVotes || (isAffinity && pokerGame.affinityPhase !== 'confirmed'),
    ),
  );

  function toggleEndGame() {
    endGameInitialReason = '';
    showEndGameModal = !showEndGameModal;
  }

  function openCompleteGame() {
    endGameInitialReason = 'Completed';
    showEndGameModal = true;
  }

  function handleEndGame({ endGameReason }: any) {
    sendSocketEvent('end_game', JSON.stringify({ endReason: endGameReason }));
    toggleEndGame();
  }
</script>

<svelte:window onkeydown={handleShortcut} onpointerdown={readyChime} />

{#snippet votingCards()}
  <PointCardGroup
    bind:this={pointCards}
    {points}
    {vote}
    onVote={handleVote}
    onRetract={handleUnvote}
    isLocked={pokerGame.votingLocked || isSpectator}
  />
  {#if !isSpectator && !pokerGame.votingLocked && pokerGame.activePlanId !== ''}
    <VoteReasonInput id="vote-reason" bind:value={voteReason} onCommit={commitVoteReason} />
  {/if}
  <!-- room above the fixed card tray on a phone -->
  <div class="h-20 md:hidden" aria-hidden="true"></div>
{/snippet}

{#snippet votingControlsCard()}
  {#if isFacilitator && !gameOver && !isAsync && !isAffinity}
    <VotingControls
      bind:this={votingControls}
      {points}
      planId={pokerGame.activePlanId}
      {sendSocketEvent}
      votingLocked={pokerGame.votingLocked}
      highestVote={highestVoteCount}
      plans={pokerGame.plans}
    />
  {/if}
{/snippet}

<svelte:head>
  <title
    >{$LL.battle()}
    {pokerGame.name} | {$LL.appName()}</title
  >
</svelte:head>

<PageLayout>
  <div class="sr-only" role="status" aria-live="polite" aria-atomic="true" data-testid="poker-live-region">
    {liveMessage}
  </div>
  {#if viewOnly}
    <ViewOnlyNotice />
  {/if}
  <div class="mb-6 flex flex-wrap">
    <div class="w-full text-center md:w-2/3 md:text-left">
      {#if !gameOver && !isAsync && !isAffinity}
        <!-- what the story is, and a way to read it, above its title so that the title has the line to itself -->
        {#if currentStory.id !== ''}
          <div
            class="mb-1 flex flex-wrap items-center justify-center gap-2 text-gray-700 dark:text-gray-300 md:justify-start"
            data-testid="currentplan-details"
          >
            {#if currentStory.type}
              <Badge label={currentStory.type} testId="currentplan-type" />
            {/if}
            {#if currentStory.referenceId}
              <span class="font-semibold" data-testid="currentplan-refid">[{currentStory.referenceId}]</span>
            {/if}
            {#if currentStory.link}
              <a
                href={currentStory.link}
                target="_blank"
                class="text-blue-800 dark:text-sky-400 inline-block"
                data-testid="currentplan-link"
              >
                <ExternalLink class="w-5 h-5" />
              </a>
            {/if}
            <HollowButton
              color="blue"
              class="text-sm"
              onClick={() => (showCurrentStory = true)}
              testid="currentplan-view"
            >
              {$LL.view()}
            </HollowButton>
          </div>
        {/if}
        <h1 class="text-4xl font-semibold font-rajdhani leading-tight dark:text-white">
          <span data-testid="currentplan-name">
            {#if currentStory.name === ''}
              [{$LL.votingNotStarted()}]
              {#if nextStory}
                <span class="text-2xl text-gray-600 dark:text-gray-400" data-testid="currentplan-next">
                  {$LL.nextStoryUp({ name: nextStory.name })}
                </span>
              {:else if storyProgress.skipped > 0}
                <span class="text-2xl text-gray-600 dark:text-gray-400" data-testid="currentplan-skipped">
                  {$LL.skippedStoriesLeft({ count: storyProgress.skipped })}
                </span>
              {:else if storyProgress.total > 0}
                <span class="text-2xl text-gray-600 dark:text-gray-400" data-testid="currentplan-done">
                  {$LL.allStoriesEstimated()}
                </span>
              {/if}
            {:else}
              {currentStory.name}
            {/if}
          </span>
        </h1>
        {#if storyLinks && currentStory.id !== ''}
          <SessionLinks
            basePath={storyLinks.basePath(currentStory.id)}
            canManage={isFacilitator}
            version={linksVersion}
            {xfetch}
            {notifications}
            class="mt-2 justify-center md:justify-start"
          />
        {/if}
      {/if}
    </div>

    <div class="w-full md:w-1/3 text-center md:text-right">
      <!-- the game, and how far through it, on the right of the header, where the timer is -->
      <h2
        class="inline-block break-words text-gray-700 dark:text-gray-300 text-3xl font-semibold font-rajdhani leading-tight"
        data-testid="battle-name"
      >
        {pokerGame.name}
      </h2>
      {#if isAsync && !gameOver}
        <span class="inline-block ms-2" data-testid="async-phase">
          <Badge
            label={pokerGame.asyncPhase === 'setup'
              ? $LL.asyncPhaseSetup()
              : pokerGame.asyncPhase === 'voting'
                ? $LL.asyncPhaseVoting()
                : $LL.asyncPhaseReview()}
          />
        </span>
      {/if}
      {#if isAffinity && !gameOver}
        <span class="inline-block ms-2" data-testid="affinity-phase">
          <Badge label={affinityPhaseLabels[pokerGame.affinityPhase ?? 'setup']()} />
        </span>
      {/if}
      {#if pokerGame.endTime}
        <EndStatusBadge
          endTime={pokerGame.endTime}
          endReason={pokerGame.endReason || 'Ended'}
          class="inline-block ms-2"
        />
      {/if}
      {#if !gameOver && !isAsync && !isAffinity && storyProgress.total > 0}
        <p class="text-gray-600 dark:text-gray-400" data-testid="story-progress">
          {$LL.storiesEstimated({ estimated: storyProgress.estimated, total: storyProgress.total })}
        </p>      {/if}
      {#if !isAsync && (!isAffinity || pokerGame.activePlanId !== '')}
        <VoteTimer
          currentStoryId={currentStory.id}
          votingLocked={pokerGame.votingLocked}
          {voteStartTime}
          timeLimitSec={gameOver ? 0 : pokerGame.voteTimeLimitSec}
          extensionSec={currentStory.voteTimeExtensionSec}
          onWarning={voteTimeAlmostUp}
          onEnded={voteTimeRanOut}
          onExtend={isFacilitator ? extendVoteTime : undefined}
        />
      {/if}
    </div>
  </div>

  {#if showCompletePrompt}
    <CompleteGamePrompt onComplete={openCompleteGame} onDismiss={() => (completePromptDismissed = true)} />
  {/if}

  <div class="flex flex-wrap mb-4 -mx-4">
    <div class="w-full lg:w-3/4 px-4">
      {#if gameOver}
        <GameSummary
          summary={gameSummary}
          sorted={isAffinity ? storyResults : undefined}
          onDownloadCsv={downloadCsv}
          onCopyMarkdown={copyMarkdown}
        />
      {/if}
      {#if isAffinity}
        {#if pokerGame.affinityPhase === 'setup'}
          {#if !gameOver}
            <p class="mb-4 dark:text-gray-300" data-testid="affinity-setup">{$LL.affinitySetupWaiting()}</p>
          {/if}
        {:else}
          {#if inTurns && !gameOver && pokerGame.affinityTurn}
            <AffinityTurn
              turn={pokerGame.affinityTurn}
              users={pokerGame.users}
              userId={$user.id}
              {isFacilitator}
              {sendSocketEvent}
            />
          {/if}
          {#if pokerGame.activePlanId !== '' && !gameOver && currentStory.id !== ''}
            {@const voted = pokerGame.plans.find(p => p.id === pokerGame.activePlanId) ?? currentStory}
            <AffinityVote
              story={voted}
              votingLocked={pokerGame.votingLocked}
              users={pokerGame.users}
              {points}
              {isFacilitator}
              {sendSocketEvent}
            >
              {#if pokerGame.votingLocked}
                <VotingMetrics
                  pointValues={points}
                  votes={voted.votes}
                  users={pokerGame.users}
                  averageRounding={pokerGame.pointAverageRounding}
                  hideVoterIdentity={pokerGame.hideVoterIdentity}
                />
                <RoundHistory story={voted} users={pokerGame.users} pointValues={points} />
              {:else if !viewOnly}
                {@render votingCards()}
              {/if}
            </AffinityVote>
          {/if}
          <AffinityBoard
            plans={pokerGame.plans}
            {points}
            users={pokerGame.users}
            canMove={canMoveCards}
            canUnsize={!inTurns}
            onVote={isFacilitator && !gameOver && pokerGame.affinityPhase === 'review' && pokerGame.activePlanId === ''
              ? storyId => sendSocketEvent('affinity_vote', storyId)
              : undefined}
            holders={heldCards.holders}
            onMove={moveCard}
            onHold={holdCard}
          />
        {/if}
        <PokerStories
          bind:this={pokerStories}
          plans={pokerGame.plans}
          {isFacilitator}
          {sendSocketEvent}
          {notifications}
          {xfetch}
          gameId={pokerGame.id}
          users={pokerGame.users}
          pointValues={points}
          {gameOver}
          hideVoterIdentity={pokerGame.hideVoterIdentity}
          canActivate={false}
        />
      {:else if isAsync}
        <AsyncStories
          bind:this={asyncStories}
          plans={pokerGame.plans}
          phase={pokerGame.asyncPhase}
          {points}
          users={pokerGame.users}
          {ownVotes}
          votingLocked={pokerGame.votingLocked}
          deadline={pokerGame.votingDeadline}
          isSpectator={isSpectator || viewOnly}
          {isFacilitator}
          {gameOver}
          hideVoterIdentity={pokerGame.hideVoterIdentity}
          gameId={pokerGame.id}
          onVote={handleAsyncVote}
          onRetract={handleAsyncUnvote}
          {sendSocketEvent}
          {notifications}
          {xfetch}
        />
      {:else}
        {#if !gameOver}
        {#if showVotingResults}
          <div class=" mb-2 md:mb-4">
            {#if !isSpectator && !viewOnly}
              <div
                class="mb-4 inline-flex items-center gap-2 rounded-full bg-white dark:bg-gray-800 shadow px-4 py-1 dark:text-gray-200"
                data-testid="your-vote"
              >
                <span class="text-sm text-gray-700 dark:text-gray-300">{$LL.pokerYourVote()}</span>
                <span class="text-2xl font-rajdhani font-semibold text-green-600 dark:text-lime-400">{vote || '–'}</span>
              </div>
            {/if}
            <VotingMetrics
              pointValues={points}
              votes={pokerGame.plans.find(p => p.id === pokerGame.activePlanId).votes}
              users={pokerGame.users}
              averageRounding={pokerGame.pointAverageRounding}
              hideVoterIdentity={pokerGame.hideVoterIdentity}
            />
            <div class="mt-4">
              {@render votingControlsCard()}
            </div>
            <div class="space-y-4 my-4">
              <VoteReasons
                votes={pokerGame.plans.find(p => p.id === pokerGame.activePlanId).votes}
                users={pokerGame.users}
                hideVoterIdentity={pokerGame.hideVoterIdentity}
              />
              <StoryDiscussion
                story={pokerGame.plans.find(p => p.id === pokerGame.activePlanId)}
                editable={isFacilitator}
                withRationale={false}
                onSaveNotes={saveStoryNotes}
                onSaveRationale={saveStoryRationale}
                onSaveNeedsInfo={saveStoryNeedsInfo}
              />
            </div>
            <RoundHistory
              story={pokerGame.plans.find(p => p.id === pokerGame.activePlanId)}
              users={pokerGame.users}
              pointValues={points}
            />
          </div>
        {:else if !viewOnly}
          {@render votingCards()}
        {/if}
      {/if}

        {#if !showVotingResults}
          {@render votingControlsCard()}
        {/if}

        <PokerStories
          bind:this={pokerStories}
          plans={pokerGame.plans}
          {isFacilitator}
          {sendSocketEvent}
          {notifications}
          {xfetch}
          gameId={pokerGame.id}
          users={pokerGame.users}
          pointValues={points}
          {gameOver}
          hideVoterIdentity={pokerGame.hideVoterIdentity}
        />
      {/if}
    </div>

    <div class="w-full lg:w-1/4 px-4">
      <div class="bg-white dark:bg-gray-800 shadow-lg mb-4 rounded-lg">
        <div class="bg-blue-500 dark:bg-gray-700 p-4 rounded-t-lg flex items-center justify-between gap-2">
          <h3 class="text-3xl text-white leading-tight font-semibold font-rajdhani uppercase">
            {$LL.warriors()}
          </h3>
          <button
            type="button"
            class="lg:hidden text-white text-sm underline"
            aria-expanded={showWarriors}
            aria-controls="poker-warriors"
            onclick={() => (showWarriors = !showWarriors)}
            data-testid="warriors-toggle"
          >
            {$LL.pokerVotedCount({ voted: votedCount, total: activeCount })}
          </button>
        </div>

        <div id="poker-warriors" class={showWarriors ? '' : 'hidden lg:block'}>
        {#each pokerGame.users as war (war.id)}
          {#if war.active}
            <UserCard
              warrior={war}
              leaders={pokerGame.leaders}
              {isFacilitator}
              voted={isAsync && pokerGame.votingLocked ? false : didVote(war.id)}
              points={isAsync ? '' : showVote(war.id)}
              autoFinishVoting={pokerGame.autoFinishVoting || isAsync}
              {sendSocketEvent}
              {notifications}
              {gameOver}
            />
          {/if}
        {/each}

        {#if isFacilitator && !gameOver && isAffinity}
          <AffinityControls
            phase={pokerGame.affinityPhase}
            turn={pokerGame.affinityTurn}
            refused={refusedStyles}
            voting={pokerGame.activePlanId !== ''}
            plans={pokerGame.plans}
            {points}
            {sendSocketEvent}
          />
        {/if}
        {#if isFacilitator && !gameOver && isAsync}
          <AsyncControls
            phase={pokerGame.asyncPhase}
            plans={pokerGame.plans}
            users={pokerGame.users}
            {sendSocketEvent}
            {notifications}
          />
        {/if}
        </div>
      </div>

      <Watchers {watchers} class="bg-white dark:bg-gray-800 shadow-lg p-4 mb-4 rounded-lg" />

      <!-- the wiki pages that link to the game as a whole, shown only when there are some -->
      {#if AppConfig.FeatureWiki && pokerGame.id}
        <SessionLinks
          basePath="/api/battles/{battleId}"
          version={linksVersion}
          {xfetch}
          {notifications}
          class="bg-white dark:bg-gray-800 shadow-lg p-4 mb-4 rounded-lg"
        />
      {/if}

      <div class="bg-white dark:bg-gray-800 shadow-lg p-4 mb-4 rounded-lg">
        <InviteUser {hostname} battleId={pokerGame.id} joinCode={pokerGame.joinCode} {notifications} />
        {#if !gameOver}
          <div class="mt-4">
            <button
              type="button"
              class="inline-flex items-center gap-2 text-start text-sm text-blue-800 dark:text-sky-400"
              aria-pressed={votingSound}
              onclick={toggleVotingSound}
              data-testid="poker-voting-sound"
            >
              {#if votingSound}
                <Bell class="w-4 h-4 shrink-0" aria-hidden="true" />
              {:else}
                <BellOff class="w-4 h-4 shrink-0" aria-hidden="true" />
              {/if}
              {$LL.pokerVotingSound()}
            </button>
          </div>
        {/if}
        <div class="mt-4">
          <button
            type="button"
            class="text-sm text-blue-800 dark:text-sky-400 underline"
            aria-keyshortcuts="?"
            onclick={() => (showShortcuts = true)}
            data-testid="poker-shortcuts-open"
          >
            {$LL.storyboardShortcuts()}
          </button>
        </div>
        {#if !isFacilitator && !viewOnly}
          <div class="mt-4 text-right">
            <HollowButton color="red" onClick={abandonBattle} testid="battle-abandon">
              {$LL.battleAbandon()}
            </HollowButton>
          </div>
        {/if}
      </div>

      <!-- only a story with a link can have come from another tool -->
      {#if isFacilitator && $user.rank !== 'GUEST' && pokerGame.plans.some(plan => plan.link)}
        <EstimateSync gameId={pokerGame.id} stories={pokerGame.plans} {xfetch} {notifications} />
      {/if}

      {#if isFacilitator}
        <div class="flex justify-end">
          <SubMenu label={$LL.gameSettings()} icon={Settings} testId="poker-settings">
            {#snippet children({ toggleSubmenu })}
              <SubMenuItem
                onClickHandler={() => {
                  toggleEditGame();
                  toggleSubmenu();
                }}
                testId="battle-edit"
                icon={Pencil}
                label={$LL.battleEdit()}
              />
              {#if !gameOver && isFacilitator}
                <SubMenuItem
                  onClickHandler={() => {
                    toggleEndGame();
                    toggleSubmenu();
                  }}
                  testId="end-game"
                  icon={TimerOff}
                  label={$LL.endGame()}
                />
              {/if}
              {#if !gameOver}
                <SubMenuItem
                  onClickHandler={() => {
                    downloadCsv();
                    toggleSubmenu();
                  }}
                  testId="battle-export-csv"
                  icon={Download}
                  label={$LL.pokerDownloadCsv()}
                />
                <SubMenuItem
                  onClickHandler={() => {
                    copyMarkdown();
                    toggleSubmenu();
                  }}
                  testId="battle-copy-markdown"
                  icon={ClipboardCopy}
                  label={$LL.pokerCopyMarkdown()}
                />
              {/if}
              <SubMenuItem
                onClickHandler={() => {
                  showCopyGame = true;
                  toggleSubmenu();
                }}
                testId="battle-copy"
                icon={Copy}
                label={$LL.copyGame()}
              />
              <SubMenuItem
                onClickHandler={() => {
                  toggleDeleteGame();
                  toggleSubmenu();
                }}
                testId="battle-delete"
                icon={Trash}
                label={$LL.battleDelete()}
              />
            {/snippet}
          </SubMenu>
        </div>
      {/if}
    </div>
  </div>

  {#if showEditGame}
    <EditPokerGame
      battleName={pokerGame.name}
      {points}
      scaleValues={pokerGame.estimationScale?.values}
      votingLocked={pokerGame.votingLocked}
      autoFinishVoting={pokerGame.autoFinishVoting}
      voteTimeLimitSec={pokerGame.voteTimeLimitSec}
      voteTimeAutoEnd={pokerGame.voteTimeAutoEnd}
      {isAsync}
      pointAverageRounding={pokerGame.pointAverageRounding}
      hideVoterIdentity={pokerGame.hideVoterIdentity}
      handleBattleEdit={handleGameEdit}
      toggleEditBattle={toggleEditGame}
      joinCode={pokerGame.joinCode}
      leaderCode={pokerGame.leaderCode}
      teamId={pokerGame.teamId}
      {notifications}
      {xfetch}
    />
  {/if}

  {#if showCurrentStory}
    <ViewStory
      togglePlanView={() => (showCurrentStory = false)}
      planName={activeStory.name}
      planType={activeStory.type}
      referenceId={activeStory.referenceId}
      planLink={activeStory.link}
      description={activeStory.description}
      acceptanceCriteria={activeStory.acceptanceCriteria}
      priority={activeStory.priority}
      story={activeStory}
      users={pokerGame.users}
      pointValues={points}
      hideVoterIdentity={pokerGame.hideVoterIdentity}
      editable={isFacilitator}
      onSaveNotes={notes => sendSocketEvent('story_notes', JSON.stringify({ planId: activeStory.id, notes }))}
      onSaveRationale={rationale =>
        sendSocketEvent('story_rationale', JSON.stringify({ planId: activeStory.id, rationale }))}
      onSaveNeedsInfo={(needsInfo, note) =>
        sendSocketEvent('story_needs_info', JSON.stringify({ planId: activeStory.id, needsInfo, note }))}
    />
  {/if}

  {#if showShortcuts}
    <ShortcutsModal closeModal={() => (showShortcuts = false)} {isFacilitator} {isAsync} {isAffinity} />
  {/if}

  {#if showEndGameModal}
    <EndGameModal
      warning={isAffinity && !pokerGame.affinityConfirmed ? $LL.affinityEndGameWarning() : ''}
      toggleModal={toggleEndGame}
      handleSubmit={handleEndGame}
      votesHidden={collectingVotes}
      initialReason={endGameInitialReason}
      {notifications}
      {xfetch}
    />
  {/if}

  {#if showCopyGame}
    <CopyGameModal
      gameId={pokerGame.id}
      gameName={pokerGame.name}
      toggleModal={() => (showCopyGame = false)}
      {notifications}
      {xfetch}
      {router}
    />
  {/if}

  {#if showDeleteGame}
    <DeleteConfirmation
      toggleDelete={toggleDeleteGame}
      handleDelete={concedeGame}
      confirmText={$LL.deleteBattleConfirmText()}
      confirmBtnText={$LL.deleteBattle()}
    />
  {/if}

  {#if socketReconnecting}
    <FullpageLoader>
      {$LL.battleSocketReconnecting()}
    </FullpageLoader>
  {:else if socketError}
    <FullpageLoader>
      {$LL.battleSocketError()}
    </FullpageLoader>
  {:else if isLoading}
    <FullpageLoader>
      {$LL.battleLoading()}
    </FullpageLoader>
  {:else if JoinPassRequired}
    <JoinCodeForm handleSubmit={authBattle} submitText={$LL.battleJoin()} />
  {/if}
</PageLayout>
