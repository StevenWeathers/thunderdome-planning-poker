<script lang="ts">
  import Sockette from '../../lib/sockette';
  import { untrack, onDestroy, onMount } from 'svelte';
  import {
    Check,
    ChevronRight,
    Crown,
    ExternalLink,
    Keyboard,
    LogOut,
    Pencil,
    Settings,
    Trash,
    Users,
    Link2,
  } from '@lucide/svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import EditRetro from '../../components/retro/EditRetro.svelte';
  import ActionItemAssignees from '../../components/retro/ActionItemAssignees.svelte';
  import ActionItemEdit from '../../components/retro/ActionItemEdit.svelte';
  import ActionItemMeta from '../../components/retro/ActionItemMeta.svelte';
  import ActionComments from '../../components/retro/ActionComments.svelte';
  import ItemComments from '../../components/retro/ItemComments.svelte';
  import CarryOverActions from '../../components/retro/CarryOverActions.svelte';
  import RetroFollowThroughStart from '../../components/retro/RetroFollowThroughStart.svelte';
  import RetroAgreementPrompt from '../../components/retro/RetroAgreementPrompt.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import BecomeFacilitator from '../../components/BecomeFacilitator.svelte';
  import LL from '../../i18n/i18n-svelte';
  import Export from '../../components/retro/Export.svelte';
  import GroupPhase from '../../components/retro/GroupPhase.svelte';
  import VotePhase from '../../components/retro/VotePhase.svelte';
  import { isPhaseComplete, type PhaseUser } from '../../components/retro/phaseReady';
  import GroupedItems from '../../components/retro/GroupedItems.svelte';
  import Icebreaker from '../../components/retro/Icebreaker.svelte';
  import NextRetro from '../../components/retro/NextRetro.svelte';
  import RotiPrompt from '../../components/retro/RotiPrompt.svelte';
  import DiscussPhase from '../../components/retro/DiscussPhase.svelte';
  import RetroActionForm from '../../components/retro/RetroActionForm.svelte';
  import RetroShortcuts from '../../components/retro/RetroShortcuts.svelte';
  import { showShortcutHelp } from '../../components/work/shortcuts';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import type { Watcher } from '../../types/user';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import { provideShowAuthors } from '../../components/retro/showAuthors';
  import { provideMentionable, type Mentionable } from '../../components/retro/mentionable';
  import { provideCommentModerator } from '../../components/retro/commentModerator';
  import { provideIssueLinks } from '../../components/integration/issueLinks';
  import { provideRiskCapture } from '../../components/risk/riskCapture';
  import SessionWorkItemBadge from '../../components/integration/SessionWorkItemBadge.svelte';
  import RetroParticipants from '../../components/retro/RetroParticipants.svelte';
  import InviteUser from '../../components/retro/InviteUser.svelte';
  import UserAvatar from '../../components/user/UserAvatar.svelte';
  import PhaseTimer from '../../components/retro/PhaseTimer.svelte';
  import BrainstormPhase from '../../components/retro/BrainstormPhase.svelte';
  import JoinCodeForm from '../../components/global/JoinCodeForm.svelte';
  import FullpageLoader from '../../components/global/FullpageLoader.svelte';
  import { getWebsocketAddress } from '../../websocketUtil';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import SubMenu from '../../components/global/SubMenu.svelte';
  import SubMenuItem from '../../components/global/SubMenuItem.svelte';
  import type { RetroAction } from '../../types/retro';
  import { buildTagSuggestions, setTagSuggestions } from '../../components/retro/retroTags';
  import SessionLinks from '../../components/session/SessionLinks.svelte';
  import { claimKey } from '../../components/retro/claims';
  import { ClaimStore } from '../../claims.svelte';
  import { getRetroSprint } from '../../components/retro/retroSprint';
  import type { SprintChoice } from '../../types/sprint';

  interface Props {
    retroId: any;
    notifications: NotificationService;
    router: any;
    xfetch: ApiClient;
  }

  let { retroId, notifications, router, xfetch }: Props = $props();

  const { AllowRegistration, AllowGuests } = AppConfig;
  const loginOrRegister = AllowGuests ? appRoutes.register : appRoutes.login;

  const hostname = window.location.origin;

  let isLoading = $state(true);
  let socketError = $state(false);
  let socketReconnecting = $state(false);
  let retro = $state({
    name: '',
    ownerId: '',
    teamId: '',
    phase: 'intro',
    phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
    phase_time_start: new Date(),
    phase_auto_advance: false,
    users: [],
    items: [],
    groups: [],
    actionItems: [],
    votes: [],
    facilitators: [],
    maxVotes: 3,
    brainstormVisibility: 'visible',
    facilitatorCode: '',
    joinCode: '',
    readyUsers: [],
    tagOptions: [],
    template: {
      id: '',
      name: '',
      description: '',
      format: {
        columns: [],
      },
    },
    allowCumulativeVoting: false,
    hideVotesDuringVoting: false,
    anonymousItems: false,
    discussionPhase: true,
    focusGroupId: '',
    roti: { counts: [] as number[], mine: 0 },
    // the server tells the person joining they may edit and delete anyone's comments
    canModerateComments: false,
  });
  const tagSuggestions = $derived(buildTagSuggestions(retro.tagOptions, retro.items));
  setTagSuggestions(() => tagSuggestions);
  const linksEnabled = AppConfig.FeatureWiki || AppConfig.FeatureDiagram || AppConfig.FeatureSketchboard;
  // goes up when the links are to be read again
  let linksVersion = $state(0);

  const sprintsEnabled = AppConfig.FeatureProject && AppConfig.FeatureRetro;
  // the retro's sprint, which the server only tells those with access to its project
  let retroSprint = $state<SprintChoice>();

  function getSprint() {
    if (!sprintsEnabled) {
      return;
    }
    getRetroSprint(xfetch, retroId)
      .then(sprint => (retroSprint = sprint))
      .catch(() => (retroSprint = undefined));
  }
  let sessionLinks = $state<ReturnType<typeof SessionLinks>>();

  function addLink(toggleSubmenu: () => void) {
    return () => {
      toggleSubmenu();
      sessionLinks?.add();
    };
  }
  // viewers watch without taking part
  let viewOnly = $state(false);
  let watchers: Watcher[] = $state([]);
  provideViewOnly(() => viewOnly);
  provideShowAuthors(() => !retro.anonymousItems);
  // everyone who joined the retro, there or not, and its team, can be mentioned in comments
  let mentionable = $state<Mentionable[]>([]);
  provideMentionable(() => mentionable);
  provideCommentModerator(() => moderatesComments);
  let mentionableFor = '';
  function getMentionable() {
    Promise.resolve(xfetch(`/api/retros/${retroId}/mentionable`))
      .then((res: Response) => res.json())
      .then((result: { data?: Mentionable[] }) => {
        mentionable = result.data ?? [];
      })
      .catch(() => {
        // comments can still be written, only the names offered after @ are missing
      });
  }
  // people join while the retro is under way, so the list is read again when the ones in it change
  $effect(() => {
    const joined = (retro.users ?? []).map(person => person.id).join(',');
    if (!isLoading && joined !== mentionableFor) {
      mentionableFor = joined;
      untrack(getMentionable);
    }
  });
  // xfetch and the others are the same for the life of the page
  const issueLinks = provideIssueLinks(
    () => `/api/retros/${retroId}`,
    untrack(() => xfetch),
    untrack(() => notifications),
  );
  provideRiskCapture(
    'retro',
    () => retroId,
    untrack(() => xfetch),
    () => notifications,
  );
  let showDeleteRetro = $state(false);
  // a completed retro shows its results to export, the board it was run on is one toggle away
  let showBoard = $state(false);
  const showExport = $derived(retro.phase === 'completed' && !showBoard);
  let groupedItems = $state([]);
  // the icebreaker question the facilitator is showing, -1 when none is
  let icebreakerIndex = $state(-1);
  let JoinPassRequired = $state(false);
  let showEditRetro = $state(false);
  // text the action item form starts with, set when an action item is started for a group
  let actionDraft = $state<{ text: string; groupId: string } | null>(null);
  const startActionFor = (group: { id?: string; name?: string }) => {
    actionDraft = { text: group.name ? `${group.name}: ` : '', groupId: group.id ?? '' };
  };
  let phaseTimeStart = $state(new Date());
  // phases that can be timed, and where the facilitator moves on to from each
  const timedPhases = ['brainstorm', 'group', 'vote', 'discuss', 'action'];
  // a retro set up without a discussion goes from the vote to the action items
  const nextPhaseOf: Record<string, string> = $derived({
    intro: 'brainstorm',
    brainstorm: 'group',
    group: 'vote',
    vote: retro.discussionPhase ? 'discuss' : 'action',
    discuss: 'action',
    action: 'completed',
  });
  // timed phases name their own limit in phaseTimeLimits, the rest have none
  const phaseTimeLimitMin = $derived(retro.phaseTimeLimits?.[retro.phase as keyof typeof retro.phaseTimeLimits] ?? 0);
  let team = $state(null);
  let columnColors = $state({});
  // a page refresh looks like leaving, so give users this long to return before moving on without them
  const departureGraceMs = 10000;
  const departingUsers = new Map<string, ReturnType<typeof setTimeout>>();

  function getAssociatedTeam() {
    if (retro.teamId) {
      xfetch(`/api/teams/${retro.teamId}`)
        .then(r => r.json())
        .then(res => {
          team = res.data.team;
        })
        .catch(err => {
          console.error(err);
        });
    }
  }

  function organizeItemsByGroup() {
    const groupMap = retro.groups.reduce((prev, g) => {
      prev[g.id] = {
        id: g.id,
        name: g.name,
        items: [],
        votes: [],
        voteCount: 0,
        userVoted: false,
        discussed: g.discussed ?? false,
      };
      return prev;
    }, {});
    let userVoteCount = 0;
    let result = [];

    retro.items.map(item => {
      groupMap[item.groupId].items.push(item);
    });

    retro.votes.map(vote => {
      groupMap[vote.groupId].voteCount = groupMap[vote.groupId].voteCount + vote.count;
      groupMap[vote.groupId].votes.push(vote);
      if (vote.userId === $user.id) {
        userVoteCount = userVoteCount + vote.count;
        groupMap[vote.groupId].userVoted = true;
      }
    });

    result = Object.values(groupMap);
    if (retro.phase === 'discuss' || retro.phase === 'action' || retro.phase === 'completed') {
      result.sort((a, b) => {
        return b.voteCount - a.voteCount;
      });
    }
    if (retro.phase === 'vote') {
      result.sort((a, b) => {
        return b.items.length - a.items.length;
      });
    }

    return result;
  }

  // who is moving which card or renaming which group, by claimKey
  const claims = new ClaimStore();

  function setClaim(key: string, userId: string) {
    // our own claim is only for the others to see
    if (userId !== $user.id) {
      claims.set(key, { userId });
    }
  }

  // the server only tells the sender, and only with a code, why it refused an event
  function handleEventError({ event, code }: { event: string; code: string }) {
    if (['group_item', 'item_drag_start', 'merge_groups', 'ungroup'].includes(event)) {
      // the move was refused, so put the card back where the server has it
      groupedItems = organizeItemsByGroup();
    }

    switch (code) {
      case 'RETRO_ITEM_LOCKED':
        notifications.warning($LL.retroItemInUse());
        break;
      case 'RETRO_GROUP_INVALID':
        notifications.warning($LL.retroGroupInvalid());
        break;
      case 'RETRO_GROUP_LOCKED':
        notifications.warning($LL.retroGroupInUse());
        break;
      case 'RETRO_PHASE_ALREADY_CHANGED':
        // another facilitator's browser advanced the phase first, nothing for this user to act on
        break;
      case 'RETRO_VOTE_LIMIT_EXCEEDED':
        notifications.warning($LL.retroVoteLimitReached());
        break;
      case 'RETRO_VOTE_ALREADY_CAST':
        notifications.warning($LL.retroVoteAlreadyCast());
        break;
      case 'RETRO_VOTE_PHASE_NOT_ACTIVE':
        notifications.warning($LL.retroVotePhaseNotActive());
        break;
      case 'RETRO_PHASE_LOCKED':
        notifications.warning($LL.retroPhaseLocked());
        break;
      case 'RETRO_ITEM_NOT_ALLOWED':
      case 'ITEM_CHANGE_NOT_ALLOWED':
        notifications.warning($LL.retroItemNotAllowed());
        break;
      case 'ONLY_FACILITATOR':
        notifications.danger($LL.removeOnlyFacilitatorError());
        break;
      case 'INCORRECT_FACILITATOR_CODE':
        notifications.danger($LL.retroIncorrectFacilitatorCode());
        break;
      default:
        notifications.danger($LL.retroEventError());
    }
  }

  const onSocketMessage = function (evt) {
    isLoading = false;
    const parsedEvent = JSON.parse(evt.data);

    switch (parsedEvent.type) {
      case 'issue_links_changed':
        issueLinks.refresh();
        break;
      case 'session_work_items_changed':
        issueLinks.refreshWorkItems();
        break;
      case 'links_changed':
        linksVersion++;
        break;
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
      case 'init':
        // they may have changed while the connection was down
        linksVersion++;
        claims.clear();
        viewOnly = false;
        watchers = [];
        JoinPassRequired = false;
        retro = JSON.parse(parsedEvent.value);
        columnColors = retro.template.format.columns.reduce((p, c) => {
          p[c.name] = c.color;
          return p;
        }, {});
        if (retro.phase != 'brainstorm') {
          groupedItems = organizeItemsByGroup();
        }
        phaseTimeStart = new Date(retro.phase_time_start);
        getAssociatedTeam();
        getSprint();
        break;
      case 'sprint_changed':
        getSprint();
        break;
      case 'user_joined': {
        retro.users = JSON.parse(parsedEvent.value) || [];
        cancelDeparture(parsedEvent.userId);
        const joinedUser = retro.users.find(u => u.id === parsedEvent.userId);
        if (joinedUser) {
          notifications.success($LL.retroUserJoined({ name: joinedUser.name }));
        }
        break;
      }
      case 'user_left': {
        const leftUser = retro.users.find(w => w.id === parsedEvent.userId);
        retro.users = JSON.parse(parsedEvent.value);
        handleDeparture(parsedEvent.userId);
        claims.dropUser(parsedEvent.userId);

        if (leftUser) {
          notifications.danger($LL.retroUserLeft({ name: leftUser.name }));
        }
        break;
      }
      case 'phase_updated':
        claims.clear();
        icebreakerIndex = -1;
        let r = JSON.parse(parsedEvent.value);
        retro.items = r.items;
        retro.groups = r.groups;
        retro.votes = r.votes;
        retro.actionItems = r.actionItems;
        retro.phase = r.phase;
        retro.focusGroupId = r.focusGroupId ?? '';
        retro.discussionPhase = r.discussionPhase ?? retro.discussionPhase;
        retro.phase_time_start = new Date(r.phase_time_start);
        retro.readyUsers = [];
        phaseTimeStart = new Date(r.phase_time_start);

        groupedItems = organizeItemsByGroup();

        if (retro.phase !== 'completed') {
          showBoard = false;
        }
        break;
      case 'items_updated': {
        const parsedValue = JSON.parse(parsedEvent.value);
        retro.items = parsedValue;
        if (retro.phase !== 'brainstorm') {
          groupedItems = organizeItemsByGroup();
        }
        break;
      }
      case 'user_marked_ready': {
        const readyUser = retro.users.find(w => w.id === parsedEvent.userId);
        retro.readyUsers = JSON.parse(parsedEvent.value);
        phaseReadyCheck();
        if (readyUser) {
          notifications.success($LL.retroUserDoneBrainstorming({ name: readyUser.name }));
        }
        break;
      }
      case 'user_marked_unready': {
        const unreadyUser = retro.users.find(w => w.id === parsedEvent.userId);
        retro.readyUsers = JSON.parse(parsedEvent.value);

        if (unreadyUser) {
          notifications.warning($LL.retroUserNoLongerDone({ name: unreadyUser.name }));
        }
        break;
      }
      case 'item_moved': {
        const parsedValue = JSON.parse(parsedEvent.value);
        const updatedItems = [...retro.items];
        const idx = updatedItems.findIndex(item => {
          return item.id === parsedValue.id;
        });
        claims.forget(claimKey('item', parsedValue.id));
        // the item may have been deleted by its author while the move was in flight
        if (idx !== -1) {
          updatedItems[idx].groupId = parsedValue.groupId;
          retro.items = updatedItems;
          groupedItems = organizeItemsByGroup();
        }
        break;
      }
      case 'item_regrouped': {
        const { item, groups } = JSON.parse(parsedEvent.value);
        claims.forget(claimKey('item', item.id));
        retro.groups = groups;
        retro.items = retro.items.map(i => (i.id === item.id ? { ...i, groupId: item.groupId } : i));
        groupedItems = organizeItemsByGroup();
        break;
      }
      case 'groups_regrouped': {
        const { items, groups } = JSON.parse(parsedEvent.value);
        const groupOf = new Map<string, string>(items.map(i => [i.id, i.groupId]));
        groupOf.forEach((_, id) => claims.forget(claimKey('item', id)));
        retro.groups = groups;
        retro.items = retro.items.map(i => (groupOf.has(i.id) ? { ...i, groupId: groupOf.get(i.id) } : i));
        groupedItems = organizeItemsByGroup();
        break;
      }
      case 'group_name_updated': {
        const parsedValue = JSON.parse(parsedEvent.value);
        const updatedGroups = [...retro.groups];
        const idx = updatedGroups.findIndex(group => {
          return group.id === parsedValue.id;
        });
        claims.forget(claimKey('group', parsedValue.id));
        if (idx !== -1) {
          updatedGroups[idx].name = parsedValue.name;
          retro.groups = updatedGroups;
          groupedItems = organizeItemsByGroup();
        }
        break;
      }
      case 'icebreaker_shown':
        icebreakerIndex = JSON.parse(parsedEvent.value).index;
        break;
      case 'roti_updated':
        retro.roti = { ...retro.roti, counts: JSON.parse(parsedEvent.value).counts };
        break;
      case 'groups_updated': {
        const parsedValue = JSON.parse(parsedEvent.value);
        retro.groups = parsedValue;
        groupedItems = organizeItemsByGroup();
        break;
      }
      case 'votes_updated': {
        const parsedValue = JSON.parse(parsedEvent.value);
        retro.votes = parsedValue;
        if (retro.phase === 'vote') {
          groupedItems = organizeItemsByGroup();
          phaseReadyCheck();
        }
        break;
      }
      case 'action_updated':
        retro.actionItems = JSON.parse(parsedEvent.value);
        selectedAction = selectedAction !== null ? retro.actionItems.find(a => a.id === selectedAction.id) : null;
        break;
      case 'facilitators_updated':
        retro.facilitators = JSON.parse(parsedEvent.value);
        break;
      case 'retro_edited':
        const revisedRetro = JSON.parse(parsedEvent.value);
        retro.name = revisedRetro.retroName;
        retro.joinCode = revisedRetro.joinCode;
        retro.brainstormVisibility = revisedRetro.brainstormVisibility;
        retro.maxVotes = revisedRetro.maxVotes;
        retro.phase_auto_advance = revisedRetro.phase_auto_advance;
        retro.hideVotesDuringVoting = revisedRetro.hideVotesDuringVoting;
        retro.anonymousItems = revisedRetro.anonymousItems ?? retro.anonymousItems;
        retro.discussionPhase = revisedRetro.discussionPhase ?? retro.discussionPhase;
        // the server sends the items again as they are now shown to this person
        if (Array.isArray(revisedRetro.items)) {
          retro.items = revisedRetro.items;
          if (retro.phase !== 'brainstorm') {
            groupedItems = organizeItemsByGroup();
          }
        }
        retro.phaseTimeLimits = revisedRetro.phaseTimeLimits ?? { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 };
        if (typeof revisedRetro.allowCumulativeVoting === 'boolean') {
          retro.allowCumulativeVoting = revisedRetro.allowCumulativeVoting;
        }
        break;
      case 'focus_updated': {
        const focus = JSON.parse(parsedEvent.value);
        retro.focusGroupId = focus.groupId;
        // the group's time starts over
        retro.phase_time_start = new Date(focus.phaseTimeStart);
        phaseTimeStart = retro.phase_time_start;
        break;
      }
      case 'group_discussed': {
        const discussed = JSON.parse(parsedEvent.value);
        retro.groups = retro.groups.map(g => (g.id === discussed.groupId ? { ...g, discussed: discussed.discussed } : g));
        groupedItems = organizeItemsByGroup();
        break;
      }
      case 'phase_time_updated':
        retro.phase_time_start = new Date(JSON.parse(parsedEvent.value));
        phaseTimeStart = retro.phase_time_start;
        break;
      case 'item_drag_started':
        setClaim(claimKey('item', JSON.parse(parsedEvent.value).itemId), parsedEvent.userId);
        break;
      case 'item_drag_ended':
        claims.release(claimKey('item', JSON.parse(parsedEvent.value).itemId), parsedEvent.userId);
        break;
      case 'group_edit_started':
        setClaim(claimKey('group', JSON.parse(parsedEvent.value).groupId), parsedEvent.userId);
        break;
      case 'group_edit_ended':
        claims.release(claimKey('group', JSON.parse(parsedEvent.value).groupId), parsedEvent.userId);
        break;
      case 'event_error':
        handleEventError(JSON.parse(parsedEvent.value));
        break;
      case 'conceded':
        // retro over, goodbye.
        notifications.warning($LL.retroDeleted());
        router.route(appRoutes.retros);
        break;
      default:
        break;
    }
  };

  let ws: any;

  onMount(() => {
    if (!$user.id) {
      router.route(`${loginOrRegister}/retro/${retroId}`);
      return;
    }

    issueLinks.loadWorkItems();

    ws = new Sockette(`${getWebsocketAddress()}/api/retro/${retroId}`, {
      timeout: 2e3,
      maxAttempts: 15,
      onmessage: onSocketMessage,
      onerror: () => {
        socketError = true;
      },
      onclose: e => {
        if (e.code === 4004) {
          router.route(appRoutes.retros);
        } else if (e.code === 4001) {
          user.delete();
          router.route(`${loginOrRegister}/retro/${retroId}`);
        } else if (e.code === 4003) {
          notifications.danger($LL.duplicateRetroSession());
          router.route(`${appRoutes.retros}`);
        } else if (e.code === 4002) {
          router.route(appRoutes.retros);
        } else {
          socketReconnecting = true;
        }
      },
      onopen: () => {
        isLoading = false;
        socketError = false;
        socketReconnecting = false;
      },
      onmaximum: () => {
        // out of attempts, so say so instead of showing a board that no longer updates
        socketReconnecting = false;
        socketError = true;
      },
    });
  });

  onDestroy(() => {
    departingUsers.forEach(timeout => clearTimeout(timeout));
    claims.clear();
    if (ws) {
      ws.close();
    }
  });

  // returns false when the event could not be sent, so callers can keep what the user typed
  const sendSocketEvent = (type: string, value: any): boolean => {
    try {
      ws.send(
        JSON.stringify({
          type,
          value,
        }),
      );
    } catch {
      notifications.danger($LL.retroNotConnected());
      return false;
    }

    return true;
  };

  function concedeRetro() {
    sendSocketEvent('concede_retro', '');
  }

  function abandonRetro(toggleSubmenu?: () => void) {
    return () => {
      sendSocketEvent('abandon_retro', '');
      toggleSubmenu?.();
    };
  }

  const toggleDeleteRetro = (toggleSubmenu?: () => void) => () => {
    showDeleteRetro = !showDeleteRetro;
    toggleSubmenu?.();
  };

  const toggleBoard = () => {
    showBoard = !showBoard;
  };

  let showActionEdit = $state(false);
  let showActionAssignees = $state(false);
  let selectedAction: RetroAction | null = $state(null);
  const toggleActionEdit = (id: string | null) => () => {
    showActionEdit = !showActionEdit;
    selectedAction = retro.actionItems.find(r => r.id === id) || null;
  };

  const toggleActionAssignees = (id: string | null) => () => {
    showActionAssignees = !showActionAssignees;
    selectedAction = retro.actionItems.find(r => r.id === id) || null;
  };

  // the action item whose comments are open, kept by id so they update as people comment
  let commentsActionId = $state('');
  const openActionComments = (id: string) => () => {
    commentsActionId = id;
  };
  const closeActionComments = () => {
    commentsActionId = '';
  };

  // the feedback item whose comments are open, opened by a link to a comment
  let commentsItemId = $state('');
  const commentsItem = $derived(retro.items.find(i => i.id === commentsItemId));

  // a link to a comment names its item or action item in the address. It is opened once the retro has loaded, then the
  // address is left as the retro's own.
  let linkedComment: { itemId: string; actionId: string } | null = (() => {
    const params = new URLSearchParams(window.location.search);
    const itemId = params.get('item') ?? '';
    const actionId = params.get('action') ?? '';
    if (!itemId && !actionId) {
      return null;
    }
    params.delete('item');
    params.delete('action');
    const query = params.toString();
    window.history.replaceState(
      window.history.state,
      '',
      `${window.location.pathname}${query ? `?${query}` : ''}${window.location.hash}`,
    );

    return { itemId, actionId };
  })();
  $effect(() => {
    if (!linkedComment) {
      return;
    }
    const { itemId, actionId } = linkedComment;
    const action = actionId ? retro.actionItems.find(a => a.id === actionId) : undefined;
    const item = itemId ? retro.items.find(i => i.id === itemId) : undefined;
    if (action) {
      commentsActionId = action.id;
    } else if (item) {
      // feedback hidden from this user while brainstorming can't be read, so neither can its comments
      const hidden =
        retro.phase === 'brainstorm' && retro.brainstormVisibility === 'hidden' && item.userId !== $user.id;
      if (!hidden) {
        commentsItemId = item.id;
      }
    } else {
      return;
    }
    linkedComment = null;
  });

  const handleUserReady = (userId: string) => () => {
    sendSocketEvent(`user_ready`, userId);
  };
  const handleUserUnReady = (userId: string) => () => {
    sendSocketEvent(`user_unready`, userId);
  };

  const handleItemGroupChange = (itemId: string, groupId: string) => {
    sendSocketEvent(
      `group_item`,
      JSON.stringify({
        itemId,
        groupId,
      }),
    );
  };

  // our own score is kept here, as the server tells everyone only how the scores add up
  const submitRoti = (score: number) => {
    if (sendSocketEvent('roti_submit', JSON.stringify({ score })) !== false) {
      retro.roti = { ...retro.roti, mine: score };
    }
  };

  const handleMergeGroups = (fromGroupId: string, intoGroupId: string) => {
    sendSocketEvent('merge_groups', JSON.stringify({ fromGroupId, intoGroupId }));
  };

  const handleUngroup = (groupId: string) => {
    sendSocketEvent('ungroup', JSON.stringify({ groupId }));
  };

  const handleGroupNameChange = (groupId: string, name: string) => {
    sendSocketEvent(
      `group_name_change`,
      JSON.stringify({
        groupId,
        name,
      }),
    );
  };

  const handleActionItem = (
    content: string,
    { dueDate, groupId, assignees }: { dueDate: string; groupId: string; assignees: string[] },
  ) => {
    sendSocketEvent(
      'create_action',
      JSON.stringify({
        content,
        dueDate,
        groupId,
        assignees,
      }),
    );
  };

  // a due date is only sent when it is being changed, otherwise the one the action has is kept
  const handleActionUpdate = (id: string, completed: boolean, content: string, dueDate?: string) => () => {
    sendSocketEvent(
      'update_action',
      JSON.stringify({
        id,
        completed: !completed,
        content,
        dueDate,
      }),
    );
  };

  const handleActionEdit = ({
    id,
    content,
    completed,
    dueDate,
  }: {
    id: string;
    content: string;
    completed: boolean;
    dueDate: string;
  }) => {
    handleActionUpdate(id, !completed, content, dueDate)();
    toggleActionEdit(null)();
  };

  const handleAssigneeAdd = (retroId: string, actionId: string, userId: string) => {
    sendSocketEvent(
      'action_assignee_add',
      JSON.stringify({
        id: actionId,
        user_id: userId,
      }),
    );
  };
  const handleAssigneeRemove = (retroId: string, actionId: string, userId: string) => () => {
    sendSocketEvent(
      'action_assignee_remove',
      JSON.stringify({
        id: actionId,
        user_id: userId,
      }),
    );
  };

  const handleActionDelete =
    ({ id }) =>
    () => {
      sendSocketEvent(
        'delete_action',
        JSON.stringify({
          id,
        }),
      );
      toggleActionEdit(null)();
    };

  const setPhase = phase => () => {
    if (!isFacilitator) {
      return;
    }
    sendSocketEvent(
      'advance_phase',
      JSON.stringify({
        phase: phase || nextPhaseOf[retro.phase],
      }),
    );
  };

  // going back from voting restarts the phase timer, and moving on again clears the votes
  const phaseOrder = ['intro', 'brainstorm', 'group', 'vote', 'discuss', 'action', 'completed'];
  let confirmBackPhase = $state<string | null>(null);

  const requestPhase = (phase: string) => () => {
    if (!isFacilitator || phase === retro.phase) {
      return;
    }
    const goingBack = phaseOrder.indexOf(phase) < phaseOrder.indexOf(retro.phase);
    if (goingBack && phaseOrder.indexOf(retro.phase) >= phaseOrder.indexOf('vote') && phaseOrder.indexOf(phase) < phaseOrder.indexOf('vote')) {
      confirmBackPhase = phase;
      return;
    }
    setPhase(phase)();
  };

  const previousPhase = () => {
    const at = phaseSteps.findIndex(step => step.phase === retro.phase);
    if (at > 0) {
      requestPhase(phaseSteps[at - 1].phase)();
    }
  };

  const openShortcuts = (toggleSubmenu?: () => void) => () => {
    toggleSubmenu?.();
    $showShortcutHelp = true;
  };

  const confirmGoBack = () => {
    const phase = confirmBackPhase;
    confirmBackPhase = null;
    if (phase) {
      setPhase(phase)();
    }
  };

  const phaseSteps = $derived([
    { phase: 'intro', label: $LL.primeDirective() },
    { phase: 'brainstorm', label: $LL.brainstorm() },
    { phase: 'group', label: $LL.group() },
    { phase: 'vote', label: $LL.vote() },
    ...(retro.discussionPhase ? [{ phase: 'discuss', label: $LL.discuss() }] : []),
    { phase: 'action', label: $LL.actionItems() },
    { phase: 'completed', label: $LL.done() },
  ]);

  const phaseDescription = $derived(
    (
      {
        brainstorm: $LL.brainstormPhaseDescription(),
        group: $LL.groupPhaseDescription(),
        vote: $LL.votePhaseDescription(),
        discuss: $LL.discussPhaseDescription(),
        action: $LL.actionPhaseDescription(),
      } as Record<string, string>
    )[retro.phase] ?? '',
  );

  const handleVote = (groupId: string) => {
    sendSocketEvent(
      `group_vote`,
      JSON.stringify({
        groupId,
      }),
    );
  };

  const handleVoteSubtract = (groupId: string) => {
    sendSocketEvent(
      `group_vote_subtract`,
      JSON.stringify({
        groupId,
      }),
    );
  };

  const handleAddFacilitator = (userId: string) => () => {
    sendSocketEvent(
      'add_facilitator',
      JSON.stringify({
        userId,
      }),
    );
  };

  const handleRemoveFacilitator = (userId: string) => () => {
    if (retro.facilitators.length === 1) {
      notifications.danger($LL.removeOnlyFacilitatorError());
      return;
    }

    sendSocketEvent(
      'remove_facilitator',
      JSON.stringify({
        userId,
      }),
    );
  };

  function authRetro(joinPasscode: string) {
    sendSocketEvent('auth_retro', joinPasscode);
  }

  function handleRetroEdit({ sprintId, ...revisedRetro }) {
    sendSocketEvent('edit_retro', JSON.stringify(revisedRetro));
    toggleEditRetro()();
    // the sprint is set apart, as it takes access to its project
    if (sprintId !== undefined) {
      xfetch(`/api/retros/${retroId}/sprint`, { method: 'PUT', body: { sprintId } })
        .then(getSprint)
        .catch(() => notifications.danger($LL.retroSprintSaveError()));
    }
  }

  function toggleEditRetro(toggleSubmenu?: () => void) {
    return () => {
      showEditRetro = !showEditRetro;
      toggleSubmenu?.();
    };
  }

  let showBecomeFacilitator = $state(false);

  function becomeFacilitator(facilitatorCode: string) {
    sendSocketEvent('self_facilitator', facilitatorCode);
    toggleBecomeFacilitator();
  }

  // the default toast is too brief to read while busy writing feedback
  const timerToastMs = Math.max(AppConfig.ToastTimeout || 0, 5000);

  function phaseTimeAlmostUp() {
    notifications.warning($LL.phaseTimerAlmostUp(), timerToastMs);
  }

  // without auto advance the facilitator decides whether to move on or add time
  function phaseTimeRanOut() {
    notifications.warning($LL.phaseTimerUp(), timerToastMs);

    // finishing the retro is always the facilitator's call, so the action phase never moves on by itself
    const next = nextPhaseOf[retro.phase];
    // and neither does the discussion, the facilitator decides when the team is done with a group
    if (isFacilitator && retro.phase_auto_advance && next && next !== 'completed' && retro.phase !== 'discuss') {
      sendSocketEvent(
        'phase_time_ran_out',
        JSON.stringify({
          phase: next,
        }),
      );
    }
  }

  function extendPhaseTime(minutes: number) {
    sendSocketEvent('phase_time_extend', JSON.stringify({ minutes }));
  }

  function isEveryoneDone() {
    // users still within their grace period are treated as present
    const users = (retro.users as PhaseUser[]).map(u => (departingUsers.has(u.id) ? { ...u, active: true } : u));

    return isPhaseComplete({ ...retro, users });
  }

  // Only call in response to user activity, never on load or phase change,
  // otherwise refreshing or going back to a finished phase would immediately advance it
  function phaseReadyCheck() {
    if (isFacilitator && retro.phase_auto_advance && isEveryoneDone()) {
      sendSocketEvent(
        'phase_all_ready',
        JSON.stringify({
          phase: nextPhaseOf[retro.phase],
        }),
      );
    }
  }

  function cancelDeparture(userId: string) {
    clearTimeout(departingUsers.get(userId));
    departingUsers.delete(userId);
  }

  function handleDeparture(userId: string) {
    cancelDeparture(userId);
    departingUsers.set(
      userId,
      setTimeout(() => {
        const wasDone = isEveryoneDone();
        departingUsers.delete(userId);

        // only advance if the user who left was the one being waited on
        if (!wasDone) {
          phaseReadyCheck();
        }
      }, departureGraceMs),
    );
  }

  function toggleBecomeFacilitator(toggleSubmenu?: () => void) {
    return () => {
      showBecomeFacilitator = !showBecomeFacilitator;
      toggleSubmenu?.();
    };
  }

  let isFacilitator = $derived(!viewOnly && retro.facilitators && retro.facilitators.includes($user.id));
  // the server knows who admins the team; facilitators made since joining are known here
  let moderatesComments = $derived(!viewOnly && (isFacilitator || !!retro.canModerateComments));
