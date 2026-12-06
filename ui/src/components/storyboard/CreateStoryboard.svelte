<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import { user } from '../../stores';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import ProjectTeamSelect from '../project/ProjectTeamSelect.svelte';
  import type { ProjectTeam } from '../../types/project';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SelectWithSubtext from '../forms/SelectWithSubtext.svelte';
  import { Crown, Lock } from '@lucide/svelte';
  import EstimationScaleSelect from './EstimationScaleSelect.svelte';
  import { isUnsubscribedOrganization } from '../subscription/orgSubscription';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ColorLegend, ColorLegendTemplate, StoryboardEstimationScale, StoryboardTemplate } from '../../types/storyboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: any;
    apiPrefix?: string;
    scope?: 'user' | 'team' | 'project';
    colorLegend?: Array<ColorLegend>;
    teamId?: string;
    organizationId?: string;
    subscribed?: boolean;
    /** project teams the user can create the storyboard for */
    projectTeams?: ProjectTeam[];
  }

  let {
    xfetch,
    notifications,
    router,
    apiPrefix = '/api',
    scope = 'user',
    colorLegend = [],
    teamId = '',
    organizationId = '',
    subscribed = false,
    projectTeams = [],
  }: Props = $props();

  let projectTeamId = $state('');
  const projectTeamQuery = () => (projectTeamId ? `?teamId=${projectTeamId}` : '');

  const { SubscriptionsEnabled } = AppConfig;

  type TeamOption = {
    id: string;
    name: string;
  };

  type ColorLegendTemplateOption = ColorLegendTemplate & {
    displayName: string;
  };

  let storyboardName = $state('');
  let joinCode = $state('');
  let facilitatorCode = $state('');
  let selectedTeam = $state('');
  let teams: Array<TeamOption> = $state([]);
  let availableTemplates: Array<ColorLegendTemplate> = $state([]);
  let selectedTemplateId = $state('');
  let selectedColorLegend: Array<ColorLegend> = $state([]);
  let templateScopeTeamId = $state('');
  let templateScopeOrganizationId = $state('');
  let canCopyFromTemplate = $state(!SubscriptionsEnabled);
  let templateAccessLoaded = $state(false);
  let templatesLoaded = $state(false);
  let isLoadingTemplates = $state(false);
  let publicScales: Array<StoryboardEstimationScale> = $state([]);
  let privateScales: Array<StoryboardEstimationScale> = $state([]);
  let selectedScaleId = $state('');
  // the structures a new storyboard can start from, blank when none is picked
  let boardTemplates: Array<StoryboardTemplate> = $state([]);
  let selectedBoardTemplateId = $state('');
  const selectedBoardTemplate = $derived(boardTemplates.find(template => template.id === selectedBoardTemplateId));

  const boardTemplateLabel = (template: StoryboardTemplate) => {
    if (template.teamId) return `${$LL.storyboardTemplateScopeTeam()}: ${template.name}`;
    if (template.organizationId) return `${$LL.storyboardTemplateScopeOrganization()}: ${template.name}`;
    return template.name;
  };
  // the most specific scales are listed first
  const estimationScales = $derived([...privateScales, ...publicScales]);

  /** @type {TextInput} */
  let storyboardNameTextInput: { focus: () => void } | undefined = $state();

  function cloneLegend(legend: Array<ColorLegend>): Array<ColorLegend> {
    return legend.map(item => ({ ...item }));
  }

  function resetTemplateSelection() {
    availableTemplates = [];
    selectedTemplateId = '';
    selectedColorLegend = cloneLegend(colorLegend);
    templatesLoaded = false;
  }

  function getTemplateLabel(template: ColorLegendTemplate) {
    return `${template.teamId ? 'Team' : 'Organization'}: ${template.name}`;
  }

  function applyTemplate(templateId: string) {
    const template = availableTemplates.find(item => item.id === templateId);
    if (!template) {
      return;
    }

    selectedColorLegend = cloneLegend(template.colorLegend);
  }

  function handleTemplateSelect(event: CustomEvent<ColorLegendTemplateOption>) {
    selectedTemplateId = event.detail.id;
    applyTemplate(selectedTemplateId);
  }

  async function loadSelectedTeamTemplateAccess(teamSelectionId: string) {
    if (!teamSelectionId) {
      templateScopeTeamId = '';
      templateScopeOrganizationId = '';
      canCopyFromTemplate = false;
      templateAccessLoaded = true;
      return;
    }

    try {
      const response = await xfetch(`/api/teams/${teamSelectionId}`);
      const result = await response.json();

      templateScopeTeamId = teamSelectionId;
      templateScopeOrganizationId = result.data.team?.organization_id ?? '';
      canCopyFromTemplate = !SubscriptionsEnabled || Boolean(result.data.team?.subscribed);
    } catch {
      canCopyFromTemplate = false;
      templateScopeTeamId = '';
      templateScopeOrganizationId = '';
      notifications.danger('Failed to get color legend template access');
    } finally {
      templateAccessLoaded = true;
    }
  }

  async function loadTemplates() {
    if ((!templateScopeTeamId && !templateScopeOrganizationId) || !canCopyFromTemplate || templatesLoaded) {
      return;
    }

    isLoadingTemplates = true;
    try {
      const requests: Array<Promise<Array<ColorLegendTemplate>>> = [];

      if (templateScopeTeamId) {
        requests.push(
          xfetch(`/api/teams/${templateScopeTeamId}/color-legend-templates`)
            .then(res => res.json())
            .then(result => result.data as Array<ColorLegendTemplate>),
        );
      }

      if (templateScopeOrganizationId) {
        requests.push(
          xfetch(`/api/organizations/${templateScopeOrganizationId}/color-legend-templates`)
            .then(res => res.json())
            .then(result => result.data as Array<ColorLegendTemplate>)
            .catch(async error => {
              if (await isUnsubscribedOrganization(error)) {
                return [];
              }
              throw error;
            }),
        );
      }

      const results = await Promise.all(requests);
      availableTemplates = results.flatMap(result => result);
      templatesLoaded = true;
    } catch (error: any) {
      // project members outside the team and organization can't read their templates, which isn't an error here
      if (scope !== 'project' || error?.[1]?.status !== 403) {
        notifications.danger('Failed to load color legend templates');
      } else {
        templatesLoaded = true;
      }
    } finally {
      isLoadingTemplates = false;
    }
  }

  const templateOptions = $derived(
    availableTemplates.map(template => ({
      ...template,
      displayName: getTemplateLabel(template),
    })),
  );

  $effect(() => {
    if (scope !== 'user') {
      return;
    }

    resetTemplateSelection();
    templateAccessLoaded = false;
    void loadSelectedTeamTemplateAccess(selectedTeam);
  });

  $effect(() => {
    if (scope === 'user') {
      return;
    }

    templateScopeTeamId = projectTeamId || teamId;
    templateScopeOrganizationId = organizationId;
    canCopyFromTemplate = !SubscriptionsEnabled || subscribed;
    templateAccessLoaded = true;
  });

  $effect(() => {
    if (!templateAccessLoaded || !canCopyFromTemplate) {
      return;
    }

    if (!templateScopeTeamId && !templateScopeOrganizationId) {
      return;
    }

    void loadTemplates();
  });

  function getScales(endpoint: string): Promise<Array<StoryboardEstimationScale>> {
    return xfetch(endpoint)
      .then(res => res.json())
      .then(result => result.data);
  }

  $effect(() => {
    const scopeTeamId = templateScopeTeamId;
    const scopeOrganizationId = templateScopeOrganizationId;
    const allowed = canCopyFromTemplate;
    let outdated = false;

    // drop a selection that belongs to the previous scope
    untrack(() => {
      privateScales = [];
      if (!publicScales.some(scale => scale.id === selectedScaleId)) {
        selectedScaleId = '';
      }
    });

    if (!allowed) {
      return;
    }

    // the project endpoint lists its team's and organization's scales together
    const prefixes =
      scope === 'project'
        ? [apiPrefix]
        : [
            ...(scopeTeamId ? [`/api/teams/${scopeTeamId}`] : []),
            ...(scopeOrganizationId ? [`/api/organizations/${scopeOrganizationId}`] : []),
          ];

    const query = scope === 'project' && scopeTeamId && scopeTeamId !== teamId ? `?teamId=${scopeTeamId}` : '';

    void Promise.allSettled(prefixes.map(prefix => getScales(`${prefix}/estimation-scales${query}`))).then(results => {
      if (outdated) {
        return;
      }
      privateScales = results.flatMap(result => (result.status === 'fulfilled' ? result.value : []));
      // organization scales are forbidden to team members outside the organization, which isn't an error here
      if (results.some(result => result.status === 'rejected' && result.reason?.[1]?.status !== 403)) {
        notifications.danger($LL.storyboardPointScalesError());
      }
    });

    return () => {
      outdated = true;
    };
  });

  // a person outside the team can only start from the built in templates
  $effect(() => {
    const scopeTeamId = templateScopeTeamId;
    if (!templateAccessLoaded) {
      return;
    }
    let outdated = false;
    untrack(() => {
      boardTemplates = [];
      selectedBoardTemplateId = '';
    });
    const list = (endpoint: string) =>
      xfetch(endpoint)
        .then(res => res.json())
        .then(result => result.data as Array<StoryboardTemplate>);
    const request = scopeTeamId
      ? list(`/api/teams/${scopeTeamId}/storyboard-templates/available`).catch(() => list('/api/storyboard-templates'))
      : list('/api/storyboard-templates');
    request
      .then(templates => {
        if (!outdated) {
          boardTemplates = templates;
        }
      })
      .catch(() => {
        if (!outdated) {
          notifications.danger($LL.storyboardTemplatesError());
        }
      });

    return () => {
      outdated = true;
    };
  });

  function createStoryboard(e: SubmitEvent) {
    e.preventDefault();
    let endpoint = scope === 'project' ? `${apiPrefix}/storyboards${projectTeamQuery()}` : `${apiPrefix}/users/${$user.id}/storyboards`;
    const body = {
      storyboardName,
      joinCode,
      facilitatorCode,
      ...(selectedColorLegend.length > 0 ? { colorLegend: selectedColorLegend } : {}),
      ...(selectedScaleId ? { estimationScaleId: selectedScaleId } : {}),
      ...(selectedBoardTemplateId ? { templateId: selectedBoardTemplateId } : {}),
    };

    if (scope !== 'project' && selectedTeam !== '') {
      endpoint = `/api/teams/${selectedTeam}/users/${$user.id}/storyboards`;
    }

    xfetch(endpoint, { body })
      .then(res => res.json())
      .then(function ({ data }) {
        router.route(`${appRoutes.storyboard}/${data.id}`);
      })
      .catch(function (error) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result: any) {
            notifications.danger(`Error encountered creating storyboard : ${result.error}`);
          });
        } else {
          notifications.danger(`Error encountered creating storyboard`);
        }
      });
  }

  function getTeams() {
    xfetch(`/api/users/${$user.id}/teams?limit=100`)
      .then(res => res.json())
      .then(function (result) {
        // sessions can't be added to a team that is only viewed
        teams = result.data.filter((team: { role?: string }) => team.role !== 'VIEWER');
      })
      .catch(function () {
        notifications.danger($LL.getTeamsError());
      });
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.register);
    }

    selectedColorLegend = cloneLegend(colorLegend);

    getTeams();
    getScales('/api/estimation-scales/public')
      .then(scales => {
        publicScales = scales;
      })
      .catch(() => {
        notifications.danger($LL.storyboardPointScalesError());
      });

    // Focus the storyboard name input field
    storyboardNameTextInput?.focus();
  });
