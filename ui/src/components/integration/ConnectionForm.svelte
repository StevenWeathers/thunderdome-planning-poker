<script lang="ts">
  import { untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import { connectionErrorMessage } from './connectionErrors';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Connection, IntegrationProvider } from '../../types/integration';

  interface Props {
    providers: IntegrationProvider[];
    /** the connection whose token is being replaced, none when adding one */
    connection?: Connection;
    handleSaved: () => void;
    toggleClose: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { providers, connection, handleSaved, toggleClose, xfetch, notifications }: Props = $props();

  let providerId = $state('');
  let name = $state('');
  let address = $state('');
  let account = $state('');
  let token = $state('');
  let expiresAt = $state('');
  let allowWrite = $state(false);
  let saving = $state(false);

  const provider = $derived(providers.find(p => p.id === (providerId || providers[0]?.id)));
  const title = $derived(connection ? $LL.connectionReplaceToken() : $LL.connectionsAdd());
  const isGitHub = $derived(provider?.id === 'github');
  const isGitLab = $derived(provider?.id === 'gitlab');
  const isForgejo = $derived(provider?.id === 'forgejo');
  const isLinear = $derived(provider?.id === 'linear');
  const isTrello = $derived(provider?.id === 'trello');
  const isAsana = $derived(provider?.id === 'asana');
  const isAzureDevOps = $derived(provider?.id === 'azure_devops');
  const isNotion = $derived(provider?.id === 'notion');
  // the token is made for the API key, which Trello doesn't keep secret, and may only read
  const trelloKey = $derived(
    connection?.provider === 'trello' ? connection.account : isTrello ? account.trim() : '',
  );
  const isConfluence = $derived(provider?.id.startsWith('confluence_') ?? false);

  // GitHub and GitLab are mostly github.com and gitlab.com, so the address starts there, unless the person has written one of their own
  let defaultAddress = '';
  $effect(() => {
    const next = isGitHub ? 'https://github.com' : isGitLab ? 'https://gitlab.com' : isLinear
          ? 'https://linear.app'
          : isAsana
            ? 'https://app.asana.com'
            : isNotion
            ? 'https://api.notion.com'
            : isTrello
            ? 'https://trello.com'
            : '';
    untrack(() => {
      if (address === '' || address === defaultAddress) {
        address = next;
      }
      defaultAddress = next;
    });
  });

  function handleSubmit(event: Event) {
    event.preventDefault();
    if (!provider && !connection) {
      return;
    }
    saving = true;

    const path = `/api/users/${$user.id}/connections`;
    const request = connection
      ? xfetch(`${path}/${connection.id}/token`, { method: 'PUT', body: { token, expiresAt } })
      : xfetch(path, {
          body: {
            provider: provider!.id,
            name,
            address,
            account: provider!.accountRequired ? account.trim() : '',
            token,
            expiresAt,
            allowWrite: allowWrite && !provider?.readOnly,
          },
        });

    request
      .then(() => {
        notifications.success($LL.connectionSaved());
        handleSaved();
        toggleClose();
      })
      .catch(async error => {
        saving = false;
        notifications.danger(await connectionErrorMessage(error, $LL));
      });
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={title}>
  <form onsubmit={handleSubmit} name="connection">
    <h3 class="text-xl font-semibold mb-4 dark:text-white">{title}</h3>

    {#if !connection}
      <div class="mb-4">
        <label class="block dark:text-gray-400 font-bold mb-2" for="connection-provider">{$LL.connectionTool()}</label>
        <SelectInput id="connection-provider" bind:value={providerId}>
          {#each providers as p (p.id)}
            <option value={p.id}>{p.name}</option>
          {/each}
        </SelectInput>
      </div>
      {#if !isLinear && !isTrello && !isAsana && !isNotion}
      <div class="mb-4">
        <label class="block dark:text-gray-400 font-bold mb-2" for="connection-address">{$LL.connectionAddress()}</label>
        <TextInput id="connection-address" type="url" bind:value={address} required />
        <span class="text-sm dark:text-gray-400">
          {isAzureDevOps
            ? $LL.connectionAddressHintAzureDevOps()
            : isConfluence
            ? $LL.connectionAddressHintConfluence()
            : isForgejo
            ? $LL.connectionAddressHintForgejo()
            : isGitLab
              ? $LL.connectionAddressHintGitLab()
              : isGitHub
              ? $LL.connectionAddressHintGitHub()
              : $LL.connectionAddressHint()}
        </span>
      </div>
      {/if}
      <div class="mb-4">
        <label class="block dark:text-gray-400 font-bold mb-2" for="connection-name">{$LL.connectionName()}</label>
        <TextInput id="connection-name" bind:value={name} maxlength={100} />
        <span class="text-sm dark:text-gray-400">{$LL.connectionNameHint()}</span>
      </div>
      {#if provider?.accountRequired}
        <div class="mb-4">
          <label class="block dark:text-gray-400 font-bold mb-2" for="connection-account">
            {isTrello ? $LL.connectionApiKey() : $LL.connectionAccount()}
          </label>
          <!-- an input keeps the type it was made with -->
          {#key isTrello}
            <TextInput id="connection-account" type={isTrello ? 'text' : 'email'} bind:value={account} required />
          {/key}
          {#if isTrello}
            <span class="text-sm dark:text-gray-400">{$LL.connectionApiKeyHintTrello()}</span>
          {/if}
        </div>
      {/if}
    {:else}
      <p class="mb-4 dark:text-gray-300">{connection.name} ({connection.baseUrl})</p>
    {/if}

    <div class="mb-4">
      <label class="block dark:text-gray-400 font-bold mb-2" for="connection-token">{$LL.connectionToken()}</label>
      <TextInput id="connection-token" type="password" bind:value={token} autocomplete="off" required />
      <span class="text-sm dark:text-gray-400">
        {isAzureDevOps || connection?.provider === 'azure_devops'
          ? $LL.connectionTokenHintAzureDevOps()
          : isNotion || connection?.provider === 'notion'
          ? $LL.connectionTokenHintNotion()
          : isAsana || connection?.provider === 'asana'
          ? $LL.connectionTokenHintAsana()
          : isTrello || connection?.provider === 'trello'
          ? $LL.connectionTokenHintTrello()
          : isLinear || connection?.provider === 'linear'
          ? $LL.connectionTokenHintLinear()
          : isConfluence || connection?.provider.startsWith('confluence_')
          ? $LL.connectionTokenHintConfluence()
          : isForgejo || connection?.provider === 'forgejo'
          ? $LL.connectionTokenHintForgejo()
          : isGitLab || connection?.provider === 'gitlab'
          ? $LL.connectionTokenHintGitLab()
          : isGitHub || connection?.provider === 'github'
            ? $LL.connectionTokenHintGitHub()
            : $LL.connectionTokenHint()}
        <!-- adding one shows this beside the write option -->
        {#if connection?.provider === 'gitlab' && connection.access === 'write'}
          {$LL.connectionGitLabWeightHint()}
          {$LL.connectionTokenHintGitLabWiki()}
        {/if}
      </span>
      {#if trelloKey}
        <a
          class="block text-sm text-blue-600 dark:text-sky-400 underline"
          href="https://trello.com/1/authorize?expiration=30days&scope=read&response_type=token&name=Thunderdome&key={encodeURIComponent(
            trelloKey,
          )}"
          target="_blank"
          rel="noopener noreferrer">{$LL.connectionTrelloTokenLink()}</a
        >
      {/if}
    </div>
    <div class="mb-4">
      <label class="block dark:text-gray-400 font-bold mb-2" for="connection-expires">{$LL.connectionExpires()}</label>
      <TextInput id="connection-expires" type="date" bind:value={expiresAt} />
      <span class="text-sm dark:text-gray-400">{$LL.connectionExpiresHint()}</span>
    </div>
    {#if !connection && !provider?.readOnly}
      <div class="mb-4 dark:text-gray-300">
        <Checkbox
          bind:checked={allowWrite}
          id="connection-allow-write"
          name="connection-allow-write"
          label={isConfluence || isGitLab ? $LL.connectionAllowWriteConfluence() : $LL.connectionAllowWrite()}
        />
        <span class="text-sm dark:text-gray-400">
          {isConfluence || isGitLab ? $LL.connectionAllowWriteHintConfluence() : $LL.connectionAllowWriteHint()}
          {#if isGitLab}{$LL.connectionTokenHintGitLabWiki()} {$LL.connectionGitLabWeightHint()}{/if}
        </span>
      </div>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={saving} testid="connection-save">{$LL.connectionSave()}</SolidButton>
    </div>
  </form>
</Modal>
