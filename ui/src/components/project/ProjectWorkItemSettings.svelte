<script lang="ts">
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import ItemSettings from '../workitem/ItemSettings.svelte';
  import CustomFieldSettings from '../workitem/CustomFieldSettings.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** false for a project without a subscription, which keeps using what it has but can't change it */
    paid?: boolean;
  }

  let { xfetch, notifications, projectId, paid = true }: Props = $props();
</script>

<div class="mb-8" data-testid="project-work-item-settings">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectWorkItemsTitle()}</h2>
  {#if paid}
    <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.projectWorkItemsHint()}</p>
    <ItemSettings {xfetch} {notifications} isEntityAdmin={true} apiPrefix={`/api/projects/${projectId}`} />
    <div class="mt-8">
      <CustomFieldSettings
        {xfetch}
        {notifications}
        isEntityAdmin={true}
        apiPrefix={`/api/projects/${projectId}`}
        forProject
      />
    </div>
  {:else}
    <FeatureSubscribeBanner salesPitch={$LL.workItemSettingsSubscribe()} />
  {/if}
</div>
