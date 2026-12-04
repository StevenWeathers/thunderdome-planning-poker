<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import CsvImport from './CsvImport.svelte';
  import JiraImport from './JiraImport.svelte';
  import JQLImport from '../jira/JQLImport.svelte';
  import { importIssues } from '../integration/importIssues';
  import StoryFromGameImport from './StoryFromGameImport.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import StoryFromStoryboardImport from './StoryFromStoryboardImport.svelte';
  import ImportFromWorkItems from './ImportFromWorkItems.svelte';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { DownloadCloud, FileText, FilePlus, FileCode, FileSpreadsheet, GitBranch } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import HollowButton from '../global/HollowButton.svelte';
  import type { ExternalIssue } from '../../types/integration';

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
  }

  let {
    notifications,
    xfetch,
    toggleImport = () => {},
    handlePlanAdd = handleAdd => {},
    gameId = '',
    handleWorkItems,
    handleIssues,
  }: Props = $props();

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

  let showJiraCloudSearch = $state(false);
  let showGameImport = $state(false);
  let showStoryboardImport = $state(false);
  let showWorkItemImport = $state(false);

  const importWorkItems = (itemIds: string[]) => {
    handleWorkItems?.(itemIds);
    toggleImport();
  };

  const toggleGameImport = () => {
    showGameImport = !showGameImport;
  };

  const toggleStoryboardImport = () => {
    showStoryboardImport = !showStoryboardImport;
  };

  const handleAdd = newPlan => {
    handlePlanAdd(newPlan);
    toggleImport();
  };

  function importStory(story) {
    handlePlanAdd({
      planName: story.name,
      type: story.type || '',
      referenceId: story.referenceId || '',
      link: story.link || '',
      description: story.description || '',
      priority: story.priority || 99,
    });
  }
</script>

<Modal
  closeModal={toggleImport}
  widthClasses="md:w-full md:mx-4 lg:w-4/5 xl:w-3/5"
  ariaLabel={$LL.modalImportPokerStories()}
