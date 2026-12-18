<script lang="ts">
  import { onMount } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { normalizeContactValue, validContactValue } from './contactValues';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ContactFieldType, ContactSection, MemberContacts } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the organization API path */
    apiPrefix: string;
    userId: string;
    name: string;
    /** hiding a value is the person's own choice */
    isSelf?: boolean;
    /** which of the organization's fields to edit */
    section?: ContactSection;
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
    section = 'contact',
    toggleClose = () => {},
    handleSaved = () => {},
  }: Props = $props();

  let contacts = $state<MemberContacts>();
  let busy = $state(false);
  // values as loaded, one that is left alone isn't checked
  let loaded: Record<string, string> = {};
  let errors = $state<Record<string, string>>({});

  const title = $derived(section === 'about' ? $LL.contactSectionAbout() : $LL.contactDetails());
  const fields = $derived(contacts?.fields.filter(field => (field.section ?? 'contact') === section) ?? []);
  const url = $derived(`${apiPrefix}/users/${userId}/contacts`);
  const inputTypes = { text: 'text', phone: 'tel', email: 'email', link: 'url' };

  function invalidMessage(type: ContactFieldType) {
    if (type === 'phone') return $LL.contactInvalidPhone();
    if (type === 'email') return $LL.contactInvalidEmail();
    if (type === 'link') return $LL.contactInvalidLink();
    return $LL.contactInvalidValue();
  }

  /** tidies the field as it will be stored and notes whether it is acceptable */
  function check(field: MemberContacts['fields'][number]) {
    if (field.value !== loaded[field.id]) {
      field.value = normalizeContactValue(field.type, field.value);
      if (!validContactValue(field.type, field.value)) {
        errors[field.id] = invalidMessage(field.type);
        return false;
      }
    }
    delete errors[field.id];
    return true;
  }

  onMount(() => {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        contacts = result.data;
        loaded = Object.fromEntries(result.data.fields.map((f: { id: string; value: string }) => [f.id, f.value]));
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
    const wrong = fields.filter(field => field.editable && !check(field));
    if (wrong.length > 0) {
      document.getElementById(`contact-${wrong[0].id}`)?.focus();
      return;
    }
    busy = true;

    const body = {
      fields: fields
        .filter(field => field.editable)
        .map(field => ({ fieldId: field.id, value: field.value, hidden: field.hidden })),
      ...(contacts.isAdmin && section === 'contact' ? { externalId: contacts.externalId } : {}),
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

<Modal closeModal={toggleClose} ariaLabel={title}>
  <!-- the browser's own checks refuse addresses and links the server takes -->
  <form class="space-y-4" novalidate onsubmit={save} data-testid="member-contacts-form">
    <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{title}: {name}</h3>

    {#if contacts}
      {#each fields as field (field.id)}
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
            dir={field.type === 'text' ? 'auto' : 'ltr'}
            placeholder={field.type === 'phone' && field.editable ? '+44 20 7946 0958' : ''}
            aria-invalid={!!errors[field.id]}
            aria-describedby={errors[field.id] ? `contact-error-${field.id}` : undefined}
            oninput={() => delete errors[field.id]}
            onchange={() => check(field)}
          />
          {#if errors[field.id]}
            <p id="contact-error-{field.id}" class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">
              {errors[field.id]}
            </p>
          {/if}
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

      {#if contacts.isAdmin && section === 'contact'}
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
