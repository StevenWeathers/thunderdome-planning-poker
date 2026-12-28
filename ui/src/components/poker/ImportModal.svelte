<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { ArrowLeft, ChevronRight, FileCode, FileSpreadsheet, ListTodo, Map as MapIcon, Plug, Spade } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import CsvImport from './CsvImport.svelte';
  import JiraImport from './JiraImport.svelte';
  import JQLImport from '../jira/JQLImport.svelte';
  import StoryFromGameImport from './StoryFromGameImport.svelte';
  import StoryFromStoryboardImport from './StoryFromStoryboardImport.svelte';
  import ImportFromWorkItems from './ImportFromWorkItems.svelte';
  import { importIssues } from '../integration/importIssues';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import LL from '../../i18n/i18n-svelte';

  import type { Component } from 'svelte';
  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Connection, ExternalIssue } from '../../types/integration';

  interface Props {
    notifications: NotificationService;
    xfetch: ApiClient;
    toggleImport?: any;
    handlePlanAdd?: any;
    gameId?: string;
    /** adds work items to the game, offered where there is a game to add them to */
    handleWorkItems?: (itemIds: string[]) => void;
    /** takes issues of another tool where there is no game yet to import them into */
    handleIssues?: (connectionId: string, issues: ExternalIssue[], includeImages: boolean) => Promise<void>;
    /** only other tools and files, for what is not a Planning Poker game, such as a Sprint Review */
    externalOnly?: boolean;
    heading?: string;
    intro?: string;
  }

  let {
    notifications,
    xfetch,
    toggleImport = () => {},
    handlePlanAdd = () => {},
    gameId = '',
    handleWorkItems,
    handleIssues,
    externalOnly = false,
    heading,
    intro,
  }: Props = $props();

  type Tool = 'jira' | 'github' | 'gitlab' | 'linear' | 'forgejo';
  type Source = 'workItems' | 'game' | 'storyboard' | Tool | 'csv' | 'jiraXml';

  interface Choice {
    id: Source;
    label: string;
    hint?: string;
    icon: Component<any>;
  }

  const tools: Tool[] = ['jira', 'github', 'gitlab', 'linear', 'forgejo'];
  // product names, which stay the same in every language
  const toolNames: Record<Tool, string> = {
    jira: 'Jira',
    github: 'GitHub',
    gitlab: 'GitLab',
    linear: 'Linear',
    forgejo: 'Forgejo / Gitea',
  };

  let source = $state<Source | null>(null);
  let connectedTools = $state<Tool[]>([]);
  let toolsLoaded = $state(false);
  let backButton = $state<HTMLButtonElement>();
  const choiceButtons: Partial<Record<Source, HTMLButtonElement>> = {};

  const isGuest = $derived($user.rank === 'GUEST');
  const canUseTools = $derived(!isGuest && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)));

  const appChoices: Choice[] = $derived(
    externalOnly ? [] : [
      handleWorkItems && AppConfig.FeatureProject && validateUserIsRegistered($user)
        ? { id: 'workItems', label: $LL.importSourceWorkItems(), hint: $LL.importSourceWorkItemsHint(), icon: ListTodo }
        : null,
      { id: 'game', label: $LL.importSourceGame(), hint: $LL.importSourceGameHint(), icon: Spade },
      AppConfig.FeatureStoryboard
        ? { id: 'storyboard', label: $LL.importSourceStoryboard(), hint: $LL.importSourceStoryboardHint(), icon: MapIcon }
        : null,
    ].filter(choice => choice !== null) as Choice[],
  );
  const toolChoices: Choice[] = $derived(connectedTools.map(tool => ({ id: tool, label: toolNames[tool], icon: Plug })));
  const fileChoices: Choice[] = $derived(
    [
      AppConfig.AllowCsvImport
        ? { id: 'csv', label: $LL.importSourceCsv(), hint: $LL.importSourceCsvHint(), icon: FileSpreadsheet }
        : null,
      AppConfig.AllowJiraImport
        ? { id: 'jiraXml', label: $LL.importSourceJiraXml(), hint: $LL.importSourceJiraXmlHint(), icon: FileCode }
        : null,
    ].filter(choice => choice !== null) as Choice[],
  );

  const titles = $derived<Record<Source, string>>({
    workItems: $LL.importFromWorkItems(),
    game: $LL.importFromGame(),
    storyboard: $LL.importFromStoryboard(),
    jira: $LL.jiraImportTitle(),
    github: $LL.githubImportTitle(),
    gitlab: $LL.gitlabImportTitle(),
    linear: $LL.linearImportTitle(),
    forgejo: $LL.forgejoImportTitle(),
    csv: $LL.importCsv(),
    jiraXml: $LL.importJiraXML(),
  });

  const isTool = (id: Source | null): id is Tool => tools.includes(id as Tool);

  function loadTools() {
    xfetch(`/api/users/${$user.id}/connections`)
      .then(res => res.json())
      .then(result => {
        const providers = (result.data as Connection[]).map(c => (c.provider.startsWith('jira_') ? 'jira' : c.provider));
        connectedTools = tools.filter(tool => providers.includes(tool));
        toolsLoaded = true;
      })
      .catch(async error => notifications.danger(await connectionErrorMessage(error, $LL)));
  }

  async function choose(id: Source) {
    source = id;
    await tick();
    backButton?.focus();
  }

  async function showChoices() {
    const from = source;
    source = null;
    await tick();
    if (from) {
      choiceButtons[from]?.focus();
    }
  }

  const takeIssues = (connectionId: string, issues: ExternalIssue[], includeImages: boolean) =>
    handleIssues
      ? handleIssues(connectionId, issues, includeImages)
      : importIssues(
          xfetch,
          gameId,
          connectionId,
          issues.map(issue => issue.key),
          includeImages,
        );

  const importWorkItems = (itemIds: string[]) => {
    handleWorkItems?.(itemIds);
    toggleImport();
  };

  // a file adds a story per row, and the dialog closes once they are all in
  let closing = false;
  const handleFileStory = (newPlan: any) => {
    handlePlanAdd(newPlan);
    if (!closing) {
      closing = true;
      queueMicrotask(toggleImport);
    }
  };

  function importStory(story) {
    handlePlanAdd({
      planName: story.name,
      type: story.type || '',
      referenceId: story.referenceId || '',
      link: story.link || '',
      description: story.description || '',
      priority: story.priority || 99,
      // links the new story to the work item of the storyboard's
      ...(story.storyboardStoryId ? { storyboardStoryId: story.storyboardStoryId } : {}),
    });
  }

  onMount(() => {
    if (canUseTools) {
      loadTools();
    }
  });
