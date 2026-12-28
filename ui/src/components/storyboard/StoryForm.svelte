<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import StoryColorSelector from './StoryColorSelector.svelte';
  import CreateRiskFromItem from '../risk/CreateRiskFromItem.svelte';
  import { Archive, Link, Trash2 } from '@lucide/svelte';
  import { onMount, untrack } from 'svelte';
  import { sanitizeStoryboardPoints, storyboardPointsMaxLength } from './storyPoints';

  import type { NotificationService } from '../../types/notifications';
  import type { UserDisplay } from '../../types/user';
  import type { StoryboardStory, StoryboardUser } from '../../types/storyboard';
  import SelectInput from '../forms/SelectInput.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import IssueLinks from '../integration/IssueLinks.svelte';
  import SessionWorkItemForm from '../integration/SessionWorkItemForm.svelte';
  import { htmlToText } from '../integration/htmlToText';
  import { useIssueLinks } from '../integration/issueLinks';
  import { useReleases } from './releases';
  import { useStoryData } from './storyData';
  import StoryComments from './StoryComments.svelte';
  import { useWorkshop } from './workshop.svelte';
  import { storyTemplateHtml, useStoryTemplate } from './storyTemplate';
  import StoryPeople from './StoryPeople.svelte';
  import StoryLabels from './StoryLabels.svelte';
  import StoryCriteria from './StoryCriteria.svelte';
  import StoryNotes from './StoryNotes.svelte';
  import StoryDependencies from './StoryDependencies.svelte';
  import ItemAttachments from '../workitem/ItemAttachments.svelte';
  import SessionLinks from '../session/SessionLinks.svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import { AppConfig, appRoutes } from '../../config';
  import type { ItemLookup } from '../../types/workitem';

  interface Props {
    toggleStoryForm?: any;
    sendSocketEvent?: any;
    notifications: NotificationService;
    story?: StoryboardStory;
    colorLegend?: any;
    users?: StoryboardUser[];
    /** values of the storyboard's point scale, empty for free text points */
    pointValues?: string[];
    /** the project the storyboard belongs to, whose statuses are offered instead of the defaults */
    projectId?: string;
    /** scroll to the discussion when the form opens */
    showDiscussion?: boolean;
  }

  let {
    toggleStoryForm = () => {},
    sendSocketEvent = () => {},
    notifications,
    story = { id: '' } as StoryboardStory,
    colorLegend = [],
    users = [],
    pointValues = [],
    projectId = '',
    showDiscussion = false,
  }: Props = $props();

  const viewOnly = useViewOnly();
  const workshop = useWorkshop();
  const storyTemplate = useStoryTemplate();

  // lets the others see that the story is open here, which they are told again when someone joins
  const announceEditing = (editing: boolean) => {
    if (story.id) {
      sendSocketEvent('editing_story', JSON.stringify({ storyId: story.id, editing }));
    }
  };
  onMount(() => {
    announceEditing(true);

    return () => announceEditing(false);
  });
  let seenJoins = untrack(() => workshop.joined);
  $effect(() => {
    const joins = workshop.joined;
    if (joins !== seenJoins) {
      seenJoins = joins;
      untrack(() => announceEditing(true));
    }
  });

  // the editor only reads its content when it starts, so the template restarts it
  let editorContent = $state(untrack(() => story.content));
  let editorVersion = $state(0);
  const isBlank = $derived(htmlToText(story.content ?? '').trim() === '' && !(story.content ?? '').includes('<img'));

  const applyStoryTemplate = () => {
    const html = storyTemplateHtml(
      $LL.storyboardTemplateAsA(),
      $LL.storyboardTemplateIWant(),
      $LL.storyboardTemplateSoThat(),
      storyTemplate.personaFor(story.id),
    );
    editorContent = html;
    editorVersion++;
    updateContent(html);
  };
  // a board can have new stories start from the template
  onMount(() => {
    if (storyTemplate.enabled() && story.id && isBlank && !viewOnly()) {
      applyStoryTemplate();
    }
  });

  const isAbsolute = new RegExp('^([a-z]+://|//)', 'i');

  let showDeleteConfirm = $state(false);
  let discussionElement: HTMLElement;
  let focusInput: any = $state();
  let storyPoints = $state('');
  let selectedStoryColor = $state('');

  // keeps points set before the scale was chosen or changed selectable, so they aren't silently lost
  const pointOptions = $derived(
    storyPoints === '' || pointValues.includes(storyPoints) ? pointValues : [storyPoints, ...pointValues],
  );

  $effect(() => {
    selectedStoryColor = story.color;
  });

  const userMap: Map<string, UserDisplay> = $derived(
    users.reduce((prev, usr) => {
      prev.set(usr.id, {
        id: usr.id,
        name: usr.name,
        avatar: usr.avatar,
        gravatarHash: usr.gravatarHash,
        pictureUrl: '',
      });
      return prev;
    }, new Map<string, UserDisplay>()),
  );

  function handleStoryDelete() {
    sendSocketEvent('delete_story', story.id);
    toggleStoryForm();
  }

  function handleStoryArchive() {
    sendSocketEvent('archive_stories', JSON.stringify({ storyIds: [story.id] }));
    toggleStoryForm();
  }

  const menuActions = $derived([
    {
      label: $LL.storyboardArchiveStory(),
      icon: Archive,
      onclick: handleStoryArchive,
      testId: 'story-archive',
    },
    {
      label: $LL.storyboardStoryDelete(),
      icon: Trash2,
      onclick: () => (showDeleteConfirm = true),
      testId: 'story-delete',
      className: 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-gray-700',
    },
  ]);

  // the statuses of the project the storyboard belongs to, none when it has no single project or it can't be read
  let projectStatuses: ItemLookup[] = $state([]);

  const defaultStatusOptions = $derived([
    { value: 'todo', label: $LL.workItemStatusToDo() },
    { value: 'in_progress', label: $LL.workItemStatusInProgress() },
    { value: 'done', label: $LL.workItemStatusDone() },
  ]);

  const usesProjectStatuses = $derived(projectStatuses.length > 0);
  const defaultStatusLabel = $derived(
    defaultStatusOptions.find(option => option.value === story.status)?.label ?? defaultStatusOptions[0].label,
  );
  // the project status is the value, or '' while the story has one of the defaults
  const selectedStatus = $derived(usesProjectStatuses ? (story.status_id ?? '') : (story.status ?? 'todo'));
  const statusOptions = $derived.by(() => {
    if (!usesProjectStatuses) {
      return defaultStatusOptions;
    }
    const options = projectStatuses.map(entry => ({
      value: entry.id,
      label: itemLookupName(entry, 'statuses', $LL),
    }));
    // keeps the status the story has selectable when the project no longer offers it
    return options.some(option => option.value === selectedStatus)
      ? options
      : [{ value: selectedStatus, label: defaultStatusLabel }, ...options];
  });

  const updateStatus = (evt: Event) => {
    const value = (evt.target as HTMLSelectElement).value;
    sendSocketEvent(
      'update_story_status',
      JSON.stringify(
        usesProjectStatuses ? { storyId: story.id, statusId: value } : { storyId: story.id, status: value },
      ),
    );
  };

  const releases = useReleases();

  const updateRelease = (evt: Event) => {
    sendSocketEvent(
      'assign_story_release',
      JSON.stringify({ storyId: story.id, releaseId: (evt.target as HTMLSelectElement).value }),
    );
  };

  const issueLinks = useIssueLinks();
  const storyData = useStoryData();
  const attachmentsAvailable = AppConfig.FeatureStoryboardAttachments === true;
  const linksEnabled = AppConfig.FeatureWiki || AppConfig.FeatureDiagram || AppConfig.FeatureSketchboard;
  // kept while it is the same story, so that edits to it don't read the links anew
  const linksPath = $derived(`/api/storyboards/${storyData.storyboardId}/stories/${story.id}`);

  // the link opens the board with this story open, for sharing it with someone on the board
  function copyStoryLink() {
    const link = `${window.location.origin}${appRoutes.storyboard}/${storyData.storyboardId}?story=${story.id}`;
    navigator.clipboard
      ?.writeText(link)
      .then(() => notifications.success($LL.storyboardStoryLinkCopied()))
      .catch(() => notifications.danger($LL.storyboardStoryLinkCopyFailed()));
  }

  onMount(() => {
    if (!projectId || !AppConfig.FeatureProject || !issueLinks) {
      return;
    }
    issueLinks
      .xfetch(`/api/projects/${projectId}/item-options`)
      .then(res => res.json())
      .then(result => {
        projectStatuses = ((result.data?.statuses ?? []) as ItemLookup[])
          .filter(entry => !entry.hidden)
          .sort((a, b) => a.sortOrder - b.sortOrder);
      })
      // the default statuses are still there to choose from, as not everyone on a storyboard can open its project
      .catch(() => {});
  });

  const changeColor = (color: string) => () => {
    sendSocketEvent(
      'update_story_color',
      JSON.stringify({
        storyId: story.id,
        color,
      }),
    );
  };

  const updateName = (evt: Event) => {
    const name = (evt.target as HTMLInputElement).value;
    sendSocketEvent(
      'update_story_name',
      JSON.stringify({
        storyId: story.id,
        name,
      }),
    );
  };

  const updateContent = (content?: string) => {
    const contentToSend = content ?? story.content;
    sendSocketEvent(
      'update_story_content',
      JSON.stringify({
        storyId: story.id,
        content: contentToSend,
      }),
    );
  };

  const updatePoints = (evt: Event) => {
    const points = sanitizeStoryboardPoints((evt.target as HTMLInputElement).value);
    storyPoints = points;
    sendSocketEvent(
      'update_story_points',
      JSON.stringify({
        storyId: story.id,
        points,
      }),
    );
  };

  const updateLink = (evt: Event) => {
    const link = (evt.target as HTMLInputElement).value;
    if (link !== '' && !isAbsolute.test(link)) {
      notifications.danger($LL.storyboardStoryLinkAbsoluteError());
      return;
    }

    sendSocketEvent(
      'update_story_link',
      JSON.stringify({
        storyId: story.id,
        link,
      }),
    );
  };

  onMount(() => {
    focusInput?.focus();
    if (showDiscussion) {
      discussionElement.scrollIntoView({ block: 'start' });
    }
  });

  $effect(() => {
    if (story?.points !== undefined) {
      storyPoints = sanitizeStoryboardPoints(story.points);
    }
  });
