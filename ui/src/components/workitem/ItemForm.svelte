<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import { linkFinder } from '../forms/linkTargets';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode, itemLookupName, workflowErrorMessage } from './itemLookups';
  import { projectImageUploader } from './uploadImage';
  import LabelInput from './LabelInput.svelte';
  import TechDebtInput from './TechDebtInput.svelte';
  import CustomFieldInputs from './CustomFieldInputs.svelte';
  import { customFieldAppliesTo, rememberCustomFields } from './customFields';
  import ParentSelect from './ParentSelect.svelte';
  import ReporterSelect from './ReporterSelect.svelte';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import { offeredReleases } from '../release/releases';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type {
    CustomField,
    DebtRating,
    CustomFieldValue,
    ItemAssignee,
    ItemLookupKind,
    ItemLookups,
    ItemTemplate,
    WorkItem,
  } from '../../types/workitem';

  interface Props {
    /** the status a new item starts with, the first one offered when empty */
    initialStatusId?: string;
    /** the sprint a new item starts in, empty to leave it to its parent */
    initialSprintId?: string;
    /** the parent a new child starts under */
    initialParent?: WorkItem | null;
    /** the title and description (HTML) a new item starts with */
    initialTitle?: string;
    initialDescription?: string;
    /** where the item is created, the project's items by default */
    submitPath?: string;
    /** the item in what the server answers with, which is the item itself by default */
    itemOf?: (data: any) => WorkItem;
    lookups: ItemLookups;
    users: ItemAssignee[];
    releases?: Release[];
    sprints?: Sprint[];
    projectPrefix: string;
    toggleClose: () => void;
    handleSaved: (item: WorkItem, response?: any) => void;
    /** after an item is saved with the form kept open for the next, which is offered when this is given */
    onAnother?: (item: WorkItem) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    initialStatusId = '',
    initialSprintId = '',
    initialParent = null,
    initialTitle = '',
    initialDescription = '',
    submitPath = '/items',
    itemOf = (data: any) => data,
    lookups,
    users,
    releases = [],
    sprints = [],
    projectPrefix,
    toggleClose,
    handleSaved,
    onAnother,
    xfetch,
    notifications,
  }: Props = $props();

  const editorModule = import('../forms/RichTextEditor.svelte');
  // hidden entries are only for what already uses them
  const offered = (kind: ItemLookupKind) => lookups[kind].filter(entry => !entry.hidden);
  const types = untrack(() => offered('types'));
  const statuses = untrack(() => offered('statuses'));
  const priorities = untrack(() => offered('priorities'));

  let title = $state(untrack(() => initialTitle));
  // a new item starts as a story, or the first standard type when stories aren't offered
  const startParent = untrack(() => initialParent);
  // a child starts one level under its parent
  const startLevel = untrack(
    () => (lookups.types.find(entry => entry.id === startParent?.typeId)?.hierarchyLevel ?? 0) + 1,
  );
  const standard = types.filter(entry => entry.hierarchyLevel === startLevel);
  const defaultType = standard.find(entry => entry.isGlobal && entry.key === 'story') ?? standard[0] ?? types[0];
  let typeId = $state(defaultType?.id ?? '');
  let statusId = $state(untrack(() => initialStatusId) || (statuses[0]?.id ?? ''));
  // until chosen, a requirement starts as a draft, an incident as investigating and other items in the first status
  let statusChosen = $state(!!untrack(() => initialStatusId));
  let priorityId = $state('');
  let parent = $state.raw<WorkItem | null>(startParent);
  let storyPoints = $state('');
  let originalEstimate = $state('');
  let techDebt = $state(false);
  let debtImpact = $state<DebtRating>('');
  let debtEffort = $state<DebtRating>('');
  let startDate = $state('');
  let endDate = $state('');
  let externalReferenceId = $state('');
  let externalReferenceLink = $state('');
  let assigneeIds = $state<string[]>([]);
  let description = $state(untrack(() => initialDescription));
  let saving = $state(false);
  let createAnother = $state(false);
  // counts the items made here, so that the description editor can start over
  let created = $state(0);
  let labels = $state<string[]>([]);
  let labelSuggestions = $state<string[]>([]);
  // the project's custom fields, and the values given to the new item
  let allCustomFields = $state<CustomField[]>([]);
  let customValues = $state<Record<string, CustomFieldValue>>({});
  // a new item is reported by whoever creates it unless they say otherwise
  let reporter = $state<{ id: string; name: string } | null>({ id: $user.id, name: $user.name });
  let uploading = $state(false);
  // null until chosen, so that a new item can take its parent's release
  let chosenRelease = $state<string | null>(null);
  const releaseChoices = untrack(() => offeredReleases(releases, undefined));
  let chosenSprint = $state<string | null>(untrack(() => initialSprintId) || null);
  // completed sprints take nothing new
  const sprintChoices = untrack(() => sprints.filter(sprint => sprint.state !== 'completed'));

  const uploadImage = projectImageUploader(
    untrack(() => xfetch),
    untrack(() => notifications),
    untrack(() => projectPrefix),
  );

  let focusInput: any;

  // what a new item can start from, listed when there are any
  let templates = $state<ItemTemplate[]>([]);
  let templateId = $state('');
  // the editor starts again with the description a template gives
  let startingDescription = $state(untrack(() => initialDescription));
  const template = $derived(templates.find(entry => entry.id === templateId));

  const levelOf = (id: string) => lookups.types.find(entry => entry.id === id)?.hierarchyLevel ?? 1;
  const level = $derived(levelOf(typeId));
  // a field limited to some item types is only asked for items of those
  const customFields = $derived(allCustomFields.filter(field => customFieldAppliesTo(field, typeId)));
  // what was typed for a field the chosen type doesn't have is left out
  const customValuesSent = $derived(
    Object.fromEntries(Object.entries(customValues).filter(([id]) => customFields.some(field => field.id === id))),
  );

  // what the server will give a new item left alone: its parent's release and sprint, if those are still open
  const chosenParent = $derived(level > 0 ? parent : null);
  const inherited = (choices: { id: string }[], id: string | null | undefined) =>
    choices.find(choice => choice.id === id)?.id ?? '';
  const releaseId = $derived(chosenRelease ?? inherited(releaseChoices, chosenParent?.releaseId));
  const sprintId = $derived(chosenSprint ?? inherited(sprintChoices, chosenParent?.sprintId));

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

  function getCustomFields() {
    xfetch(`${projectPrefix}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        allCustomFields = Array.isArray(result.data) ? result.data : [];
        rememberCustomFields(allCustomFields);
      })
      .catch(() => {
        // an item can be made without them
      });
  }

  function getTemplates() {
    xfetch(`${projectPrefix}/item-templates`)
      .then(res => res.json())
      .then(result => {
        templates = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => {
        // an item can be made without one
      });
  }

  // a parent only fits the level it was chosen for
  function handleTypeChange() {
    parent = null;
    if (!statusChosen) {
      const chosen = types.find(entry => entry.id === typeId);
      const start = chosen?.isRequirement ? 'draft' : chosen?.isIncident ? 'investigating' : '';
      const first = start ? statuses.find(entry => entry.isGlobal && entry.key === start) : undefined;
      statusId = (first ?? statuses[0])?.id ?? '';
    }
  }

  // fills in what the template holds, leaving the fields it says nothing of as they are
  function applyTemplate(id: string) {
    const previous = template;
    templateId = id;
    const chosen = templates.find(entry => entry.id === id);
    if (!chosen) {
      return;
    }

    // a prefix of the template chosen before gives way to this one
    const typed = previous && title.startsWith(previous.titlePrefix) ? title.slice(previous.titlePrefix.length) : title;
    title = chosen.titlePrefix + typed;
    if (chosen.typeId && types.some(entry => entry.id === chosen.typeId) && chosen.typeId !== typeId) {
      typeId = chosen.typeId;
      handleTypeChange();
    }
    if (chosen.priorityId && priorities.some(entry => entry.id === chosen.priorityId)) {
      priorityId = chosen.priorityId;
    }
    if (chosen.storyPoints) {
      storyPoints = chosen.storyPoints;
    }
    if (chosen.labels.length) {
      const known = new Set(labels.map(label => label.toLowerCase()));
      labels = [...labels, ...chosen.labels.filter(label => !known.has(label.toLowerCase()))];
    }
    // values of fields the project no longer has would only be refused
    const known = new Set(customFields.map(field => field.id));
    const preset = Object.entries(chosen.customFields ?? {}).filter(([id]) => known.has(id));
    if (preset.length) {
      customValues = { ...customValues, ...Object.fromEntries(preset) };
    }
    if (chosen.description) {
      description = chosen.description;
      startingDescription = chosen.description;
      created++;
    }
    focusInput?.focus();
  }

  const errors: Record<string, () => string> = {
    ITEM_DATES_INVALID: () => $LL.workItemDatesInvalid(),
    ITEM_LINK_INVALID: () => $LL.workItemLinkUrlInvalid(),
    ITEM_PARENT_INVALID: () => $LL.workItemParentInvalid(),
    ITEM_CHILDREN_INVALID: () => $LL.workItemChildrenInvalid(),
    ITEM_ASSIGNEE_INVALID: () => $LL.workItemAssigneeInvalid(),
    ITEM_LABEL_INVALID: () => $LL.workItemLabelInvalid(),
    ITEM_REPORTER_INVALID: () => $LL.workItemReporterInvalid(),
    RELEASE_RELEASED: () => $LL.releaseReleasedError(),
    SPRINT_COMPLETED: () => $LL.sprintClosedError(),
    REQUEST_TOO_LARGE: () => $LL.workItemTooLarge(),
  };

  // keeps what usually stays the same between items, such as the type, status and parent
  function startAnother() {
    title = '';
    description = '';
    startingDescription = '';
    templateId = '';
    storyPoints = '';
    originalEstimate = '';
    techDebt = false;
    debtImpact = '';
    debtEffort = '';
    startDate = '';
    endDate = '';
    externalReferenceId = '';
    externalReferenceLink = '';
    customValues = {};
    saving = false;
    created++;
    focusInput?.focus();
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    const body = {
      title,
      typeId,
      statusId,
      priorityId,
      parentId: chosenParent?.id ?? '',
      description,
      storyPoints,
      originalEstimateHours: originalEstimate === '' ? 0 : Number(originalEstimate),
      ...(techDebt ? { techDebt, debtImpact, debtEffort } : {}),
      startDate,
      endDate,
      externalReferenceId,
      externalReferenceLink,
      assigneeIds: $state.snapshot(assigneeIds),
      labels: $state.snapshot(labels),
      reporterId: reporter?.id ?? '',
      ...(Object.keys(customValuesSent).length ? { customFields: $state.snapshot(customValuesSent) } : {}),
      ...(templateId ? { templateId } : {}),
      // left out, the server keeps or inherits it
      ...(chosenRelease === null ? {} : { releaseId: chosenRelease }),
      ...(chosenSprint === null ? {} : { sprintId: chosenSprint }),
    };

    xfetch(`${projectPrefix}${submitPath}`, { method: 'POST', body })
      .then(res => res.json())
      .then(result => {
        const item = itemOf(result.data);
        notifications.success($LL.workItemSaved());
        if (onAnother && createAnother) {
          onAnother(item);
          startAnother();
        } else {
          handleSaved(item, result.data);
        }
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        const message = errors[code];
        notifications.danger(message ? message() : workflowErrorMessage(code, $LL) || $LL.workItemSaveError());
      });
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => {
    getLabels();
    getCustomFields();
    getTemplates();
    focusInput?.focus();
  });

  const featureOn = useProjectFeatures();
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemCreate()} widthClasses="md:w-11/12 xl:w-5/6 2xl:max-w-7xl">
  <form onsubmit={onSubmit} name="workItem">
    <h2 class="mb-4 pe-10 text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.workItemCreate()}</h2>
    <!-- as on an item's own page: what takes room on the left, the short fields on the right -->
    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div class="min-w-0 space-y-4">
    {#if templates.length}
      <div>
        <label class={labelClass} for="itemTemplate">{$LL.workItemTemplate()}</label>
        <SelectInput
          value={templateId}
          id="itemTemplate"
          onchange={(event: Event) => applyTemplate((event.target as HTMLSelectElement).value)}
          data-testid="item-template"
        >
          <option value="">{$LL.workItemTemplateNone()}</option>
          {#each templates as entry (entry.id)}
            <option value={entry.id}>{entry.name}</option>
          {/each}
        </SelectInput>
        {#if template?.subItems.length}
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="item-template-sub-items">
            {$LL.workItemTemplateSubItems({ count: template.subItems.length })}
          </p>
        {/if}
      </div>
    {/if}

    <div>
      <label class={labelClass} for="itemTitle">{$LL.workItemTitle()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="itemTitle" maxlength={255} required />
    </div>

    <div>
      <div class={labelClass}>{$LL.description()}</div>
      <!-- loaded when first needed, so that reading items doesn't download the editor -->
      {#await editorModule}
        <div class="min-h-40"></div>
      {:then { default: RichTextEditor }}
        <!-- starts over for the next item when another is created -->
        {#key created}
          <RichTextEditor
            people={users.filter(person => person.id !== $user.id)}
            content={startingDescription}
            label={$LL.description()}
            id="itemDescription"
            onChange={(html: string) => (description = html)}
            {uploadImage}
            findLinks={linkFinder(xfetch)}
            onBusy={(busy: boolean) => (uploading = busy)}
          />
        {/key}
      {/await}
    </div>

      </div>
      <div class="min-w-0 space-y-4">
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
        <SelectInput bind:value={statusId} id="itemStatus" onchange={() => (statusChosen = true)}>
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
          <ParentSelect
            id="itemParent"
            selected={parent}
            level={level - 1}
            {projectPrefix}
            onSelect={chosen => (parent = chosen)}
            {xfetch}
            {notifications}
          />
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
      {#if featureOn('timeTracking')}
      <div>
        <label class={labelClass} for="itemOriginalEstimate">{$LL.workItemOriginalEstimateHours()}</label>
        <TextInput
          bind:value={originalEstimate}
          id="itemOriginalEstimate"
          type="number"
          min="0"
          max="1000"
          step="0.25"
        />
      </div>
      {/if}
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
      <TechDebtInput bind:techDebt bind:impact={debtImpact} bind:effort={debtEffort} />
      {#if customFields.length}
        <CustomFieldInputs fields={customFields} values={customValues} people={users} onChange={next => (customValues = next)} />
      {/if}
    <fieldset>
      <legend class={labelClass}>{$LL.workItemAssignees()}</legend>
      <div class="flex max-h-40 flex-wrap gap-x-4 gap-y-2 overflow-y-auto text-gray-800 dark:text-gray-200">
        {#each users as assignee (assignee.id)}
          <label class="flex items-center gap-2">
            <input type="checkbox" value={assignee.id} bind:group={assigneeIds} />
            {assignee.name}
          </label>
        {/each}
      </div>
    </fieldset>

      </div>
    </div>

    <!-- stays in view while the fields scroll -->
    <div class="sticky bottom-0 z-10 mt-4 flex items-center justify-end gap-2 bg-white py-3 dark:bg-gray-800">
      {#if onAnother}
        <label class="me-2 flex items-center gap-2 text-gray-800 dark:text-gray-200">
          <input type="checkbox" bind:checked={createAnother} data-testid="item-create-another" />
          {$LL.workItemCreateAnother()}
        </label>
      {/if}
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || uploading || title.trim() === '' || !typeId} testid="item-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
