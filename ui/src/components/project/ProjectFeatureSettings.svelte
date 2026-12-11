<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import ProjectFeatureList from './ProjectFeatureList.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectFeature } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the features the project has turned off */
    disabled: ProjectFeature[];
    onSaved: (disabled: ProjectFeature[]) => void;
  }

  let { xfetch, notifications, projectId, disabled, onSaved }: Props = $props();

  // includes those the instance doesn't have, so saving keeps them as they were
  let off = $state<ProjectFeature[]>(untrack(() => [...disabled]));
  let saving = $state(false);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;
    xfetch(`/api/projects/${projectId}/features`, { method: 'PUT', body: { disabled: off } })
      .then(res => res.json())
      .then(result => {
        off = result.data.disabled;
        notifications.success($LL.projectFeaturesSaved());
        onSaved(result.data.disabled);
      })
      .catch(() => {
        notifications.danger($LL.projectFeaturesSaveError());
      })
      .finally(() => {
        saving = false;
      });
  }
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-features">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectFeaturesTitle()}</h2>
  <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.projectFeaturesHint()}</p>
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <ProjectFeatureList bind:off idPrefix="settings-feature" />
    <div class="flex justify-end">
      <SolidButton type="submit" disabled={saving} testid="project-features-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</div>
