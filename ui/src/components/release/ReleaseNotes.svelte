<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import RichText from '../workitem/RichText.svelte';
  import { projectImageUploader } from '../workitem/uploadImage';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReleaseNotes, ReleaseNotesItemGroup } from '../../types/release';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    releaseId: string;
    /** project admins write the notes, others read them */
    isAdmin: boolean;
    /** only the notes of a released release can be published */
    released: boolean;
    /** tells the page whether notes are written, which deleting the release takes with it */
    onLoaded?: (notes: ReleaseNotes) => void;
  }

  let { xfetch, notifications, projectPrefix, releaseId, isAdmin, released, onLoaded = () => {} }: Props = $props();

  const path = $derived(`${projectPrefix}/releases/${releaseId}/notes`);
  const uploadImage = projectImageUploader(
    untrack(() => xfetch),
    untrack(() => notifications),
    untrack(() => projectPrefix),
  );

  let notes = $state<ReleaseNotes | null>(null);
  let editing = $state(false);
  let title = $state('');
  let body = $state('');
  // the editor reads its content once, so adding to it starts it over
  let content = $state('');
  let revision = $state(0);
  let version = 0;
  let saving = $state(false);
  let uploading = $state(false);
  // loaded when first needed, so that reading notes doesn't download the editor
  let editor = $state<Promise<typeof import('../forms/RichTextEditor.svelte')> | null>(null);

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        notes = result.data;
        onLoaded(result.data);
      })
      .catch(() => notifications.danger($LL.releaseNotesLoadError()));
  }

  // read again once released or reopened, as reopening unpublishes the notes
  $effect(() => {
    void path;
    void released;
    untrack(load);
  });

  let publishing = $state(false);
  const publishErrors: Record<string, () => string> = {
    RELEASE_NOT_RELEASED: () => $LL.releaseNotesPublishAfterRelease(),
    RELEASE_NOTES_PORTAL_OFF: () => $LL.releaseNotesPublishNeedsPortal(),
  };

  function publish(method: 'POST' | 'DELETE') {
    publishing = true;
    xfetch(`${path}/publish`, { method })
      .then(res => res.json())
      .then(result => {
        notes = result.data;
        onLoaded(result.data);
        notifications.success(method === 'POST' ? $LL.releaseNotesPublishedNow() : $LL.releaseNotesUnpublished());
      })
      .catch(async error => {
        const message = publishErrors[await apiErrorCode(error)] ?? $LL.releaseNotesPublishError;
        notifications.danger(message());
        load();
      })
      .finally(() => (publishing = false));
  }

  function edit() {
    if (!notes) {
      return;
    }
    ({ title, body, version } = notes);
    content = body;
    editor = import('../forms/RichTextEditor.svelte');
    editing = true;
  }

  function cancel() {
    editing = false;
    load();
  }

  const escape = (text: string) => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');

  function addWorkItems() {
    xfetch(`${path}/work-items`)
      .then(res => res.json())
      .then(result => {
        const groups: ReleaseNotesItemGroup[] = result.data;
        if (!groups.length) {
          notifications.info($LL.releaseNotesNoItems());
          return;
        }
        body += groups
          .map(group => {
            const entries = group.titles.map(entry => `<li>${escape(entry)}</li>`).join('');

            return `<h3>${escape(group.typeName)}</h3><ul>${entries}</ul>`;
          })
          .join('');
        content = body;
        revision += 1;
      })
      .catch(() => notifications.danger($LL.releaseNotesLoadError()));
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!title.trim() || saving || uploading) {
      return;
    }
    saving = true;

    xfetch(path, { method: 'PUT', body: { title: title.trim(), body, version } })
      .then(res => res.json())
      .then(result => {
        notes = result.data;
        onLoaded(result.data);
        editing = false;
        notifications.success($LL.releaseNotesSaved());
      })
      .catch(async error => {
        const changed = (await apiErrorCode(error)) === 'RELEASE_NOTES_CHANGED';
        notifications.danger(changed ? $LL.releaseNotesChanged() : $LL.releaseNotesSaveError());
      })
      .finally(() => (saving = false));
  }

  const written = $derived(!!notes && notes.version > 0);
