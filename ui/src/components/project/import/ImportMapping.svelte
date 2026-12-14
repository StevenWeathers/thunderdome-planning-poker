<script lang="ts">
  import { onMount } from 'svelte';

  import SolidButton from '../../global/SolidButton.svelte';
  import HollowButton from '../../global/HollowButton.svelte';
  import SelectInput from '../../forms/SelectInput.svelte';
  import { itemLookupName } from '../../workitem/itemLookups';
  import { formatFileSize } from '../../workitem/fileSize';
  import { AppConfig } from '../../../config';
  import { importErrorMessage } from './importErrors';
  import LL, { locale } from '../../../i18n/i18n-svelte';

  import type { ApiClient } from '../../../types/apiclient';
  import type { NotificationService } from '../../../types/notifications';
  import type { ItemLookup, ItemLookupKind } from '../../../types/workitem';
  import {
    personKey,
    type ImportCount,
    type ImportGroupCount,
    type ImportMapping,
    type ImportMappingOptions,
    type ImportPreview,
    type ProjectImport,
  } from '../../../types/projectimport';

  interface Props {
    projectId: string;
    /** an import whose issues are read */
    projectImport: ProjectImport;
    /** whether the import may be run, which needs the project's owner to be subscribed */
    canRun?: boolean;
    /** called when the import has been started */
    onrun: () => void;
    oncancel: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, projectImport, canRun = true, onrun, oncancel, xfetch, notifications }: Props = $props();

  let options = $state<ImportMappingOptions | null>(null);
  let mapping = $state<ImportMapping>({
    types: {},
    statuses: {},
    priorities: {},
    people: {},
    fields: {},
    includeAttachments: false,
    includeArchived: false,
  });
  // what saving the choices says importing would do, until a choice is changed
  let preview = $state<ImportPreview | null>(null);
  let working = $state(false);

  const summary = $derived(projectImport.summary!);
  // files can be copied where the server keeps them outside the database, and when the issues have any
  const canCopyFiles = $derived(
    Boolean(AppConfig.FeatureProjectAttachments) && ((summary.attachments ?? 0) > 0 || (summary.pictures ?? 0) > 0),
  );
  // an import read before sprints and releases were, has neither
  const sprints = $derived(summary.sprints ?? []);
  const releases = $derived(summary.releases ?? []);
  const base = $derived(`/api/projects/${projectId}/imports/${projectImport.id}`);
  const archived = $derived(summary.archived ?? 0);
  // a status that only archived issues have needs no match when they are left out
  const statuses = $derived(summary.statuses.filter(s => mapping.includeArchived || !s.archivedOnly));
  // every type and status the issues use needs an entry before the choices can be saved
  const complete = $derived(
    summary.types.every(t => mapping.types[t.name]) && statuses.every(s => mapping.statuses[s.name]),
  );

  // an entry can be made for a name the project has none for, and a type only where it isn't an epic or sub-task
  const creatableType = (type: ImportCount) => !type.isSubTask && type.name.trim().toLowerCase() !== 'epic';
  const taken = (entries: ItemLookup[], kind: ItemLookupKind, label: string) =>
    entries.some(entry => [entry.name, name(entry, kind)].some(n => n.trim().toLowerCase() === label.trim().toLowerCase()));

  // what a sprint or release of Jira is called here, which is where it stands
  const stateNames: Record<string, () => string> = {
    closed: () => $LL.projectImportStateCompleted(),
    active: () => $LL.projectImportStateRunning(),
    future: () => $LL.projectImportStatePlanned(),
    released: () => $LL.projectImportStateReleased(),
    upcoming: () => $LL.projectImportStateUpcoming(),
  };
  const groupList = (groups: ImportGroupCount[]) =>
    groups
      .map(g => $LL.projectImportGroupEntry({ name: g.name, state: (stateNames[g.state] ?? (() => g.state))(), count: g.count }))
      .join(', ');

  const fail = async (error: unknown) => notifications.danger(await importErrorMessage(error, $LL));
  const name = (entry: ItemLookup, kind: ItemLookupKind) => itemLookupName(entry, kind, $LL);

  function choose() {
    preview = null;
  }

  function load() {
    xfetch(`${base}/mapping`)
      .then(res => res.json())
      .then(result => {
        options = result.data as ImportMappingOptions;
        const chosen = options.saved ?? options.suggested;
        mapping = {
          types: { ...chosen.types },
          statuses: { ...chosen.statuses },
          priorities: { ...chosen.priorities },
          people: { ...chosen.people },
          fields: { ...chosen.fields },
          // chosen before, or on where there are files to copy
          includeAttachments: canCopyFiles ? (options.saved?.includeAttachments ?? true) : false,
          // nothing is left out unless it is asked for
          includeArchived: archived > 0 ? (options.saved?.includeArchived ?? true) : false,
        };
      })
      .catch(fail);
  }

  function save() {
    working = true;
    xfetch(`${base}/mapping`, { method: 'PUT', body: mapping })
      .then(res => res.json())
      .then(result => (preview = result.data as ImportPreview))
      .catch(fail)
      .finally(() => (working = false));
  }

  function run() {
    working = true;
    xfetch(`${base}/run`, { method: 'POST' })
      .then(() => onrun())
      .catch(fail)
      .finally(() => (working = false));
  }

  onMount(load);

  const findingMessages: Record<string, (count: number) => string> = {
    TITLE_CUT: count => $LL.projectImportFindingTitleCut({ count }),
    STORY_POINTS_DROPPED: count => $LL.projectImportFindingPointsDropped({ count }),
    LABELS_DROPPED: count => $LL.projectImportFindingLabelsDropped({ count }),
    LABEL_CUT: count => $LL.projectImportFindingLabelCut({ count }),
    PARENT_NOT_IN_IMPORT: count => $LL.projectImportFindingParentMissing({ count }),
    HIERARCHY_TOO_DEEP: count => $LL.projectImportFindingTooDeep({ count }),
    LINK_CONVERTED: count => $LL.projectImportFindingLinkConverted({ count }),
    LINK_NOT_IN_IMPORT: count => $LL.projectImportFindingLinkMissing({ count }),
    RELEASES_DROPPED: count => $LL.projectImportFindingReleasesDropped({ count }),
    SPRINTS_NOT_STARTED: count => $LL.projectImportFindingSprintsNotStarted({ count }),
    COMMENTS_RESTRICTED: count => $LL.projectImportFindingCommentsRestricted({ count }),
    COMMENTS_OVER: count => $LL.projectImportFindingCommentsOver({ count }),
    COMMENTS_MISSING: count => $LL.projectImportFindingCommentsMissing({ count }),
    CHECKLIST_CUT: count => $LL.projectImportFindingChecklistCut({ count }),
    CHECKLIST_OVER: count => $LL.projectImportFindingChecklistOver({ count }),
    WEB_LINKS_OVER: count => $LL.projectImportFindingWebLinksOver({ count }),
    FILES_LINKED: count => $LL.projectImportFindingFilesLinked({ count }),
    CUSTOM_FIELDS_DROPPED: count => $LL.projectImportFindingCustomFields({ count }),
  };
