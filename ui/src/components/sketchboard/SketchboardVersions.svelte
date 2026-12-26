<script lang="ts">
  // the published copies of a board, which never change
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SketchboardThumbnail from './SketchboardThumbnail.svelte';
  import SketchboardCompare from './SketchboardCompare.svelte';
  import SketchboardSignOff from './SketchboardSignOff.svelte';
  import WikiApprovalBadge from '../wiki/WikiApprovalBadge.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardContent, SketchboardVersion } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the board */
    path: string;
    canEdit?: boolean;
    /** may remove an approver who has decided */
    isAdmin?: boolean;
    userId: string;
    /** the board as it is now */
    current: SketchboardContent;
    /** the version whose sign-off is open at first */
    signOff?: number;
    /** saves what is drawn, and gives the revision that makes, or nothing when it couldn't be saved */
    saved: () => Promise<number | undefined>;
    onRestored: () => void;
    onClose: () => void;
  }

  let {
    xfetch,
    notifications,
    path,
    canEdit = false,
    isAdmin = false,
    userId,
    current,
    signOff = 0,
    saved,
    onRestored,
    onClose,
  }: Props = $props();

  let versions = $state.raw<SketchboardVersion[] | null>(null);
  let shown = $state.raw<SketchboardVersion | null>(null);
  let note = $state('');
  let busy = $state(false);
  // svelte-ignore state_referenced_locally
  let signing = $state(signOff);
  let comparing = $state(0);

  const json = (url: string) => xfetch(url).then(res => res.json());
  const failed = () => notifications.danger($LL.sketchboardLoadError());

  const load = () =>
    json(`${path}/versions`)
      .then(result => (versions = result.data))
      .catch(failed);

  onMount(() => {
    void load();
    if (signOff) view(signOff);
  });

  // only the answer to the latest request is shown
  let asked = 0;
  function view(version: number) {
    const ask = ++asked;
    json(`${path}/versions/${version}`)
      .then(result => ask === asked && (shown = result.data))
      .catch(failed);
  }

  async function publish(event: Event) {
    event.preventDefault();
    busy = true;
    try {
      const revision = await saved();
      if (revision === undefined) {
        notifications.danger($LL.sketchboardSaveError());
        return;
      }
      const result = await xfetch(`${path}/versions`, { method: 'POST', body: { note, revision } }).then(res =>
        res.json(),
      );
      notifications.success($LL.sketchPublished({ version: result.data.version }));
      note = '';
      await load();
    } catch (error) {
      const code = await apiErrorCode(error);
      notifications.danger(
        code === 'SKETCHBOARD_CHANGED'
          ? $LL.sketchPublishChanged()
          : code === 'SKETCHBOARD_VERSION_LIMIT_REACHED'
            ? $LL.sketchVersionsLimit()
            : $LL.sketchboardSaveError(),
      );
    } finally {
      busy = false;
    }
  }

  function restore(version: number) {
    busy = true;
    xfetch(`${path}/versions/${version}/restore`, { method: 'POST' })
      .then(onRestored)
      .catch(() => notifications.danger($LL.sketchboardSaveError()))
      .finally(() => (busy = false));
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.sketchVersions()} widthClasses={comparing ? 'md:w-5/6' : 'md:w-2/3'}>
  <div class="space-y-3 pt-8 text-gray-800 dark:text-gray-200" data-testid="sketchboard-versions-panel">
    <h2 class="text-xl font-semibold">{comparing ? $LL.diagramCompare() : $LL.sketchVersions()}</h2>
    {#if comparing}
      <SketchboardCompare
        {xfetch}
        {notifications}
        {path}
        {current}
        versions={versions ?? []}
        version={comparing}
        onBack={() => (comparing = 0)}
      />
    {:else}
    {#if canEdit}
      <form class="flex flex-wrap items-center gap-2" onsubmit={publish}>
        <div class="min-w-0 flex-1">
          <TextInput
            bind:value={note}
            id="sketchboardVersionNote"
            maxlength={500}
            aria-label={$LL.sketchPublishNote()}
            placeholder={$LL.sketchPublishNote()}
          />
        </div>
        <SolidButton type="submit" disabled={busy} testid="sketchboard-publish">{$LL.sketchPublish()}</SolidButton>
      </form>
    {/if}
    {#if versions && !versions.length}
      <p>{$LL.sketchVersionsNone()}</p>
    {/if}
    {#if shown?.content}
      <figure class="rounded border border-gray-300 dark:border-gray-600" data-testid="sketchboard-version-image">
        <SketchboardThumbnail
          {xfetch}
          {path}
          background={shown.content.background}
          elements={shown.content.elements}
          label={$LL.sketchVersionNumber({ version: shown.version })}
          class="h-64"
        />
      </figure>
    {/if}
    <ul class="max-h-72 space-y-2 overflow-y-auto">
      {#each versions ?? [] as version (version.version)}
        <li
          class="flex flex-wrap items-center justify-between gap-2 rounded p-2 {shown?.version === version.version
            ? 'bg-indigo-50 dark:bg-gray-700'
            : ''}"
          data-testid="sketchboard-version"
        >
          <div class="min-w-0 break-words">
            <div class="font-semibold">
              {$LL.sketchVersionNumber({ version: version.version })}
              {#if version.approvalStatus}
                <WikiApprovalBadge status={version.approvalStatus} />
              {/if}
            </div>
            {#if version.note}
              <div class="whitespace-pre-line">{version.note}</div>
            {/if}
            <div class="text-sm text-gray-600 dark:text-gray-400">
              {#if version.createdBy}{version.createdBy} ·{/if}
              <time datetime={version.createdAt}>{new Date(version.createdAt).toLocaleString()}</time>
            </div>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => view(version.version)} testid="sketchboard-version-view">
              {$LL.sketchView()}
            </HollowButton>
            <HollowButton onClick={() => (comparing = version.version)} testid="sketchboard-version-compare">
              {$LL.diagramCompare()}
            </HollowButton>
            <HollowButton
              onClick={() => (signing = signing === version.version ? 0 : version.version)}
              testid="sketchboard-version-signoff"
            >
              {$LL.wikiApproval()}
            </HollowButton>
            {#if canEdit}
              <SolidButton onClick={() => restore(version.version)} disabled={busy} testid="sketchboard-version-restore">
                {$LL.sketchRestore()}
              </SolidButton>
            {/if}
          </div>
          {#if signing === version.version}
            <div class="w-full">
              <SketchboardSignOff
                {xfetch}
                {notifications}
                boardPath={path}
                path="{path}/versions/{version.version}"
                {userId}
                canAsk={canEdit}
                {isAdmin}
                onChange={load}
              />
            </div>
          {/if}
        </li>
      {/each}
    </ul>
    {/if}
  </div>
</Modal>
