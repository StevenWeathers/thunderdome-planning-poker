<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode, itemLookupName } from './itemLookups';
  import { projectImageUploader } from './uploadImage';
  import LabelInput from './LabelInput.svelte';
  import ReporterSelect from './ReporterSelect.svelte';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import { offeredReleases } from '../release/releases';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemAssignee, ItemLookupKind, ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    /** the item being edited, null to create one */
    item?: WorkItem | null;
    /** the status a new item starts with, the first one offered when empty */
    initialStatusId?: string;
    /** the sprint a new item starts in, empty to leave it to its parent */
    initialSprintId?: string;
    /** the parent a new child starts under */
    initialParent?: WorkItem | null;
    lookups: ItemLookups;
    users: ItemAssignee[];
    releases?: Release[];
    sprints?: Sprint[];
    projectPrefix: string;
    toggleClose: () => void;
    handleSaved: (item: WorkItem) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { item = null, initialStatusId = '', initialSprintId = '', initialParent = null, lookups, users, releases = [], sprints = [], projectPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => item);
  const editorModule = import('../forms/RichTextEditor.svelte');
  // hidden entries are only offered to the item already using them
  const offered = (kind: ItemLookupKind, current: string | null | undefined) =>
    lookups[kind].filter(entry => !entry.hidden || entry.id === current);
  const types = untrack(() => offered('types', initial?.typeId));
  const statuses = untrack(() => offered('statuses', initial?.statusId));
  const priorities = untrack(() => offered('priorities', initial?.priorityId));

  let title = $state(initial?.title ?? '');
  // a new item starts as a story, or the first standard type when stories aren't offered
  const startParent = untrack(() => initialParent);
  // a child starts one level under its parent
  const startLevel = untrack(
    () => (lookups.types.find(entry => entry.id === startParent?.typeId)?.hierarchyLevel ?? 0) + 1,
  );
  const standard = types.filter(entry => entry.hierarchyLevel === startLevel);
  const defaultType = standard.find(entry => entry.isGlobal && entry.key === 'story') ?? standard[0] ?? types[0];
  let typeId = $state(initial?.typeId ?? defaultType?.id ?? '');
  let statusId = $state(initial?.statusId ?? (untrack(() => initialStatusId) || (statuses[0]?.id ?? '')));
  let priorityId = $state(initial?.priorityId ?? '');
  let parentId = $state(initial?.parentId ?? startParent?.id ?? '');
  let storyPoints = $state(initial?.storyPoints ?? '');
  let startDate = $state(initial?.startDate ?? '');
  let endDate = $state(initial?.endDate ?? '');
  let externalReferenceId = $state(initial?.externalReferenceId ?? '');
  let externalReferenceLink = $state(initial?.externalReferenceLink ?? '');
  let assigneeIds = $state<string[]>(initial?.assignees.map(assignee => assignee.id) ?? []);
  let description = $state(initial?.description ?? '');
  let saving = $state(false);
  let labels = $state<string[]>(initial?.labels ?? []);
  let labelSuggestions = $state<string[]>([]);
  // a new item is reported by whoever creates it unless they say otherwise
  let reporter = $state<{ id: string; name: string } | null>(
    initial ? (initial.reporter ?? null) : { id: $user.id, name: $user.name },
  );
  let uploading = $state(false);
  // null until chosen, so that a new item can take its parent's release
  let chosenRelease = $state<string | null>(initial ? (initial.releaseId ?? '') : null);
  const releaseChoices = untrack(() => offeredReleases(releases, initial?.releaseId));
  let chosenSprint = $state<string | null>(
    initial ? (initial.sprintId ?? '') : untrack(() => initialSprintId) || null,
  );
  // completed sprints take nothing new
  const sprintChoices = untrack(() =>
    sprints.filter(sprint => sprint.state !== 'completed' || sprint.id === initial?.sprintId),
  );

  const uploadImage = projectImageUploader(
    untrack(() => xfetch),
    untrack(() => notifications),
    untrack(() => projectPrefix),
  );

  let focusInput: any;

  // someone already assigned stays selectable after losing access to the project
  const assignable = untrack(() => [
    ...users,
    ...(initial?.assignees ?? []).filter(assignee => !users.some(u => u.id === assignee.id)),
  ]);

  let others = $state<WorkItem[]>([]);
  const levelOf = (id: string) => lookups.types.find(entry => entry.id === id)?.hierarchyLevel ?? 1;
  const level = $derived(levelOf(typeId));
  const parents = $derived(others.filter(other => other.id !== initial?.id && levelOf(other.typeId) === level - 1));
  // the current parent stays listed even when it isn't among the items loaded
  const missingParent = $derived(
    initial?.parentId && level === levelOf(initial.typeId) && !parents.some(parent => parent.id === initial.parentId),
  );

  // what the server will give a new item left alone: its parent's release and sprint, if those are still open
  const chosenParent = $derived(
    level > 0 ? (parentId === startParent?.id ? startParent : others.find(other => other.id === parentId)) : undefined,
  );
  const inherited = (choices: { id: string }[], id: string | null | undefined) =>
    choices.find(choice => choice.id === id)?.id ?? '';
  const releaseId = $derived(chosenRelease ?? inherited(releaseChoices, chosenParent?.releaseId));
  const sprintId = $derived(chosenSprint ?? inherited(sprintChoices, chosenParent?.sprintId));

  function getOthers() {
    xfetch(`${projectPrefix}/items?limit=1000`)
      .then(res => res.json())
      .then(result => {
        others = result.data;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function getLabels() {
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => {
        labelSuggestions = result.data;
      })
      .catch(() => {
        // typing a label works without suggestions
      });
  }

  // a parent only fits the level it was chosen for
  function handleTypeChange() {
    parentId = initial && levelOf(typeId) === levelOf(initial.typeId) ? (initial.parentId ?? '') : '';
  }

  const errors: Record<string, () => string> = {
    ITEM_DATES_INVALID: () => $LL.workItemDatesInvalid(),
    ITEM_LINK_INVALID: () => $LL.workItemLinkInvalid(),
    ITEM_PARENT_INVALID: () => $LL.workItemParentInvalid(),
    ITEM_CHILDREN_INVALID: () => $LL.workItemChildrenInvalid(),
    ITEM_ASSIGNEE_INVALID: () => $LL.workItemAssigneeInvalid(),
    ITEM_LABEL_INVALID: () => $LL.workItemLabelInvalid(),
    ITEM_REPORTER_INVALID: () => $LL.workItemReporterInvalid(),
    RELEASE_RELEASED: () => $LL.releaseReleasedError(),
    SPRINT_COMPLETED: () => $LL.sprintClosedError(),
    REQUEST_TOO_LARGE: () => $LL.workItemTooLarge(),
  };

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    const body = {
      title,
      typeId,
      statusId,
      priorityId,
      parentId: level === 0 ? '' : parentId,
      description,
      storyPoints,
      startDate,
      endDate,
      externalReferenceId,
      externalReferenceLink,
      assigneeIds: $state.snapshot(assigneeIds),
      labels: $state.snapshot(labels),
      reporterId: reporter?.id ?? '',
      // left out, the server keeps or inherits it
      ...(chosenRelease === null ? {} : { releaseId: chosenRelease }),
      ...(chosenSprint === null ? {} : { sprintId: chosenSprint }),
    };

    xfetch(initial ? `${projectPrefix}/items/${initial.id}` : `${projectPrefix}/items`, {
      method: initial ? 'PUT' : 'POST',
      body,
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.workItemSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemSaveError());
      });
  }

  const formTitle = $derived(item ? $LL.workItemEdit() : $LL.workItemCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => {
    getOthers();
    getLabels();
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3">
  <form onsubmit={onSubmit} name="workItem" class="space-y-4">
    <div>
      <label class={labelClass} for="itemTitle">{$LL.workItemTitle()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="itemTitle" maxlength={255} required />
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="itemType">{$LL.workItemType()}</label>
        <SelectInput bind:value={typeId} id="itemType" onchange={handleTypeChange} required>
          {#each types as entry (entry.id)}
            <option value={entry.id}>{itemLookupName(entry, 'types', $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="itemStatus">{$LL.workItemStatus()}</label>
        <SelectInput bind:value={statusId} id="itemStatus">
          {#each statuses as entry (entry.id)}
            <option value={entry.id}>{itemLookupName(entry, 'statuses', $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="itemPriority">{$LL.workItemPriority()}</label>
        <SelectInput bind:value={priorityId} id="itemPriority">
          <option value="">{$LL.workItemNone()}</option>
          {#each priorities as entry (entry.id)}
            <option value={entry.id}>{itemLookupName(entry, 'priorities', $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      {#if level > 0}
        <div>
          <label class={labelClass} for="itemParent">{$LL.workItemParent()}</label>
          <SelectInput bind:value={parentId} id="itemParent">
            <option value="">{$LL.workItemNone()}</option>
            {#if missingParent}
              <option value={initial?.parentId}>{initial?.parentKey}</option>
            {/if}
            <!-- listed before the others have loaded -->
            {#if startParent && level === startLevel && !parents.some(parent => parent.id === startParent.id)}
              <option value={startParent.id}>{startParent.itemKey} {startParent.title}</option>
            {/if}
            {#each parents as parent (parent.id)}
              <option value={parent.id}>{parent.itemKey} {parent.title}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      {#if releaseChoices.length}
        <div>
          <label class={labelClass} for="itemRelease">{$LL.workItemRelease()}</label>
          <SelectInput
            value={releaseId}
            id="itemRelease"
            onchange={(event: Event) => (chosenRelease = (event.target as HTMLSelectElement).value)}
          >
            <option value="">{$LL.workItemNone()}</option>
            {#each releaseChoices as release (release.id)}
              <option value={release.id}>{release.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      {#if sprintChoices.length}
        <div>
          <label class={labelClass} for="itemSprint">{$LL.workItemSprint()}</label>
          <SelectInput
            value={sprintId}
            id="itemSprint"
            onchange={(event: Event) => (chosenSprint = (event.target as HTMLSelectElement).value)}
          >
            <option value="">{$LL.workItemNone()}</option>
            {#each sprintChoices as sprint (sprint.id)}
              <option value={sprint.id}>{sprint.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      <div>
        <label class={labelClass} for="itemStoryPoints">{$LL.workItemStoryPoints()}</label>
        <TextInput bind:value={storyPoints} id="itemStoryPoints" maxlength={8} />
      </div>
      <div>
        <label class={labelClass} for="itemStartDate">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="itemStartDate" type="date" />
      </div>
      <div>
        <label class={labelClass} for="itemEndDate">{$LL.workItemEndDate()}</label>
        <TextInput bind:value={endDate} id="itemEndDate" type="date" min={startDate || undefined} />
      </div>
      <div>
        <label class={labelClass} for="itemReferenceId">{$LL.workItemReferenceId()}</label>
        <TextInput bind:value={externalReferenceId} id="itemReferenceId" maxlength={100} />
      </div>
      <div>
        <label class={labelClass} for="itemReferenceLink">{$LL.workItemReferenceLink()}</label>
        <TextInput bind:value={externalReferenceLink} id="itemReferenceLink" type="url" maxlength={2048} />
      </div>
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="itemReporter">{$LL.workItemReporter()}</label>
        <ReporterSelect
          id="itemReporter"
          selected={reporter}
          {projectPrefix}
          onSelect={person => (reporter = person)}
          {xfetch}
          {notifications}
        />
      </div>
      <div>
        <label class={labelClass} for="itemLabels">{$LL.workItemLabels()}</label>
        <LabelInput id="itemLabels" {labels} suggestions={labelSuggestions} onChange={value => (labels = value)} />
      </div>
    </div>

    <fieldset>
      <legend class={labelClass}>{$LL.workItemAssignees()}</legend>
      <div class="flex max-h-40 flex-wrap gap-x-4 gap-y-2 overflow-y-auto text-gray-800 dark:text-gray-200">
        {#each assignable as assignee (assignee.id)}
          <label class="flex items-center gap-2">
            <input type="checkbox" value={assignee.id} bind:group={assigneeIds} />
            {assignee.name}
          </label>
        {/each}
      </div>
    </fieldset>

    <div>
      <div class={labelClass}>{$LL.description()}</div>
      <!-- loaded when first needed, so that reading items doesn't download the editor -->
      {#await editorModule}
        <div class="min-h-40"></div>
      {:then { default: RichTextEditor }}
        <RichTextEditor
          people={users.filter(person => person.id !== $user.id)}
          content={initial?.description ?? ''}
          label={$LL.description()}
          id="itemDescription"
          onChange={(html: string) => (description = html)}
          {uploadImage}
          onBusy={(busy: boolean) => (uploading = busy)}
        />
      {/await}
    </div>

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || uploading || title.trim() === '' || !typeId} testid="item-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
