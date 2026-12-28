<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Connection, IssueContainer, PageParent, PublishedPage } from '../../types/integration';

  interface Props {
    /** the session's API path */
    path: string;
    /** the headings of the page, in the language the person reads */
    labels: () => Record<string, string>;
    /** says what the page will hold */
    notice: string;
    /** what the page starts out titled, which the person can change */
    name: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    closeModal: () => void;
  }

  let { path: sessionPath, labels, notice, name, xfetch, notifications, closeModal }: Props = $props();

  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let connectionId = $state('');
  let spaceQuery = $state('');
  let spaces = $state<IssueContainer[]>([]);
  let spaceKey = $state('');
  let spacesLoaded = $state(false);
  let pageQuery = $state('');
  let pages = $state<PageParent[]>([]);
  let parentId = $state('');
  let title = $state(untrack(() => name.slice(0, 255)));
  let publishing = $state(false);
  let published = $state<PublishedPage | null>(null);
  let error = $state('');
  // answers for an earlier choice are ignored
  let spaceRequest = 0;
  let pageRequest = 0;

  const ready = $derived(connectionId !== '' && spaceKey !== '' && title.trim() !== '');
  const isGitLab = $derived(connections.find(c => c.id === connectionId)?.provider === 'gitlab');
  const path = () => `/api/users/${$user.id}/connections`;
  const fail = async (err: unknown) => {
    error = await connectionErrorMessage(err, $LL);
  };

  function loadSpaces() {
    const current = ++spaceRequest;
    error = '';
    spaceKey = '';
    spacesLoaded = false;
    resetPages();
    xfetch(`${path()}/${connectionId}/spaces?query=${encodeURIComponent(spaceQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === spaceRequest) {
          spaces = result.data;
          spacesLoaded = true;
        }
      })
      .catch(fail);
  }

  function resetPages() {
    parentId = '';
    pages = [];
  }

  function loadPages() {
    const current = ++pageRequest;
    error = '';
    parentId = '';
    xfetch(
      `${path()}/${connectionId}/spaces/${encodeURIComponent(spaceKey)}/pages?query=${encodeURIComponent(pageQuery)}`,
    )
      .then(res => res.json())
      .then(result => {
        if (current === pageRequest) {
          pages = result.data;
        }
      })
      .catch(fail);
  }

  function chooseConnection() {
    spaceQuery = '';
    spaces = [];
    loadSpaces();
  }

  function chooseSpace() {
    pageQuery = '';
    resetPages();
    loadPages();
  }

  function publish() {
    publishing = true;
    error = '';
    xfetch(`${sessionPath}/pages`, {
      body: { connectionId, spaceKey, parentId, title, ...labels() },
    })
      .then(res => res.json())
      .then(result => {
        published = result.data;
        notifications.success($LL.retroPublished());
      })
      .catch(fail)
      .finally(() => {
        publishing = false;
      });
  }

  const onEnter = (search: () => void) => (event: KeyboardEvent) => {
    if (event.key === 'Enter') {
      // not a submission of whatever surrounds this
      event.preventDefault();
      search();
    }
  };

  onMount(() => {
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = (result.data as Connection[]).filter(
          c =>
            (c.provider.startsWith('confluence_') || c.provider === 'gitlab') && c.access === 'write' && c.status === 'ok',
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

<Modal {closeModal} ariaLabel={$LL.retroPublishTitle()}>
  <div class="space-y-3 dark:text-gray-300" data-testid="retro-publish">
    <h3 class="text-xl font-semibold dark:text-white">{$LL.retroPublishTitle()}</h3>

    {#if published}
      <p>
        <a
          href={published.url}
          target="_blank"
          rel="noopener noreferrer"
          class="font-bold text-blue-700 dark:text-sky-400 underline"
          data-testid="retro-published-link">{published.title}</a
        >
      </p>
      <div class="flex justify-end">
        <SolidButton onClick={closeModal} testid="retro-publish-close">{$LL.close()}</SolidButton>
      </div>
    {:else}
      {#if loaded && connections.length === 0}
        <p class="text-sm">
          {$LL.retroPublishNoConnection()}
          <a href="{appRoutes.profile}?tab=connections" target="_blank" class="text-blue-700 dark:text-sky-400 underline">
            {$LL.jiraImportProfileLink()}
          </a>
        </p>
      {:else if loaded}
        <SelectInput aria-label={$LL.retroPublishConnection()} bind:value={connectionId} onchange={chooseConnection}>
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
              onkeydown={onEnter(loadSpaces)}
            />
            <HollowButton color="teal" onClick={loadSpaces} testid="retro-publish-space-search">
              {$LL.jiraImportSearch()}
            </HollowButton>
          </div>
          <SelectInput aria-label={$LL.retroPublishSpace()} bind:value={spaceKey} onchange={chooseSpace}>
            <option value="" disabled>{$LL.retroPublishSpace()}</option>
            {#each spaces as space (space.key)}
              <option value={space.key}>{space.name} ({space.key})</option>
            {/each}
          </SelectInput>
          {#if spacesLoaded && spaces.length === 0}
            <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="retro-publish-no-spaces">
              {isGitLab ? $LL.retroPublishNoSpacesGitLab() : $LL.retroPublishNoSpaces()}
            </p>
          {/if}
        {/if}

        {#if spaceKey !== ''}
          <div class="flex gap-2">
            <TextInput
              aria-label={$LL.retroPublishParentSearch()}
              placeholder={$LL.retroPublishParentSearch()}
              bind:value={pageQuery}
              onkeydown={onEnter(loadPages)}
            />
            <HollowButton color="teal" onClick={loadPages} testid="retro-publish-page-search">
              {$LL.jiraImportSearch()}
            </HollowButton>
          </div>
          <SelectInput aria-label={$LL.retroPublishParent()} bind:value={parentId}>
            <option value="">{$LL.retroPublishTopOfSpace()}</option>
            {#each pages as parent (parent.id)}
              <option value={parent.id}>{parent.title}</option>
            {/each}
          </SelectInput>
        {/if}

        <TextInput aria-label={$LL.retroPublishPageTitle()} bind:value={title} maxlength={255} />
        <p class="text-sm text-gray-600 dark:text-gray-400">{notice}</p>
      {/if}

      {#if error !== ''}
        <p class="text-sm font-semibold text-red-700 dark:text-red-300" role="alert">{error}</p>
      {/if}

      <div class="flex flex-wrap justify-end gap-2">
        <HollowButton color="blue" onClick={closeModal} testid="retro-publish-cancel">{$LL.cancel()}</HollowButton>
        <SolidButton onClick={publish} disabled={!ready || publishing} testid="retro-publish-submit">
          {$LL.retroPublishSubmit()}
        </SolidButton>
      </div>
    {/if}
  </div>
</Modal>
