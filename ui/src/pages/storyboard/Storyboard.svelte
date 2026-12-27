<script lang="ts">
  import Sockette from '../../lib/sockette';
  import { tick, untrack, onDestroy, onMount } from 'svelte';

  import AddGoal from '../../components/storyboard/AddGoal.svelte';
  import ColumnForm from '../../components/storyboard/ColumnForm.svelte';
  import ColorLegendForm from '../../components/storyboard/ColorLegendForm.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import EditStoryboard from '../../components/storyboard/EditStoryboard.svelte';
  import ExportStoryboard from '../../components/storyboard/ExportStoryboard.svelte';
  import ImportStoryboard from '../../components/storyboard/ImportStoryboard.svelte';
  import DuplicateStoryboard from '../../components/storyboard/DuplicateStoryboard.svelte';
  import StoryboardShare from '../../components/storyboard/StoryboardShare.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import SessionLinks from '../../components/session/SessionLinks.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import BecomeFacilitator from '../../components/BecomeFacilitator.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import {
    Crown,
    Download,
    Upload,
    Copy,
    CalendarRange,
    Tag,
    Globe,
    GoalIcon,
    KanbanIcon,
    Keyboard,
    ListChecks,
    Rows3,
    History,
    Redo2,
    Undo2,
    LayoutDashboardIcon,
    LogOut,
    MinusIcon,
    Pencil,
    Plus,
    PlusIcon,
    SendToBack,
    Settings,
    StretchHorizontal,
    SwatchBook,
    Timer,
    Trash,
    Route,
    Users,
    Link2,
  } from '@lucide/svelte';
  import JoinCodeForm from '../../components/global/JoinCodeForm.svelte';
  import FullpageLoader from '../../components/global/FullpageLoader.svelte';
  import { getWebsocketAddress } from '../../websocketUtil';
  import SubMenu from '../../components/global/SubMenu.svelte';
  import SubMenuItem from '../../components/global/SubMenuItem.svelte';
  import HistoryModal from '../../components/storyboard/HistoryModal.svelte';
  import { UndoStack } from '../../components/storyboard/undo.svelte';
  import Personas from '../../components/storyboard/Personas.svelte';
  import GoalSection from '../../components/storyboard/GoalSection.svelte';
  import GoalOrder from '../../components/storyboard/GoalOrder.svelte';
  import ReleaseLanes from '../../components/storyboard/ReleaseLanes.svelte';
  import ReleasesModal from '../../components/storyboard/ReleasesModal.svelte';
  import { provideReleases } from '../../components/storyboard/releases';
  import BoardSetupModal from '../../components/storyboard/BoardSetupModal.svelte';
  import { provideStoryTemplate, singlePersonaFor } from '../../components/storyboard/storyTemplate';
  import LabelsModal from '../../components/storyboard/LabelsModal.svelte';
  import {
    mergeAssignees,
    provideStoryData,
    relationOf,
    storiesById,
    storyRefs,
  } from '../../components/storyboard/storyData';
  import BulkBar from '../../components/storyboard/BulkBar.svelte';
  import { localizeDndAria } from '../../components/storyboard/dndAria';
  import FilterBar from '../../components/storyboard/FilterBar.svelte';
  import ShortcutsModal from '../../components/storyboard/ShortcutsModal.svelte';
  import SendToPokerModal from '../../components/storyboard/SendToPokerModal.svelte';
  import { provideSendToPoker } from '../../components/storyboard/sendToPoker';
  import WorkshopBanner from '../../components/storyboard/WorkshopBanner.svelte';
  import WorkshopModal from '../../components/storyboard/WorkshopModal.svelte';
  import { provideWorkshop, WorkshopState } from '../../components/storyboard/workshop.svelte';
  import { BoardView, provideBoardView, ZOOM_MAX, ZOOM_MIN } from '../../components/storyboard/boardView.svelte';
  import { filterQuery, parseFilterQuery, searchHits } from '../../components/storyboard/filters';
  import { dialogOpen, isTyping, registerAction, runShortcut, shortcutKey, singleKeysEnabled } from '../../components/work/shortcuts';
  import type {
    StoryboardPersona,
    PersonaTemplate,
    StoryboardUser,
    Storyboard,
    ColorLegend,
    StoryboardGoal,
    StoryboardColumn,
    StoryboardStory,
    StoryboardEstimationScale,
    StoryboardRelease,
  } from '../../types/storyboard';
  import ParticipantsMenu from '../../components/global/ParticipantsMenu.svelte';
  import InviteLink from '../../components/global/InviteLink.svelte';
  import type { NotificationService } from '../../types/notifications';
  import GoalColumns from '../../components/storyboard/GoalColumns.svelte';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import type { Watcher } from '../../types/user';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import { provideIssueLinks } from '../../components/integration/issueLinks';
  import { provideRiskCapture } from '../../components/risk/riskCapture';
  import SessionWorkItemProgress from '../../components/integration/SessionWorkItemProgress.svelte';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    router: any;
    storyboardId: string;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { storyboardId, notifications, router, xfetch }: Props = $props();

  const { AllowGuests } = AppConfig;
  const loginOrRegister = AllowGuests ? appRoutes.register : appRoutes.login;

  const hostname = window.location.origin;

  let isLoading = $state(true);
  let JoinPassRequired = $state(false);
  let socketError = $state(false);
  let socketReconnecting = $state(false);
  let storyboard: Storyboard = $state({
    id: '',
    name: '',
    goals: [] as StoryboardGoal[],
    users: [] as StoryboardUser[],
    color_legend: [] as ColorLegend[],
    personas: [] as StoryboardPersona[],
    releases: [] as StoryboardRelease[],
    facilitators: [] as string[],
    facilitatorCode: '',
    joinCode: '',
    owner_id: '',
  });
  // viewers watch without taking part
  let viewOnly = $state(false);
  const linksEnabled = AppConfig.FeatureWiki || AppConfig.FeatureDiagram || AppConfig.FeatureSketchboard;
  // goes up when the links are to be read again
  let linksVersion = $state(0);
  // how many links each story has, by its ID
  let storyLinkCounts = $state<Record<string, number>>({});
  // only the answer to the latest request is used
  let latestCounts = 0;
  $effect(() => {
    // the first is once the board has been joined, which reading them takes
    if (!linksEnabled || linksVersion === 0) {
      return;
    }
    untrack(() => {
      const request = ++latestCounts;
      xfetch(`/api/storyboards/${storyboardId}/story-link-counts`)
        .then(res => res.json())
        .then(result => {
          if (request === latestCounts) {
            storyLinkCounts = result.data ?? {};
          }
        })
        .catch(() => {
          notifications.danger($LL.sessionLinkLoadError());
        });
    });
  });

  let sessionLinks = $state<ReturnType<typeof SessionLinks>>();

  function addLink(toggleSubmenu: () => void) {
    return () => {
      toggleSubmenu();
      sessionLinks?.add();
    };
  }
  let watchers: Watcher[] = $state([]);
  // the workshop the facilitator runs: the timer, brainstorm, dot voting and who is editing what
  const workshop = new WorkshopState();
  provideWorkshop(workshop);
  // editing is paused for everyone but the facilitators while the facilitator has it so
  provideViewOnly(() => viewOnly || (workshop.editingPaused && !isFacilitator));
  provideReleases(() => storyboard.releases ?? []);
  provideStoryTemplate({
    enabled: () => storyboard.storyTemplate ?? false,
    personaFor: storyId => singlePersonaFor(storyboard.goals ?? [], storyId),
  });
  // the filter, search, zoom and collapsed goals and columns, which are the view of this person only
  const view = new BoardView(
    untrack(() => storyboardId),
    () => storyboard.releases ?? [],
  );
  provideBoardView(view);
  const storyMap = $derived(storiesById(storyboard.goals ?? []));
  // the people a comment can mention, from the server as who can open the board is for it to say
  let mentionable: { id: string; name: string }[] = $state([]);
  // the stories to send to a Planning Poker game, and what they are from
  let pokerSend: { label: string; storyIds: string[] } | null = $state(null);
  // facilitators send stories, where there are games to send them to
  provideSendToPoker(() =>
    AppConfig.FeaturePoker && isFacilitator
      ? (label, storyIds) => {
          // stories a brainstorm still hides are for their authors alone
          const sendable = storyIds.filter(id => !storyMap.get(id)?.hidden);
          if (sendable.length > 0) {
            pokerSend = { label, storyIds: sendable };
          }
        }
      : null,
  );
  provideStoryData({
    get storyboardId() {
      return storyboardId;
    },
    labels: () => storyboard.labels ?? [],
    assignees: () => mergeAssignees(storyboard.users ?? [], storyboard.projectUsers ?? []),
    stories: () => storyRefs(storyboard.goals ?? []),
    storyMap: () => storyMap,
    releases: () => storyboard.releases ?? [],
    linkCount: id => storyLinkCounts[id] ?? 0,
    linksVersion: () => linksVersion,
    isFacilitator: () => isFacilitator,
    moderatesComments: () => moderatesComments,
    mentionable: () => mentionable,
    relation: (hovered, id) => {
      const story = storyMap.get(id);
      return story ? relationOf(storyMap.get(hovered), story) : null;
    },
  });
  // xfetch and the others are the same for the life of the page
  const issueLinks = provideIssueLinks(
    () => `/api/storyboards/${storyboardId}`,
    untrack(() => xfetch),
    untrack(() => notifications),
  );
  provideRiskCapture(
    'storyboard',
    () => storyboardId,
    untrack(() => xfetch),
    () => notifications,
  );
  let showColorLegend = $state(false);
  let showColorLegendForm = $state(false);
  let showPersonas = $state(false);
  let editColumn: StoryboardColumn | null = $state(null);
  let showColumnForm = $state(false);
  let columnFormGoalId = $state('');
  let showDeleteStoryboard = $state(false);
  let showEditStoryboard = $state(false);
  let showExportStoryboard = $state(false);
  let showImportStoryboard = $state(false);
  let showDuplicateStoryboard = $state(false);
  let showShare = $state(false);
  let columnOrderEditMode = $state(false);
  let goalOrderEditMode = $state(false);
  const scale = $derived(view.scale);
  let filtersOpen = $state(false);
  let showShortcuts = $state(false);
  let filterBar: FilterBar | undefined = $state();
  // the goals the stories are mapped in, or the releases they are scheduled into
  let boardView: 'goals' | 'releases' = $state('goals');
  let showReleases = $state(false);
  let showLabels = $state(false);
  let showWorkshop = $state(false);
  let showBoardSetup = $state(false);
  let showHistory = $state(false);
  // changes when stories are archived, restored or deleted, which the history shows
  let archiveVersion = $state(0);
  const undoStack = new UndoStack();
  // where each story is on the board as the server has it, for taking a move back
  const positions = new Map<string, { goalId: string; columnId: string; nextId: string; releaseId: string }>();

  let ws: any;

  const onSocketMessage = function (evt: MessageEvent) {
    isLoading = false;
    const parsedEvent = JSON.parse(evt.data);

    switch (parsedEvent.type) {
      case 'issue_links_changed':
        issueLinks.refresh();
        break;
      case 'session_work_items_changed':
        issueLinks.refreshWorkItems();
        // a story shows what is on its work item
        linksVersion++;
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
        viewOnly = false;
        watchers = [];
        JoinPassRequired = false;
        storyboard = JSON.parse(parsedEvent.value);
        workshop.apply(storyboard.workshop, true);
        openLinkedStory();
        break;
      case 'workshop_updated':
        workshop.apply(JSON.parse(parsedEvent.value));
        break;
      case 'stories_revealed': {
        const revealed = JSON.parse(parsedEvent.value);
        storyboard.goals = revealed.goals;
        workshop.apply(revealed.workshop);
        linksVersion++;
        break;
      }
      case 'my_dots_updated':
        workshop.setMyDots(JSON.parse(parsedEvent.value).myDots);
        break;
      case 'view_shared':
        if (parsedEvent.userId !== $user.id) {
          workshop.receiveView(JSON.parse(parsedEvent.value));
        }
        break;
      case 'story_editing': {
        const editing = JSON.parse(parsedEvent.value);
        workshop.setEditing(parsedEvent.userId, editing.storyId, editing.editing);
        break;
      }
      case 'event_error': {
        const { code } = JSON.parse(parsedEvent.value);
        if (code === 'STORYBOARD_STORY_LOCKED') {
          notifications.warning($LL.storyboardStoryInUse());
          // the move was refused, so put the story back where the server has it
          sendSocketEvent('refresh_stories', '');
        }
        break;
      }
      case 'story_dragging': {
        const moving = JSON.parse(parsedEvent.value);
        workshop.setDragging(parsedEvent.userId, moving.storyId, moving.dragging);
        break;
      }
      case 'user_joined':
        workshop.joined++;
        storyboard.users = JSON.parse(parsedEvent.value);
        // someone new can now be mentioned
        loadMentionable();
        updateActiveUserCount();
        const joinedUser = storyboard.users.find(w => w.id === parsedEvent.userId);
        if (joinedUser) {
          notifications.success(`${joinedUser.name} joined.`);
        }
        break;
      case 'user_left':
        const leftUser = storyboard.users.find(w => w.id === parsedEvent.userId);
        workshop.dropUser(parsedEvent.userId);
        storyboard.users = JSON.parse(parsedEvent.value);
        updateActiveUserCount();
        if (leftUser) {
          notifications.danger(`${leftUser.name} left.`);
        }
        break;
      case 'storyboard_updated': {
        const updated = JSON.parse(parsedEvent.value);
        // stories may have come onto the board with links, from another or an earlier version of it
        linksVersion++;
        // the board may have been put back, so what was done is no longer where it was
        undoStack.clear();
        storyboard = updated;
        workshop.apply(updated.workshop);
        break;
      }
      case 'goal_added':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'goal_revised':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'goal_deleted':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'goal_moved':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'column_added':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'column_updated':
        storyboard.goals = JSON.parse(parsedEvent.value);
        if (editColumn !== null) {
          storyboard.goals.map(goal => {
            goal.columns.map(column => {
              if (editColumn && column.id === editColumn.id) {
                editColumn = column;
              }
            });
          });
        }
        break;
      case 'activities_updated':
      case 'column_moved':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'story_added':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'story_updated':
        storyboard.goals = JSON.parse(parsedEvent.value);

        break;
      case 'story_moved':
        storyboard.goals = JSON.parse(parsedEvent.value);
        break;
      case 'story_deleted':
        storyboard.goals = JSON.parse(parsedEvent.value);
        archiveVersion++;
        break;
      case 'stories_archived':
      case 'stories_restored':
        storyboard.goals = JSON.parse(parsedEvent.value);
        archiveVersion++;
        // archived stories aren't counted, so what comes back has to be
        linksVersion++;
        break;
      case 'releases_updated':
        storyboard.releases = JSON.parse(parsedEvent.value);
        break;
      case 'release_deleted': {
        // the stories of the release are unscheduled with it
        const deleted = JSON.parse(parsedEvent.value);
        storyboard.releases = deleted.releases;
        storyboard.goals = deleted.goals;
        break;
      }
      case 'journey_updated':
        storyboard.journey = JSON.parse(parsedEvent.value);
        break;
      case 'share_link_changed':
        storyboard.hasPublicLink = JSON.parse(parsedEvent.value).enabled;
        break;
      case 'story_template_updated':
        storyboard.storyTemplate = JSON.parse(parsedEvent.value).enabled;
        break;
      case 'labels_updated':
        storyboard.labels = JSON.parse(parsedEvent.value);
        break;
      case 'label_deleted': {
        // the stories lose the label with it
        const deleted = JSON.parse(parsedEvent.value);
        storyboard.labels = deleted.labels;
        storyboard.goals = deleted.goals;
        break;
      }
      case 'personas_updated':
        storyboard.personas = JSON.parse(parsedEvent.value);
        break;
      case 'storyboard_edited':
        const revisedStoryboard = JSON.parse(parsedEvent.value);
        storyboard.name = revisedStoryboard.storyboardName;
        storyboard.joinCode = revisedStoryboard.joinCode;
        // only present when the point scale changed
        if (revisedStoryboard.estimationScaleId !== undefined) {
          storyboard.estimationScaleId = revisedStoryboard.estimationScaleId;
          storyboard.estimationScale = revisedStoryboard.estimationScale ?? null;
        }
        break;
      case 'storyboard_conceded':
        // storyboard over, goodbye.
        notifications.warning($LL.storyboardDeleted());
        router.route(appRoutes.storyboards);
        break;
      default:
        break;
    }
    rememberPositions();
  };

  const send = (type: string, value: any) => {
    ws.send(
      JSON.stringify({
        type,
        value,
      }),
    );
  };

  function rememberPositions() {
    positions.clear();
    for (const goal of storyboard.goals ?? []) {
      for (const column of goal.columns) {
        column.stories.forEach((story, index) => {
          positions.set(story.id, {
            goalId: goal.id,
            columnId: column.id,
            nextId: column.stories[index + 1]?.id ?? '',
            releaseId: story.release_id ?? '',
          });
        });
      }
    }
  }

  // the story edits that can be taken back by writing what they changed back
  const undoableEdits: Record<string, 'color' | 'points' | 'status'> = {
    update_story_color: 'color',
    update_story_points: 'points',
    update_story_status: 'status',
  };

  // notes what the person did so it can be taken back, from the board as it is before the change
  function trackUndo(type: string, value: any) {
    if (viewOnly || typeof value !== 'string') {
      return;
    }
    let payload: any;
    try {
      payload = JSON.parse(value);
    } catch {
      return;
    }

    if (type === 'move_story') {
      const before = positions.get(payload.storyId);
      if (!before) {
        return;
      }
      undoStack.push({
        label: $LL.storyboardUndoMove(),
        undo: () => {
          if (!storyMap.has(payload.storyId)) {
            return;
          }
          // in front of the story it was before, when that one is still in the column
          const next = positions.get(before.nextId);
          const placeBefore = next && next.columnId === before.columnId ? before.nextId : '';
          // back to its release too, when the move changed it and the release is still there
          let releaseId: string | undefined;
          if (payload.releaseId !== undefined) {
            releaseId = storyboard.releases?.some(release => release.id === before.releaseId) ? before.releaseId : '';
          }
          send(
            'move_story',
            JSON.stringify({
              storyId: payload.storyId,
              goalId: before.goalId,
              columnId: before.columnId,
              placeBefore,
              releaseId,
            }),
          );
        },
        redo: () => storyMap.has(payload.storyId) && send(type, value),
      });
    } else if (type === 'archive_stories') {
      undoStack.push({
        label: $LL.storyboardUndoArchive(),
        undo: () => send('restore_stories', value),
        redo: () => send('archive_stories', value),
      });
    } else if (undoableEdits[type]) {
      const field = undoableEdits[type];
      const story = storyMap.get(payload.storyId);
      if (!story) {
        return;
      }
      // a story that uses the statuses of a project is put back to the one it had
      const previous =
        field === 'status' && payload.statusId !== undefined
          ? { storyId: payload.storyId, statusId: story.status_id ?? '' }
          : { storyId: payload.storyId, [field]: story[field] };
      if (field === 'status' && payload.statusId !== undefined && !story.status_id) {
        return;
      }
      undoStack.push({
        label: $LL.storyboardUndoEdit(),
        undo: () => storyMap.has(payload.storyId) && send(type, JSON.stringify(previous)),
        redo: () => storyMap.has(payload.storyId) && send(type, value),
      });
    }
  }

  const sendSocketEvent = (type: string, value: any) => {
    trackUndo(type, value);
    send(type, value);
  };

  function handleUndo() {
    undoStack.undo();
  }

  function handleRedo() {
    undoStack.redo();
  }

  function toggleHistory(toggleSubmenu?: () => void) {
    return () => {
      showHistory = !showHistory;
      toggleSubmenu?.();
    };
  }

  function authStoryboard(joinPasscode: string) {
    sendSocketEvent('auth_storyboard', joinPasscode);
  }

  // a story added in a release row is given that release
  const addStory = (goalId: string, columnId: string, releaseId?: string) => () => {
    sendSocketEvent(
      'add_story',
      JSON.stringify({
        goalId,
        columnId,
        releaseId,
      }),
    );
  };

  const handleAddFacilitator = (userId: string) => {
    sendSocketEvent(
      'facilitator_add',
      JSON.stringify({
        userId,
      }),
    );
  };

  const handleRemoveFacilitator = (userId: string) => {
    if (storyboard.facilitators.length === 1) {
      notifications.danger($LL.removeOnlyFacilitatorError());
      return;
    }

    sendSocketEvent(
      'facilitator_remove',
      JSON.stringify({
        userId,
      }),
    );
  };

  function concedeStoryboard() {
    sendSocketEvent('concede_storyboard', '');
  }

  function abandonStoryboard(toggleSubmenu?: () => void) {
    return () => {
      sendSocketEvent('abandon_storyboard', '');
      toggleSubmenu?.();
    };
  }

  function togglePersonas(toggleSubmenu?: () => void) {
    return () => {
      showColorLegend = false;
      showPersonas = !showPersonas;
      toggleSubmenu?.();
    };
  }

  function closeColumnForm() {
    showColumnForm = false;
    columnFormGoalId = '';
    editColumn = null;
  }

  function toggleColumnEdit(column: StoryboardColumn | null = null) {
    return () => {
      if (column) {
        editColumn = column;
        columnFormGoalId = '';
        showColumnForm = true;
        return;
      }

      closeColumnForm();
    };
  }

  function toggleEditLegend(toggleSubmenu?: () => void) {
    return () => {
      showColorLegend = false;
      showColorLegendForm = !showColorLegendForm;
      toggleSubmenu?.();
    };
  }

  const toggleDeleteStoryboard = (toggleSubmenu?: () => void) => {
    return () => {
      showDeleteStoryboard = !showDeleteStoryboard;
      toggleSubmenu?.();
    };
  };

  const toggleExportStoryboard = (toggleSubmenu?: () => void) => {
    return () => {
      showExportStoryboard = !showExportStoryboard;
      toggleSubmenu?.();
    };
  };

  const toggleDuplicateStoryboard = (toggleSubmenu?: () => void) => {
    return () => {
      showDuplicateStoryboard = !showDuplicateStoryboard;
      toggleSubmenu?.();
    };
  };

  const toggleShare = (toggleSubmenu?: () => void) => {
    return () => {
      showShare = !showShare;
      toggleSubmenu?.();
    };
  };

  const toggleImportStoryboard = (toggleSubmenu?: () => void) => {
    return () => {
      showImportStoryboard = !showImportStoryboard;
      toggleSubmenu?.();
    };
  };

  let showAddGoal = $state(false);
  let reviseGoalId = $state('');
  let reviseGoalName = $state('');
  let reviseGoalDescription = $state('');
  let reviseGoalDefaultStoryColor = $state<string | null>(null);

  const toggleAddGoal = (goalId?: string) => () => {
    if (goalId) {
      const goal = storyboard.goals.find(p => p.id === goalId);
      if (goal) {
        reviseGoalId = goalId;
        reviseGoalName = goal.name;
        reviseGoalDescription = goal.description ?? '';
        reviseGoalDefaultStoryColor = goal.default_story_color;
      }
    } else {
      reviseGoalId = '';
      reviseGoalName = '';
      reviseGoalDescription = '';
      reviseGoalDefaultStoryColor = null;
    }
    showAddGoal = !showAddGoal;
  };

  const handleGoalAdd = (goal: { name: string; defaultStoryColor: string | null; description?: string }) => {
    sendSocketEvent('add_goal', JSON.stringify(goal));
  };

  const handleGoalRevision = (updatedGoal: any) => {
    sendSocketEvent('revise_goal', JSON.stringify(updatedGoal));
  };

  const handleGoalDeletion = (goalId: String) => {
    sendSocketEvent('delete_goal', goalId);
  };

  const handleColumnRevision = (column: StoryboardColumn) => {
    sendSocketEvent('revise_column', JSON.stringify(column));
  };

  const addColumn = (goalId: string) => {
    sendSocketEvent(
      'add_column',
      JSON.stringify({
        goalId,
        name: '',
        defaultStoryColor: null,
      }),
    );
  };

  const handleLegendRevision = (legend: ColorLegend[]) => {
    sendSocketEvent('revise_color_legend', JSON.stringify(legend));
  };

  const handlePersonaAdd = (persona: Omit<StoryboardPersona, 'id'>) => {
    sendSocketEvent('add_persona', JSON.stringify(persona));
  };

  const handlePersonaRevision = (persona: StoryboardPersona) => {
    sendSocketEvent('update_persona', JSON.stringify(persona));
  };

  const handleDeletePersona = (personaId: string) => () => {
    sendSocketEvent('delete_persona', personaId);
  };

  const getPersonaTemplates = (): Promise<PersonaTemplate[]> =>
    xfetch(`/api/storyboards/${storyboardId}/persona-templates`)
      .then(res => res.json())
      .then(result => result.data);

  const handleLoadPersonaTemplate = (templateId: string) => {
    sendSocketEvent('load_persona_template', templateId);
  };

  const getEstimationScales = (): Promise<StoryboardEstimationScale[]> =>
    xfetch(`/api/storyboards/${storyboardId}/estimation-scales`)
      .then(res => res.json())
      .then(result => result.data);

  function handleStoryboardEdit(revisedStoryboard: any) {
    sendSocketEvent('edit_storyboard', JSON.stringify(revisedStoryboard));
    toggleEditStoryboard()();
  }

  function toggleEditStoryboard(toggleSubmenu?: () => void) {
    return () => {
      showEditStoryboard = !showEditStoryboard;
      toggleSubmenu?.();
    };
  }

  const toggleColumnOrderEdit = () => {
    columnOrderEditMode = !columnOrderEditMode;
  };

  const toggleGoalOrderEdit = () => {
    goalOrderEditMode = !goalOrderEditMode;
  };

  function toggleBoardSetup(toggleSubmenu?: () => void) {
    return () => {
      showBoardSetup = !showBoardSetup;
      toggleSubmenu?.();
    };
  }

  function toggleWorkshop(toggleSubmenu?: () => void) {
    return () => {
      showWorkshop = !showWorkshop;
      toggleSubmenu?.();
    };
  }

  function toggleLabels(toggleSubmenu?: () => void) {
    return () => {
      showLabels = !showLabels;
      toggleSubmenu?.();
    };
  }

  function toggleReleases(toggleSubmenu?: () => void) {
    return () => {
      showReleases = !showReleases;
      toggleSubmenu?.();
    };
  }

  let showBecomeFacilitator = $state(false);

  function becomeFacilitator(facilitatorCode: string) {
    sendSocketEvent('facilitator_self', facilitatorCode);
    toggleBecomeFacilitator();
  }

  function toggleBecomeFacilitator(toggleSubmenu?: () => void) {
    return () => {
      showBecomeFacilitator = !showBecomeFacilitator;
      toggleSubmenu?.();
    };
  }

  function updateActiveUserCount() {
  }

  const increaseScale = () => view.zoomIn();
  const decreaseScale = () => view.zoomOut();

  let isFacilitator = $derived(!viewOnly && storyboard.facilitators.includes($user.id));
  // the server knows who admins the team; facilitators made since joining are known here
  let moderatesComments = $derived(!viewOnly && (isFacilitator || !!storyboard.canModerateComments));

  // the announcements of dragging are in the language of the page
  $effect(() => {
    localizeDndAria($LL);
  });
  workshop.send = (type, value) => sendSocketEvent(type, value);
  $effect(() => {
    workshop.participant = !viewOnly;
    workshop.isFacilitator = isFacilitator;
  });
  // stories added during a brainstorm are counted as they come, which the workshop is not told of
  $effect(() => {
    workshop.hiddenCount = (storyboard.goals ?? []).reduce(
      (total, goal) =>
        total + goal.columns.reduce((inGoal, column) => inGoal + column.stories.filter(story => story.hidden).length, 0),
      0,
    );
  });
  $effect(() => {
    view.sortVotes = workshop.sortByVotes && workshop.dotState === 'revealed' ? workshop.counts : null;
  });
  // keeps the countdown and the age of a shared view current
  $effect(() => {
    if (workshop.timerEndsAt === null && !workshop.sharing && workshop.sharedAt === 0) {
      return;
    }
    const tick = setInterval(() => (workshop.now = Date.now()), 500);

    return () => clearInterval(tick);
  });

  const goalScrollers = () => Array.from(document.querySelectorAll<HTMLElement>('[data-goal-scroller]'));

  // what a facilitator who is sharing sends: where the page is scrolled to, as a share of what there is to scroll
  function shareView() {
    const page = document.documentElement;
    const scroller = goalScrollers()[0];
    const share = (at: number, room: number) => (room > 0 ? Math.min(1, Math.max(0, at / room)) : 0);
    workshop.send(
      'share_view',
      JSON.stringify({
        x: scroller ? share(scroller.scrollLeft, scroller.scrollWidth - scroller.clientWidth) : 0,
        y: share(window.scrollY, page.scrollHeight - window.innerHeight),
        scale: view.scale,
        board: boardView,
        filter: filterQuery(view.filter, view.search),
      }),
    );
  }

  $effect(() => {
    if (!isFacilitator || !workshop.sharing) {
      return;
    }
    let pending: ReturnType<typeof setTimeout> | null = null;
    // at most a few times a second, with the last position always sent
    const onScroll = () => {
      if (pending === null) {
        pending = setTimeout(() => {
          pending = null;
          shareView();
        }, 150);
      }
    };
    // scrolling of the goals doesn't bubble, so it is caught on the way down
    window.addEventListener('scroll', onScroll, { capture: true, passive: true });
    shareView();

    return () => {
      window.removeEventListener('scroll', onScroll, { capture: true });
      if (pending !== null) {
        clearTimeout(pending);
      }
    };
  });
  $effect(() => {
    // zoom changes what there is to scroll, so it is shared when it changes
    void view.scale;
    void boardView;
    void view.filter;
    void view.search;
    if (isFacilitator && workshop.sharing) {
      untrack(() => setTimeout(shareView, 0));
    }
  });

  // goes where the facilitator who is sharing is looking
  $effect(() => {
    const shared = workshop.sharedView;
    if (!shared || !workshop.following) {
      return;
    }
    untrack(async () => {
      if (shared.board === 'goals' || shared.board === 'releases') {
        boardView = shared.board;
        await tick();
      }
      if (typeof shared.filter === 'string' && shared.filter !== filterQuery(view.filter, view.search)) {
        const { filter, search } = parseFilterQuery(shared.filter);
        view.setFilter(filter);
        view.setSearch(search);
      }
      if (Math.abs(shared.scale - view.scale) > 0.001) {
        view.scale = Math.min(Math.max(shared.scale, ZOOM_MIN), ZOOM_MAX);
        await tick();
      }
      const page = document.documentElement;
      window.scrollTo({ top: shared.y * Math.max(0, page.scrollHeight - window.innerHeight) });
      for (const scroller of goalScrollers()) {
        scroller.scrollLeft = shared.x * Math.max(0, scroller.scrollWidth - scroller.clientWidth);
      }
    });
  });

  // only those who can do something with the view only link are offered it. Whether someone who might be able to
  // does depends on their place in the team, which the server is asked about
  const publicLinks = AppConfig.FeatureStoryboardPublicLinks === true;
  let mightShare = $derived(
    publicLinks && $user.rank !== 'GUEST' && (isFacilitator || moderatesComments || $user.rank === 'ADMIN'),
  );
  let shareAccess = $state<{ canCreate: boolean; needsSubscription?: boolean; locked?: boolean } | null>(null);
  let canShare = $derived(
    mightShare &&
      !!shareAccess &&
      // the dialog is where those who manage the link see why an admin locked it
      (shareAccess.canCreate || !!shareAccess.needsSubscription || !!shareAccess.locked || !!storyboard.hasPublicLink),
  );

  $effect(() => {
    if (!mightShare) {
      return;
    }
    xfetch(`/api/storyboards/${storyboardId}/share`)
      .then(res => res.json())
      .then(result => (shareAccess = result.data))
      .catch(() => (shareAccess = null));
  });

  // falls back to the board if the user stops being a facilitator while reordering
  let showGoalOrder = $derived(goalOrderEditMode && isFacilitator);

  // the stories with the search, and those a bulk change can reach
  const hits = $derived(searchHits(storyboard.goals ?? [], view.search, view.filter, storyboard.releases ?? []));
  const visibleStoryIds = $derived(
    (storyboard.goals ?? []).flatMap(goal =>
      // goals and columns that are collapsed hide their stories, which must not be changed unseen
      boardView === 'goals' && view.isGoalCollapsed(goal.id)
        ? []
        : goal.columns.flatMap(column =>
            boardView === 'goals' && view.isColumnCollapsed(column.id)
              ? []
              : view.visibleStories(goal, column).map(story => story.id),
          ),
    ),
  );
  const noStoriesMatch = $derived(
    view.filtering &&
      (storyboard.goals ?? []).length > 0 &&
      (storyboard.goals ?? []).every(goal => goal.columns.every(column => view.visibleStories(goal, column).length === 0)),
  );

  // a selection is for changing stories, which the modes that rearrange the board and watching leave out
  $effect(() => {
    if (view.selecting && (viewOnly || columnOrderEditMode || showGoalOrder)) {
      view.stopSelecting();
    }
  });

  async function jumpToHit(direction: 1 | -1) {
    const storyId = view.stepHit(hits, direction);
    if (!storyId) {
      return;
    }
    view.reveal(storyboard.goals, storyId);
    // once the goal and column are open
    await tick();
    document
      .querySelector(`[data-storyid="${CSS.escape(storyId)}"]`)
      ?.scrollIntoView({ block: 'center', inline: 'center', behavior: 'smooth' });
  }

  function toggleSelecting() {
    if (view.selecting) {
      view.stopSelecting();
    } else if (!viewOnly) {
      view.startSelecting();
    }
  }

  function toggleShortcuts(toggleSubmenu?: () => void) {
    return () => {
      showShortcuts = !showShortcuts;
      toggleSubmenu?.();
    };
  }

  // what the keyboard does on this page, which the command palette lists too
  const pageShortcuts = $derived([
    { id: 'storyboard-find', key: 'f', label: $LL.storyboardShortcutSearch(), run: () => filterBar?.focusSearch() },
    { id: 'storyboard-filters', key: 'l', label: $LL.storyboardShortcutFilters(), run: () => (filtersOpen = !filtersOpen) },
    { id: 'storyboard-hide-closed', key: 'h', label: $LL.storyboardShortcutHideClosed(), run: () => view.toggleHideClosed() },
    { id: 'storyboard-select', key: 's', label: $LL.storyboardShortcutSelect(), run: toggleSelecting },
    { id: 'storyboard-help', key: '?', label: $LL.storyboardShortcutHelp(), run: () => (showShortcuts = !showShortcuts) },
  ]);

  $effect(() => {
    const removers = pageShortcuts.map(shortcut => registerAction(shortcut));

    return () => removers.forEach(remove => remove());
  });

  // single keys for what is done often, left alone while typing, with a dialog open, or with a modifier held.
  // Where the app's own handler has run one already it has prevented the default, and this leaves it be.
  function handleShortcut(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.isComposing && !e.defaultPrevented) {
      const key = shortcutKey(e);
      const redo = (key === 'z' && e.shiftKey) || (key === 'y' && !e.shiftKey);
      if ((key === 'z' || redo) && !viewOnly && !isTyping(e.target) && !dialogOpen()) {
        e.preventDefault();
        if (redo) {
          handleRedo();
        } else {
          handleUndo();
        }
      }

      return;
    }
    if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || e.isComposing) {
      return;
    }
    if (isTyping(e.target) || dialogOpen()) {
      return;
    }

    if (!runShortcut(e, pageShortcuts) && $singleKeysEnabled && shortcutKey(e) === 'n') {
      // the column of the story that has the focus
      const holder = (e.target as HTMLElement | null)?.closest<HTMLElement>('[data-columnid]');
      if (!viewOnly && holder?.dataset.goalid && holder.dataset.columnid) {
        e.preventDefault();
        const row = boardView === 'goals' ? holder.closest<HTMLElement>('[data-releaseid]') : null;
        addStory(holder.dataset.goalid, holder.dataset.columnid, row?.dataset.releaseid)();
      }
    }
  }

  // a link to a story, with its ID in the address, opens it once, then leaves the address as the board's own
  function openLinkedStory() {
    const params = new URLSearchParams(window.location.search);
    const id = params.get('story');
    if (!id) {
      return;
    }
    params.delete('story');
    const query = params.toString();
    window.history.replaceState(
      window.history.state,
      '',
      `${window.location.pathname}${query ? `?${query}` : ''}${window.location.hash}`,
    );
    if (storiesById(storyboard.goals ?? []).has(id)) {
      view.openStoryId = id;
    }
  }

  function loadMentionable() {
    xfetch(`/api/storyboards/${storyboardId}/mentionable`)
      .then(res => res.json())
      .then(result => {
        mentionable = result.data ?? [];
      })
      // comments can still be written, there is only no one to pick to mention
      .catch(() => {});
  }

  onMount(() => {
    if (!$user.id) {
      router.route(`${loginOrRegister}/storyboard/${storyboardId}`);
      return;
    }

    issueLinks.loadWorkItems();
    loadMentionable();

    ws = new Sockette(`${getWebsocketAddress()}/api/storyboard/${storyboardId}`, {
      timeout: 2e3,
      maxAttempts: 15,
      onmessage: onSocketMessage,
      onerror: () => {
        socketError = true;
      },
      onclose: e => {
        if (e.code === 4004) {
          router.route(appRoutes.storyboards);
        } else if (e.code === 4001) {
          user.delete();
          router.route(`${loginOrRegister}/storyboard/${storyboardId}`);
        } else if (e.code === 4003) {
          notifications.danger($LL.duplicateStoryboardSession());
          router.route(`${appRoutes.storyboards}`);
        } else if (e.code === 4002) {
          router.route(appRoutes.storyboards);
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
        socketReconnecting = false;
      },
    });
  });

  onDestroy(() => {
    workshop.endDrag();
    workshop.clearDragTimers();
    if (ws) {
      ws.close();
    }
  });
</script>

<svelte:head>
  <title>{$LL.storyboard()} {storyboard.name} | {$LL.appName()}</title>
</svelte:head>

<svelte:window onkeydown={handleShortcut} />

<div class={view.selecting ? 'w-full pb-24' : 'w-full'}>
  <div
    class="px-6 py-2 bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-gray-800 dark:to-gray-900 border-b border-t border-blue-200 dark:border-gray-700 flex
        flex-wrap gap-y-2 shadow-sm"
  >
    <div class="grow flex items-center gap-2.5">
      <div
        class="flex items-center justify-center w-9 h-9 bg-blue-600 dark:bg-blue-500 rounded-lg shadow-md"
        title={$LL.storyboard()}
      >
        <LayoutDashboardIcon class="w-6 h-6 text-white" />
      </div>
      <h1 class="text-3xl font-bold leading-tight text-gray-900 dark:text-gray-100">
        {storyboard.name}
      </h1>
      <SessionWorkItemProgress />
      {#if publicLinks && storyboard.hasPublicLink}
        {@const badge =
          'inline-flex items-center gap-1 rounded-full bg-amber-100 px-2 py-0.5 text-sm font-semibold text-amber-900 dark:bg-amber-900 dark:text-amber-100'}
        {#if canShare}
          <button type="button" class={badge} onclick={toggleShare()} data-testid="public-link-on">
            <Globe class="h-4 w-4" aria-hidden="true" />{$LL.storyboardPublicLinkOn()}
          </button>
        {:else}
          <span class={badge} title={$LL.storyboardShareHint()} data-testid="public-link-on">
            <Globe class="h-4 w-4" aria-hidden="true" />{$LL.storyboardPublicLinkOn()}
          </span>
        {/if}
      {/if}
    </div>
    <div class="flex flex-wrap justify-end gap-2 ms-auto">
      {#if showGoalOrder}
        <SolidButton color="yellow" onClick={toggleGoalOrderEdit} testid="goal-order-done">
          <SendToBack class="inline-block w-4 h-4 me-1" />{$LL.storyboardEndGoalOrderEdit()}
        </SolidButton>
      {:else if !columnOrderEditMode}
        <div
          class="flex items-center gap-1 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg p-1 shadow-sm"
          role="group"
          aria-label={$LL.storyboardView()}
        >
          <button
            type="button"
            onclick={() => (boardView = 'goals')}
            aria-pressed={boardView === 'goals'}
            class="px-3 py-1.5 rounded-md text-sm font-semibold transition-colors {boardView === 'goals'
              ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
              : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'}"
            data-testid="view-goals"
          >
            {$LL.storyboardViewGoals()}
          </button>
          <button
            type="button"
            onclick={() => (boardView = 'releases')}
            aria-pressed={boardView === 'releases'}
            class="px-3 py-1.5 rounded-md text-sm font-semibold transition-colors {boardView === 'releases'
              ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
              : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'}"
            data-testid="view-releases"
          >
            {$LL.releases()}
          </button>
        </div>
        <div class="w-px h-8 bg-gray-300 dark:bg-gray-600 self-center"></div>
        <div
          class="flex items-center gap-1 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg p-1 shadow-sm"
        >
          <button
            onclick={decreaseScale}
            disabled={scale <= ZOOM_MIN}
            class="p-2 rounded-md transition-colors hover:bg-gray-100 dark:hover:bg-gray-600 disabled:cursor-not-allowed disabled:hover:bg-transparent dark:disabled:hover:bg-transparent text-gray-800 dark:text-gray-100 disabled:text-gray-500 dark:disabled:text-gray-400"
            title={$LL.storyboardZoomOut()}
            aria-label={$LL.storyboardZoomOut()}
          >
            <MinusIcon class="w-4 h-4" />
          </button>
          <button
            onclick={increaseScale}
            disabled={scale >= ZOOM_MAX}
            class="p-2 rounded-md transition-colors hover:bg-gray-100 dark:hover:bg-gray-600 disabled:cursor-not-allowed disabled:hover:bg-transparent dark:disabled:hover:bg-transparent text-gray-800 dark:text-gray-100 disabled:text-gray-500 dark:disabled:text-gray-400"
            title={$LL.storyboardZoomIn()}
            aria-label={$LL.storyboardZoomIn()}
          >
            <PlusIcon class="w-4 h-4" />
          </button>
          <div class="w-px h-6 bg-gray-300 dark:bg-gray-600"></div>
          <span class="sr-only">Zoom Board</span>
          <div class="px-1 flex items-center text-gray-600 dark:text-gray-400">
            <LayoutDashboardIcon class="w-6 h-6" />
          </div>
        </div>
        {#if !viewOnly}
          <div
            class="flex items-center gap-1 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg p-1 shadow-sm"
          >
            <button
              type="button"
              onclick={handleUndo}
              disabled={!undoStack.canUndo}
              title={undoStack.canUndo ? `${$LL.storyboardUndo()}: ${undoStack.undoLabel}` : $LL.storyboardUndo()}
              aria-label={$LL.storyboardUndo()}
              class="p-2 rounded-md transition-colors hover:bg-gray-100 dark:hover:bg-gray-600 disabled:cursor-not-allowed disabled:hover:bg-transparent dark:disabled:hover:bg-transparent text-gray-800 dark:text-gray-100 disabled:text-gray-500 dark:disabled:text-gray-400"
              data-testid="undo"
            >
              <Undo2 class="w-4 h-4" />
            </button>
            <button
              type="button"
              onclick={handleRedo}
              disabled={!undoStack.canRedo}
              title={undoStack.canRedo ? `${$LL.storyboardRedo()}: ${undoStack.redoLabel}` : $LL.storyboardRedo()}
              aria-label={$LL.storyboardRedo()}
              class="p-2 rounded-md transition-colors hover:bg-gray-100 dark:hover:bg-gray-600 disabled:cursor-not-allowed disabled:hover:bg-transparent dark:disabled:hover:bg-transparent text-gray-800 dark:text-gray-100 disabled:text-gray-500 dark:disabled:text-gray-400"
              data-testid="redo"
            >
              <Redo2 class="w-4 h-4" />
            </button>
          </div>
        {/if}
        <div
          class="flex items-center gap-1 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg p-1 shadow-sm"
        >
          <button
            type="button"
            onclick={() => view.toggleCompact()}
            aria-pressed={view.compact}
            title={$LL.storyboardCompactCards()}
            aria-label={$LL.storyboardCompactCards()}
            class="p-2 rounded-md transition-colors {view.compact
              ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
              : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'}"
            data-testid="compact-toggle"
          >
            <Rows3 class="w-4 h-4" />
          </button>
          {#if boardView === 'goals' && (storyboard.releases ?? []).length > 0}
            <button
              type="button"
              onclick={() => view.toggleSwimlanes()}
              aria-pressed={view.swimlanes}
              title={$LL.storyboardSwimlanes()}
              aria-label={$LL.storyboardSwimlanes()}
              class="p-2 rounded-md transition-colors {view.swimlanes
                ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
                : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'}"
              data-testid="swimlanes-toggle"
            >
              <StretchHorizontal class="w-4 h-4" />
            </button>
          {/if}
          {#if !viewOnly}
            <button
              type="button"
              onclick={toggleSelecting}
              aria-pressed={view.selecting}
              title={$LL.storyboardSelect()}
              aria-label={$LL.storyboardSelect()}
              class="p-2 rounded-md transition-colors {view.selecting
                ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
                : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'}"
              data-testid="select-toggle"
            >
              <ListChecks class="w-4 h-4" />
            </button>
          {/if}
        </div>
        <div class="w-px h-8 bg-gray-300 dark:bg-gray-600 self-center"></div>
        {#if !viewOnly && boardView === 'goals'}
        <SolidButton color="green" onClick={() => toggleAddGoal(undefined)()} testid="goal-add">
          <Plus class="inline-block w-4 h-4" />&nbsp;{$LL.storyboardAddGoal()}
        </SolidButton>
        {/if}
        <SubMenu label="Storyboard Settings" icon={Settings} testId="storyboard-settings" class="w-72">
          {#snippet children({ toggleSubmenu })}
            <SubMenuItem
              onClickHandler={togglePersonas(toggleSubmenu)}
              testId="personas-toggle"
              icon={Users}
              label={$LL.personas()}
            />
            {#if !viewOnly}
            <SubMenuItem
              onClickHandler={toggleReleases(toggleSubmenu)}
              testId="releases-manage"
              icon={CalendarRange}
              label={$LL.storyboardManageReleases()}
            />
            <SubMenuItem
              onClickHandler={toggleLabels(toggleSubmenu)}
              testId="labels-manage"
              icon={Tag}
              label={$LL.storyboardManageLabels()}
            />
            {#if isFacilitator}
              <SubMenuItem
                onClickHandler={toggleBoardSetup(toggleSubmenu)}
                testId="board-setup"
                icon={Route}
                label={$LL.storyboardBoardSetup()}
              />
              {#if linksEnabled}
                <SubMenuItem
                  onClickHandler={addLink(toggleSubmenu)}
                  testId="session-link-add"
                  icon={Link2}
                  label={$LL.sessionLinkAdd()}
                />
              {/if}
            {/if}
            {#if isFacilitator}
              <SubMenuItem
                onClickHandler={toggleWorkshop(toggleSubmenu)}
                testId="workshop-manage"
                icon={Timer}
                label={$LL.storyboardWorkshop()}
              />
            {/if}
            <SubMenuItem
              onClickHandler={toggleEditLegend(toggleSubmenu)}
              testId="colorlegend"
              icon={SwatchBook}
              label={$LL.colorLegend()}
            />
            {/if}
            <SubMenuItem
              onClickHandler={toggleHistory(toggleSubmenu)}
              testId="history-open"
              icon={History}
              label={$LL.storyboardHistory()}
            />
            <SubMenuItem
              onClickHandler={toggleShortcuts(toggleSubmenu)}
              testId="shortcuts-open"
              icon={Keyboard}
              label={$LL.storyboardShortcuts()}
            />
            {#if canShare}
              <SubMenuItem
                onClickHandler={toggleShare(toggleSubmenu)}
                testId="storyboard-share-open"
                icon={Globe}
                label={$LL.storyboardShareLink()}
              />
            {/if}
            <SubMenuItem
              onClickHandler={toggleExportStoryboard(toggleSubmenu)}
              testId="storyboard-export"
              icon={Download}
              label={$LL.export()}
            />
            {#if isFacilitator}
              <SubMenuItem
                onClickHandler={toggleImportStoryboard(toggleSubmenu)}
                testId="storyboard-import"
                icon={Upload}
                label={$LL.storyboardImport()}
              />
              <SubMenuItem
                onClickHandler={toggleDuplicateStoryboard(toggleSubmenu)}
                testId="storyboard-duplicate"
                icon={Copy}
                label={$LL.storyboardDuplicate()}
              />
              <SubMenuItem
                onClickHandler={toggleEditStoryboard(toggleSubmenu)}
                testId="storyboard-edit"
                icon={Pencil}
                label={$LL.editStoryboard()}
              />
              <SubMenuItem
                onClickHandler={toggleDeleteStoryboard(toggleSubmenu)}
                testId="storyboard-delete"
                icon={Trash}
                label={$LL.deleteStoryboard()}
              />
            {:else if !viewOnly}
              <SubMenuItem
                onClickHandler={toggleBecomeFacilitator(toggleSubmenu)}
                testId="become-facilitator"
                icon={Crown}
                label={$LL.becomeFacilitator()}
              />
              <SubMenuItem
                onClickHandler={abandonStoryboard(toggleSubmenu)}
                testId="storyboard-leave"
                icon={LogOut}
                label={$LL.leaveStoryboard()}
              />
            {/if}
          {/snippet}
        </SubMenu>
      {/if}
      {#if linksEnabled && storyboard.id}
        <SessionLinks
          bind:this={sessionLinks}
          menu
          basePath="/api/storyboards/{storyboardId}"
          canManage={isFacilitator}
          version={linksVersion}
          {xfetch}
          {notifications}
        />
      {/if}
      <ParticipantsMenu
        users={storyboard.users}
        {watchers}
        facilitators={storyboard.facilitators}
        canManage={isFacilitator}
        onAddFacilitator={handleAddFacilitator}
        onRemoveFacilitator={handleRemoveFacilitator}
      >
        {#snippet footer()}
          <InviteLink url="{hostname}{appRoutes.storyboard}/{storyboard.id}" />
        {/snippet}
      </ParticipantsMenu>
    </div>
  </div>
  {#if viewOnly}
    <div class="px-6 pt-3">
      <ViewOnlyNotice />
    </div>
  {/if}
  <WorkshopBanner {sendSocketEvent} {notifications} />
  {#if !showGoalOrder && !columnOrderEditMode}
    <FilterBar
      bind:this={filterBar}
      colorLegend={storyboard.color_legend}
      personas={storyboard.personas}
      releases={storyboard.releases ?? []}
      {hits}
      onJump={jumpToHit}
      {filtersOpen}
      onToggleFilters={() => (filtersOpen = !filtersOpen)}
    />
  {/if}
  {#if noStoriesMatch}
    <p class="mx-6 my-4 text-gray-700 dark:text-gray-300" data-testid="filter-no-matches">
      {$LL.storyboardFilterNoMatches()}
    </p>
  {/if}
  {#if boardView === 'releases' && !showGoalOrder}
    <ReleaseLanes
      goals={storyboard.goals}
      releases={storyboard.releases ?? []}
      {scale}
      {sendSocketEvent}
      {notifications}
      colorLegend={storyboard.color_legend}
      users={storyboard.users}
      pointValues={storyboard.estimationScale?.values}
      projectId={storyboard.projectId}
      manageReleases={toggleReleases()}
    />
  {:else}
  {#if storyboard.goals && storyboard.goals.length === 0}
    <div
      class="m-6 p-6 border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg text-center text-gray-500 dark:text-gray-400"
    >
      <div class="mx-auto h-24 w-24 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center mb-6">
        <GoalIcon class="h-12 w-12 text-slate-400" />
      </div>
      <p class="text-xl text-slate-600 dark:text-slate-400 mb-2">No goals created yet.</p>
      <p class="text-sm text-slate-500 dark:text-slate-500 max-w-2xl mx-auto">
        Story mapping goals are the big outcomes or user journeys you want to achieve. Each goal becomes a section where
        you organize stories into columns to map how work supports that outcome.
      </p>
      <div class="mt-6 flex justify-center">
        {#if !viewOnly}
        <SolidButton color="green" onClick={() => toggleAddGoal(undefined)()} testid="goal-add-empty">
          <Plus class="inline-block w-4 h-4" />&nbsp;{$LL.storyboardAddGoal()}
        </SolidButton>
        {/if}
      </div>
    </div>
  {/if}
  {#if showGoalOrder}
    <GoalOrder bind:goals={storyboard.goals} {sendSocketEvent} />
  {/if}
  {#each showGoalOrder ? [] : storyboard.goals as goal, goalIndex (goal.id)}
    <GoalSection
      {goal}
      handleDelete={handleGoalDeletion}
      {addColumn}
      toggleEdit={toggleAddGoal}
      {goalIndex}
      {isFacilitator}
      {columnOrderEditMode}
      {toggleColumnOrderEdit}
      {toggleGoalOrderEdit}
      {sendSocketEvent}
    >
      {#snippet children({ columnSelectionMode, selectedColumnIds, toggleColumnSelection })}
        <!-- in column order edit mode an empty goal still renders GoalColumns, which provides the drop target -->
        {#if goal.columns.length === 0 && !columnOrderEditMode}
          <div
            class="m-6 p-6 border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg text-center text-gray-500 dark:text-gray-400"
          >
            <div
              class="mx-auto h-24 w-24 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center mb-6"
            >
              <KanbanIcon class="h-12 w-12 text-slate-400" />
            </div>
            <p class="text-xl text-slate-600 dark:text-slate-400 mb-2">No columns created yet.</p>
            <p class="text-sm text-slate-500 dark:text-slate-500 max-w-2xl mx-auto">
              Columns help you organize the stories for this goal. You can create columns for different stages of work,
              different types of work, or however else you'd like to group your stories.
            </p>
            <div class="mt-6 flex justify-center">
              {#if !viewOnly}
              <SolidButton color="green" onClick={() => addColumn(goal.id)} testid="goal-col-add-empty">
                <Plus class="inline-block w-4 h-4" />&nbsp;{$LL.storyboardAddColumn()}
              </SolidButton>
              {/if}
            </div>
          </div>
        {:else}
          <GoalColumns
            bind:goals={storyboard.goals}
            {goal}
            {goalIndex}
            {columnOrderEditMode}
            {addStory}
            {toggleColumnEdit}
            {sendSocketEvent}
            {notifications}
            colorLegend={storyboard.color_legend}
            users={storyboard.users}
            {scale}
            personas={storyboard.personas}
            pointValues={storyboard.estimationScale?.values}
            projectId={storyboard.projectId}
            {columnSelectionMode}
            {selectedColumnIds}
            {toggleColumnSelection}
            journey={storyboard.journey}
          />
        {/if}
      {/snippet}
    </GoalSection>
  {/each}
  {/if}
</div>

{#if view.selecting}
  <BulkBar
    colorLegend={storyboard.color_legend}
    releases={storyboard.releases ?? []}
    visibleIds={visibleStoryIds}
    {sendSocketEvent}
    {storyboardId}
    {xfetch}
    {notifications}
    canTransfer={isFacilitator}
  />
{/if}

{#if showShortcuts}
  <ShortcutsModal closeModal={toggleShortcuts()} />
{/if}

{#if showWorkshop}
  <WorkshopModal {sendSocketEvent} closeModal={toggleWorkshop()} />
{/if}

{#if showHistory}
  <HistoryModal
    {storyboardId}
    {isFacilitator}
    {archiveVersion}
    {xfetch}
    {notifications}
    {sendSocketEvent}
    closeModal={toggleHistory()}
  />
{/if}

{#if showBoardSetup}
  <BoardSetupModal
    {storyboardId}
    teamId={storyboard.teamId}
    journeyEnabled={storyboard.journey?.enabled ?? false}
    storyTemplate={storyboard.storyTemplate ?? false}
    {sendSocketEvent}
    {xfetch}
    {notifications}
    closeModal={toggleBoardSetup()}
  />
{/if}

{#if pokerSend}
  <SendToPokerModal
    {storyboardId}
    label={pokerSend.label}
    storyIds={pokerSend.storyIds}
    {xfetch}
    {notifications}
    closeModal={() => (pokerSend = null)}
  />
{/if}

{#if showLabels}
  <LabelsModal labels={storyboard.labels ?? []} {sendSocketEvent} closeModal={toggleLabels()} />
{/if}

{#if showReleases}
  <ReleasesModal releases={storyboard.releases ?? []} {sendSocketEvent} closeModal={toggleReleases()} />
{/if}

{#if showAddGoal}
  <AddGoal
    {handleGoalAdd}
    toggleAddGoal={toggleAddGoal(undefined)}
    {handleGoalRevision}
    goalId={reviseGoalId}
    goalName={reviseGoalName}
    goalDescription={reviseGoalDescription}
    goalDefaultStoryColor={reviseGoalDefaultStoryColor}
    colorLegend={storyboard.color_legend}
  />
{/if}

{#if showColumnForm && editColumn}
  <ColumnForm
    {handleColumnRevision}
    toggleColumnEdit={closeColumnForm}
    column={editColumn}
    goalId={columnFormGoalId}
    colorLegend={storyboard.color_legend}
    activities={storyboard.goals.find(goal => goal.columns.some(column => column.id === editColumn?.id))?.activities}
    {sendSocketEvent}
  />
{/if}

{#if showColorLegendForm}
  <ColorLegendForm
    {handleLegendRevision}
    toggleEditLegend={toggleEditLegend()}
    colorLegend={storyboard.color_legend}
    {isFacilitator}
    teamId={storyboard.teamId}
    {xfetch}
    {notifications}
  />
{/if}

{#if showEditStoryboard}
  <EditStoryboard
    storyboardName={storyboard.name}
    {handleStoryboardEdit}
    toggleEditStoryboard={toggleEditStoryboard()}
    joinCode={storyboard.joinCode}
    facilitatorCode={storyboard.facilitatorCode}
    estimationScale={storyboard.estimationScale}
    {getEstimationScales}
    onEstimationScalesError={() => notifications.danger($LL.storyboardPointScalesError())}
  />
{/if}

{#if showExportStoryboard}
  <ExportStoryboard {storyboard} closeModal={toggleExportStoryboard()} />
{/if}

{#if showDuplicateStoryboard}
  <DuplicateStoryboard
    {storyboardId}
    storyboardName={storyboard.name}
    {xfetch}
    {notifications}
    {router}
    closeModal={toggleDuplicateStoryboard()}
  />
{/if}

{#if showShare}
  <StoryboardShare {storyboardId} {xfetch} {notifications} toggleClose={toggleShare()} />
{/if}

{#if showImportStoryboard}
  <ImportStoryboard {storyboardId} {xfetch} {notifications} closeModal={toggleImportStoryboard()} />
{/if}

{#if showDeleteStoryboard}
  <DeleteConfirmation
    toggleDelete={toggleDeleteStoryboard()}
    handleDelete={concedeStoryboard}
    confirmText={'Are you sure you want to delete this Storyboard?'}
    confirmBtnText={'Delete Storyboard'}
  />
{/if}

{#if showBecomeFacilitator}
  <BecomeFacilitator handleBecomeFacilitator={becomeFacilitator} toggleBecomeFacilitator={toggleBecomeFacilitator()} />
{/if}

{#if showPersonas}
  <Personas
    personas={storyboard.personas}
    closeModal={togglePersonas()}
    onDelete={handleDeletePersona}
    onAdd={handlePersonaAdd}
    onUpdate={handlePersonaRevision}
    loadTemplates={getPersonaTemplates}
    onLoadTemplate={handleLoadPersonaTemplate}
    {isFacilitator}
  />
{/if}

{#if socketReconnecting}
  <FullpageLoader>
    {$LL.reloadingStoryboard()}
  </FullpageLoader>
{:else if socketError}
  <FullpageLoader>
    {$LL.joinStoryboardError()}
  </FullpageLoader>
{:else if isLoading}
  <FullpageLoader>
    {$LL.loadingStoryboard()}
  </FullpageLoader>
{:else if JoinPassRequired}
  <JoinCodeForm handleSubmit={authStoryboard} submitText={$LL.joinStoryboard()} />
{/if}
