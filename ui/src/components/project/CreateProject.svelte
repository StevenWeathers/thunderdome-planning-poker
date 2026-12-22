<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import ColorPicker from '../forms/ColorPicker.svelte';
  import ProjectFeatureList from './ProjectFeatureList.svelte';
  import { projectPatterns } from './projectPatterns';
  import { offeredFeatures, featureEnabled, optInFeatures } from './projectFeatures';
  import JiraProjectPicker from './import/JiraProjectPicker.svelte';
  import { importErrorMessage } from './import/importErrors';
  import { appRoutes } from '../../config';
  import { onMount } from 'svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { IssueContainer } from '../../types/integration';
  import type { ProjectFeature, ProjectTemplate } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix?: string;
    toggleCreate?: any;
    handleCreate?: any;
    toggleUpdate?: any;
    handleUpdate?: any;
    projectId?: string;
    projectKey?: string;
    projectName?: string;
    color?: string;
    description?: string;
    organizationId?: string;
    departmentId?: string;
    teamId?: string;
    isPublic?: boolean;
    /** shows the form on the page instead of in a dialog */
    inline?: boolean;
    /** offers to fill a new project from a Jira project, or says it needs a subscription. Nothing when absent. */
    jiraImport?: 'available' | 'subscribe';
    /** takes the person to the import once it has started */
    router?: any;
    /** whether templates may be used, which needs the owner to be subscribed */
    templatesAvailable?: boolean;
  }

  let {
    xfetch,
    notifications,
    apiPrefix = '/api',
    toggleCreate = () => {},
    handleCreate = () => {},
    toggleUpdate = () => {},
    handleUpdate = () => {},
    projectId = '',
    projectKey = $bindable(''),
    projectName = $bindable(''),
    color = $bindable('gray'),
    description = $bindable(''),
    organizationId = '',
    departmentId = '',
    teamId = '',
    isPublic = $bindable(false),
    inline = false,
    jiraImport,
    router,
    templatesAvailable = true,
  }: Props = $props();

  // a new project starts from a pattern, which only suggests the features that stay on
  let patternId = $state(projectPatterns[0].id);
  let off = $state<ProjectFeature[]>([...projectPatterns[0].disabled]);

  function choosePattern(id: string) {
    patternId = id;
    templateId = '';
    off = [...(projectPatterns.find(pattern => pattern.id === id)?.disabled ?? [])];
  }

  // a template of the owner, or a parent of it, replaces the pattern. Its features are the ones to start from, and
  // can still be changed.
  let templates = $state<ProjectTemplate[]>([]);
  let templateId = $state('');

  function chooseTemplate(template: ProjectTemplate) {
    templateId = template.id;
    patternId = '';
    off = [...template.disabledFeatures];
  }

  function loadTemplates() {
    // the admin page has no owner to ask for templates
    if (projectId !== '' || apiPrefix === '/api/admin' || !templatesAvailable) {
      return;
    }
    xfetch(`${apiPrefix}/project-templates`)
      .then(res => res.json())
      .then(result => {
        templates = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => {
        // the patterns are still there to start from
      });
  }

  // a project made to be filled from Jira takes its key and name from it, which can still be changed
  let importIssues = $state(false);
  let jiraConnectionId = $state('');
  let jiraProjectKey = $state('');
  let filledKey = '';
  let filledName = '';

  function fillFrom(jira: IssueContainer | undefined) {
    if (!jira) {
      return;
    }
    const key = jira.key.toUpperCase();
    // the permanent key is the Jira key where it fits, so that ABC-12 stays ABC-12
    if (/^[A-Z0-9]{2,10}$/.test(key) && (projectKey === '' || projectKey === filledKey)) {
      projectKey = key;
      filledKey = key;
    }
    if (projectName === '' || projectName === filledName) {
      projectName = jira.name;
      filledName = jira.name;
    }
  }

  /** starts reading the Jira project into the project just made, taking the project away again when it can't */
  async function startImport(created: { id: string }): Promise<boolean> {
    try {
      await xfetch(`/api/projects/${created.id}/imports`, {
        body: { connectionId: jiraConnectionId, containerKey: jiraProjectKey },
      });

      return true;
    } catch (error) {
      // an empty project isn't what was asked for
      await xfetch(`${apiPrefix}/projects/${created.id}`, { method: 'DELETE' }).catch(() =>
        notifications.danger($LL.projectRemoveError()),
      );
      notifications.danger(await importErrorMessage(error, $LL));

      return false;
    }
  }

  function toggleClose() {
    if (projectId != '') {
      toggleUpdate();
    } else {
      toggleCreate();
    }
  }

  function onSubmit(e: Event) {
    e.preventDefault();

    const body: any = {
      projectKey: projectKey.toUpperCase(),
      name: projectName,
      isPublic,
      color,
    };

    // Only include description if it has a value
    if (description && description.trim() !== '') {
      body.description = description.trim();
    }

    // the admin endpoint needs to know what the project belongs to, the scoped endpoints take it from the path
    if (organizationId) body.organizationId = organizationId;
    if (departmentId) body.departmentId = departmentId;
    if (teamId) body.teamId = teamId;

    // a project with everything on doesn't need to say so, unless a template would turn some off
    // the server leaves the opt in ones off unless they are named, so only those to start on are sent
    const disabledFeatures = off.filter(
      feature => offeredFeatures().includes(feature) && !optInFeatures.includes(feature),
    );
    if (projectId === '' && templateId) body.templateId = templateId;
    if (projectId === '' && (disabledFeatures.length > 0 || templateId)) body.disabledFeatures = disabledFeatures;
    // those off unless asked for are named when they are to start on
    const enabledFeatures = optInFeatures.filter(feature => featureEnabled(off, feature));
    if (projectId === '' && enabledFeatures.length > 0) body.enabledFeatures = enabledFeatures;

    const url = projectId !== '' ? `${apiPrefix}/projects/${projectId}` : `${apiPrefix}/projects`;

    const method = projectId !== '' ? 'PUT' : 'POST';

    xfetch(url, {
      method,
      body,
    })
      .then(res => {
        if (!res.ok) {
          throw new Error(`HTTP error! status: ${res.status}`);
        }
        return res.json();
      })
      .then(async function (result) {
        if (projectId !== '') {
          notifications.success($LL.projectUpdateSuccess());
          handleUpdate();
          return;
        }

        const created = result.data;
        const importing = importIssues && jiraImport === 'available';
        if (importing && !(await startImport(created))) {
          return;
        }
        notifications.success($LL.projectCreateSuccess());
        handleCreate(created);
        if (importing) {
          router?.route(`${appRoutes.projects}/${created.id}/import`);
        }
      })
      .catch(function (error) {
        console.error('Project API error:', error);
        if (error?.[1]?.status === 409) {
          notifications.danger($LL.projectKeyExists());
        } else if (projectId !== '') {
          notifications.danger($LL.projectUpdateError());
        } else {
          notifications.danger($LL.projectCreateError());
        }
      });
  }

  // Validation for project key format (2-10 chars, alphanumeric uppercase)
  let projectKeyValid = $derived(() => {
    const keyRegex = /^[A-Z0-9]{2,10}$/;
    return projectKey === '' || keyRegex.test(projectKey.toUpperCase());
  });

  let createDisabled = $derived(
    projectName === '' ||
      projectKey === '' ||
      !projectKeyValid() ||
      projectKey.length < 2 ||
      projectKey.length > 10 ||
      (importIssues && (jiraConnectionId === '' || jiraProjectKey === '')),
  );

  function handleProjectKeyInput(event: Event) {
    const target = event.target as HTMLInputElement;
    projectKey = target.value.toUpperCase();
  }

  let focusInput: any;
  onMount(() => {
    loadTemplates();
    if (!inline) {
      focusInput?.focus();
    }
  });

  // Auto-format project key to uppercase
  $effect(() => {
    if (projectKey) {
      projectKey = projectKey.toUpperCase();
    }
  });
</script>

{#if inline}
  {@render projectForm()}
{:else}
  <Modal closeModal={toggleClose} ariaLabel={projectId ? $LL.modalUpdateProject() : $LL.modalCreateProject()}>
    {@render projectForm()}
  </Modal>
{/if}

{#snippet projectForm()}
  <form onsubmit={onSubmit} name="createProject">
    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectKey">
        {$LL.projectKey()}
      </label>
      <TextInput
        bind:value={projectKey}
        bind:this={focusInput}
        placeholder={$LL.projectKeyPlaceholder()}
        id="projectKey"
        name="projectKey"
        required
        maxlength="10"
        pattern={`[A-Z0-9]{2,10}`}
        oninput={handleProjectKeyInput}
        disabled={projectId !== ''}
        aria-describedby="projectKeyHelp"
        class={!projectKeyValid() ? 'border-red-500' : ''}
      />
      {#if !projectKeyValid() && projectKey !== ''}
        <p class="text-red-500 text-sm mt-1">
          {$LL.projectKeyValidationError()}
        </p>
      {/if}
      <p class="text-gray-500 text-sm mt-1" id="projectKeyHelp">
        {projectId ? '' : $LL.projectKeyHelp()}
        {$LL.projectKeyPermanent()}
      </p>
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectName">
        {$LL.name()}
      </label>
      <TextInput
        bind:value={projectName}
        placeholder={$LL.projectNamePlaceholder()}
        id="projectName"
        name="projectName"
        required
        maxlength="255"
      />
    </div>

    <div class="mb-4">
      <ColorPicker bind:value={color} name="projectColor" label={$LL.projectKeyColor()} />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectDescription">
        {$LL.description()}
      </label>
      <textarea
        bind:value={description}
        placeholder={$LL.projectDescriptionPlaceholder()}
        id="projectDescription"
        name="projectDescription"
        rows="3"
        class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent dark:bg-gray-700 dark:border-gray-600 dark:text-white dark:placeholder-gray-400"
      ></textarea>
    </div>

    <!-- a team's project is always open to the team -->
    {#if !teamId}
      <div class="mb-4">
        <Checkbox
          bind:checked={isPublic}
          id="projectIsPublic"
          name="projectIsPublic"
          label={departmentId ? $LL.projectPublicDepartment() : $LL.projectPublicOrganization()}
        />
        <p class="text-gray-500 dark:text-gray-400 text-sm mt-1">{$LL.projectPrivateHelp()}</p>
      </div>
    {/if}

    {#if !projectId}
      <fieldset class="mb-4 space-y-3 text-gray-800 dark:text-gray-200" data-testid="project-pattern">
        <legend class="block text-gray-700 font-bold mb-2 dark:text-gray-400">{$LL.projectPattern()}</legend>
        <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.projectPatternHint()}</p>
        <div class="flex flex-wrap gap-4">
          {#each projectPatterns as pattern (pattern.id)}
            <label class="flex cursor-pointer items-center gap-2">
              <input
                type="radio"
                name="projectPattern"
                value={pattern.id}
                checked={patternId === pattern.id}
                onchange={() => choosePattern(pattern.id)}
              />
              {pattern.name($LL)}
            </label>
          {/each}
        </div>
        {#if templates.length}
          <div class="flex flex-wrap items-center gap-4" data-testid="project-templates">
            <span class="font-semibold">{$LL.projectTemplates()}</span>
            {#each templates as template (template.id)}
              <label class="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  name="projectPattern"
                  value={template.id}
                  checked={templateId === template.id}
                  onchange={() => chooseTemplate(template)}
                />
                {template.name}
              </label>
            {/each}
          </div>
          {#if templateId}
            <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.projectTemplateChosenHint()}</p>
          {/if}
        {/if}
        <ProjectFeatureList bind:off idPrefix="create-feature" />
      </fieldset>
    {/if}

    {#if !projectId && jiraImport === 'available'}
      <div class="mb-4 space-y-3 rounded-lg border border-gray-200 dark:border-gray-700 p-3" data-testid="project-import-option">
        <Checkbox
          bind:checked={importIssues}
          id="projectImportIssues"
          name="projectImportIssues"
          label={$LL.projectImportAlso()}
        />
        {#if importIssues}
          <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.projectImportKeyHint()}</p>
          <JiraProjectPicker
            idPrefix="create"
            bind:connectionId={jiraConnectionId}
            bind:containerKey={jiraProjectKey}
            onchosen={fillFrom}
            {xfetch}
            {notifications}
          />
        {/if}
      </div>
    {:else if !projectId && jiraImport === 'subscribe'}
      <div data-testid="project-import-subscribe">
        <FeatureSubscribeBanner salesPitch={$LL.projectImportSubscribe()} />
      </div>
    {/if}

    <!-- Show scope information -->
    {#if teamId || departmentId || organizationId}
      <div class="mb-4 p-3 bg-blue-50 dark:bg-blue-900/20 rounded-lg">
        <p class="text-sm text-blue-700 dark:text-blue-300">
          <strong>{$LL.projectScope()}:</strong>
          {#if teamId}
            {$LL.team()}
          {:else if departmentId}
            {$LL.department()}
          {:else if organizationId}
            {$LL.organization()}
          {/if}
        </p>
      </div>
    {/if}

    <div>
      <div class="text-right">
        <SolidButton type="submit" disabled={createDisabled}>
          {projectId ? $LL.projectUpdate() : importIssues ? $LL.projectImportCreateAndImport() : $LL.projectCreate()}
        </SolidButton>
      </div>
    </div>
  </form>
{/snippet}
