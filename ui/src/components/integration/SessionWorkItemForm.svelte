<script lang="ts">
  import { readable } from 'svelte/store';

  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SessionWorkItemBadge from './SessionWorkItemBadge.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { useIssueLinks } from './issueLinks';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { SessionWorkItem } from '../../types/workitem';

  interface Props {
    /** which of the session's records, as its API path names them */
    records: 'actions' | 'stories' | 'feedback';
    recordId: string;
  }

  let { records, recordId }: Props = $props();

  type ProjectChoice = { id: string; name: string };

  const session = useIssueLinks();
  const workItems = session?.workItems ?? readable<SessionWorkItem[]>([]);
  const viewOnly = useViewOnly();

  const linked = $derived($workItems.some(entry => entry.recordId === recordId));
  const canCreate = $derived(!viewOnly() && $user.rank !== 'GUEST');
  const lastProject = 'thunderdome.sessionWorkItemProject';

  let open = $state(false);
  let projects = $state<ProjectChoice[]>([]);
  let loaded = $state(false);
  let projectId = $state('');
  let techDebt = $state(false);
  let saving = $state(false);

  const path = $derived(`${session?.path}/${records}/${recordId}/work-item`);

  function remembered() {
    try {
      return localStorage.getItem(lastProject) ?? '';
    } catch {
      return '';
    }
  }

  function remember(id: string) {
    try {
      localStorage.setItem(lastProject, id);
    } catch {
      // the choice is only for convenience
    }
  }

  function start() {
    open = true;
    techDebt = false;
    loaded = false;
    session!
      .xfetch(`/api/users/${$user.id}/projects?limit=100`)
      .then(res => res.json())
      .then(result => {
        projects = result.data ?? [];
        const last = remembered();
        projectId = projects.some(project => project.id === last)
          ? last
          : projects.length === 1
            ? projects[0].id
            : '';
        loaded = true;
      })
      .catch(() => {
        open = false;
        session!.notifications().danger($LL.myProjectsError());
      });
  }

  const failures: Record<string, () => string> = {
    SESSION_WORK_ITEM_EXISTS: () => $LL.sessionWorkItemExists(),
    SESSION_RECORD_NOT_FOUND: () => $LL.sessionWorkItemRecordGone(),
    PROJECT_MEMBERSHIP_REQUIRED: () => $LL.sessionWorkItemNotMember(),
  };

  function create() {
    if (saving || projectId === '') {
      return;
    }
    saving = true;

    session!
      .xfetch(path, { method: 'POST', body: { projectId, ...(techDebt ? { techDebt } : {}) } })
      .then(res => res.json())
      .then(result => {
        remember(projectId);
        open = false;
        session!.notifications().success($LL.sessionWorkItemCreated({ key: result.data.item.itemKey }));
      })
      .catch(async error => {
        const message = failures[await apiErrorCode(error)];
        session!.notifications().danger(message ? message() : $LL.sessionWorkItemCreateError());
      })
      .finally(() => {
        saving = false;
        session!.loadWorkItems();
      });
  }

  function unlink() {
    session!
      .xfetch(path, { method: 'DELETE' })
      .then(() => session!.notifications().success($LL.sessionWorkItemUnlinked()))
      .catch(() => session!.notifications().danger($LL.sessionWorkItemUnlinkError()))
      .finally(() => session!.loadWorkItems());
  }
</script>

{#if session && AppConfig.FeatureProject && recordId && (linked || canCreate)}
  <div class="space-y-2 border-t border-gray-200 pt-4 dark:border-gray-700" data-testid="session-work-item-form">
    <div class="text-lg text-gray-700 dark:text-gray-300">{$LL.sessionWorkItemTitle()}</div>

    {#if linked}
      <div class="flex flex-wrap items-center gap-3">
        <SessionWorkItemBadge {recordId} />
        {#if canCreate}
          <HollowButton color="red" onClick={unlink} testid="session-work-item-unlink">
            {$LL.sessionWorkItemUnlink()}
          </HollowButton>
        {/if}
      </div>
    {:else if !open}
      <HollowButton color="blue" onClick={start} testid="session-work-item-new">
        {$LL.sessionWorkItemCreate()}
      </HollowButton>
    {:else}
      <div class="space-y-3 rounded-lg border border-gray-200 p-3 dark:border-gray-600">
        {#if loaded && projects.length === 0}
          <p class="text-sm dark:text-gray-300">{$LL.sessionWorkItemNoProjects()}</p>
        {:else if loaded}
          <label
            for="session-work-item-project"
            class="block text-sm font-bold text-gray-700 dark:text-gray-400"
          >
            {$LL.project()}
          </label>
          <SelectInput bind:value={projectId} id="session-work-item-project">
            <option value="" disabled>{$LL.selectProject()}</option>
            {#each projects as project (project.id)}
              <option value={project.id}>{project.name}</option>
            {/each}
          </SelectInput>
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.sessionWorkItemNotice()}</p>
          {#if records === 'actions'}
            <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              <input type="checkbox" bind:checked={techDebt} data-testid="session-work-item-tech-debt" />
              {$LL.techDebtCreateFromAction()}
            </label>
          {/if}
        {/if}

        <div class="flex flex-wrap justify-end gap-2">
          <HollowButton color="blue" onClick={() => (open = false)} testid="session-work-item-cancel">
            {$LL.cancel()}
          </HollowButton>
          <SolidButton onClick={create} disabled={projectId === '' || saving} testid="session-work-item-create">
            {$LL.sessionWorkItemCreate()}
          </SolidButton>
        </div>
      </div>
    {/if}
  </div>
{/if}
