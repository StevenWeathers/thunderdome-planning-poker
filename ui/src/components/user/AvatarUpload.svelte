<script lang="ts">
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { AVATAR_MAX_BYTES, prepareAvatar } from './prepareAvatar';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    /** whose avatar it is */
    userId: string;
    /** the avatar setting, which says when it is a picture that was uploaded */
    avatar?: string | null;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { userId, avatar = $bindable(), notifications, xfetch }: Props = $props();

  const isUploaded = $derived((avatar ?? '').startsWith('upload-'));
  const isSelf = $derived(userId !== '' && userId === $user.id);
  const isAdmin = $derived(validateUserIsAdmin($user));
  // a registered person uploads their own picture, an admin may only take one away
  const canUpload = $derived(AppConfig.FeatureUserAvatarUploads && isSelf && $user.rank !== 'GUEST');
  const subscribed = $derived(!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed) || isAdmin);
  const canRemove = $derived(isUploaded && (isSelf || isAdmin));

  let fileInput: HTMLInputElement | undefined = $state();
  let uploading = $state(false);
  let showRemove = $state(false);

  function changed(setting: string) {
    avatar = setting;
    if (isSelf) {
      user.update({ ...$user, avatar: setting });
    }
  }

  async function handleFile(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const original = input.files?.[0];
    input.value = '';
    if (!original) {
      return;
    }

    uploading = true;
    try {
      const file = await prepareAvatar(original);
      if (file.size > AVATAR_MAX_BYTES) {
        notifications.danger($LL.avatarUploadTooLarge());
        return;
      }

      const result = await xfetch(`/api/users/${userId}/avatar`, { method: 'POST', body: file }).then(res =>
        res.json(),
      );
      changed(result.data.avatar);
      notifications.success($LL.avatarUploadSuccess());
    } catch (error) {
      const messages: Record<string, () => string> = {
        IMAGE_TOO_LARGE: $LL.avatarUploadTooLarge,
        IMAGE_INVALID: $LL.avatarUploadInvalid,
        IMAGE_DIMENSIONS_TOO_LARGE: $LL.avatarUploadDimensions,
      };
      const message = messages[await apiErrorCode(error)];
      notifications.danger(message ? message() : $LL.avatarUploadError());
    } finally {
      uploading = false;
    }
  }

  function toggleRemove() {
    showRemove = !showRemove;
  }

  function handleRemove() {
    xfetch(`/api/users/${userId}/avatar`, { method: 'DELETE' })
      .then(res => res.json())
      .then(result => {
        changed(result.data.avatar);
        showRemove = false;
        notifications.success($LL.avatarRemoveSuccess());
      })
      .catch(() => {
        showRemove = false;
        notifications.danger($LL.avatarRemoveError());
      });
  }
</script>

{#if canUpload && !subscribed}
  <FeatureSubscribeBanner salesPitch={$LL.avatarUploadSubscribePitch()} />
{:else if canUpload || canRemove}
  <div class="flex flex-wrap items-center gap-2" data-testid="avatar-upload">
    {#if canUpload}
      <input
        bind:this={fileInput}
        type="file"
        accept="image/png,image/jpeg,image/gif,image/webp"
        class="hidden"
        aria-label={$LL.avatarUploadPicture()}
        data-testid="avatar-file"
        onchange={handleFile}
      />
      <HollowButton
        color="blue"
        size="small"
        disabled={uploading}
        onClick={() => fileInput?.click()}
        testid="avatar-upload-button"
      >
        {isUploaded ? $LL.avatarReplacePicture() : $LL.avatarUploadPicture()}
      </HollowButton>
    {/if}
    {#if canRemove}
      <HollowButton color="red" size="small" disabled={uploading} onClick={toggleRemove} testid="avatar-remove-button">
        {$LL.avatarRemovePicture()}
      </HollowButton>
    {/if}
  </div>
  {#if canUpload}
    <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.avatarUploadHint()}</p>
  {/if}
{/if}

{#if showRemove}
  <DeleteConfirmation
    toggleDelete={toggleRemove}
    handleDelete={handleRemove}
    confirmText={$LL.avatarRemoveConfirm()}
    confirmBtnText={$LL.avatarRemovePicture()}
    permanent={false}
    ariaLabel={$LL.avatarRemovePicture()}
  />
{/if}
