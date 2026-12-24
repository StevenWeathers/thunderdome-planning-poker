<script lang="ts">
  import FavoriteButton from '../global/FavoriteButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    projectName: string;
    /** whether it is one, which a list already knows. Left out, it is asked for. */
    favorite?: boolean;
    /** after it was marked or unmarked */
    onChange?: (favorite: boolean) => void;
  }

  let { xfetch, notifications, projectId, projectName, favorite, onChange }: Props = $props();
</script>

<FavoriteButton
  {xfetch}
  {notifications}
  url="/api/projects/{projectId}/favorite"
  addLabel={$LL.projectFavoriteAdd({ name: projectName })}
  removeLabel={$LL.projectFavoriteRemove({ name: projectName })}
  errorMessage={$LL.projectFavoriteError()}
  testid="project-favorite"
  {favorite}
  {onChange}
/>