</script>

<div class="space-y-6" data-testid="import-mapping">
  <div>
    <h2 class="text-2xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportMappingTitle()}</h2>
    <p class="text-gray-700 dark:text-gray-300">
      {$LL.projectImportMappingIntro({ count: summary.total, project: projectImport.containerKey })}
    </p>
    {#if summary.truncated}
      <p class="text-amber-700 dark:text-amber-400" data-testid="import-truncated">
        {$LL.projectImportTruncated({ count: summary.total })}
      </p>
    {/if}
  </div>

  {#if options}
    <section>
      <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportTypes()}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 mt-2">
        {#each summary.types as type (type.name)}
          <label class="flex flex-col gap-1 text-gray-700 dark:text-gray-300">
            <span>{type.name} <span class="text-sm">({$LL.projectImportIssues({ count: type.count })})</span></span>
            <SelectInput bind:value={mapping.types[type.name]} onchange={choose} data-testid="map-type-{type.name}">
              <option value="">{$LL.projectImportChoose()}</option>
              {#each options.types as entry (entry.id)}
                <option value={entry.id}>{name(entry, 'types')}</option>
              {/each}
              {#if options.canCreate && creatableType(type) && !taken(options.types, 'types', type.name)}
                <option value="create">{$LL.projectImportCreateType({ name: type.name })}</option>
              {/if}
            </SelectInput>
          </label>
        {/each}
      </div>
    </section>

    <section>
      <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportStatuses()}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 mt-2">
        {#each statuses as status (status.name)}
          <label class="flex flex-col gap-1 text-gray-700 dark:text-gray-300">
            <span>{status.name} <span class="text-sm">({$LL.projectImportIssues({ count: status.count })})</span></span>
            <SelectInput bind:value={mapping.statuses[status.name]} onchange={choose} data-testid="map-status-{status.name}">
              <option value="">{$LL.projectImportChoose()}</option>
              {#each options.statuses as entry (entry.id)}
                <option value={entry.id}>{name(entry, 'statuses')}</option>
              {/each}
              {#if options.canCreate && !taken(options.statuses, 'statuses', status.name)}
                <option value="create">{$LL.projectImportCreateStatus({ name: status.name })}</option>
              {/if}
            </SelectInput>
          </label>
        {/each}
      </div>
    </section>

    {#if summary.priorities.length > 0}
      <section>
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportPriorities()}</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 mt-2">
          {#each summary.priorities as priority (priority.name)}
            <label class="flex flex-col gap-1 text-gray-700 dark:text-gray-300">
              <span>
                {priority.name} <span class="text-sm">({$LL.projectImportIssues({ count: priority.count })})</span>
              </span>
              <SelectInput
                bind:value={mapping.priorities[priority.name]}
                onchange={choose}
                data-testid="map-priority-{priority.name}"
              >
                <option value="">{$LL.projectImportNoPriority()}</option>
                {#each options.priorities as entry (entry.id)}
                  <option value={entry.id}>{name(entry, 'priorities')}</option>
                {/each}
                {#if options.canCreate && !taken(options.priorities, 'priorities', priority.name)}
                  <option value="create">{$LL.projectImportCreatePriority({ name: priority.name })}</option>
                {/if}
              </SelectInput>
            </label>
          {/each}
        </div>
      </section>
    {/if}

    {#if summary.people.length > 0}
      <section>
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportPeople()}</h3>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectImportPeopleHint()}</p>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 mt-2">
          {#each summary.people as person (personKey(person))}
            <label class="flex flex-col gap-1 text-gray-700 dark:text-gray-300">
              <span>{person.name} <span class="text-sm">({$LL.projectImportIssues({ count: person.count })})</span></span>
              <SelectInput
                bind:value={mapping.people[personKey(person)]}
                onchange={choose}
                data-testid="map-person-{personKey(person)}"
              >
                <option value="">{$LL.projectImportKeepName()}</option>
                {#each options.users as candidate (candidate.id)}
                  <option value={candidate.id}>{candidate.name}</option>
                {/each}
              </SelectInput>
            </label>
          {/each}
        </div>
      </section>
    {/if}

    {#if (summary.fields ?? []).length > 0}
      <section data-testid="import-fields">
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportFields()}</h3>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectImportFieldsHint()}</p>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 mt-2">
          {#each summary.fields ?? [] as field (field.name)}
            <label class="flex flex-col gap-1 text-gray-700 dark:text-gray-300">
              <span>{field.name} <span class="text-sm">({$LL.projectImportIssues({ count: field.count })})</span></span>
              <SelectInput
                bind:value={mapping.fields![field.name]}
                onchange={choose}
                data-testid="map-field-{field.name}"
              >
                <option value="">{$LL.projectImportFieldSkip()}</option>
                {#each (options.fields ?? []).filter(own => own.type !== 'person') as own (own.id)}
                  <option value={own.id}>{own.name}</option>
                {/each}
                {#if options.canCreate && !(options.fields ?? []).some(own => own.name.trim().toLowerCase() === field.name.trim().toLowerCase())}
                  <option value="create">{$LL.projectImportFieldCreate({ name: field.name })}</option>
                {/if}
              </SelectInput>
            </label>
          {/each}
        </div>
      </section>
    {/if}

    {#if archived > 0}
      <section data-testid="import-archived">
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportArchived()}</h3>
        <label class="mt-1 flex items-start gap-2 text-gray-700 dark:text-gray-300">
          <input
            type="checkbox"
            class="mt-1"
            bind:checked={mapping.includeArchived}
            onchange={choose}
            data-testid="import-include-archived"
          />
          <span>{$LL.projectImportArchivedInclude({ count: archived })}</span>
        </label>
      </section>
    {/if}

    {#if canCopyFiles}
      <section data-testid="import-attachments">
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportAttachments()}</h3>
        <label class="mt-1 flex items-start gap-2 text-gray-700 dark:text-gray-300">
          <input
            type="checkbox"
            class="mt-1"
            bind:checked={mapping.includeAttachments}
            onchange={choose}
            data-testid="import-include-attachments"
          />
          <span>
            {#if (summary.attachments ?? 0) > 0}
              {$LL.projectImportAttachmentsCopy({
                count: summary.attachments ?? 0,
                size: formatFileSize(summary.attachmentBytes ?? 0, $locale),
              })}
            {:else}
              {$LL.projectImportPicturesCopy({ count: summary.pictures ?? 0 })}
            {/if}
          </span>
        </label>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectImportAttachmentsHint()}</p>
        {#if (summary.attachments ?? 0) > 0 && (summary.pictures ?? 0) > 0}
          <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="import-pictures-note">
            {$LL.projectImportPicturesNote({ count: summary.pictures ?? 0 })}
          </p>
        {/if}
      </section>
    {/if}

    {#if sprints.length + releases.length > 0}
      <section data-testid="import-groups">
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportSprintsReleases()}</h3>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectImportGroupHint()}</p>
        {#if sprints.length > 0}
          <p class="mt-1 text-gray-700 dark:text-gray-300">
            <span class="font-medium">{$LL.projectImportSprints()}:</span>
            {groupList(sprints)}
          </p>
        {/if}
        {#if releases.length > 0}
          <p class="mt-1 text-gray-700 dark:text-gray-300">
            <span class="font-medium">{$LL.projectImportReleases()}:</span>
            {groupList(releases)}
          </p>
        {/if}
      </section>
    {/if}

    {#if summary.findings.length > 0}
      <section data-testid="import-findings">
        <h3 class="text-xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportFindings()}</h3>
        <ul class="list-disc ps-5 text-gray-700 dark:text-gray-300">
          {#each summary.findings as finding (finding.code)}
            {#if findingMessages[finding.code]}
              <li>{findingMessages[finding.code](finding.count)}</li>
            {/if}
          {/each}
        </ul>
      </section>
    {/if}

    {#if preview}
      <section class="rounded-lg bg-gray-100 dark:bg-gray-900 p-4" data-testid="import-preview">
        <p class="font-medium text-gray-800 dark:text-gray-200">{$LL.projectImportPreviewCreate({ count: preview.create })}</p>
        {#if preview.parentDropped > 0}
          <p class="text-gray-700 dark:text-gray-300">
            {$LL.projectImportPreviewParents({ count: preview.parentDropped })}
          </p>
        {/if}
        {#if preview.newSprints + preview.newReleases > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-groups">
            {$LL.projectImportPreviewGroups({ sprints: preview.newSprints, releases: preview.newReleases })}
          </p>
        {/if}
        {#if preview.comments > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-comments">
            {$LL.projectImportPreviewComments({ count: preview.comments })}
          </p>
        {/if}
        {#if (preview.attachments ?? 0) > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-attachments">
            {$LL.projectImportPreviewAttachments({
              count: preview.attachments ?? 0,
              size: formatFileSize(preview.attachmentBytes ?? 0, $locale),
            })}
          </p>
        {/if}
        {#if (preview.pictures ?? 0) > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-pictures">
            {$LL.projectImportPreviewPictures({ count: preview.pictures ?? 0 })}
          </p>
        {/if}
        {#if (preview.attachmentsLeftOut ?? 0) > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-attachments-left-out">
            {$LL.projectImportPreviewAttachmentsLeftOut({ count: preview.attachmentsLeftOut ?? 0 })}
          </p>
        {/if}
        <p class="text-gray-700 dark:text-gray-300">
          {$LL.projectImportPreviewPeople({ matched: preview.peopleMatched, text: preview.peopleAsText })}
        </p>
        {#if (preview.newFields ?? 0) + (preview.fieldValuesDropped ?? 0) > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-fields">
            {$LL.projectImportPreviewFields({ made: preview.newFields ?? 0, dropped: preview.fieldValuesDropped ?? 0 })}
          </p>
        {/if}
        {#if preview.newTypes + preview.newStatuses + preview.newPriorities > 0}
          <p class="text-gray-700 dark:text-gray-300" data-testid="import-preview-made">
            {$LL.projectImportPreviewMade({
              types: preview.newTypes,
              statuses: preview.newStatuses,
              priorities: preview.newPriorities,
            })}
          </p>
        {/if}
      </section>
    {/if}

    <div class="flex flex-wrap justify-between gap-2">
      <HollowButton color="red" onClick={oncancel} testid="import-cancel">{$LL.projectImportCancel()}</HollowButton>
      <div class="flex flex-wrap gap-2">
        <HollowButton onClick={save} disabled={!complete || working} testid="import-preview-button">
          {$LL.projectImportPreview()}
        </HollowButton>
        <SolidButton onClick={run} disabled={!preview || working || !canRun} testid="import-run">
          {$LL.projectImportRun({ count: preview?.create ?? summary.total - (mapping.includeArchived ? 0 : archived) })}
        </SolidButton>
      </div>
    </div>
    {#if !preview}
      <p class="text-end text-sm text-gray-600 dark:text-gray-400">{$LL.projectImportNeedsPreview()}</p>
    {/if}
  {/if}
</div>
