<script lang="ts">
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { LOGO_MAX_BYTES, logoSrc } from './entityColor';
  import EntityTile from './EntityTile.svelte';
  import ProjectKeyTag from './ProjectKeyTag.svelte';
  import HollowButton from './HollowButton.svelte';
  import DeleteConfirmation from './DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from './FeatureSubscribeBanner.svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin } from '../../validationUtils';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    /** the address of what the logo is for, such as /api/teams/{id}, which the logo itself is under */
    apiPath: string;
    name: string;
    color?: string;
    /** the key of a project, whose tag the logo goes in front of. Left out for a tile of initials. */
    projectKey?: string;
    /** when the logo was uploaded, 0 or not set when there is none */
    logoVersion?: number;
    /** whether the person may change the logo: they administer what it is for */
    canEdit?: boolean;
    /** whether what it is for may have one uploaded, which a subscription decides when they are in use */
    subscribed?: boolean;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let {
    apiPath,
    name,
    color = 'gray',
    projectKey = '',
    logoVersion = $bindable(0),
    canEdit = false,
    subscribed = true,
    notifications,
    xfetch,
  }: Props = $props();

  // with subscriptions on, a logo is for what is subscribed to, which global admins may do for any
  const paid = $derived(!AppConfig.SubscriptionsEnabled || subscribed || validateUserIsAdmin($user));
  const hasLogo = $derived(Boolean(logoVersion));
  const canUpload = $derived(AppConfig.FeatureLogoUploads && canEdit);
  const canRemove = $derived(hasLogo && canEdit);

  let fileInput: HTMLInputElement | undefined = $state();
  let uploading = $state(false);
  let showRemove = $state(false);

  async function handleFile(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) {
      return;
    }
    if (file.size > LOGO_MAX_BYTES) {
      notifications.danger($LL.logoUploadTooLarge());
      return;
    }

    uploading = true;
    try {
      const result = await xfetch(`${apiPath}/logo`, { method: 'POST', body: file }).then(res => res.json());
      logoVersion = result.data.logoVersion;
      notifications.success($LL.logoUploadSuccess());
    } catch (error) {
      const messages: Record<string, () => string> = {
        IMAGE_TOO_LARGE: $LL.logoUploadTooLarge,
        IMAGE_INVALID: $LL.logoUploadInvalid,
        IMAGE_DIMENSIONS_TOO_LARGE: $LL.logoUploadDimensions,
      };
      const message = messages[await apiErrorCode(error)];
      notifications.danger(message ? message() : $LL.logoUploadError());
    } finally {
      uploading = false;
    }
  }

  function toggleRemove() {
    showRemove = !showRemove;
  }

  function handleRemove() {
    xfetch(`${apiPath}/logo`, { method: 'DELETE' })
      .then(() => {
        logoVersion = 0;
        showRemove = false;
        notifications.success($LL.logoRemoveSuccess());
      })
      .catch(() => {
        showRemove = false;
        notifications.danger($LL.logoRemoveError());
      });
  }
</script>

{#if canUpload || canRemove}
  <div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="logo-upload">
    <h2 class="block text-gray-700 font-bold mb-2 dark:text-gray-400">{$LL.logo()}</h2>
    <div class="flex flex-wrap items-center gap-4">
      {#if projectKey}
        <ProjectKeyTag {projectKey} {color} logo={logoSrc(apiPath, logoVersion)} testid="logo-preview" />
      {:else}
        <EntityTile {name} {color} logo={logoSrc(apiPath, logoVersion)} size="lg" testid="logo-preview" />
      {/if}
      {#if canUpload && paid}
        <input
          bind:this={fileInput}
          type="file"
          accept="image/png,image/jpeg,image/gif,image/webp"
          class="hidden"
          aria-label={$LL.logoUploadPicture()}
          data-testid="logo-file"
          onchange={handleFile}
        />
        <HollowButton
          color="blue"
          size="small"
          disabled={uploading}
          onClick={() => fileInput?.click()}
          testid="logo-upload-button"
        >
          {hasLogo ? $LL.logoReplace() : $LL.logoUploadPicture()}
        </HollowButton>
      {/if}
      {#if canRemove}
        <HollowButton color="red" size="small" disabled={uploading} onClick={toggleRemove} testid="logo-remove-button">
          {$LL.logoRemove()}
        </HollowButton>
      {/if}
    </div>
    {#if canUpload && paid}
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">{$LL.logoUploadHint()}</p>
    {:else if canUpload}
      <FeatureSubscribeBanner salesPitch={$LL.logoUploadSubscribePitch()} />
    {/if}
  </div>
{/if}

{#if showRemove}
  <DeleteConfirmation
    toggleDelete={toggleRemove}
    handleDelete={handleRemove}
    confirmText={$LL.logoRemoveConfirm()}
    confirmBtnText={$LL.logoRemove()}
    permanent={false}
    ariaLabel={$LL.logoRemove()}
  />
{/if}