</script>

{#snippet choiceList(choices: Choice[])}
  <ul class="grid grid-cols-1 sm:grid-cols-2 gap-3">
    {#each choices as choice (choice.id)}
      <li>
        <button
          type="button"
          bind:this={choiceButtons[choice.id]}
          onclick={() => choose(choice.id)}
          data-testid="import-from-{choice.id.replace(/[A-Z]/g, c => `-${c.toLowerCase()}`)}"
          aria-labelledby="import-{choice.id}-label"
          aria-describedby={choice.hint ? `import-${choice.id}-hint` : undefined}
          class="flex w-full h-full items-center gap-3 p-3 text-start rounded-lg border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 hover:border-indigo-400 hover:bg-indigo-50 dark:hover:border-indigo-500 dark:hover:bg-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
        >
          <span
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-indigo-100 text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300"
          >
            <choice.icon class="h-5 w-5" aria-hidden="true" />
          </span>
          <span class="min-w-0 flex-1">
            <span id="import-{choice.id}-label" class="block font-semibold text-gray-900 dark:text-white">
              {choice.label}
            </span>
            {#if choice.hint}
              <span id="import-{choice.id}-hint" class="block text-sm text-gray-600 dark:text-gray-400">
                {choice.hint}
              </span>
            {/if}
          </span>
          <ChevronRight class="h-5 w-5 shrink-0 text-gray-400 rtl:-scale-x-100" aria-hidden="true" />
        </button>
      </li>
    {/each}
  </ul>
{/snippet}

{#snippet group(id: string, heading: string, body: import('svelte').Snippet)}
  <section class="mb-6 last:mb-0" aria-labelledby="import-group-{id}">
    <h3
      id="import-group-{id}"
      class="mb-2 text-sm font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400"
    >
      {heading}
    </h3>
    {@render body()}
  </section>
{/snippet}

{#snippet appBody()}
  {@render choiceList(appChoices)}
{/snippet}

{#snippet toolBody()}
  {#if isGuest}
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.connectionsLoginRequired()}</p>
  {:else if !canUseTools}
    <FeatureSubscribeBanner salesPitch={$LL.connectionsSubscribePitch()} />
  {:else if connectedTools.length === 0}
    <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="import-tools-none">
      {$LL.importToolsNone()}
      <a
        href="{appRoutes.profile}?tab=connections"
        class="font-semibold text-blue-600 dark:text-sky-400 underline"
        target="_blank">{$LL.jiraImportProfileLink()}</a
      >
    </p>
  {:else}
    {@render choiceList(toolChoices)}
  {/if}
{/snippet}

{#snippet fileBody()}
  {@render choiceList(fileChoices)}
{/snippet}

<Modal
  closeModal={toggleImport}
  widthClasses="md:w-full md:mx-4 lg:w-4/5 xl:w-3/5"
  ariaLabel={heading ?? $LL.modalImportPokerStories()}
>
  {#if source === null}
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">{heading ?? $LL.importPlans()}</h2>
      <p class="mt-1 text-gray-600 dark:text-gray-400">{intro ?? $LL.importStoriesIntro()}</p>
    </div>

    {#if appChoices.length > 0}
      {@render group('app', $LL.importGroupThunderdome(), appBody)}
    {/if}
    {#if !canUseTools || toolsLoaded}
      {@render group('tools', $LL.importGroupTools(), toolBody)}
    {/if}
    {#if fileChoices.length > 0}
      {@render group('files', $LL.importGroupFiles(), fileBody)}
    {/if}
  {:else}
    <div class="mb-6">
      <button
        type="button"
        bind:this={backButton}
        onclick={showChoices}
        class="inline-flex items-center gap-1 text-sm font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
        data-testid="import-back"
      >
        <ArrowLeft class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
        {$LL.importBackToSources()}
      </button>
      <h2 class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">{titles[source]}</h2>
    </div>

    {#if source === 'workItems'}
      <ImportFromWorkItems {notifications} {xfetch} handleImport={importWorkItems} />
    {:else if source === 'game'}
      <StoryFromGameImport {notifications} {xfetch} handleImport={importStory} {gameId} />
    {:else if source === 'storyboard'}
      <StoryFromStoryboardImport {notifications} {xfetch} handleImport={importStory} />
    {:else if source === 'csv'}
      <p class="mb-2 text-gray-600 dark:text-gray-400">{$LL.importCsvFields()}</p>
      <code
        class="block mb-4 p-3 rounded-md border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-900 text-gray-700 dark:text-gray-300 break-all"
        dir="ltr">Type,Title,ReferenceId,Link,Description,AcceptanceCriteria</code
      >
      <div class="sm:max-w-xs">
        <CsvImport handlePlanAdd={handleFileStory} {notifications} />
      </div>
    {:else if source === 'jiraXml'}
      <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.importJiraXmlHint()}</p>
      <div class="sm:max-w-xs">
        <JiraImport handlePlanAdd={handleFileStory} {notifications} />
      </div>
    {:else if isTool(source)}
      <JQLImport provider={source} {notifications} {xfetch} handleImport={takeIssues} images={!externalOnly} />
    {/if}
  {/if}
</Modal>