</script>

<Modal closeModal={toggleStoryForm} widthClasses="w-full md:w-11/12 max-w-screen-2xl" ariaLabel={$LL.modalStoryboardStory()}>
  <div class="flex flex-col pt-6 h-[calc(100dvh-8rem)]">
    <!-- one scrolling area, with the details beside the description on large screens and below it on small ones -->
    <div class="flex-1 min-h-0 overflow-y-auto overscroll-contain dark:[color-scheme:dark] pt-4 px-1 pb-1">
      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_22rem] lg:grid-rows-[auto_1fr]">
        <div class="story-description">
          <div class="mb-6">
            <label for="storyName" class="sr-only">{$LL.storyboardStoryName()}</label>
            <div class="flex items-center gap-2">
              <div class="flex-1">
                <TextInput
                  id="storyName"
                  disabled={viewOnly()}
                  onchange={updateName}
                  value={story.name}
                  placeholder={$LL.storyboardStoryNamePlaceholder()}
                  name="storyName"
                  bind:this={focusInput}
                />
              </div>
              {#if story.id}
                <button
                  type="button"
                  class="shrink-0 rounded-lg border border-gray-300 p-2 text-gray-600 hover:bg-gray-100 dark:border-gray-600 dark:text-gray-300 dark:hover:bg-gray-700"
                  onclick={copyStoryLink}
                  data-testid="story-copy-link"
                  title={$LL.storyboardStoryCopyLink()}
                  aria-label={$LL.storyboardStoryCopyLink()}
                >
                  <Link class="h-5 w-5" aria-hidden="true" />
                </button>
              {/if}
            </div>
          </div>
          <label for="storyDescription" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
            {$LL.storyboardStoryDescription()}
          </label>
          {#if viewOnly()}
            <div
              class="border border-gray-300 dark:border-gray-600 rounded-lg overflow-hidden bg-white dark:bg-gray-900"
            >
              <!-- sanitized by the server before it is stored -->
              <div id="storyDescription" class="unreset p-3 text-gray-800 dark:text-gray-100" data-testid="story-description-view">
                {@html story.content}
              </div>
            </div>
          {:else}
            {#if isBlank}
              <button
                type="button"
                class="mb-2 text-sm text-blue-600 dark:text-cyan-400 hover:underline"
                onclick={applyStoryTemplate}
                data-testid="story-template-use"
              >
                {$LL.storyboardTemplateUse()}
              </button>
            {/if}
            {#key editorVersion}
              <RichTextEditor
                content={editorContent}
                label={$LL.storyboardStoryDescriptionPlaceholder()}
                id="storyDescription"
                onChange={(c: string) => {
                  updateContent(c);
                }}
              />
            {/key}
          {/if}
        </div>

        <aside
          class="flex flex-col gap-5 self-start rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30
            lg:col-start-2 lg:row-start-1 lg:row-span-2 lg:sticky lg:top-0 lg:max-h-[calc(100dvh-16rem)] lg:overflow-y-auto"
          aria-label={$LL.storyboardStoryDetails()}
        >
          {#if !viewOnly()}
            <div class="flex justify-end -mb-2">
              <ActionsMenu ariaLabel={$LL.actions()} testId="story-actions" actions={menuActions} minWidthClass="min-w-48" iconSize="large" />
            </div>
          {/if}
          <div class="flex justify-end empty:hidden">
            <CreateRiskFromItem itemId={story.id} title={story.name?.trim() || htmlToText(story.content ?? '')} />
          </div>
          <fieldset class="flex min-w-0 flex-col gap-5" disabled={viewOnly()}>
          <div>
            <label for="storyStatus" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
              {$LL.storyboardStoryStatus()}
            </label>
            <SelectInput id="storyStatus" name="storyStatus" value={selectedStatus} onchange={updateStatus}>
              {#each statusOptions as option (option.value)}
                <option value={option.value}>{option.label}</option>
              {/each}
            </SelectInput>
          </div>

          {#if releases().length > 0}
            <div>
              <label for="storyRelease" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
                {$LL.storyboardStoryRelease()}
              </label>
              <SelectInput id="storyRelease" name="storyRelease" value={story.release_id ?? ''} onchange={updateRelease}>
                <option value="">{$LL.storyboardReleaseUnscheduled()}</option>
                {#each releases() as release (release.id)}
                  <option value={release.id}>{release.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}

          <div>
            <label for="storyPoints" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
              {$LL.storyboardStoryPoints()}
            </label>
            {#if pointValues.length > 0}
              <SelectInput id="storyPoints" name="storyPoints" value={storyPoints} onchange={updatePoints}>
                <option value="">{$LL.storyboardNoPoints()}</option>
                {#each pointOptions as point (point)}
                  <option value={point}>{point}</option>
                {/each}
              </SelectInput>
            {:else}
              <input
                class="bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none
                          rounded w-full py-2 px-3 text-gray-700 dark:text-gray-400 leading-tight
                          focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400"
                id="storyPoints"
                bind:value={storyPoints}
                onchange={updatePoints}
                maxlength={storyboardPointsMaxLength}
                placeholder={$LL.storyboardStoryPointsPlaceholder()}
                name="storyPoints"
              />
            {/if}
          </div>

          <div>
            <div class="text-gray-700 dark:text-gray-300 mb-2 text-lg">{$LL.storyboardStoryColor()}</div>
            <StoryColorSelector bind:value={selectedStoryColor} {colorLegend} onSelect={color => changeColor(color)()} />
          </div>

          <div>
            <label for="storyLink" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
              {$LL.storyboardStoryLink()}
              <span class="text-gray-500 dark:text-gray-400 font-normal ms-1">{$LL.optional()}</span>
            </label>
            <TextInput
              id="storyLink"
              onchange={updateLink}
              value={story.link}
              placeholder="https://jira.company.com/browse/PROJ-123"
              name="storyLink"
              type="url"
              icon={Link}
              iconPosition="start"
            />
          </div>

          <StoryPeople {story} {sendSocketEvent} />
          <StoryLabels {story} {sendSocketEvent} />
          </fieldset>

          <IssueLinks
            records="stories"
            recordId={story.id}
            draft={() => ({ title: story.name ?? '', description: htmlToText(story.content ?? '') })}
          />
          <SessionWorkItemForm records="stories" recordId={story.id} />
        </aside>

        <div bind:this={discussionElement} class="self-start lg:col-start-1" data-testid="story-discussion">
          <StoryComments
            {story}
            {userMap}
            people={storyData.mentionable()}
            isAdmin={storyData.moderatesComments()}
            {sendSocketEvent}
          />
        </div>

        <div class="flex flex-col gap-6 lg:col-start-1">
          <fieldset class="contents" disabled={viewOnly()}>
            <StoryCriteria {story} {sendSocketEvent} />
            <StoryDependencies {story} {sendSocketEvent} />
            <StoryNotes {story} {sendSocketEvent} />
          </fieldset>
          {#if linksEnabled && issueLinks && story.id}
            <!-- beside the files rather than the details, whose sticky column would trap the picker -->
            <SessionLinks
              basePath={linksPath}
              canManage={!viewOnly()}
              version={storyData.linksVersion?.()}
              xfetch={issueLinks.xfetch}
              {notifications}
            />
          {/if}
          {#if attachmentsAvailable && issueLinks && story.id}
            <ItemAttachments
              xfetch={issueLinks.xfetch}
              {notifications}
              basePath="/api/storyboards/{storyData.storyboardId}/stories/{story.id}/attachments"
              available={attachmentsAvailable}
              version={String(story.attachment_count ?? 0)}
              isAdmin={storyData.isFacilitator()}
              readOnly={viewOnly()}
            />
          {/if}
        </div>
      </div>
    </div>
  </div>

  {#if showDeleteConfirm}
    <!-- outside the sticky sidebar, whose stacking context would trap the dialog -->
    <DeleteConfirmation
      toggleDelete={() => (showDeleteConfirm = false)}
      handleDelete={handleStoryDelete}
      confirmText={$LL.storyboardStoryDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</Modal>

<style>
  .story-description :global(.rich-text) {
    min-height: max(12rem, 30vh);
  }
</style>