</script>

{#if notes && (written || isAdmin)}
  <section class="mb-6" aria-labelledby="release-notes-heading" data-testid="release-notes">
    <div class="mb-2 flex flex-wrap items-center gap-3">
      <h2 id="release-notes-heading" class="font-rajdhani text-xl font-semibold uppercase dark:text-white">
        {$LL.releaseNotes()}
      </h2>
      {#if written && !notes.publishedAt}
        <span
          class="rounded bg-gray-200 px-2 py-0.5 text-xs font-semibold uppercase text-gray-700 dark:bg-gray-700 dark:text-gray-200"
          data-testid="release-notes-draft"
        >
          {$LL.releaseNotesDraft()}
        </span>
      {/if}
      {#if notes.publishedAt}
        <span
          class="rounded bg-green-100 px-2 py-0.5 text-xs font-semibold uppercase text-green-800 dark:bg-green-900 dark:text-green-200"
        >
          {$LL.releaseNotesPublished()}
        </span>
        {#if notes.portalSlug}
          <a
            class="text-sm font-semibold text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.feedbackPortal}/{notes.portalSlug}/whats-new/{releaseId}"
          >
            {$LL.releaseNotesView()}
          </a>
        {/if}
      {/if}
      {#if isAdmin && written && !editing}
        <HollowButton onClick={edit} testid="release-notes-edit">{$LL.edit()}</HollowButton>
        {#if notes.publishedAt}
          <HollowButton
            color="red"
            disabled={publishing}
            onClick={() => publish('DELETE')}
            testid="release-notes-unpublish"
          >
            {$LL.releaseNotesUnpublish()}
          </HollowButton>
        {:else if released && notes.portalSlug}
          <SolidButton disabled={publishing} onClick={() => publish('POST')} testid="release-notes-publish">
            {$LL.releaseNotesPublish()}
          </SolidButton>
        {/if}
      {/if}
    </div>
    {#if isAdmin && written}
      <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">
        {#if notes.publishedAt && !notes.portalSlug}
          {$LL.releaseNotesHidden()}
        {:else if !notes.publishedAt && !released}
          {$LL.releaseNotesPublishAfterRelease()}
        {:else if !notes.publishedAt && !notes.portalSlug}
          {$LL.releaseNotesPublishNeedsPortal()}
        {/if}
      </p>
    {/if}

    {#if editing && editor}
      <form class="space-y-2" onsubmit={save}>
        <label class="block font-bold text-gray-700 dark:text-gray-400" for="releaseNotesTitle">
          {$LL.releaseNotesTitle()}
        </label>
        <TextInput id="releaseNotesTitle" bind:value={title} maxlength="200" required />
        {#await editor}
          <div class="min-h-40"></div>
        {:then { default: RichTextEditor }}
          {#key revision}
            <RichTextEditor
              {content}
              label={$LL.releaseNotes()}
              onChange={(value: string) => (body = value)}
              {uploadImage}
              onBusy={(busy: boolean) => (uploading = busy)}
            />
          {/key}
        {/await}
        <div class="flex flex-wrap justify-between gap-2">
          <HollowButton color="blue" onClick={addWorkItems} testid="release-notes-items">
            {$LL.releaseNotesFromItems()}
          </HollowButton>
          <div class="flex gap-2">
            <HollowButton onClick={cancel}>{$LL.cancel()}</HollowButton>
            <SolidButton type="submit" disabled={saving || uploading || !title.trim()} testid="release-notes-save">
              {$LL.save()}
            </SolidButton>
          </div>
        </div>
      </form>
    {:else if written}
      <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
        <h3 class="mb-2 break-words text-lg font-semibold dark:text-white" dir="auto">{notes.title}</h3>
        <RichText html={notes.body} testid="release-notes-body" />
      </div>
    {:else}
      <HollowButton onClick={edit} testid="release-notes-write">{$LL.releaseNotesWrite()}</HollowButton>
    {/if}
  </section>
{/if}