</script>

<svelte:head>
  <title>{$LL.retro()} {retro.name} | {$LL.appName()}</title>
</svelte:head>

<div class="flex flex-col flex-grow w-full">
  <div
    class="px-6 py-2 bg-gray-100 dark:bg-gray-800 border-b border-t border-gray-400 dark:border-gray-700 flex
        flex-wrap gap-y-2 print:hidden"
  >
    <div class="grow flex flex-wrap items-center gap-x-3">
      <h1 class="text-3xl font-bold leading-tight dark:text-gray-200">
        {retro.name}
      </h1>
      {#if retroSprint}
        <a
          class="text-sm font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href="{appRoutes.projects}/{retroSprint.projectId}/sprints/{retroSprint.id}"
          data-testid="retro-sprint">{retroSprint.name}</a
        >
      {/if}
      {#if retro.anonymousItems}
        <span
          class="text-sm font-semibold px-2 py-0.5 rounded-full bg-gray-200 dark:bg-gray-700 text-gray-700 dark:text-gray-300"
          title={$LL.retroAnonymousItemsHelp()}
          data-testid="retro-anonymous-badge">{$LL.retroAnonymousBadge()}</span
        >
      {/if}
    </div>
    <div class="flex justify-end space-x-2">
      <div>
        {#if retro.phase === 'completed'}
          <SolidButton color="green" onClick={toggleBoard} testid="retro-view-toggle">
            {#if showBoard}
              {$LL.export()}
            {:else}
              {$LL.retroBoard()}
            {/if}
          </SolidButton>
          {#if isFacilitator && !viewOnly}
            <NextRetro {retroId} retroName={retro.name} teamId={retro.teamId} {xfetch} {notifications} {router} />
          {/if}
        {/if}
        {#if timedPhases.includes(retro.phase) && phaseTimeLimitMin > 0}
          <!-- keyed so each phase starts its own warning and ended notices -->
          {#key retro.phase + (retro.phase === 'discuss' ? retro.focusGroupId : '')}
            <PhaseTimer
              retroId={retro.id}
              timeLimitMin={phaseTimeLimitMin}
              timeStart={phaseTimeStart}
              onWarning={phaseTimeAlmostUp}
              onEnded={phaseTimeRanOut}
              onExtend={isFacilitator ? extendPhaseTime : undefined}
            />
          {/key}
        {/if}

        {#if isFacilitator}
          {#if retro.phase !== 'completed'}
            <SolidButton color="green" onClick={setPhase(null)} testid="retro-nextphase">
              {$LL.nextPhase()}
            </SolidButton>
          {/if}
        {/if}
        {#if linksEnabled && retro.id}
          <SessionLinks
            bind:this={sessionLinks}
            menu
            basePath="/api/retros/{retroId}"
            canManage={isFacilitator}
            version={linksVersion}
            {xfetch}
            {notifications}
          />
        {/if}
        {#if !viewOnly}
        <SubMenu label={$LL.retroSettings()} icon={Settings} testId="retro-settings">
          {#snippet children({ toggleSubmenu })}
            <SubMenuItem
              onClickHandler={openShortcuts(toggleSubmenu)}
              testId="retro-shortcuts"
              icon={Keyboard}
              label={$LL.shortcutsTitle()}
            />
            {#if isFacilitator}
              <SubMenuItem
                onClickHandler={toggleEditRetro(toggleSubmenu)}
                testId="retro-edit"
                icon={Pencil}
                label={$LL.editRetro()}
              />
              {#if linksEnabled}
                <SubMenuItem
                  onClickHandler={addLink(toggleSubmenu)}
                  testId="session-link-add"
                  icon={Link2}
                  label={$LL.sessionLinkAdd()}
                />
              {/if}
              <SubMenuItem
                onClickHandler={toggleDeleteRetro(toggleSubmenu)}
                testId="retro-delete"
                icon={Trash}
                label={$LL.deleteRetro()}
              />
            {:else}
              <SubMenuItem
                onClickHandler={toggleBecomeFacilitator(toggleSubmenu)}
                testId="become-facilitator"
                icon={Crown}
                label={$LL.becomeFacilitator()}
              />
              <SubMenuItem
                onClickHandler={abandonRetro(toggleSubmenu)}
                testId="retro-leave"
                icon={LogOut}
                label={$LL.leaveRetro()}
              />
            {/if}
          {/snippet}
        </SubMenu>
        {/if}
      </div>
    </div>
  </div>
  <div
    class="px-6 py-2 bg-gray-100 dark:bg-gray-800 border-b border-gray-400 dark:border-gray-700 flex flex-wrap items-center gap-2 print:hidden"
  >
    <nav class="grow" aria-label={$LL.retroPhaseNavLabel()} data-testid="retro-phase-nav">
      <ol class="flex flex-wrap items-center text-gray-500 dark:text-gray-300">
        {#each phaseSteps as step, i (step.phase)}
          {#if i > 0}
            <li class="flex-initial px-1" aria-hidden="true">
              <ChevronRight class="inline-block rtl:rotate-180" />
            </li>
          {/if}
          <li
            class="flex-initial px-1 {retro.phase === step.phase &&
              'border-b-2 border-blue-500 dark:border-yellow-400 text-gray-800 dark:text-gray-200'}"
          >
            <button
              onclick={requestPhase(step.phase)}
              aria-current={retro.phase === step.phase ? 'step' : undefined}
              disabled={!isFacilitator && retro.phase !== step.phase}
              title={!isFacilitator ? $LL.retroFacilitatorOnlyPhase() : undefined}
              class="disabled:cursor-not-allowed"
              data-testid="retro-phase-{step.phase}"
            >
              {step.label}
            </button>
          </li>
        {/each}
      </ol>
    </nav>
    <RetroParticipants
      users={retro.users}
      {watchers}
      {viewOnly}
      phase={retro.phase}
      facilitators={retro.facilitators}
      readyUsers={retro.readyUsers}
      votes={retro.votes}
      items={retro.items}
      maxVotes={retro.maxVotes}
      allowCumulativeVoting={retro.allowCumulativeVoting}
      hideVotesDuringVoting={retro.hideVotesDuringVoting}
      {handleAddFacilitator}
      {handleRemoveFacilitator}
      {handleUserReady}
      {handleUserUnReady}
    />
  </div>
  {#if phaseDescription}
    <p
      class="px-6 py-1 text-sm text-gray-600 dark:text-gray-400 bg-gray-50 dark:bg-gray-900 border-b border-gray-300 dark:border-gray-700 print:hidden"
    >
      <span data-testid="retro-phase-description">{phaseDescription}</span>
      {#if !isFacilitator}
        <span class="ms-1" role="status" data-testid="retro-phase-guidance">{$LL.retroFacilitatorMovesOn()}</span>
      {/if}
    </p>
  {/if}
  {#if retro.phase === 'completed'}
    <RotiPrompt roti={retro.roti} onScore={submitRoti} />
  {/if}
  {#if showExport}
    <Export {retro} {notifications} {retroId} {xfetch} {isFacilitator} teamId={retro.teamId} />
  {/if}
  {#if !showExport}
    <div class="w-full p-4 flex flex-col flex-grow" data-retro-board>
      {#if viewOnly}
        <ViewOnlyNotice />
      {/if}
      {#if retro.phase === 'intro'}
          <div class="m-auto w-full md:w-3/4 lg:w-2/3 dark:text-white">
            {#if team}
              <div class="pt-10">
                {#if isFacilitator}
                  <RetroFollowThroughStart {team} {retroId} {xfetch} />
                {/if}
                <RetroAgreementPrompt {team} {xfetch} />
                <CarryOverActions {team} {retroId} {xfetch} {notifications} />
              </div>
            {/if}
            <h2 class="md:mt-14 lg:mt-20 text-3xl md:text-4xl lg:text-5xl font-rajdhani mb-2 tracking-wide">
              {$LL.primeDirective()}
            </h2>
            <div class="title-line bg-yellow-thunder"></div>
            <p class="md:leading-loose tracking-wider text-xl md:text-2xl lg:text-3xl">
              {$LL.retroPrimeDirectiveQuote()}
            </p>
            <p class="tracking-wider md:text-lg lg:text-xl">
              &mdash;{$LL.retroPrimeDirectiveSource()}
              <a
                aria-label={$LL.retroPrimeDirectiveLink()}
                rel="noopener noreferrer"
                href="https://retrospectivewiki.org/index.php?title=The_Prime_Directive"
                target="_blank"
                class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              >
                <ExternalLink class="w-6 h-6 md:w-8 md:h-8" />
              </a>
            </p>
            <Icebreaker index={icebreakerIndex} {isFacilitator} {sendSocketEvent} />
          </div>
      {/if}
      <div class="grow flex">
        {#if retro.phase === 'brainstorm'}
          <BrainstormPhase
            items={retro.items}
            phase={retro.phase}
            {isFacilitator}
            {sendSocketEvent}
            template={retro.template}
            users={retro.users}
            brainstormVisibility={retro.brainstormVisibility}
            {columnColors}
          />
        {/if}
        {#if retro.phase === 'group'}
          <div class="w-full grid grid-cols-2 md:grid-cols-4 gap-2 md:gap-4">
            <GroupPhase
              phase={retro.phase}
              groups={groupedItems}
              handleItemChange={handleItemGroupChange}
              {handleMergeGroups}
              {handleUngroup}
              {handleGroupNameChange}
              users={retro.users}
              claims={claims.holders}
              {sendSocketEvent}
              {isFacilitator}
              {columnColors}
            />
          </div>
        {/if}
        {#if retro.phase === 'vote'}
          <div class="w-full">
            <div class="grid grid-cols-2 md:grid-cols-4 gap-2 md:gap-4">
              <VotePhase
                phase={retro.phase}
                groups={groupedItems}
                {handleVote}
                {handleVoteSubtract}
                allowCumulativeVoting={retro.allowCumulativeVoting}
                voteLimit={retro.maxVotes}
                users={retro.users}
                {sendSocketEvent}
                {isFacilitator}
                {columnColors}
                hideVotesDuringVoting={retro.hideVotesDuringVoting}
              />
            </div>
          </div>
        {/if}
        {#if retro.phase === 'discuss' || retro.phase === 'action' || retro.phase === 'completed'}
          <div class="w-full md:w-2/3">
            {#if retro.phase === 'discuss'}
              <DiscussPhase
                groups={groupedItems}
                focusGroupId={retro.focusGroupId}
                users={retro.users}
                {sendSocketEvent}
                {isFacilitator}
                {columnColors}
                onAddAction={startActionFor}
              />
            {:else}
              <div class="grid grid-cols-2 md:grid-cols-3 gap-2 md:gap-4">
                <GroupedItems
                  phase={retro.phase}
                  groups={groupedItems}
                  users={retro.users}
                  {sendSocketEvent}
                  {isFacilitator}
                  {columnColors}
                />
              </div>
            {/if}
          </div>
          <div class="w-full md:w-1/3">
            <div class="ps-4">
              {#if retro.phase === 'discuss' && team}
                <CarryOverActions {team} {retroId} {xfetch} {notifications} />
              {/if}
              {#if (retro.phase === 'action' || retro.phase === 'discuss') && !viewOnly}
                <RetroActionForm
                  onsubmit={handleActionItem}
                  draft={actionDraft}
                  groups={groupedItems.filter(g => g.items?.length > 0)}
                  users={retro.users
                    .filter(u => !u.memberDisabled)
                    .sort((a, b) => Number(!!b.active) - Number(!!a.active))}
                />
              {/if}
              {#each retro.actionItems as item, i}
                <div
                  class="mb-2 p-2 bg-white dark:bg-gray-800 shadow border-s-4 border-indigo-500 dark:border-violet-400"
                >
                  <div class="flex items-start">
                    {#if !viewOnly}
                      <div class="flex-shrink flex flex-col gap-1 pe-2">
                        <button
                          type="button"
                          class="rounded-md p-1.5 text-gray-600 hover:bg-gray-200 hover:text-indigo-600 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-violet-400 transition-colors"
                          title={$LL.edit()}
                          aria-label={$LL.edit()}
                          onclick={toggleActionEdit(item.id)}
                          data-testid="action-edit"
                        >
                          <Pencil class="w-5 h-5" aria-hidden="true" />
                        </button>
                        <button
                          type="button"
                          class="rounded-md p-1.5 text-gray-600 hover:bg-gray-200 hover:text-indigo-600 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-violet-400 transition-colors"
                          title={$LL.assignees()}
                          aria-label={$LL.assignees()}
                          onclick={toggleActionAssignees(item.id)}
                          data-testid="action-assignees"
                        >
                          <Users class="w-5 h-5" aria-hidden="true" />
                        </button>
                      </div>
                    {/if}
                    <div class="flex-grow dark:text-white">
                      <div class="pe-2">
                        {#each item.assignees as assignee}
                          <UserAvatar
                            warriorId={assignee.id}
                            gravatarHash={assignee.gravatarHash}
                            avatar={assignee.avatar}
                            userName={assignee.name}
                            width={24}
                            class="inline-block me-2"
                          />
                        {/each}
                        <span class="whitespace-pre-wrap break-words">{item.content}</span>
                        <div class="mt-1"><SessionWorkItemBadge recordId={item.id} /></div>
                        <ActionItemMeta action={item} onComments={openActionComments(item.id)} />
                      </div>
                    </div>
                    <div class="flex-shrink pt-1">
                      <input
                        type="checkbox"
                        id="{i}Completed"
                        checked={item.completed}
                        disabled={viewOnly}
                        class="opacity-0 absolute h-6 w-6"
                        onchange={handleActionUpdate(item.id, item.completed, item.content)}
                      />
                      <div
                        class="bg-white dark:bg-gray-800 border-2 rounded-md
                                            border-gray-400 dark:border-gray-300 w-6 h-6 flex flex-shrink-0
                                            justify-center items-center me-2
                                            focus-within:border-blue-500 dark:focus-within:border-sky-500"
                      >
                        <Check class="hidden w-4 h-4 text-green-600 pointer-events-none" />
                      </div>
                      <label for="{i}Completed" class="select-none"></label>
                    </div>
                  </div>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      </div>

      <div class="w-full self-end mb-4 mt-8">
        {#if retro.phase === 'intro'}
          <div class="mt-4 flex w-full p-2 dark:text-white justify-center">
            <div class="w-full md:w-1/2 lg:w-1/3 p-4 bg-white dark:bg-gray-800 shadow-lg rounded-lg">
              <InviteUser {hostname} retroId={retro.id} />
            </div>
          </div>
        {/if}
      </div>
    </div>
  {/if}
</div>

{#if !isLoading && !JoinPassRequired && !socketError}
  <RetroShortcuts
    phase={retro.phase}
    {isFacilitator}
    {viewOnly}
    boardShown={!showExport}
    columnCount={retro.template.format.columns.length}
    onNextPhase={setPhase(null)}
    onPreviousPhase={previousPhase}
  />
{/if}

{#if showEditRetro}
  <EditRetro
    retroName={retro.name}
    {handleRetroEdit}
    toggleEditRetro={toggleEditRetro()}
    joinCode={retro.joinCode}
    facilitatorCode={retro.facilitatorCode}
    maxVotes={`${retro.maxVotes}`}
    brainstormVisibility={retro.brainstormVisibility}
    phaseAutoAdvance={retro.phase_auto_advance}
    hideVotesDuringVoting={retro.hideVotesDuringVoting}
    anonymousItems={retro.anonymousItems}
    discussionPhase={retro.discussionPhase}
    phase={retro.phase}
    phaseTimeLimits={retro.phaseTimeLimits}
    allowCumulativeVoting={retro.allowCumulativeVoting}
    teamId={retro.teamId}
    sprint={retroSprint}
    {xfetch}
    {notifications}
  />
{/if}

{#if confirmBackPhase}
  <DeleteConfirmation
    toggleDelete={() => (confirmBackPhase = null)}
    handleDelete={confirmGoBack}
    confirmText={$LL.retroPhaseBackConfirm({ phase: phaseSteps.find(s => s.phase === confirmBackPhase)?.label ?? '' })}
    confirmBtnText={$LL.retroPhaseBackConfirmBtn()}
    permanent={false}
    ariaLabel={$LL.retroPhaseBackConfirmLabel()}
  />
{/if}

{#if showDeleteRetro}
  <DeleteConfirmation
    toggleDelete={toggleDeleteRetro()}
    handleDelete={concedeRetro}
    confirmText={$LL.confirmDeleteRetro()}
    confirmBtnText={$LL.deleteRetro()}
  />
{/if}

{#if showActionEdit}
  <ActionItemEdit
    toggleEdit={toggleActionEdit(null)}
    handleEdit={handleActionEdit}
    handleDelete={handleActionDelete}
    action={selectedAction}
  />
{/if}

{#if commentsItem}
  <ItemComments
    toggleComments={() => (commentsItemId = '')}
    item={commentsItem}
    users={retro.users}
    {sendSocketEvent}
  />
{/if}

{#if commentsActionId !== ''}
  <ActionComments
    {xfetch}
    {notifications}
    toggleComments={closeActionComments}
    actions={retro.actionItems}
    users={retro.users}
    selectedActionId={commentsActionId}
    readOnly={viewOnly}
    isAdmin={moderatesComments}
  />
{/if}

{#if showActionAssignees}
  <ActionItemAssignees
    {xfetch}
    {notifications}
    toggleAssignees={toggleActionAssignees(null)}
    assignableUsers={retro.users}
    action={selectedAction}
    {handleAssigneeAdd}
    {handleAssigneeRemove}
  />
{/if}

{#if showBecomeFacilitator}
  <BecomeFacilitator handleBecomeFacilitator={becomeFacilitator} toggleBecomeFacilitator={toggleBecomeFacilitator()} />
{/if}

{#if socketReconnecting}
  <FullpageLoader>
    {$LL.reloadingRetro()}
  </FullpageLoader>
{:else if socketError}
  <FullpageLoader>
    {$LL.retroJoinError()}
  </FullpageLoader>
{:else if isLoading}
  <FullpageLoader>
    {$LL.loadingRetro()}
  </FullpageLoader>
{:else if JoinPassRequired}
  <JoinCodeForm handleSubmit={authRetro} submitText={$LL.joinRetro()} />
{/if}

<style lang="postcss">
  :global(input:checked ~ div) {
    @apply border-green-500;
  }

  :global(input:checked ~ div svg) {
    @apply block;
  }
</style>
