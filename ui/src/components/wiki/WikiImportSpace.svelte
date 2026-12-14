<script lang="ts">
  import { onMount } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { Connection, IssueContainer } from '../../types/integration';

  interface Props {
    xfetch: ApiClient;
    disabled: boolean;
    /** the space chosen, null until there is one */
    onChoose: (space: { connectionId: string; spaceKey: string } | null) => void;
  }

  let { xfetch, disabled, onChoose }: Props = $props();

  let connections = $state.raw<Connection[]>([]);
  let loaded = $state(false);
  let connectionId = $state('');
  let spaceQuery = $state('');
  let spaces = $state.raw<IssueContainer[]>([]);
  let spaceKey = $state('');
  let spacesLoaded = $state(false);
  let error = $state('');
  // answers for an earlier choice are ignored
  let request = 0;

  const path = () => `/api/users/${$user.id}/connections`;
  const fail = async (err: unknown) => {
    error = await connectionErrorMessage(err, $LL);
  };

  function loadSpaces() {
    const current = ++request;
    error = '';
    spaceKey = '';
    spacesLoaded = false;
    onChoose(null);
    xfetch(`${path()}/${connectionId}/spaces?query=${encodeURIComponent(spaceQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          spaces = result.data;
          spacesLoaded = true;
        }
      })
      .catch(fail);
  }

  function chooseConnection() {
    spaceQuery = '';
    spaces = [];
    loadSpaces();
  }

  onMount(() => {
    onChoose(null);
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = (result.data as Connection[]).filter(
          c => c.provider.startsWith('confluence_') && c.status === 'ok',
        );
        loaded = true;
        if (connections.length === 1) {
          connectionId = connections[0].id;
          chooseConnection();
        }
      })
      .catch(fail);
  });
</script>

<div class="space-y-3">
  {#if loaded && connections.length === 0}
    <p class="text-sm">
      {$LL.wikiImportNoConnection()}
      <a href="{appRoutes.profile}?tab=connections" target="_blank" class="text-blue-700 underline dark:text-sky-400">
        {$LL.jiraImportProfileLink()}
      </a>
    </p>
  {:else if loaded}
    <SelectInput aria-label={$LL.retroPublishConnection()} bind:value={connectionId} onchange={chooseConnection} {disabled}>
      <option value="" disabled>{$LL.retroPublishConnection()}</option>
      {#each connections as connection (connection.id)}
        <option value={connection.id}>{connection.name}</option>
      {/each}
    </SelectInput>

    {#if connectionId !== ''}
      <div class="flex gap-2">
        <TextInput
          aria-label={$LL.retroPublishSpaceSearch()}
          placeholder={$LL.retroPublishSpaceSearch()}
          bind:value={spaceQuery}
          onkeydown={(event: KeyboardEvent) => {
            if (event.key === 'Enter') {
              // not a submission of the import
              event.preventDefault();
              loadSpaces();
            }
          }}
        />
        <HollowButton color="teal" onClick={loadSpaces} {disabled}>{$LL.jiraImportSearch()}</HollowButton>
      </div>
      <SelectInput
        aria-label={$LL.retroPublishSpace()}
        bind:value={spaceKey}
        onchange={() => onChoose({ connectionId, spaceKey })}
        {disabled}
      >
        <option value="" disabled>{$LL.retroPublishSpace()}</option>
        {#each spaces as space (space.key)}
          <option value={space.key}>{space.name} ({space.key})</option>
        {/each}
      </SelectInput>
      {#if spacesLoaded && spaces.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.retroPublishNoSpaces()}</p>
      {/if}
    {/if}
  {/if}

  {#if error !== ''}
    <p class="text-sm font-semibold text-red-700 dark:text-red-300" role="alert">{error}</p>
  {/if}
</div>
