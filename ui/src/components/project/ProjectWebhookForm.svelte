<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { webhookEvents } from './projectWebhookEvents';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectWebhook } from '../../types/projectwebhook';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId?: string;
    /** the API path of the owner when it isn't a project, such as a team or an organization */
    apiPrefix?: string;
    /** the events that can be chosen, those of a project when left out */
    eventChoices?: readonly string[];
    /** the events a new webhook starts with */
    defaultEvents?: string[];
    /** the webhook being changed, a new one is made when left out */
    webhook?: ProjectWebhook;
    /** what is said when there are as many webhooks as there can be, that of a project when left out */
    limitMessage?: string;
    onSaved: (webhook: ProjectWebhook) => void;
    onClose: () => void;
  }

  let {
    xfetch,
    notifications,
    projectId,
    apiPrefix,
    eventChoices: choices = webhookEvents,
    defaultEvents = ['item.created', 'item.status_changed'],
    webhook,
    limitMessage,
    onSaved,
    onClose,
  }: Props = $props();

  // the form starts from the webhook it was opened for
  // svelte-ignore state_referenced_locally
  let url = $state(webhook?.url ?? '');
  // svelte-ignore state_referenced_locally
  const initial = webhook?.events ?? defaultEvents;
  // svelte-ignore state_referenced_locally
  let chosen = $state<Record<string, boolean>>(Object.fromEntries(choices.map(event => [event, initial.includes(event)])));
  // svelte-ignore state_referenced_locally
  let active = $state(webhook?.active ?? true);
  let saving = $state(false);

  const events = $derived(choices.filter(event => chosen[event]));
  const base = $derived(`${apiPrefix ?? `/api/projects/${projectId}`}/outbound-webhooks`);
  const eventLabels: Record<string, () => string> = {
    'item.created': () => $LL.projectWebhookEventItemCreated(),
    'item.updated': () => $LL.projectWebhookEventItemUpdated(),
    'item.status_changed': () => $LL.projectWebhookEventItemStatusChanged(),
    'item.deleted': () => $LL.projectWebhookEventItemDeleted(),
    'item.commented': () => $LL.projectWebhookEventItemCommented(),
    'sprint.started': () => $PL.projectWebhookEventSprintStarted(),
    'sprint.completed': () => $PL.projectWebhookEventSprintCompleted(),
    'release.released': () => $LL.projectWebhookEventReleaseReleased(),
    'release.notes_published': () => $LL.projectWebhookEventReleaseNotesPublished(),
    'test.run_created': () => $LL.projectWebhookEventTestRunCreated(),
    'test.run_closed': () => $LL.projectWebhookEventTestRunClosed(),
    'test.result_recorded': () => $LL.projectWebhookEventTestResultRecorded(),
    'wiki.page_created': () => $LL.projectWebhookEventWikiPageCreated(),
    'wiki.page_updated': () => $LL.projectWebhookEventWikiPageUpdated(),
    'wiki.page_moved': () => $LL.projectWebhookEventWikiPageMoved(),
    'wiki.page_deleted': () => $LL.projectWebhookEventWikiPageDeleted(),
    'wiki.page_restored': () => $LL.projectWebhookEventWikiPageRestored(),
    'item.approval_requested': () => $LL.projectWebhookEventItemApprovalRequested(),
    'item.approval_decided': () => $LL.projectWebhookEventItemApprovalDecided(),
    'wiki.approval_requested': () => $LL.projectWebhookEventWikiApprovalRequested(),
    'wiki.approval_decided': () => $LL.projectWebhookEventWikiApprovalDecided(),
    'member.roles_changed': () => $LL.webhookEventMemberRolesChanged(),
    'member.reporting_line_changed': () => $LL.webhookEventMemberReportingLineChanged(),
    'member.joined': () => $LL.webhookEventMemberJoined(),
    'member.left': () => $LL.webhookEventMemberLeft(),
    'member.disabled': () => $LL.webhookEventMemberDisabled(),
    'member.enabled': () => $LL.webhookEventMemberEnabled(),
  };

  async function failed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'OUTBOUND_WEBHOOK_INVALID'
        ? $LL.projectWebhooksInvalid()
        : code === 'OUTBOUND_WEBHOOK_LIMIT_REACHED'
          ? (limitMessage ?? $LL.projectWebhooksLimit())
          : $LL.projectWebhooksSaveError(),
    );
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    saving = true;

    const body = { url: url.trim(), events, ...(webhook ? { active } : {}) };
    xfetch(webhook ? `${base}/${webhook.id}` : base, { method: webhook ? 'PUT' : 'POST', body })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.projectWebhooksSaved());
        onSaved(result.data);
      })
      .catch(failed)
      .finally(() => (saving = false));
  }
</script>

<Modal closeModal={onClose} ariaLabel={webhook ? $LL.projectWebhooksEdit() : $LL.projectWebhooksAdd()}>
  <form onsubmit={save} data-testid="webhook-form">
    <h3 class="mb-4 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {webhook ? $LL.projectWebhooksEdit() : $LL.projectWebhooksAdd()}
    </h3>

    <label for="webhook-url" class="block mb-1 text-sm font-semibold text-gray-700 dark:text-gray-300">
      {$LL.projectWebhooksUrl()}
    </label>
    <TextInput
      id="webhook-url"
      type="url"
      bind:value={url}
      placeholder="https://example.com/thunderdome"
      maxlength={2048}
      required
      dir="ltr"
      data-testid="webhook-url"
    />

    <fieldset class="mt-4">
      <legend class="mb-2 text-sm font-semibold text-gray-700 dark:text-gray-300">{$LL.projectWebhooksEvents()}</legend>
      <div class="grid gap-2 sm:grid-cols-2">
        {#each choices as event (event)}
          <Checkbox
            id="webhook-event-{event}"
            label={eventLabels[event]()}
            bind:checked={chosen[event]}
          />
        {/each}
      </div>
    </fieldset>

    {#if webhook}
      <div class="mt-4">
        <Checkbox id="webhook-active" label={$LL.projectWebhooksActive()} bind:checked={active} />
      </div>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <HollowButton onClick={onClose} testid="webhook-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || events.length === 0 || url.trim() === ''} testid="webhook-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
