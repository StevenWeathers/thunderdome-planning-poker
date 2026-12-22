<script lang="ts">
  import WeeksSettings from '../../components/project/WeeksSettings.svelte';
  import ProjectFeatureSettings from '../../components/project/ProjectFeatureSettings.svelte';
  import { featureEnabled } from '../../components/project/projectFeatures';
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes, AppConfig, PathPrefix } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { defaultCooldownWeeks, defaultCycleWeeks, defaultSprintWeeks } from '../../components/sprint/cooldown';
  import { defaultBigAppetiteWeeks, defaultSmallAppetiteWeeks } from '../../components/pitch/appetite';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import CreateProject from '../../components/project/CreateProject.svelte';
  import ProjectCodeWebhook from '../../components/project/ProjectCodeWebhook.svelte';
  import ProjectCodeStatusRules from '../../components/project/ProjectCodeStatusRules.svelte';
  import ProjectAutomation from '../../components/project/ProjectAutomation.svelte';
  import RequirementApprovalSetting from '../../components/project/RequirementApprovalSetting.svelte';
  import ProjectDefinition from '../../components/project/ProjectDefinition.svelte';
  import ProjectScoring from '../../components/project/ProjectScoring.svelte';
  import ProjectWorkItemSettings from '../../components/project/ProjectWorkItemSettings.svelte';
  import ProjectBoardSettings from '../../components/project/ProjectBoardSettings.svelte';
  import ProjectBoards from '../../components/project/ProjectBoards.svelte';
  import ProjectWebhooks from '../../components/project/ProjectWebhooks.svelte';
  import ItemTemplateSettings from '../../components/project/ItemTemplateSettings.svelte';
  import SaveProjectTemplate from '../../components/project/SaveProjectTemplate.svelte';
  import ProjectLabels from '../../components/project/ProjectLabels.svelte';
  import ProjectTimeCategories from '../../components/project/ProjectTimeCategories.svelte';
  import ProjectCeremonies from '../../components/project/ProjectCeremonies.svelte';
  import LogoUpload from '../../components/global/LogoUpload.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ProjectMeta } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  let project = $state<any>(null);
  let meta = $state<Partial<ProjectMeta>>({});
  // shows the stored values again after a save, the server normalizes the key
  let formVersion = $state(0);
  let showDelete = $state(false);
  type Group = 'general' | 'boards' | 'work-items' | 'time' | 'integrations' | 'data';

  // the board, backlog and time settings are only for a project that has those features
  const groups = $derived.by(() => {
    const all: { id: Group; label: string; enabled: boolean }[] = [
      { id: 'general', label: $LL.projectSettingsGeneral(), enabled: true },
      {
        id: 'boards',
        label: $LL.projectBoardsTitle(),
        enabled: featureEnabled(meta.disabledFeatures, 'board') || featureEnabled(meta.disabledFeatures, 'backlog'),
      },
      { id: 'work-items', label: $LL.workItems(), enabled: true },
      { id: 'time', label: $LL.projectTime(), enabled: featureEnabled(meta.disabledFeatures, 'timeTracking') },
      { id: 'integrations', label: $LL.projectSettingsIntegrations(), enabled: true },
      { id: 'data', label: $LL.projectSettingsData(), enabled: true },
    ];

    return all.filter(entry => entry.enabled);
  });

  // the chosen group is kept in the address, so a link opens it and a reload stays on it
  let chosen = $state(new URLSearchParams(window.location.search).get('settings') ?? '');
  const group = $derived(groups.find(entry => entry.id === chosen)?.id ?? groups[0].id);

  function choose(id: Group) {
    chosen = id;
    const url = new URL(window.location.href);
    url.searchParams.set('settings', id);
    window.history.replaceState(window.history.state, '', url);
  }

  // the board whose settings are edited
  let settingsBoardId = $state('');
  let showArchive = $state(false);

  // a project is changed through the entity that owns it
  const ownerPrefix = $derived.by(() => {
    if (project?.teamId) {
      return `/api/teams/${project.teamId}`;
    }
    const organizationPrefix = `/api/organizations/${meta.organization?.id}`;

    return project?.departmentId ? `${organizationPrefix}/departments/${project.departmentId}` : organizationPrefix;
  });

  function getProject() {
    xfetch(`/api/projects/${projectId}`)
      .then(res => res.json())
      .then(function (result) {
        if (!result.meta?.canManage) {
          router.route(`${appRoutes.projects}/${projectId}`);
          return;
        }
        meta = result.meta;
        project = { ...result.data, logoVersion: result.data.logoVersion ?? 0 };
        formVersion += 1;
      })
      .catch(function () {
        notifications.danger($LL.projectGetError());
      });
  }

  function toggleDelete() {
    showDelete = !showDelete;
  }

  function toggleArchive() {
    showArchive = !showArchive;
  }

  // archiving asks first, restoring only gives the project back
  function setArchived(archive: boolean) {
    xfetch(`${ownerPrefix}/projects/${projectId}/archive`, { method: archive ? 'PUT' : 'DELETE' })
      .then(function () {
        showArchive = false;
        notifications.success(archive ? $LL.projectArchiveSuccess() : $LL.projectRestoreSuccess());
        getProject();
      })
      .catch(function () {
        showArchive = false;
        notifications.danger(archive ? $LL.projectArchiveError() : $LL.projectRestoreError());
      });
  }

  function deleteProject() {
    xfetch(`${ownerPrefix}/projects/${projectId}`, { method: 'DELETE' })
      .then(function () {
        notifications.success($LL.projectRemoveSuccess());
        router.route(appRoutes.projects);
      })
      .catch(function () {
        showDelete = false;
        notifications.danger($LL.projectRemoveError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    getProject();
  });
  const appetiteCards = $derived([
    {
      size: 'big',
      field: 'bigAppetiteWeeks' as const,
      weeks: defaultBigAppetiteWeeks,
      title: $LL.pitchAppetiteBig(),
    },
    {
      size: 'small',
      field: 'smallAppetiteWeeks' as const,
      weeks: defaultSmallAppetiteWeeks,
      title: $LL.pitchAppetiteSmall(),
    },
  ]);
</script>

<svelte:head>
  <title>{$LL.projectSettings()} {project?.name ?? ''} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="settings"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  {#if project}
    <div class="max-w-2xl">
      <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white break-words">
        {$LL.projectSettings()}: {project.name}
      </h1>

      <nav aria-label={$LL.settingsSections()} class="mb-6 flex flex-wrap gap-2">
        {#each groups as entry (entry.id)}
          <button
            type="button"
            class="rounded-full px-4 py-2 font-semibold transition-colors {entry.id === group
              ? 'bg-indigo-500 text-white'
              : 'bg-gray-200 text-gray-800 hover:bg-gray-300 dark:bg-gray-700 dark:text-gray-200 dark:hover:bg-gray-600'}"
            aria-current={entry.id === group ? 'page' : undefined}
            data-testid="settings-group-{entry.id}"
            onclick={() => choose(entry.id)}
          >
            {entry.label}
          </button>
        {/each}
      </nav>

      {#if group === 'general'}
        <div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-settings-form">
          {#key formVersion}
            <CreateProject
              inline={true}
              handleUpdate={getProject}
              {projectId}
              projectKey={project.projectKey}
              projectName={project.name}
              color={project.color}
              description={project.description}
              isPublic={project.isPublic}
              organizationId={project.teamId ? '' : (meta.organization?.id ?? '')}
              departmentId={project.departmentId ?? ''}
              teamId={project.teamId ?? ''}
              apiPrefix={ownerPrefix}
              {xfetch}
              {notifications}
            />
          {/key}
        </div>

        <LogoUpload
          {xfetch}
          {notifications}
          apiPath={`/api/projects/${projectId}`}
          name={project.name}
          color={project.color}
          projectKey={project.projectKey}
          bind:logoVersion={project.logoVersion}
          canEdit={Boolean(meta.canManage)}
          subscribed={meta.paid !== false}
        />

        <!-- until the project has loaded, saving would not know what is off -->
        {#if meta.disabledFeatures}
          <ProjectFeatureSettings
            {xfetch}
            {notifications}
            {projectId}
            disabled={meta.disabledFeatures}
            onSaved={disabledFeatures => (meta = { ...meta, disabledFeatures })}
          />
        {/if}

        {#if meta.disabledFeatures && featureEnabled(meta.disabledFeatures, 'sprints') && !featureEnabled(meta.disabledFeatures, 'cycles')}
          <WeeksSettings
            {xfetch}
            {notifications}
            url={`/api/projects/${projectId}/sprint-settings`}
            field="sprintWeeks"
            weeks={meta.sprintWeeks ?? defaultSprintWeeks}
            testid="sprint-settings"
            title={$LL.projectFeatureSprints()}
            hint={$LL.sprintLengthHint()}
            label={$LL.sprintLength()}
            savedMessage={$LL.sprintSettingsSaved()}
            errorMessage={$LL.sprintSettingsSaveError()}
            onSaved={sprintWeeks => (meta = { ...meta, sprintWeeks })}
          />
        {/if}

        {#if meta.disabledFeatures && featureEnabled(meta.disabledFeatures, 'cycles')}
          <WeeksSettings
            {xfetch}
            {notifications}
            url={`/api/projects/${projectId}/cycle-settings`}
            field="cycleWeeks"
            weeks={meta.cycleWeeks ?? defaultCycleWeeks}
            testid="cycle-settings"
            title={$LL.projectFeatureCycles()}
            hint={$PL.cycleLengthHint()}
            label={$LL.cycleLength()}
            savedMessage={$LL.cycleSettingsSaved()}
            errorMessage={$LL.cycleSettingsSaveError()}
            onSaved={cycleWeeks => (meta = { ...meta, cycleWeeks })}
          />
        {/if}

        {#if meta.disabledFeatures && featureEnabled(meta.disabledFeatures, 'cooldown')}
          <WeeksSettings
            {xfetch}
            {notifications}
            url={`/api/projects/${projectId}/cooldown-settings`}
            field="cooldownWeeks"
            weeks={meta.cooldownWeeks ?? defaultCooldownWeeks}
            testid="cooldown-settings"
            title={$LL.projectFeatureCooldown()}
            hint={$PL.cooldownLengthHint()}
            label={$LL.cooldownLength()}
            savedMessage={$LL.cooldownSettingsSaved()}
            errorMessage={$LL.cooldownSettingsSaveError()}
            onSaved={cooldownWeeks => (meta = { ...meta, cooldownWeeks })}
          />
        {/if}

        {#if meta.disabledFeatures && featureEnabled(meta.disabledFeatures, 'pitches')}
          {#each appetiteCards as card (card.field)}
            <WeeksSettings
              {xfetch}
              {notifications}
              url={`/api/projects/${projectId}/appetite-settings`}
              field={card.field}
              weeks={meta[card.field] ?? card.weeks}
              testid="appetite-settings-{card.size}"
              title={card.title}
              hint={$LL.appetiteLengthHint()}
              label={$LL.appetiteLength()}
              savedMessage={$LL.appetiteSettingsSaved()}
              errorMessage={$LL.appetiteSettingsSaveError()}
              onSaved={weeks => (meta = { ...meta, [card.field]: weeks })}
            />
          {/each}
        {/if}

        <div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-archive-card">
          <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
            {meta.archivedAt ? $LL.projectRestore() : $LL.projectArchive()}
          </h2>
          <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectArchiveDescription()}</p>
          {#if meta.archivedAt}
            <SolidButton onClick={() => setArchived(false)} testid="project-restore">
              {$LL.projectRestore()}
            </SolidButton>
          {:else}
            <SolidButton onClick={toggleArchive} testid="project-archive">{$LL.projectArchive()}</SolidButton>
          {/if}
        </div>

        <div class="rounded-lg border border-red-300 dark:border-red-700 p-4 md:p-6">
          <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.removeProject()}</h2>
          <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectRemoveDescription()}</p>
          <SolidButton color="red" onClick={toggleDelete} testid="project-delete">{$LL.removeProject()}</SolidButton>
        </div>
      {:else if group === 'boards'}
        <ProjectBoards {xfetch} {notifications} {projectId} bind:selectedId={settingsBoardId} />
        {#key settingsBoardId}
          <ProjectBoardSettings {xfetch} {notifications} {projectId} boardId={settingsBoardId} />
        {/key}
      {:else if group === 'work-items'}
        <ProjectWorkItemSettings {xfetch} {notifications} {projectId} paid={meta.paid !== false} />

        <ProjectAutomation {xfetch} {notifications} {projectId} />

        <RequirementApprovalSetting
          {xfetch}
          {notifications}
          {projectId}
          enabled={Boolean(meta.requirementApproval)}
          onSaved={requirementApproval => (meta = { ...meta, requirementApproval })}
        />

        <ProjectDefinition {xfetch} {notifications} {projectId} />

        <ProjectScoring {xfetch} {notifications} {projectId} />

        <ProjectLabels {xfetch} {notifications} {projectId} />

        <ItemTemplateSettings {xfetch} {notifications} {projectId} paid={meta.paid !== false} />

        <SaveProjectTemplate {xfetch} {notifications} {projectId} {ownerPrefix} paid={meta.paid !== false} />
      {:else if group === 'time'}
        <ProjectTimeCategories {xfetch} {notifications} {projectId} />

        <ProjectCeremonies {xfetch} {notifications} {projectId} />
      {:else if group === 'integrations'}
        <ProjectCodeWebhook {xfetch} {notifications} {projectId} projectKey={project.projectKey} />
        <ProjectCodeStatusRules {xfetch} {notifications} {projectId} projectKey={project.projectKey} />

        {#if AppConfig.FeatureProjectWebhooks}
          <ProjectWebhooks {xfetch} {notifications} {projectId} paid={meta.paid !== false} />
        {/if}
      {:else if group === 'data'}
        <div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-import-card">
          <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectImportTitle()}</h2>
          {#if meta.paid === false}
            <FeatureSubscribeBanner salesPitch={$LL.projectImportSubscribe()} />
          {:else}
            <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectImportSettingsDescription()}</p>
            <SolidButton href="{appRoutes.projects}/{projectId}/import" testid="project-import-link">
              {$LL.projectImportOpen()}
            </SolidButton>
          {/if}
        </div>

        <div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-export-card">
          <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectExportTitle()}</h2>
          <p class="mb-4 text-gray-700 dark:text-gray-300">{$PL.projectExportDescription()}</p>
          <!-- a streamed download the server names, so no copy of it is held in the page. A target keeps the app's router from taking the click. -->
          <SolidButton
            href="{PathPrefix}/api/projects/{projectId}/export"
            options={{ target: '_blank', rel: 'noopener' }}
            testid="project-export"
          >
            {$LL.projectExportDownload()}
          </SolidButton>
        </div>
      {/if}
    </div>
  {/if}

  {#if showArchive}
    <DeleteConfirmation
      toggleDelete={toggleArchive}
      handleDelete={() => setArchived(true)}
      permanent={false}
      ariaLabel={$LL.projectArchive()}
      confirmText={$LL.projectArchiveConfirmText()}
      confirmBtnText={$LL.projectArchive()}
    />
  {/if}

  {#if showDelete}
    <DeleteConfirmation
      toggleDelete={toggleDelete}
      handleDelete={deleteProject}
      permanent={true}
      confirmText={$LL.removeProjectConfirmText()}
      confirmBtnText={$LL.removeProject()}
    />
  {/if}
</ProjectPageLayout>
