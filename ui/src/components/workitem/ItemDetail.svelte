<script lang="ts">
  import { itemSaveErrors } from './itemSaveErrors';
  import { createTypingTracker } from './typingTracker';
  import { featureEnabled, provideProjectFeatures } from '../project/projectFeatures';
  import type { ProjectFeature } from '../../types/project';
  import { onMount, tick, untrack } from 'svelte';
  import {
    Archive,
    ArchiveRestore,
    ArrowRightLeft,
    Clock,
    Copy,
    CopyPlus,
    Flag,
    GitBranch,
    Maximize2,
    Printer,
    Trash2,
  } from '@lucide/svelte';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ChildrenOffer from './ChildrenOffer.svelte';
  import ItemComments from './ItemComments.svelte';
  import ItemDescription from './ItemDescription.svelte';
  import ItemFields from './ItemFields.svelte';
  import ItemForm from './ItemForm.svelte';
  import ItemAttachments from './ItemAttachments.svelte';
  import ItemFlag from './ItemFlag.svelte';
  import ItemFlagClear from './ItemFlagClear.svelte';
  import ItemFlagForm from './ItemFlagForm.svelte';
  import ItemAcceptance from './ItemAcceptance.svelte';
  import ItemChecklist from './ItemChecklist.svelte';
  import ItemIncident from './ItemIncident.svelte';
  import PitchPanel from '../pitch/PitchPanel.svelte';
  import BetProgress from '../pitch/BetProgress.svelte';
  import BetScopes from '../pitch/BetScopes.svelte';
  import HillChart from '../hill/HillChart.svelte';
  import { defaultBigAppetiteWeeks, defaultSmallAppetiteWeeks } from '../pitch/appetite';
  import { hasPitchText } from '../pitch/pitch';
  import ItemWebLinks from './ItemWebLinks.svelte';
  import ItemCodeLinks from './ItemCodeLinks.svelte';
  import ItemObjectives from '../objective/ItemObjectives.svelte';
  import ItemInitiatives from '../initiative/ItemInitiatives.svelte';
  import ItemRisks from '../risk/ItemRisks.svelte';
  import ItemTestCases from '../testing/ItemTestCases.svelte';
  import ItemFeedback from '../feedback/ItemFeedback.svelte';
  import ItemWikiPages from './ItemWikiPages.svelte';
  import ItemDiagrams from './ItemDiagrams.svelte';
  import ItemSketchboards from './ItemSketchboards.svelte';
  import ItemWorklog from './ItemWorklog.svelte';
  import ItemWorklogActivity from './ItemWorklogActivity.svelte';
  import Modal from '../global/Modal.svelte';
  import ItemHistory from './ItemHistory.svelte';
  import ItemLinks from './ItemLinks.svelte';
  import WikiApproval from '../wiki/WikiApproval.svelte';
  import ItemMove from './ItemMove.svelte';
  import ItemPrint from './ItemPrint.svelte';
  import ItemTitle from './ItemTitle.svelte';
  import SubItems from './SubItems.svelte';
  import WatchButton from './WatchButton.svelte';
  import { cloneTitle, offersAfterSave, sendInPages, type ChildrenOffer as Offer } from './childrenToMove';
  import { branchName } from './branchName';
  import { itemPageSize, loadItems } from './loadItems';
  import { emptyLookups, loadProjectItemContext, type ProjectItemContext } from './projectItems';
  import { apiErrorCode, sendWithDefinitionOverride, workflowErrorMessage } from './itemLookups';
  import { itemAlong, itemPath, itemTrail, liveProjectId, onRemoteItemsChanged, type ItemRef } from './itemModal';
  import { copyText, registerAction, registerActions, runShortcut, singleKeysEnabled, type PageAction } from '../work/shortcuts';
  import { rememberItem } from '../work/recentItems';
  import { get } from 'svelte/store';
  import { user } from '../../stores';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { provideViewOnly } from '../global/viewOnly';
  import ViewOnlyNotice from '../global/ViewOnlyNotice.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemPitch, WorkItem } from '../../types/workitem';

  interface Props {
    projectId: string;
    itemId: string;
    /** shown over another page, which offers the item's own page */
    inModal?: boolean;
    onLoaded?: (context: ProjectItemContext) => void;
    onItem?: (item: WorkItem) => void;
    /** after anything about the item is saved */
    onChanged?: () => void;
    onDeleted: () => void;
    /** after the item is cloned, with the clone */
    onCloned?: (clone: WorkItem) => void;
    /** after the item is moved to another project, or found to be in one, with where it is */
    onMoved?: (where: { projectId: string; itemId: string }) => void;
    /** whether there is typing that leaving would lose */
    onDirty?: (dirty: boolean) => void;
    /** goes to another item of the list this one was picked from */
    onStep?: (ref: ItemRef) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    projectId,
    itemId,
    inModal = false,
    onLoaded = () => {},
    onItem = () => {},
    onChanged = () => {},
    onDeleted,
    onCloned = () => {},
    onMoved = () => {},
    onDirty = () => {},
    onStep,
    xfetch,
    notifications,
  }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let context = $state<ProjectItemContext | null>(null);
  // the item can be shown over a page of no project, so it says for itself what its project has on
  const featureOn = (feature: ProjectFeature) => featureEnabled(context?.meta.disabledFeatures, feature);
  provideProjectFeatures(featureOn);
  const timeTracked = $derived(featureOn('timeTracking'));
  // a project with pitches off makes no new ones
  const cloneable = $derived(!item?.pitch || featureOn('pitches'));
  // a pitch with pitches on is the page of its bet, listing its scopes
  const shaped = $derived(!!item?.pitch && featureOn('pitches'));
  const appetiteWeeks = $derived(
    {
      '': 0,
      big: context?.meta.bigAppetiteWeeks ?? defaultBigAppetiteWeeks,
      small: context?.meta.smallAppetiteWeeks ?? defaultSmallAppetiteWeeks,
    }[item?.pitch?.appetite ?? ''],
  );
  let item = $state<WorkItem | null>(null);
  let children = $state<WorkItem[]>([]);
  let failed = $state(false);
  let showDelete = $state(false);
  let showAddChild = $state(false);
  let showArchive = $state(false);
  let changingArchive = $state(false);
  let cloning = $state(false);
  let showMove = $state(false);
  let showCloneTo = $state(false);
  // the items under this one that could follow it into its new release or sprint, asked about one at a time
  let offers = $state<Offer[]>([]);
  const offer = $derived(offers[0]);
  // commenting can start the viewer watching
  let commented = $state(0);
  let activity = $state<'comments' | 'history' | 'worklog'>('comments');

  let printer = $state<ItemPrint>();
  let showWorklog = $state(false);
  let showFlag = $state(false);
  let showFlagClear = $state(false);

  // what the keys act on, which also says which dialog they belong to
  let root = $state<HTMLElement>();
  let titleField = $state<ItemTitle>();
  let watchButton = $state<WatchButton>();
  let commentList = $state<ItemComments>();

  const field = <T extends HTMLElement = HTMLElement>(selector: string) => root?.querySelector<T>(selector);

  async function openAssignees() {
    const button = field('[data-testid="item-assignees"]');
    button?.focus();
    if (button?.getAttribute('aria-expanded') === 'false') {
      button.click();
    }
    await tick();
    field('[data-testid="item-assignees"] + div input')?.focus();
  }

  // a list of choices is opened where the browser can
  function choose(selector: string) {
    const select = field<HTMLSelectElement>(selector);
    select?.focus();
    try {
      select?.showPicker();
    } catch {
      // the arrow keys change it from here
    }
  }

  function assignToMe() {
    if (!item || item.assignees.some(assignee => assignee.id === $user.id)) {
      return;
    }
    save({ assigneeIds: [...item.assignees.map(assignee => assignee.id), $user.id] });
  }

  async function comment() {
    activity = 'comments';
    await tick();
    commentList?.compose();
  }

  // the keys of the open item, which the command palette and the shortcut list offer too
  const itemActions = $derived.by(() => {
    if (!item || !context) {
      return [];
    }
    const of = { group: 'item' as const, within: () => root };
    const found: PageAction[] = [];
    if (!locked) {
      found.push(
        { ...of, id: 'item-title-key', key: 'e', label: $LL.shortcutEditTitle(), run: () => titleField?.edit() },
        { ...of, id: 'item-comment-key', key: 'm', label: $LL.shortcutComment(), run: comment },
        { ...of, id: 'item-assignees-key', key: 'a', label: $LL.shortcutAssignees(), run: openAssignees },
      );
      if (context.users.some(person => person.id === $user.id)) {
        found.push({ ...of, id: 'item-assign-me', key: 'i', label: $LL.shortcutAssignMe(), run: assignToMe });
      }
      found.push(
        {
          ...of,
          id: 'item-status-key',
          key: 's',
          label: $LL.shortcutStatus(),
          run: () => choose('[data-testid="item-status"]'),
        },
        {
          ...of,
          id: 'item-priority-key',
          key: 'p',
          label: $LL.shortcutPriority(),
          run: () => choose('#fieldPriority'),
        },
        { ...of, id: 'item-labels-key', key: 'l', label: $LL.shortcutLabels(), run: () => field('#fieldLabels')?.focus() },
        { ...of, id: 'item-flag-key', key: 'f', label: $LL.shortcutFlag(), run: () => (showFlag = true) },
      );
      if (timeTracked) {
        found.push({
          ...of,
          id: 'item-log-work-key',
          key: 'q',
          label: $LL.workItemWorklogLog(),
          run: () => (showWorklog = true),
        });
      }
    }
    found.push({ ...of, id: 'item-watch-key', key: 'w', label: $LL.shortcutWatch(), run: () => watchButton?.toggle() });
    if (onStep) {
      const next = itemAlong($itemTrail, item.id, 1);
      const previous = itemAlong($itemTrail, item.id, -1);
      if (next) {
        found.push({ ...of, id: 'item-next', key: 'j', label: $LL.shortcutNextItem(), run: () => onStep(next) });
      }
      if (previous) {
        found.push({
          ...of,
          id: 'item-previous',
          key: 'k',
          label: $LL.shortcutPreviousItem(),
          run: () => onStep(previous),
        });
      }
    }

    return found;
  });

  $effect(() => registerActions(itemActions));

  // what can be done to the item, by what the person may do
  const menuActions = $derived.by(() => {
    const actions = [];
    // those who can't change the item can still read the work logged
    if (timeTracked) {
      actions.push({
        label: locked ? $LL.workItemWorklog() : $LL.workItemWorklogLog(),
        icon: Clock,
        onclick: () => (showWorklog = true),
        testId: 'item-log-work-action',
        shortcut: locked || !$singleKeysEnabled ? undefined : 'Q',
      });
    }
    if (item) {
      actions.push({
        label: $LL.workItemBranchCopy(),
        icon: GitBranch,
        onclick: copyBranch,
        testId: 'item-copy-branch',
      });
    }
    if (!locked) {
      actions.push({
        label: item?.flag ? $LL.workItemFlagEdit() : $LL.workItemFlagAdd(),
        icon: Flag,
        onclick: () => (showFlag = true),
        testId: 'item-flag-action',
      });
    }
    if (!viewOnly && cloneable) {
      actions.push({ label: $LL.workItemClone(), icon: Copy, onclick: cloneItem, testId: 'item-clone', disabled: cloning });
      actions.push({
        label: $LL.workItemCloneToProject(),
        icon: CopyPlus,
        onclick: () => (showCloneTo = true),
        testId: 'item-clone-to',
      });
    }
    if (isAdmin && !viewOnly) {
      actions.push({
        label: $LL.workItemMoveToProject(),
        icon: ArrowRightLeft,
        onclick: () => (showMove = true),
        testId: 'item-move-open',
      });
    }
    if (!viewOnly && archived) {
      actions.push({
        label: $LL.workItemRestore(),
        icon: ArchiveRestore,
        onclick: () => changeArchive('restore'),
        testId: 'item-restore',
      });
    } else if (!viewOnly) {
      // others go with it, so that is worth confirming
      actions.push({
        label: $LL.workItemArchive(),
        icon: Archive,
        onclick: () => (children.length ? (showArchive = true) : changeArchive('archive')),
        testId: 'item-archive',
      });
    }
    actions.push({ label: $LL.exportPdf(), icon: Printer, onclick: () => printer?.print(), testId: 'item-print' });
    if (canDelete) {
      actions.push({
        label: $LL.delete(),
        icon: Trash2,
        onclick: () => (showDelete = true),
        testId: 'item-delete',
        className: 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-gray-700',
      });
    }

    return actions;
  });

  const lookups = $derived(context?.lookups ?? emptyLookups());
  const meta = $derived(context?.meta ?? {});
  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  const canDelete = $derived(!viewOnly && item !== null && (item.createdBy === $user.id || isAdmin));
  const archived = $derived(Boolean(item?.archivedAt));
  const locked = $derived(archived || viewOnly);

  // counts the changes other people made, which the comments read again
  let remote = $state(0);
  const typing = createTypingTracker(['title', 'description', 'comments'] as const, ['title', 'description'], {
    onTyping: typed => onDirty(typed),
    refresh: () => getItem(),
  });
  const setDirty = (part: 'title' | 'description' | 'comments', value: boolean) => typing.set(part, value);

  // the page behind a dialog may have no live connection to its project, which polling stands in for
  const pollMs = 15000;
  onMount(() => {
    if (!inModal) {
      return;
    }
    const timer = setInterval(() => {
      if (document.visibilityState === 'visible' && get(liveProjectId) !== projectId) {
        refreshRemote();
      }
    }, pollMs);

    return () => clearInterval(timer);
  });

  onRemoteItemsChanged(() => refreshRemote());

  function refreshRemote() {
    remote += 1;
    if (!item) {
      return;
    }
    typing.remoteChanged();
  }

  function failure() {
    failed = item === null;
    if (failed) {
      relocate();
      return;
    }
    notifications.danger($LL.workItemError());
  }

  // a link made before the item was moved leads to where it is now
  function relocate() {
    xfetch(`/api/work-items/${itemId}/location`)
      .then(res => res.json())
      .then(result => {
        if (result.data.projectId !== projectId) {
          onMoved({ projectId: result.data.projectId, itemId: result.data.itemId });
          return;
        }
        notifications.danger($LL.workItemError());
      })
      .catch(() => notifications.danger($LL.workItemError()));
  }

  function getItem() {
    const id = itemId;

    return xfetch(`${projectPrefix}/items/${id}`)
      .then(res => res.json())
      .then(async result => {
        // an archived item's children are archived too
        const state = result.data.archivedAt ? '&archived=true' : '';
        // all of them, as archiving, printing and moving them along concern every one
        const under = await loadItems(xfetch, projectPrefix, `parentId=${id}${state}`, Infinity);
        // the page may have moved to another item meanwhile
        if (id !== itemId) {
          return;
        }
        item = result.data;
        children = under.items;
        rememberItem($user.id, result.data);
        onItem(result.data);
      })
      .catch(failure);
  }

  const changed = () => {
    onChanged();
    return getItem();
  };

  const saveErrors = $derived({
    ...itemSaveErrors($PL),
    RELEASE_REMOVE_FORBIDDEN: () => $LL.releaseRemoveForbidden(),
  });

  // saves go one at a time, so that their answers can't arrive out of order
  let queue: Promise<unknown> = Promise.resolve();

  /** saves the fields given and leaves the rest as they are stored, answering whether it could */
  function save(changes: Record<string, unknown>): Promise<boolean> {
    const id = itemId;
    const result = queue.then(() =>
      sendWithDefinitionOverride(
        headers => xfetch(`${projectPrefix}/items/${id}`, { method: 'PATCH', body: changes, headers }),
        isAdmin,
        $LL,
      )
        .then(res => res.json())
        .then(answer => {
          onChanged();
          if (id !== itemId || !item) {
            return true;
          }
          offerChildren(item, answer.data, changes);
          item = answer.data;
          onItem(answer.data);
          return true;
        })
        .catch(async error => {
          const code = await apiErrorCode(error);
          const message = saveErrors[code];
          notifications.danger(message ? message() : workflowErrorMessage(code, $LL) || $LL.workItemSaveError());
          return false;
        }),
    );
    queue = result;

    return result;
  }

  /** saves what is given of a pitch, answering whether it could */
  function savePitch(changes: Partial<ItemPitch>): Promise<boolean> {
    const id = itemId;
    const result = queue.then(() =>
      xfetch(`${projectPrefix}/items/${id}/pitch`, { method: 'PUT', body: changes })
        .then(res => res.json())
        .then(answer => {
          onChanged();
          if (id === itemId && item) {
            item = answer.data;
            onItem(answer.data);
          }
          return true;
        })
        .catch(async error => {
          const message = saveErrors[await apiErrorCode(error)];
          notifications.danger(message ? message() : $LL.pitchSaveError());
          return false;
        }),
    );
    queue = result;

    return result;
  }

  function offerChildren(before: WorkItem, after: WorkItem, changes: Record<string, unknown>) {
    offers = offersAfterSave(before, after, changes, children, offers);
  }

  async function moveChildren() {
    if (!offer) {
      return;
    }
    const { field, itemIds, groupId } = offer;
    offers = offers.slice(1);
    const release = field === 'releaseId';

    const { moved, failed } = await sendInPages(itemIds, itemPageSize, page =>
      xfetch(`${projectPrefix}/${release ? 'item-release' : 'item-sprint'}`, {
        method: 'PUT',
        body: { itemIds: page, [field]: groupId, includeChildren: true },
      }),
    );
    if (failed) {
      notifications.danger(release ? $LL.releaseItemsError() : $PL.sprintItemsError());
    } else {
      notifications.success(release ? $LL.releaseItemsUpdated() : $PL.sprintItemsUpdated());
    }
    // earlier requests stand when a later one fails
    if (moved > 0) {
      changed();
    }
  }

  function offerQuestion(asked: Offer) {
    if (asked.field === 'releaseId') {
      return asked.groupId ? $LL.releaseChildrenMove({ name: asked.name }) : $LL.releaseChildrenRemove();
    }

    return asked.groupId ? $LL.sprintChildrenMove({ name: asked.name }) : featureOn('backlog')
        ? $LL.sprintChildrenRemove()
        : $PL.sprintChildrenRemoveUnplanned();
  }

  function changeArchive(action: 'archive' | 'restore') {
    showArchive = false;
    if (changingArchive || !item) {
      return;
    }
    changingArchive = true;
    const { id, parentKey } = item;

    xfetch(`${projectPrefix}/items/${id}/${action}`, { method: 'PUT' })
      .then(() => {
        notifications.success(action === 'archive' ? $LL.workItemArchived() : $LL.workItemRestored());
        changed();
      })
      .catch(async error => {
        if ((await apiErrorCode(error)) === 'ITEM_PARENT_ARCHIVED') {
          notifications.danger($LL.workItemRestoreParentFirst({ key: parentKey }));
          return;
        }
        notifications.danger(action === 'archive' ? $LL.workItemArchiveError() : $LL.workItemRestoreError());
      })
      .finally(() => (changingArchive = false));
  }

  function copy(text: string, done: string) {
    copyText(text).then(copied => (copied ? notifications.success(done) : notifications.danger($LL.copyError())));
  }

  function copyBranch() {
    if (item) {
      copy(branchName(item.itemKey, item.title), $LL.workItemBranchCopied());
    }
  }

  // the command palette offers these while the item is open
  $effect(() => {
    if (!item) {
      return;
    }
    const { itemKey } = item;
    const removers = [
      registerAction({
        id: 'copy-item-link',
        label: $LL.commandCopyLink(),
        run: () => copy(`${window.location.origin}${itemPath({ projectId, itemId })}`, $LL.itemLinkCopied()),
      }),
      registerAction({
        id: 'copy-item-branch',
        label: $LL.workItemBranchCopy(),
        run: copyBranch,
      }),
      registerAction({
        id: 'copy-item-key',
        label: $LL.commandCopyKey(),
        run: () => copy(itemKey, $LL.itemKeyCopied()),
      }),
    ];
    if (!viewOnly && cloneable) {
      removers.push(registerAction({ id: 'clone-item', label: $LL.workItemClone(), run: cloneItem }));
    }

    return () => removers.forEach(remove => remove());
  });

  function cloneItem() {
    if (cloning || !item) {
      return;
    }
    cloning = true;
    // named here so that it is in the language of the person cloning, within what the server keeps
    const title = cloneTitle($LL.workItemCloneTitle({ title: item.title }));

    xfetch(`${projectPrefix}/items/${item.id}/clone`, { method: 'POST', body: { title } })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.workItemCloned({ key: result.data.itemKey }));
        onChanged();
        onCloned(result.data);
      })
      .catch(() => {
        notifications.danger($LL.workItemCloneError());
      })
      .finally(() => (cloning = false));
  }

  function handleDelete() {
    showDelete = false;
    xfetch(`${projectPrefix}/items/${itemId}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemDeleted());
        onDeleted();
      })
      .catch(() => {
        notifications.danger($LL.workItemDeleteError());
      });
  }

  onMount(() => {
    loadProjectItemContext(
      untrack(() => xfetch),
      untrack(() => projectPrefix),
    )
      .then(loaded => {
        context = loaded;
        onLoaded(loaded);
        return getItem();
      })
      .catch(failure);
  });

  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
  const tabClass = (selected: boolean) =>
    `border-b-2 px-3 py-2 font-semibold ${
      selected
        ? 'border-indigo-500 text-indigo-600 dark:text-indigo-300'
        : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
    }`;
</script>

<svelte:window onkeydown={event => runShortcut(event, itemActions)} />

{#if failed}
  <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.workItemError()}</p>
{:else if item && context}
  <div bind:this={root} class="flex h-full flex-col text-gray-800 dark:text-gray-200">
    <!-- room at the end for the modal's close button -->
    <div class="mb-3 flex flex-wrap items-center justify-between gap-3 {inModal ? 'pe-10' : ''}">
      <nav class="min-w-0 text-sm" aria-label={$LL.workItems()}>
        <a class={linkClass} href="{appRoutes.projects}/{projectId}">{context.projectName}</a>
        <span class="mx-1" aria-hidden="true">/</span>
        <a class={linkClass} href="{appRoutes.projects}/{projectId}/items">{$LL.workItems()}</a>
        {#if item.parentId}
          <span class="mx-1" aria-hidden="true">/</span>
          <a class={linkClass} href={itemPath({ projectId, itemId: item.parentId })} dir="ltr">{item.parentKey}</a>
        {/if}
        <span class="mx-1" aria-hidden="true">/</span>
        <span dir="ltr">{item.itemKey}</span>
      </nav>
      <div class="flex flex-wrap items-center gap-2">
        <WatchButton
          bind:this={watchButton}
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          version="{item.updatedAt}:{commented}"
        />
        <ActionsMenu ariaLabel={$LL.actions()} testId="item-actions" actions={menuActions} minWidthClass="min-w-56" />
        <ItemPrint bind:this={printer} {item} childItems={children} {lookups} projectName={context.projectName} />
        {#if inModal}
          <a
            class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-200 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-gray-600 dark:hover:text-white"
            href={itemPath({ projectId, itemId: item.id })}
            data-full-page
            aria-label={$LL.workItemOpenFullPage()}
            title={$LL.workItemOpenFullPage()}
            data-testid="item-full-page"
          >
            <Maximize2 class="h-5 w-5" aria-hidden="true" />
          </a>
        {/if}
      </div>
    </div>

    {#if viewOnly}
      <ViewOnlyNotice />
    {/if}

    {#if archived}
      <p
        class="mb-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
        data-testid="item-archived"
      >
        {$LL.workItemArchivedNotice()}
      </p>
    {/if}

    <!-- in the modal each column scrolls on its own, so the fields stay in reach of long text -->
    <div class="grid min-h-0 flex-1 gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div class="min-w-0 space-y-6 {inModal ? 'lg:overflow-y-auto lg:pe-2' : ''}" data-testid="item-main">
        <div class="flex items-start gap-2">
          <div class="min-w-0 flex-1">
            <ItemTitle
              bind:this={titleField}
              itemKey={item.itemKey}
              title={item.title}
              readOnly={locked}
              onSave={title => save({ title })}
              onDirty={value => setDirty('title', value)}
            />
          </div>
          <ItemFlag flag={item.flag ?? null} readOnly={locked} onOpen={() => (showFlagClear = true)} />
        </div>

        <ItemDescription
          title={item.pitch && featureOn('pitches') ? $LL.pitchProblem() : undefined}
          html={item.description}
          people={context.users}
          {projectPrefix}
          readOnly={locked}
          onSave={description => save({ description })}
          onDirty={value => setDirty('description', value)}
          {xfetch}
          {notifications}
        />

        {#if shaped && item.pitch?.state === 'bet'}
          <BetProgress
            pitch={item}
            scopes={children}
            {lookups}
            weeks={appetiteWeeks}
            sprintEnd={context.sprints.find(sprint => sprint.id === item?.sprintId)?.endDate ?? ''}
            readOnly={locked}
            onDone={statusId => save({ statusId })}
          />
        {/if}

        {#if shaped && item.pitch?.state === 'bet' && featureOn('hillCharts')}
          <HillChart
            items={children}
            {lookups}
            {projectId}
            {projectPrefix}
            readOnly={locked}
            onChanged={changed}
            {xfetch}
            {notifications}
          />
        {/if}

        {#if item.pitch && (featureOn('pitches') || hasPitchText(item.pitch))}
          {#key item.id}
            <PitchPanel
              pitch={item.pitch}
              on={featureOn('pitches')}
              readOnly={locked}
              people={context.users}
              {projectPrefix}
              onSave={savePitch}
              onDirty={setDirty}
              {xfetch}
              {notifications}
            />
          {/key}
        {/if}

        {#if featureOn('incidents') && lookups.types.find(entry => entry.id === item.typeId)?.isIncident}
          <ItemIncident
            {xfetch}
            {notifications}
            {projectPrefix}
            {projectId}
            itemId={item.id}
            itemKey={item.itemKey}
            itemTitle={item.title}
            version={item.updatedAt}
            readOnly={locked}
            wikiEnabled={AppConfig.FeatureWiki && featureOn('wiki')}
            onChange={changed}
          />
        {/if}

        <ItemAcceptance
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          version={item.updatedAt}
          readOnly={locked}
          onChange={changed}
        />

        <ItemChecklist
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          version={item.updatedAt}
          readOnly={locked}
          onChange={changed}
        />

        {#snippet scopeList()}
          <BetScopes
            scopes={children}
            {lookups}
            {projectId}
            {projectPrefix}
            readOnly={locked}
            onChanged={changed}
            {xfetch}
            {notifications}
          />
        {/snippet}

        <SubItems
          parent={item}
          {children}
          {lookups}
          {projectId}
          {projectPrefix}
          onAdded={changed}
          onAddDetailed={() => (showAddChild = true)}
          {xfetch}
          {notifications}
          readOnly={locked}
          title={shaped ? $LL.pitchScopes() : undefined}
          list={shaped ? scopeList : undefined}
        />

        {#if lookups.types.find(entry => entry.id === item.typeId)?.isRequirement}
          <WikiApproval
            path={`/api/projects/${projectId}/items/${item.id}/approval`}
            peoplePath={`/api/projects/${projectId}/assignable-users`}
            refreshOn={item.updatedAt}
            kind="requirement"
            userId={$user.id}
            canManage={!locked}
            {xfetch}
            {notifications}
            onChange={changed}
            onStale={changed}
          />
        {/if}

        <ItemLinks
          {xfetch}
          {notifications}
          {projectPrefix}
          {projectId}
          itemId={item.id}
          version={item.updatedAt}
          isRequirement={!!lookups.types.find(entry => entry.id === item.typeId)?.isRequirement}
          readOnly={locked}
          onChange={changed}
        />

        <ItemWebLinks
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          version={item.updatedAt}
          readOnly={locked}
          onChange={changed}
        />

        <ItemCodeLinks {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />

        <ItemObjectives {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />

        <ItemInitiatives {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />

        {#if featureOn('tests')}
          <ItemTestCases
            {xfetch}
            {notifications}
            {projectPrefix}
            projectId={item.projectId}
            itemId={item.id}
            readOnly={locked}
          />
        {/if}

        {#if AppConfig.FeatureRisks && featureOn('risks')}
          <ItemRisks {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />
        {/if}

        {#if AppConfig.FeatureFeedbackPortal && featureOn('feedback')}
          <ItemFeedback {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />
        {/if}

        {#if AppConfig.FeatureWiki && featureOn('wiki')}
          <ItemWikiPages {xfetch} {notifications} {projectPrefix} itemId={item.id} />
        {/if}

        {#if AppConfig.FeatureSketchboard && featureOn('sketchboards')}
          <ItemSketchboards
            {xfetch}
            {notifications}
            {projectPrefix}
            {projectId}
            itemId={item.id}
            version={item.updatedAt}
            readOnly={locked}
          />
        {/if}

        {#if AppConfig.FeatureDiagram && featureOn('diagrams')}
          <ItemDiagrams
            {xfetch}
            {notifications}
            {projectPrefix}
            {projectId}
            itemId={item.id}
            version={item.updatedAt}
            readOnly={locked}
          />
        {/if}

        <ItemAttachments
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          version={item.updatedAt}
          {isAdmin}
          readOnly={locked}
          onChange={changed}
        />

        <div>
          <h2 id="item-activity" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
            {$LL.workItemActivity()}
          </h2>
          <div
            class="flex gap-1 border-b border-gray-200 dark:border-gray-700"
            role="tablist"
            aria-labelledby="item-activity"
          >
            <button
              type="button"
              role="tab"
              aria-selected={activity === 'comments'}
              class={tabClass(activity === 'comments')}
              onclick={() => (activity = 'comments')}
            >
              {$LL.comments()}
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activity === 'history'}
              class={tabClass(activity === 'history')}
              data-testid="item-history-toggle"
              onclick={() => (activity = 'history')}
            >
              {$LL.workItemHistory()}
            </button>
            {#if timeTracked}
            <button
              type="button"
              role="tab"
              aria-selected={activity === 'worklog'}
              class={tabClass(activity === 'worklog')}
              data-testid="item-worklog-toggle"
              onclick={() => (activity = 'worklog')}
            >
              {$LL.workItemWorklogTab()}
            </button>
            {/if}
          </div>
          <!-- comments stay in place while history is shown, so that nothing half typed is lost -->
          <div class:hidden={activity !== 'comments'}>
            <ItemComments
              bind:this={commentList}
              {xfetch}
              {notifications}
              {projectPrefix}
              itemId={item.id}
              {isAdmin}
              readOnly={locked}
              people={context.users}
              version={remote}
              onSaved={() => (commented += 1)}
              onDirty={value => setDirty('comments', value)}
            />
          </div>
          {#if activity === 'history'}
            <ItemHistory {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />
          {/if}
          {#if activity === 'worklog'}
            <ItemWorklogActivity
              {xfetch}
              {notifications}
              {projectPrefix}
              itemId={item.id}
              originalEstimateHours={item.originalEstimateHours}
              version={item.updatedAt}
              onLog={locked ? undefined : () => (showWorklog = true)}
            />
          {/if}
        </div>
      </div>

      <div class="min-w-0 {inModal ? 'lg:overflow-y-auto lg:pe-1' : ''}">
        <ItemFields
          {item}
          {lookups}
          workflows={context.workflows}
          users={context.users}
          releases={context.releases}
          sprints={context.sprints}
          {isAdmin}
          {projectId}
          {projectPrefix}
          readOnly={locked}
          onSave={save}
          {xfetch}
          {notifications}
        />
      </div>
    </div>
  </div>

  {#if showAddChild}
    <ItemForm
      releases={context.releases}
      sprints={context.sprints}
      initialParent={item}
      {lookups}
      users={context.users}
      {projectPrefix}
      toggleClose={() => (showAddChild = false)}
      handleSaved={() => {
        showAddChild = false;
        changed();
      }}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if offer}
    <!-- the next question gets a dialog of its own -->
    {#key offer.field}
      <ChildrenOffer
        question={offerQuestion(offer)}
        onOnly={() => (offers = offers.slice(1))}
        onInclude={moveChildren}
        toggleClose={() => (offers = offers.slice(1))}
      />
    {/key}
  {/if}

  {#if showArchive}
    <DeleteConfirmation
      toggleDelete={() => (showArchive = false)}
      handleDelete={() => changeArchive('archive')}
      confirmText={$LL.workItemArchiveConfirm()}
      confirmBtnText={$LL.workItemArchive()}
      ariaLabel={$LL.workItemArchive()}
      permanent={false}
    />
  {/if}

  {#if showFlagClear && item.flag}
    <ItemFlagClear
      {xfetch}
      {notifications}
      {projectPrefix}
      itemId={item.id}
      flag={item.flag}
      onClose={() => (showFlagClear = false)}
      onChange={changed}
    />
  {/if}

  {#if showFlag}
    <ItemFlagForm
      {xfetch}
      {notifications}
      {projectPrefix}
      itemId={item.id}
      flag={item.flag ?? null}
      onClose={() => (showFlag = false)}
      onChange={changed}
    />
  {/if}

  {#if showWorklog}
    <Modal
      closeModal={() => (showWorklog = false)}
      widthClasses="md:w-2/3 lg:w-1/2"
      ariaLabelledby="item-worklog"
    >
      <ItemWorklog
        {xfetch}
        {notifications}
        {projectPrefix}
        itemId={item.id}
        version={item.updatedAt}
        {isAdmin}
        readOnly={locked}
        originalEstimateHours={item.originalEstimateHours}
        onChange={changed}
        startLogging
      />
    </Modal>
  {/if}

  {#if showCloneTo}
    <ItemMove
      mode="clone"
      {projectId}
      {item}
      {xfetch}
      {notifications}
      toggleClose={() => (showCloneTo = false)}
      onMoved={clone => {
        showCloneTo = false;
        onMoved({ projectId: clone.projectId, itemId: clone.id });
      }}
    />
  {/if}

  {#if showMove}
    <ItemMove
      {projectId}
      {item}
      {xfetch}
      {notifications}
      toggleClose={() => (showMove = false)}
      onMoved={moved => {
        showMove = false;
        onChanged();
        onMoved({ projectId: moved.projectId, itemId: moved.id });
      }}
    />
  {/if}

  {#if showDelete}
    <DeleteConfirmation
      toggleDelete={() => (showDelete = false)}
      {handleDelete}
      confirmText={$LL.workItemDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
{/if}
