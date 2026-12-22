<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import ProjectWebhookForm from './ProjectWebhookForm.svelte';
  import ProjectWebhookDeliveries from './ProjectWebhookDeliveries.svelte';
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
    /** what it says, those of a project when left out */
    title?: string;
    description?: string;
    subscribe?: string;
    none?: string;
    /** said when no more can be added, that of a project when left out */
    limitMessage?: string;
    /** false for a project without a subscription, which can look after its webhooks but not add or send */
    paid?: boolean;
  }

  let {
    xfetch,
    notifications,
    projectId,
    apiPrefix,
    eventChoices,
    defaultEvents,
    title,
    description,
    subscribe,
    none,
    limitMessage,
    paid = true,
  }: Props = $props();

  let webhooks = $state<ProjectWebhook[]>([]);
  let loaded = $state(false);
  let editing = $state<ProjectWebhook | undefined>();
  let adding = $state(false);
  let viewing = $state<ProjectWebhook | undefined>();
  let removing = $state<ProjectWebhook | undefined>();
  // only known right after it is made, the server can't give it again
  let shownSecret = $state<{ id: string; secret: string } | undefined>();

  const base = $derived(`${apiPrefix ?? `/api/projects/${projectId}`}/outbound-webhooks`);

  function load() {
    xfetch(base)
      .then(res => res.json())
      .then(result => {
        webhooks = result.data;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectWebhooksLoadError()));
  }

  function saved(webhook: ProjectWebhook) {
    if (webhook.secret) {
      shownSecret = { id: webhook.id, secret: webhook.secret };
    }
    adding = false;
    editing = undefined;
    load();
  }

  function rotate(webhook: ProjectWebhook) {
    xfetch(`${base}/${webhook.id}/secret`, { method: 'POST' })
      .then(res => res.json())
      .then(result => {
        shownSecret = { id: webhook.id, secret: result.data.secret };
        notifications.success($LL.projectWebhooksRotated());
      })
      .catch(() => notifications.danger($LL.projectWebhooksRotateError()));
  }

  function ping(webhook: ProjectWebhook) {
    xfetch(`${base}/${webhook.id}/ping`, { method: 'POST' })
      .then(() => notifications.success($LL.projectWebhooksPinged()))
      .catch(() => notifications.danger($LL.projectWebhooksPingError()));
  }

  function remove() {
    const webhook = removing;
    removing = undefined;
    if (!webhook) {
      return;
    }

    xfetch(`${base}/${webhook.id}`, { method: 'DELETE' })
      .then(() => {
        if (shownSecret?.id === webhook.id) {
          shownSecret = undefined;
        }
        notifications.success($LL.projectWebhooksDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.projectWebhooksDeleteError()));
  }

  function selectAll(event: FocusEvent) {
    (event.currentTarget as HTMLInputElement).select();
  }

  onMount(load);
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-webhooks">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{title ?? $LL.projectWebhooksTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{description ?? $PL.projectWebhooksDescription()}</p>

  {#if !paid}
    <FeatureSubscribeBanner salesPitch={subscribe ?? $LL.projectWebhooksSubscribe()} />
  {/if}

  {#if loaded}
    {#if webhooks.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{none ?? $LL.projectWebhooksNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each webhooks as webhook (webhook.id)}
        <li class="py-3" data-testid="webhook-row">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0">
              <div class="break-all font-mono text-sm dark:text-white" dir="ltr" data-testid="webhook-row-url">
                {webhook.url}
              </div>
              <div class="text-xs text-gray-600 dark:text-gray-400">
                {webhook.events.join(', ')}
              </div>
              {#if !webhook.active}
                <div class="text-sm font-semibold text-red-600 dark:text-red-400" data-testid="webhook-off">
                  {#if webhook.disabledReason === 'gone'}
                    {$LL.projectWebhooksDisabledGone()}
                  {:else if webhook.disabledReason === 'failing'}
                    {$LL.projectWebhooksDisabledFailing()}
                  {:else}
                    {$LL.projectWebhooksOff()}
                  {/if}
                </div>
              {:else if webhook.failingSince}
                <div class="text-sm text-yellow-700 dark:text-yellow-300">
                  {$LL.projectWebhooksFailingSince({ date: new Date(webhook.failingSince).toLocaleString() })}
                </div>
              {/if}
            </div>
            <div class="flex flex-wrap gap-2">
              <HollowButton onClick={() => (editing = webhook)} testid="webhook-edit">{$LL.edit()}</HollowButton>
              {#if paid}
                <HollowButton onClick={() => ping(webhook)} testid="webhook-ping">{$LL.projectWebhooksPing()}</HollowButton>
              {/if}
              <HollowButton onClick={() => (viewing = webhook)} testid="webhook-deliveries-open">
                {$LL.projectWebhooksDeliveries()}
              </HollowButton>
              <HollowButton onClick={() => rotate(webhook)} testid="webhook-rotate">
                {$LL.projectWebhooksRotate()}
              </HollowButton>
              <HollowButton color="red" onClick={() => (removing = webhook)} testid="webhook-delete">
                {$LL.delete()}
              </HollowButton>
            </div>
          </div>

          {#if shownSecret?.id === webhook.id}
            <label for="webhook-secret-{webhook.id}" class="mt-3 block text-sm font-semibold text-gray-700 dark:text-gray-300">
              {$LL.projectWebhooksSecret()}
            </label>
            <input
              id="webhook-secret-{webhook.id}"
              class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 font-mono text-sm dark:border-gray-600 dark:bg-gray-900 dark:text-white"
              value={shownSecret.secret}
              dir="ltr"
              readonly
              onfocus={selectAll}
              data-testid="webhook-secret"
            />
            <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectWebhooksSecretNotice()}</p>
          {/if}
        </li>
      {/each}
    </ul>

    {#if paid}
      <SolidButton onClick={() => (adding = true)} testid="webhook-add">{$LL.projectWebhooksAdd()}</SolidButton>
    {/if}
  {/if}
</div>

{#if adding || editing}
  <ProjectWebhookForm
    {xfetch}
    {notifications}
    {projectId}
    {apiPrefix}
    {eventChoices}
    {defaultEvents}
    webhook={editing}
    {limitMessage}
    onSaved={saved}
    onClose={() => {
      adding = false;
      editing = undefined;
    }}
  />
{/if}

{#if viewing}
  <ProjectWebhookDeliveries
    {xfetch}
    {notifications}
    {projectId}
    {apiPrefix}
    webhook={viewing}
    canRedeliver={paid}
    onClose={() => (viewing = undefined)}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = undefined)}
    handleDelete={remove}
    confirmText={$LL.projectWebhooksDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
