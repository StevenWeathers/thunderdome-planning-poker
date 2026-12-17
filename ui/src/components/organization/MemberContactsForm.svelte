<script lang="ts">
  import { onMount } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { MemberContacts } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the organization API path */
    apiPrefix: string;
    userId: string;
    name: string;
    /** hiding a value is the person's own choice */
    isSelf?: boolean;
    toggleClose?: () => void;
    handleSaved?: () => void;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    userId,
    name,
    isSelf = false,
    toggleClose = () => {},
    handleSaved = () => {},
  }: Props = $props();

  let contacts = $state<MemberContacts>();
  let busy = $state(false);

  const url = $derived(`${apiPrefix}/users/${userId}/contacts`);
  const inputTypes = { text: 'text', phone: 'tel', email: 'email', link: 'url' };

  onMount(() => {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        contacts = result.data;
      })
      .catch(() => {
        notifications.danger($LL.contactGetError());
        toggleClose();
      });
  });

  function errorMessage(code: string) {
    if (code === 'CONTACT_VALUE_INVALID') return $LL.contactInvalidValue();
    if (code === 'DUPLICATE_EXTERNAL_ID') return $LL.contactDuplicateExternalId();
    return $LL.contactSaveError();
  }

  function save(event: Event) {
    event.preventDefault();
    if (!contacts) return;
    busy = true;

    const body = {
      fields: contacts.fields
        .filter(field => field.editable)
        .map(field => ({ fieldId: field.id, value: field.value, hidden: field.hidden })),
      ...(contacts.isAdmin ? { externalId: contacts.externalId } : {}),
    };
    xfetch(url, { method: 'PUT', body })
      .then(() => {
        notifications.success($LL.contactSaved());
        handleSaved();
        toggleClose();
      })
      .catch(async error => {
        notifications.danger(errorMessage(await apiErrorCode(error)));
      })
      .finally(() => {
        busy = false;
      });
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.contactDetails()}>
  <form class="space-y-4" onsubmit={save} data-testid="member-contacts-form">
    <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{$LL.contactDetails()}: {name}</h3>

    {#if contacts}
      {#each contacts.fields as field (field.id)}
        <div>
          <label class="mb-1 block font-bold text-gray-700 dark:text-gray-400" for="contact-{field.id}">
            {field.name}
          </label>
          <TextInput
            id="contact-{field.id}"
            type={inputTypes[field.type]}
            bind:value={field.value}
            maxlength={256}
            disabled={!field.editable}
          />
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {#if !field.editable}
              <span>{$LL.contactReadOnly()}</span>
            {/if}
            {#if field.updatedAt}
              <span>
                {$LL.contactUpdatedBy({
                  name: field.updatedByName || '—',
                  date: new Date(field.updatedAt).toLocaleDateString(),
                })}
              </span>
            {/if}
          </div>
          {#if isSelf && field.memberEditable && field.visibility === 'members'}
            <label class="mt-1 flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              <input type="checkbox" bind:checked={field.hidden} />
              {$LL.contactHide()}
            </label>
          {/if}
        </div>
      {/each}

      {#if contacts.isAdmin}
        <div>
          <label class="mb-1 block font-bold text-gray-700 dark:text-gray-400" for="contactExternalId">
            {$LL.contactExternalId()}
          </label>
          <TextInput id="contactExternalId" bind:value={contacts.externalId} maxlength={128} />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{$LL.contactExternalIdHelp()}</p>
        </div>
      {/if}

      <div class="text-right">
        <SolidButton type="submit" disabled={busy} testid="member-contacts-save">{$LL.contactSave()}</SolidButton>
      </div>
    {/if}
  </form>
</Modal>
