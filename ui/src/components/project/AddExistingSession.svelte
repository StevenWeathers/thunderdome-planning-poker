<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Session {
    id: string;
    name: string;
  }

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** lists the user's sessions of one kind */
    sessionsEndpoint: string;
    /** sessions are linked by posting to `${linkPrefix}/{id}` */
    linkPrefix: string;
    linkedIds?: string[];
    toggleClose: () => void;
    onAdded: () => void;
  }

  let { xfetch, notifications, sessionsEndpoint, linkPrefix, linkedIds = [], toggleClose, onAdded }: Props = $props();

  let sessions = $state<Session[]>([]);
  let loaded = $state(false);
  const available = $derived(sessions.filter(session => !linkedIds.includes(session.id)));

  function addSession(id: string) {
    xfetch(`${linkPrefix}/${id}`, { method: 'POST' })
      .then(function () {
        notifications.success($LL.projectSessionAdded());
        onAdded();
      })
      .catch(function (error) {
        notifications.danger(
          error?.[1]?.status === 403 ? $LL.projectSessionRequiresFacilitator() : $LL.projectSessionAddError(),
        );
      });
  }

  onMount(() => {
    xfetch(`${sessionsEndpoint}?limit=100&offset=0`)
      .then(res => res.json())
      .then(function (result) {
        sessions = result.data ?? [];
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.projectSessionAddError());
      });
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.projectAddExisting()}>
  <h2 class="text-2xl font-semibold font-rajdhani mb-4 dark:text-white">{$LL.projectAddExisting()}</h2>
  {#if loaded && available.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$LL.projectNoSessionsToAdd()}</p>
  {/if}
  <ul class="max-h-96 overflow-y-auto divide-y divide-gray-200 dark:divide-gray-700">
    {#each available as session (session.id)}
      <li class="flex items-center justify-between gap-4 py-2">
        <span class="min-w-0 break-words dark:text-white" data-testid="existing-session-name">{session.name}</span>
        <HollowButton onClick={() => addSession(session.id)}>{$LL.projectAddSession()}</HollowButton>
      </li>
    {/each}
  </ul>
</Modal>
