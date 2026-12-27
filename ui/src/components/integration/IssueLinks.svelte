<script lang="ts">
  import { onMount } from 'svelte';
  import { readable } from 'svelte/store';

  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { useIssueLinks } from './issueLinks';
  import { connectionErrorMessage } from './connectionErrors';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { Connection, IssueContainer, IssueLink, IssueType } from '../../types/integration';

  interface Props {
    /** which of the session's records, as its API path names them */
    records: 'actions' | 'stories' | 'feedback';
    recordId: string;
    /** what the form starts with, which the person can change before it is sent */
    draft: () => { title: string; description: string };
    /** only shows the issues there are */
    readOnly?: boolean;
  }

  let { records, recordId, draft, readOnly = false }: Props = $props();

  const session = useIssueLinks();
  const links = session?.links ?? readable<IssueLink[]>([]);
  const viewOnly = useViewOnly();

  const mine = $derived($links.filter(link => link.recordId === recordId));
  const canCreate = $derived(
    !readOnly && !viewOnly() && $user.rank !== 'GUEST' && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)),
  );

  let open = $state(false);
  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let connectionId = $state('');
  let query = $state('');
  let containers = $state<IssueContainer[]>([]);
  let containerKey = $state('');
  let types = $state<IssueType[]>([]);
  let issueTypeId = $state('');
  let title = $state('');
  let description = $state('');
  let allowAnother = $state(false);
  let creating = $state(false);
  let error = $state('');
  // answers for an earlier choice are ignored
  let containerRequest = 0;
  let typeRequest = 0;

  const ready = $derived(
    connectionId !== '' &&
      containerKey !== '' &&
      issueTypeId !== '' &&
      title.trim() !== '' &&
      (mine.length === 0 || allowAnother),
  );

  const path = () => `/api/users/${$user.id}/connections`;
  const fail = async (err: unknown) => {
    error = await connectionErrorMessage(err, $LL);
  };

  function start() {
    const initial = draft();
    title = initial.title.slice(0, 255);
    description = initial.description;
    allowAnother = false;
    error = '';
    // nothing from the last time is shown, which loading would otherwise replace under the person's hands
    loaded = false;
    connections = [];
    connectionId = '';
    query = '';
    containers = [];
    resetContainer();
    open = true;

    session!
      .xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = (result.data as Connection[]).filter(
          c => c.provider.startsWith('jira_') && c.access === 'write' && c.status === 'ok',
        );
        loaded = true;
        if (connections.length === 1) {
          connectionId = connections[0].id;
          loadContainers();
        }
      })
      .catch(fail);
  }

  function resetContainer() {
    containerKey = '';
    issueTypeId = '';
    types = [];
  }

  function loadContainers() {
    const current = ++containerRequest;
    error = '';
    resetContainer();
    session!
      .xfetch(`${path()}/${connectionId}/containers?query=${encodeURIComponent(query)}`)
      .then(res => res.json())
      .then(result => {
        if (current === containerRequest) {
          containers = result.data;
        }
      })
      .catch(fail);
  }

  function loadTypes() {
    const current = ++typeRequest;
    error = '';
    issueTypeId = '';
    types = [];
    session!
      .xfetch(`${path()}/${connectionId}/containers/${encodeURIComponent(containerKey)}/issue-types`)
      .then(res => res.json())
      .then(result => {
        if (current === typeRequest) {
          types = result.data;
          issueTypeId = (types.find(t => t.name === 'Task') ?? types[0])?.id ?? '';
        }
      })
      .catch(fail);
  }

  function create() {
    creating = true;
    error = '';
    session!
      .xfetch(`${session!.path}/${records}/${recordId}/issues`, {
        body: { connectionId, containerKey, issueTypeId, title, description, allowAnother },
      })
      .then(res => res.json())
      .then(result => {
        session!.notifications.success($LL.issueCreated({ key: result.data.key }));
        open = false;
      })
      .catch(fail)
      .finally(() => {
        creating = false;
        session!.load();
      });
  }

  function dismiss(link: IssueLink) {
    session!
      .xfetch(`${session!.path}/issue-links/${link.id}`, { method: 'DELETE' })
      .catch(fail)
      .finally(session!.load);
  }

  onMount(() => session?.load());
</script>

