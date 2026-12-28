<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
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
    /** lists the sessions the user can add: those they facilitate that aren't on the project */
    sessionsEndpoint: string;
    /** sessions are linked by posting to `${linkPrefix}/{id}` */
    linkPrefix: string;
    /** further query parameters of the list */
    params?: Record<string, string>;
    /** sent with each link */
    linkBody?: Record<string, unknown>;
    toggleClose: () => void;
    onAdded: () => void;
  }

  let {
    xfetch,
    notifications,
    sessionsEndpoint,
    linkPrefix,
    params: listParams = {},
    linkBody,
    toggleClose,
    onAdded,
  }: Props = $props();

  const pageLimit = 20;
  const searchDelayMs = 300;

  let sessions = $state<Session[]>([]);
  let count = $state(0);
  let search = $state('');
  let loaded = $state(false);
  let loading = $state(false);
  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  // only the latest request may change the list, earlier ones can answer late
  let latestRequest = 0;

  function getSessions(offset: number) {
    const request = ++latestRequest;
    const params = new URLSearchParams({ ...listParams, limit: `${pageLimit}`, offset: `${offset}` });
    if (search.trim() !== '') {
      params.set('search', search.trim());
    }
    loading = true;

    xfetch(`${sessionsEndpoint}?${params}`)
      .then(res => res.json())
      .then(function (result) {
        if (request !== latestRequest) {
          return;
        }
        sessions = offset === 0 ? result.data : [...sessions, ...result.data];
        count = result.meta.count;
        loaded = true;
        loading = false;
      })
      .catch(function () {
        if (request !== latestRequest) {
          return;
        }
        loading = false;
        notifications.danger($LL.projectSessionAddError());
      });
  }

  function onSearch() {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => getSessions(0), searchDelayMs);
  }

  function addSession(id: string) {
    xfetch(`${linkPrefix}/${id}`, { method: 'POST', ...(linkBody ? { body: linkBody } : {}) })
      .then(function () {
        notifications.success($LL.projectSessionAdded());
        onAdded();
      })
      .catch(function (error) {
        // the user can stop being a facilitator while the list is open
        notifications.danger(
          error?.[1]?.status === 403 ? $LL.projectSessionRequiresFacilitator() : $LL.projectSessionAddError(),
        );
      });
  }

  onMount(() => getSessions(0));
  onDestroy(() => clearTimeout(searchTimer));
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.projectAddExisting()}>
  <h2 class="text-2xl font-semibold font-rajdhani mb-4 dark:text-white">{$LL.projectAddExisting()}</h2>
  <div class="mb-4">
    <TextInput
      bind:value={search}
      oninput={onSearch}
      id="existingSessionSearch"
      name="existingSessionSearch"
      placeholder={$LL.projectSessionSearch()}
      aria-label={$LL.projectSessionSearch()}
    />
  </div>
  {#if loaded && sessions.length === 0}
    <p class="text-gray-600 dark:text-gray-400">
      {search.trim() === '' ? $LL.projectNoSessionsToAdd() : $LL.projectNoMatchingSessions()}
    </p>
  {/if}
  <ul class="max-h-96 overflow-y-auto divide-y divide-gray-200 dark:divide-gray-700">
    {#each sessions as session (session.id)}
      <li class="flex items-center justify-between gap-4 py-2">
        <span class="min-w-0 break-words dark:text-white" data-testid="existing-session-name">{session.name}</span>
        <HollowButton onClick={() => addSession(session.id)}>{$LL.projectAddSession()}</HollowButton>
      </li>
    {/each}
  </ul>
  {#if sessions.length < count}
    <div class="mt-4 text-center">
      <HollowButton disabled={loading} onClick={() => getSessions(sessions.length)}>
        {$LL.projectLoadMore()}
      </HollowButton>
    </div>
  {/if}
</Modal>