</script>

<form onsubmit={createStoryboard} name="createStoryboard">
  {#if scope === 'project'}
    <ProjectTeamSelect teams={projectTeams} bind:value={projectTeamId} onchange={resetTemplateSelection} />
  {/if}

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="storyboardName">
      {$LL.storyboardName()}
    </label>
    <div class="control">
      <TextInput
        name="storyboardName"
        bind:value={storyboardName}
        bind:this={storyboardNameTextInput}
        placeholder={$LL.storyboardNamePlaceholder()}
        id="storyboardName"
        required
      />
    </div>
  </div>

  {#if scope === 'user' && apiPrefix === '/api' && $user.rank !== 'GUEST'}
    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="selectedTeam">
        {$LL.associateTeam()}
        {#if !AppConfig.RequireTeams}{$LL.optional()}
        {/if}
      </label>
      <SelectInput bind:value={selectedTeam} id="selectedTeam" name="selectedTeam">
        <option value="" disabled>{$LL.selectTeam()}</option>
        {#each teams as team}
          <option value={team.id}>
            {team.name}
          </option>
        {/each}
      </SelectInput>
    </div>
  {/if}

  {#if templateAccessLoaded && canCopyFromTemplate && (templateScopeTeamId || templateScopeOrganizationId)}
    <div
      class="mb-4 space-y-3 rounded-lg border border-gray-200 bg-gray-50 p-4 dark:border-gray-700 dark:bg-gray-900/60"
    >
      <p class="text-sm text-gray-600 dark:text-gray-400">
        Start this storyboard with a saved team or organization color legend.
      </p>

      {#if availableTemplates.length > 0}
        <div class="space-y-2">
          <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="templateSelector">
            Color Legend
          </label>
          <SelectWithSubtext
            items={templateOptions}
            label="Select a color legend template..."
            selectedItemId={selectedTemplateId}
            itemType="color_legend_template"
            nameField="displayName"
            on:change={handleTemplateSelect}
          />
        </div>
      {:else if isLoadingTemplates}
        <p class="text-sm text-gray-600 dark:text-gray-400">Loading color legend templates...</p>
      {:else}
        <p class="text-sm text-gray-600 dark:text-gray-400">
          No color legend templates are available for this scope yet.
        </p>
      {/if}
    </div>
  {/if}

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="boardTemplate">
      {$LL.storyboardTemplateStartFrom()}
    </label>
    <SelectInput bind:value={selectedBoardTemplateId} id="boardTemplate" name="boardTemplate" data-testid="board-template-select">
      <option value="">{$LL.storyboardTemplateBlank()}</option>
      {#each boardTemplates as template (template.id)}
        <option value={template.id}>{boardTemplateLabel(template)}</option>
      {/each}
    </SelectInput>
    {#if selectedBoardTemplate?.description}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="board-template-description">
        {selectedBoardTemplate.description}
      </p>
    {/if}
  </div>

  <div class="mb-4">
    <EstimationScaleSelect bind:value={selectedScaleId} scales={estimationScales} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
      {$LL.passCode()}
    </label>
    <div class="control">
      <TextInput
        name="joinCode"
        bind:value={joinCode}
        placeholder={$LL.optionalPasscodePlaceholder()}
        id="joinCode"
        icon={Lock}
      />
    </div>
    <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (joinCode = code)} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="facilitatorCode" id="facilitatorCodeLabel">
      {$LL.facilitatorCodeOptional()}
    </label>
    <div class="control">
      <TextInput
        name="facilitatorCode"
        bind:value={facilitatorCode}
        placeholder={$LL.facilitatorCodePlaceholder()}
        id="facilitatorCode"
        icon={Crown}
      />
    </div>
    <GenerateCodeButton describedBy="facilitatorCodeLabel" onGenerate={code => (facilitatorCode = code)} />
  </div>

  <div class="text-right">
    <SolidButton type="submit">{$LL.createStoryboard()}</SolidButton>
  </div>
</form>