{#if session && recordId && (mine.length > 0 || canCreate)}
  <div class="space-y-2 border-t border-gray-200 dark:border-gray-700 pt-4" data-testid="issue-links">
    <div class="text-gray-700 dark:text-gray-300 text-lg">{$LL.issueLinksTitle()}</div>

    {#if mine.length > 0}
      <ul class="space-y-1">
        {#each mine as link (link.id)}
          <li class="text-sm dark:text-gray-300" data-testid="issue-link">
            {#if link.state === 'linked'}
              <a
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
                class="font-bold text-blue-700 dark:text-sky-400 underline">{link.key}</a
              >
              {link.title}
            {:else if link.state === 'pending'}
              {$LL.issuePending({ title: link.title })}
            {:else}
              <span class="text-red-700 dark:text-red-300">{$LL.issueUnknown({ title: link.title })}</span>
              {#if canCreate}
                <HollowButton color="red" onClick={() => dismiss(link)} testid="issue-dismiss">
                  {$LL.issueDismiss()}
                </HollowButton>
              {/if}
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if canCreate && !open}
      <HollowButton color="blue" onClick={start} testid="issue-new">{$LL.issueNew()}</HollowButton>
    {:else if canCreate}
      <div class="space-y-3 rounded-lg border border-gray-200 dark:border-gray-600 p-3" data-testid="issue-form">
        {#if loaded && connections.length === 0}
          <p class="text-sm dark:text-gray-300">
            {$LL.issueNoConnection()}
            <a href="{appRoutes.profile}?tab=connections" target="_blank" class="text-blue-700 dark:text-sky-400 underline">
              {$LL.jiraImportProfileLink()}
            </a>
          </p>
        {:else if loaded}
          <SelectInput
            aria-label={$LL.jiraImportSelect()}
            bind:value={connectionId}
            onchange={() => loadContainers()}
          >
            <option value="" disabled>{$LL.jiraImportSelect()}</option>
            {#each connections as connection (connection.id)}
              <option value={connection.id}>{connection.name}</option>
            {/each}
          </SelectInput>

          {#if connectionId !== ''}
            <div class="flex gap-2">
              <TextInput
                aria-label={$LL.issueProjectSearch()}
                placeholder={$LL.issueProjectSearch()}
                bind:value={query}
                onkeydown={(event: KeyboardEvent) => {
                  if (event.key === 'Enter') {
                    // not a submission of whatever surrounds this
                    event.preventDefault();
                    loadContainers();
                  }
                }}
              />
              <HollowButton color="teal" onClick={loadContainers} testid="issue-search">
                {$LL.jiraImportSearch()}
              </HollowButton>
            </div>
            <SelectInput aria-label={$LL.issueProject()} bind:value={containerKey} onchange={() => loadTypes()}>
              <option value="" disabled>{$LL.issueProject()}</option>
              {#each containers as container (container.key)}
                <option value={container.key}>{container.name} ({container.key})</option>
              {/each}
            </SelectInput>
          {/if}

          {#if containerKey !== ''}
            <SelectInput aria-label={$LL.issueType()} bind:value={issueTypeId}>
              <option value="" disabled>{$LL.issueType()}</option>
              {#each types as type (type.id)}
                <option value={type.id}>{type.name}</option>
              {/each}
            </SelectInput>
          {/if}

          <TextInput aria-label={$LL.issueTitle()} bind:value={title} maxlength={255} />
          <textarea
            aria-label={$LL.issueDescription()}
            bind:value={description}
            rows="5"
            class="w-full rounded border-2 border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-900 py-2 px-3 text-gray-700 dark:text-gray-300"
          ></textarea>
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.issueSendNotice()}</p>

          {#if mine.length > 0}
            <label class="flex items-start gap-2 text-sm dark:text-gray-300 cursor-pointer">
              <input type="checkbox" class="mt-1" bind:checked={allowAnother} />
              <span>{$LL.issueAllowAnother()}</span>
            </label>
          {/if}
        {/if}

        {#if error !== ''}
          <p class="text-sm font-semibold text-red-700 dark:text-red-300" role="alert">{error}</p>
        {/if}

        <div class="flex flex-wrap justify-end gap-2">
          <HollowButton color="blue" onClick={() => (open = false)} testid="issue-cancel">{$LL.cancel()}</HollowButton>
          <SolidButton onClick={create} disabled={!ready || creating} testid="issue-create">
            {$LL.issueCreate()}
          </SolidButton>
        </div>
      </div>
    {/if}
  </div>
{/if}
