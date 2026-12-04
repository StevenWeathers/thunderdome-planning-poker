<script lang="ts">
  import { onMount } from 'svelte';
  import { PathPrefix } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** a work item key of the project, shown in the examples */
    projectKey?: string;
  }

  let { xfetch, notifications, projectId, projectKey = 'KEY' }: Props = $props();

  let loaded = $state(false);
  let createdAt = $state('');
  // only known right after it is made, the server can't give it again
  let secret = $state('');
  let busy = $state(false);
  let showRemove = $state(false);

  const base = $derived(`/api/projects/${projectId}/code-webhook`);
  const address = $derived(`${window.location.origin}${PathPrefix}/api/projects/${projectId}/webhooks/code`);
  const created = $derived(createdAt !== '');

  function load() {
    xfetch(base)
      .then(res => res.json())
      .then(result => {
        createdAt = result.data?.createdAt ?? '';
        loaded = true;
      })
      .catch(error => {
        // no webhook yet is how the server says it
        if (error?.[1]?.status === 404) {
          createdAt = '';
          loaded = true;
          return;
        }
        notifications.danger($LL.projectCodeWebhookLoadError());
      });
  }

  function save() {
    if (busy) {
      return;
    }
    busy = true;
    const rotating = created;

    xfetch(base, { method: 'POST' })
      .then(res => res.json())
      .then(result => {
        secret = result.data.secret;
        createdAt = result.data.createdAt;
        notifications.success(rotating ? $LL.projectCodeWebhookRotated() : $LL.projectCodeWebhookCreated());
      })
      .catch(() => {
        notifications.danger($LL.projectCodeWebhookSaveError());
      })
      .finally(() => (busy = false));
  }

  function toggleRemove() {
    showRemove = !showRemove;
  }

  function remove() {
    xfetch(base, { method: 'DELETE' })
      .then(() => {
        showRemove = false;
        secret = '';
        createdAt = '';
        notifications.success($LL.projectCodeWebhookRemoved());
      })
      .catch(() => {
        showRemove = false;
        notifications.danger($LL.projectCodeWebhookRemoveError());
      });
  }

  function selectAll(event: FocusEvent) {
    (event.currentTarget as HTMLInputElement).select();
  }

  onMount(load);
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-code-webhook">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectCodeWebhookTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectCodeWebhookDescription({ example: `${projectKey}-12` })}</p>

  {#if loaded}
    {#if created}
      <label for="code-webhook-address" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
        {$LL.projectCodeWebhookAddress()}
      </label>
      <input
        id="code-webhook-address"
        class="mb-3 w-full rounded border-2 border-gray-300 bg-gray-100 p-2 font-mono text-sm dark:border-gray-600 dark:bg-gray-900 dark:text-white"
        value={address}
        dir="ltr"
        readonly
        onfocus={selectAll}
        data-testid="code-webhook-address"
      />

      {#if secret}
        <label for="code-webhook-secret" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.projectCodeWebhookSecret()}
        </label>
        <input
          id="code-webhook-secret"
          class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 font-mono text-sm dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          value={secret}
          dir="ltr"
          readonly
          onfocus={selectAll}
          data-testid="code-webhook-secret"
        />
        <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.projectCodeWebhookSecretNotice()}</p>

        <label for="code-webhook-token-address" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.projectCodeWebhookAddressWithToken()}
        </label>
        <input
          id="code-webhook-token-address"
          class="mb-3 w-full rounded border-2 border-gray-300 bg-gray-100 p-2 font-mono text-sm dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          value="{address}?token={secret}"
          dir="ltr"
          readonly
          onfocus={selectAll}
          data-testid="code-webhook-token-address"
        />
      {:else}
        <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">
          {$LL.projectCodeWebhookCreatedAt({ date: new Date(createdAt).toLocaleDateString() })}
          {$LL.projectCodeWebhookRotateNotice()}
        </p>
      {/if}

      <div class="flex flex-wrap gap-3">
        <HollowButton onClick={save} disabled={busy} testid="code-webhook-rotate">
          {$LL.projectCodeWebhookRotate()}
        </HollowButton>
        <SolidButton color="red" onClick={toggleRemove} testid="code-webhook-remove">
          {$LL.projectCodeWebhookRemove()}
        </SolidButton>
      </div>
    {:else}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectCodeWebhookNone()}</p>
      <SolidButton onClick={save} disabled={busy} testid="code-webhook-create">
        {$LL.projectCodeWebhookCreate()}
      </SolidButton>
    {/if}
  {/if}
</div>

{#if showRemove}
  <DeleteConfirmation
    toggleDelete={toggleRemove}
    handleDelete={remove}
    permanent={false}
    confirmText={$LL.projectCodeWebhookRemoveConfirm()}
    confirmBtnText={$LL.projectCodeWebhookRemove()}
  />
{/if}