>
  <div>
    <!-- Header -->
    <div class="mb-8">
      <h2 class="text-2xl sm:text-3xl font-bold text-gray-900 dark:text-white mb-2">Import Stories</h2>
      <p class="text-gray-600 dark:text-gray-400 text-sm sm:text-base">
        Choose your preferred method to import poker planning stories
      </p>
    </div>

    <!-- Internal Import Section -->
    {#if !showJiraCloudSearch}
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-indigo-50 to-blue-50 dark:from-indigo-950/20 dark:to-blue-950/20 rounded-xl p-6 border border-indigo-100 dark:border-indigo-800/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-indigo-500 rounded-lg flex items-center justify-center">
              <DownloadCloud class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">Internal Import</h3>
          </div>

          {#if !showGameImport && !showStoryboardImport && !showWorkItemImport}
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {#if handleWorkItems && AppConfig.FeatureProject && validateUserIsRegistered($user)}
                <HollowButton
                  fullWidth={true}
                  size="large"
                  color="green"
                  onClick={() => (showWorkItemImport = true)}
                  testid="import-from-work-items"
                >
                  {$LL.importFromWorkItems()}
                </HollowButton>
              {/if}
                <HollowButton fullWidth={true} size="large" color="blue" onClick={toggleGameImport}>
                  Import from Game
                </HollowButton>
                <HollowButton fullWidth={true} size="large" color="purple" onClick={toggleStoryboardImport}>
                  Import from Storyboard
                </HollowButton>
            </div>
          {/if}
        </div>

        {#if showWorkItemImport}
          <div
            class="mt-6 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-6 shadow-sm"
          >
            <ImportFromWorkItems {notifications} {xfetch} handleImport={importWorkItems} />
          </div>
        {/if}

        {#if showGameImport}
          <div
            class="mt-6 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-6 shadow-sm"
          >
            <StoryFromGameImport {notifications} {xfetch} handleImport={importStory} {gameId} />
          </div>
        {/if}

        {#if showStoryboardImport}
          <div
            class="mt-6 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-6 shadow-sm"
          >
            <StoryFromStoryboardImport {notifications} {xfetch} handleImport={importStory} />
          </div>
        {/if}
      </div>
    {/if}

    <!-- External Import Sections -->
    {#if !showGameImport && !showStoryboardImport && !showWorkItemImport}
      <!-- Jira Section -->
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-blue-50 to-cyan-50 dark:from-blue-950/20 dark:to-cyan-950/20 rounded-xl p-6 border border-blue-100 dark:border-blue-800/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-blue-500 rounded-lg flex items-center justify-center">
              <FileText class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.jiraImportTitle()}</h3>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
            <JQLImport
              {notifications}
              {xfetch}
              handleImport={takeIssues}
              onConnectionSelected={() => {
                showJiraCloudSearch = true;
              }}
            />
          </div>
        </div>
      </div>

      <!-- GitHub Section -->
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-slate-50 to-gray-100 dark:from-slate-950/20 dark:to-gray-900/20 rounded-xl p-6 border border-slate-200 dark:border-slate-700/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-slate-700 rounded-lg flex items-center justify-center">
              <GitBranch class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.githubImportTitle()}</h3>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
            <JQLImport
              provider="github"
              {notifications}
              {xfetch}
              handleImport={takeIssues}
              onConnectionSelected={() => {
                showJiraCloudSearch = true;
              }}
            />
          </div>
        </div>
      </div>

      <!-- GitLab Section -->
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-orange-50 to-amber-50 dark:from-orange-950/20 dark:to-amber-950/20 rounded-xl p-6 border border-orange-200 dark:border-orange-700/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-orange-600 rounded-lg flex items-center justify-center">
              <GitBranch class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.gitlabImportTitle()}</h3>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
            <JQLImport
              provider="gitlab"
              {notifications}
              {xfetch}
              handleImport={takeIssues}
              onConnectionSelected={() => {
                showJiraCloudSearch = true;
              }}
            />
          </div>
        </div>
      </div>

      <!-- Linear Section -->
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-indigo-50 to-violet-50 dark:from-indigo-950/20 dark:to-violet-950/20 rounded-xl p-6 border border-indigo-200 dark:border-indigo-700/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center">
              <GitBranch class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.linearImportTitle()}</h3>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
            <JQLImport
              provider="linear"
              {notifications}
              {xfetch}
              handleImport={takeIssues}
              onConnectionSelected={() => {
                showJiraCloudSearch = true;
              }}
            />
          </div>
        </div>
      </div>

      <!-- Forgejo Section -->
      <div class="mb-8">
        <div
          class="bg-gradient-to-r from-emerald-50 to-teal-50 dark:from-emerald-950/20 dark:to-teal-950/20 rounded-xl p-6 border border-emerald-200 dark:border-emerald-700/30"
        >
          <div class="flex items-center gap-3 mb-4">
            <div class="w-8 h-8 bg-emerald-600 rounded-lg flex items-center justify-center">
              <GitBranch class="w-4 h-4 text-white" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">{$LL.forgejoImportTitle()}</h3>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
            <JQLImport
              provider="forgejo"
              {notifications}
              {xfetch}
              handleImport={takeIssues}
              onConnectionSelected={() => {
                showJiraCloudSearch = true;
              }}
            />
          </div>
        </div>
      </div>

      {#if !showJiraCloudSearch}
        <!-- File Import Section -->
        <div class="space-y-6">
          <div
            class="bg-gradient-to-r from-amber-50 to-orange-50 dark:from-amber-950/20 dark:to-orange-950/20 rounded-xl p-6 border border-amber-100 dark:border-amber-800/30"
          >
            <div class="flex items-center gap-3 mb-6">
              <div class="w-8 h-8 bg-amber-500 rounded-lg flex items-center justify-center">
                <FilePlus class="w-4 h-4 text-white" />
              </div>
              <h3 class="text-xl font-semibold text-gray-900 dark:text-white">File Import</h3>
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <!-- Jira XML Import -->
              <div
                class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-6 h-full flex flex-col"
              >
                <div class="flex items-center gap-2 mb-4">
                  <div class="w-6 h-6 bg-blue-100 dark:bg-blue-900/30 rounded-md flex items-center justify-center">
                    <FileCode class="w-4 h-4 text-blue-600 dark:text-blue-400" />
                  </div>
                  <h4 class="text-lg font-medium text-gray-900 dark:text-white">
                    {$LL.importJiraXML()}
                  </h4>
                </div>
                <p class="text-gray-600 dark:text-gray-400 mb-4 flex-grow">Import stories from Jira XML export files</p>
                <div class="mt-auto">
                  <JiraImport handlePlanAdd={handleAdd} {notifications} />
                </div>
              </div>

              <!-- CSV Import -->
              <div
                class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-6 h-full flex flex-col"
              >
                <div class="flex items-center gap-2 mb-4">
                  <div class="w-6 h-6 bg-green-100 dark:bg-green-900/30 rounded-md flex items-center justify-center">
                    <FileSpreadsheet class="w-4 h-4 text-green-600 dark:text-green-400" />
                  </div>
                  <h4 class="text-lg font-medium text-gray-900 dark:text-white">
                    {$LL.importCsv()}
                  </h4>
                </div>

                <div class="mb-4 flex-grow">
                  <p class="text-gray-600 dark:text-gray-400 mb-3">
                    CSV file must include these fields (header row optional):
                  </p>
                  <div class="bg-gray-50 dark:bg-gray-900 rounded-md p-3 border border-gray-200 dark:border-gray-700">
                    <code class="text-gray-700 dark:text-gray-300 break-all">
                      Type,Title,ReferenceId,Link,Description,AcceptanceCriteria
                    </code>
                  </div>
                </div>

                <div class="mt-auto">
                  <CsvImport handlePlanAdd={handleAdd} {notifications} />
                </div>
              </div>
            </div>
          </div>
        </div>
      {/if}
    {/if}
  </div>
</Modal>
