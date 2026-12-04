<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemLookup } from '../../types/workitem';

  interface Props {
    /** the API path of the roadmap */
    roadmapPrefix: string;
    /** the API path of the owner of the roadmap, whose projects the work item can be made in */
    apiPrefix: string;
    toggleClose: () => void;
    /** told once the work item is made, and put on the roadmap when it could be */
    handleCreated: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { roadmapPrefix, apiPrefix, toggleClose, handleCreated, xfetch, notifications }: Props = $props();

  type ProjectOption = { id: string; name: string };

  // a project's own roadmap holds the work of that project only
  const ownProject = $derived(apiPrefix.match(/^\/api\/projects\/([^/]+)$/)?.[1] ?? '');

  let projects = $state<ProjectOption[]>([]);
  // a project's own roadmap starts on that project; the form is opened afresh for each roadmap
  // svelte-ignore state_referenced_locally
  let projectId = $state(ownProject);
  let types = $state<ItemLookup[]>([]);
  let typeId = $state('');
  let title = $state('');
  let startDate = $state('');
  let endDate = $state('');
  let saving = $state(false);
  let focusInput: any;
  // a slower, older project's types must not replace the chosen one's
  let request = 0;

  function getTypes(id: string) {
    const current = ++request;
    types = [];
    typeId = '';
    if (!id) {
      return;
    }

    xfetch(`/api/projects/${id}/item-options`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        // the epic, which is what a roadmap plans, else what is highest in the hierarchy
        types = (result.data.types as ItemLookup[]).filter(type => !type.hidden);
        const lowest = Math.min(...types.map(type => type.hierarchyLevel));
        typeId = (types.find(type => type.isGlobal && type.key === 'epic') ?? types.find(type => type.hierarchyLevel === lowest))?.id ?? '';
      })
      .catch(() => {
        notifications.danger($LL.workItemLookupsError());
      });
  }

  async function create(event: Event) {
    event.preventDefault();
    saving = true;

    let itemId = '';
    try {
      const result = await (
        await xfetch(`/api/projects/${projectId}/items`, {
          method: 'POST',
          body: { title, typeId, startDate, endDate },
        })
      ).json();
      itemId = result.data.id;
    } catch {
      saving = false;
      notifications.danger($LL.workItemSaveError());
      return;
    }

    try {
      await xfetch(`${roadmapPrefix}/items`, { method: 'POST', body: { itemId } });
      notifications.success($LL.roadmapItemCreated());
    } catch {
      // it exists, so it can still be added from the list of what could be
      notifications.danger($LL.roadmapItemsAddError());
    }
    handleCreated();
  }

  onMount(() => {
    if (ownProject) {
      getTypes(ownProject);
    } else {
      xfetch(`${apiPrefix}/projects?limit=100`)
        .then(res => res.json())
        .then(result => {
          projects = (result.data ?? []).map((project: ProjectOption) => ({ id: project.id, name: project.name }));
          if (projects.length === 1) {
            projectId = projects[0].id;
            getTypes(projectId);
          }
        })
        .catch(() => {
          notifications.danger($LL.myProjectsError());
        });
    }
    focusInput?.focus();
  });

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.roadmapCreateItem()} widthClasses="md:w-1/2">
  <form onsubmit={create} name="roadmap-create-item" class="space-y-4">
    {#if !ownProject}
      <div>
        <label class={labelClass} for="roadmapItemProject">{$LL.project()}</label>
        <SelectInput
          bind:value={projectId}
          id="roadmapItemProject"
          onchange={() => getTypes(projectId)}
          required
        >
          <option value="" disabled>{$LL.project()}</option>
          {#each projects as project (project.id)}
            <option value={project.id}>{project.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
    <div>
      <label class={labelClass} for="roadmapItemType">{$LL.workItemType()}</label>
      <SelectInput bind:value={typeId} id="roadmapItemType" required>
        {#each types as type (type.id)}
          <option value={type.id}>{type.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="roadmapItemTitle">{$LL.workItemTitle()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="roadmapItemTitle" maxlength={255} required />
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="roadmapItemStart">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="roadmapItemStart" type="date" />
      </div>
      <div>
        <label class={labelClass} for="roadmapItemEnd">{$LL.workItemEndDate()}</label>
        <TextInput bind:value={endDate} id="roadmapItemEnd" type="date" />
      </div>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || !projectId || !typeId || title.trim() === ''} testid="roadmap-item-create">
        {$LL.create()}
      </SolidButton>
    </div>
  </form>
</Modal>
