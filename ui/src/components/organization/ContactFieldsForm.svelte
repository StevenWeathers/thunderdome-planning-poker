<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowDown, ArrowUp, Trash2 } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ContactField, ContactSection } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the organization API path */
    apiPrefix: string;
    toggleClose?: () => void;
    handleChanged?: () => void;
  }

  let { xfetch, notifications, apiPrefix, toggleClose = () => {}, handleChanged = () => {} }: Props = $props();

  const blank = (): ContactField => ({ id: '', name: '', type: 'text', visibility: 'members', memberEditable: false, section: 'contact' });

  let fields = $state<ContactField[]>([]);
  let added = $state<ContactField>(blank());
  let deleting = $state<ContactField>();

  const url = $derived(`${apiPrefix}/contact-fields`);
  const types = $derived([
    { value: 'text', label: $LL.contactFieldTypeText() },
    { value: 'phone', label: $LL.contactFieldTypePhone() },
    { value: 'email', label: $LL.contactFieldTypeEmail() },
    { value: 'link', label: $LL.contactFieldTypeLink() },
  ]);

  const sections = $derived<{ value: ContactSection; label: string }[]>([
    { value: 'contact', label: $LL.contactDetails() },
    { value: 'about', label: $LL.contactSectionAbout() },
  ]);
  const inSection = (section: ContactSection) => fields.filter(f => (f.section ?? 'contact') === section);

  function load() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        fields = result.data;
      })
      .catch(() => notifications.danger($LL.contactGetError()));
  }

  function errorMessage(code: string) {
    if (code === 'DUPLICATE_CONTACT_FIELD') return $LL.contactDuplicateField();
    if (code === 'CONTACT_FIELD_RESERVED') return $LL.contactReservedField();
    if (code === 'CONTACT_FIELD_LIMIT') return $LL.contactFieldLimit();
    return $LL.contactSaveError();
  }

  function send(path: string, options: { method: string; body?: unknown }, done = () => {}) {
    xfetch(path, options)
      .then(() => {
        done();
        load();
        handleChanged();
      })
      .catch(async error => notifications.danger(errorMessage(await apiErrorCode(error))));
  }

  function save(event: Event, field: ContactField) {
    event.preventDefault();
    const { id, name, type, visibility, memberEditable, section } = field;
    send(
      id ? `${url}/${id}` : url,
      { method: id ? 'PUT' : 'POST', body: { name, type, visibility, memberEditable, section } },
      () => {
        notifications.success($LL.contactSaved());
        if (!id) added = blank();
      },
    );
  }

  // a field moves past its neighbour in its own section, the other section keeps its places
  function move(field: ContactField, by: number) {
    const neighbours = inSection(field.section ?? 'contact');
    const other = neighbours[neighbours.indexOf(field) + by];
    const order = fields.map(f => f.id);
    const from = order.indexOf(field.id);
    const to = order.indexOf(other.id);
    [order[from], order[to]] = [order[to], order[from]];
    send(`${url}/order`, { method: 'PUT', body: { fieldIds: order } });
  }

  function remove() {
    send(`${url}/${deleting?.id}`, { method: 'DELETE' });
    deleting = undefined;
  }

  onMount(load);

  const iconClass =
    'rounded p-1 text-gray-500 hover:bg-gray-100 disabled:opacity-30 dark:text-gray-400 dark:hover:bg-gray-700';
</script>

{#snippet editor(field: ContactField)}
  <div class="grid gap-2 sm:grid-cols-2">
    <div class="sm:col-span-2">
      <TextInput bind:value={field.name} aria-label={$LL.contactFieldName()} maxlength={64} required />
    </div>
    <SelectInput bind:value={field.type} aria-label={$LL.contactFieldType()}>
      {#each types as type (type.value)}
        <option value={type.value}>{type.label}</option>
      {/each}
    </SelectInput>
    <div class="sm:col-span-2 sm:order-last">
      <SelectInput bind:value={field.section} aria-label={$LL.contactFieldSection()}>
        {#each sections as section (section.value)}
          <option value={section.value}>{section.label}</option>
        {/each}
      </SelectInput>
    </div>
    <SelectInput bind:value={field.visibility} aria-label={$LL.contactFieldVisibility()}>
      <option value="members">{$LL.contactVisibleMembers()}</option>
      <option value="admins">{$LL.contactVisibleAdmins()}</option>
    </SelectInput>
  </div>
  <label class="mt-2 flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
    <input type="checkbox" bind:checked={field.memberEditable} />
    {$LL.contactFieldMemberEditable()}
  </label>
{/snippet}

<Modal closeModal={toggleClose} ariaLabel={$LL.contactFields()}>
  <div class="space-y-4" data-testid="contact-fields-form">
    <div>
      <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{$LL.contactFields()}</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.contactFieldsHelp()}</p>
      <p class="mt-1 text-sm text-amber-700 dark:text-amber-400" data-testid="contact-fields-warning">
        {$LL.contactFieldSensitive()}
      </p>
    </div>

    <div class="max-h-96 space-y-4 overflow-y-auto">
      {#each sections as section (section.value)}
        {@const list = inSection(section.value)}
        {#if list.length > 0}
          <section aria-label={section.label}>
            <h4 class="mb-2 font-bold text-gray-700 dark:text-gray-300">{section.label}</h4>
            <ul class="space-y-4">
              {#each list as field, index (field.id)}
              <li class="border-b border-gray-200 pb-3 dark:border-gray-700" data-testid="contact-field">
                <form onsubmit={event => save(event, field)}>
                  {@render editor(field)}
                  <div class="mt-2 flex items-center justify-end gap-1">
                    <button
                      type="button"
                      class={iconClass}
                      aria-label={$LL.contactFieldMoveUp({ name: field.name })}
                      disabled={index === 0}
                      onclick={() => move(field, -1)}
                    >
                      <ArrowUp class="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      class={iconClass}
                      aria-label={$LL.contactFieldMoveDown({ name: field.name })}
                      disabled={index === list.length - 1}
                      onclick={() => move(field, 1)}
                    >
                      <ArrowDown class="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      class={iconClass}
                      aria-label={$LL.contactFieldDelete({ name: field.name })}
                      onclick={() => (deleting = field)}
                    >
                      <Trash2 class="h-4 w-4" />
                    </button>
                    <SolidButton type="submit">{$LL.contactSave()}</SolidButton>
                  </div>
                </form>
              </li>
              {/each}
            </ul>
          </section>
        {/if}
      {/each}
    </div>

    <form onsubmit={event => save(event, added)} data-testid="contact-field-new">
      <h4 class="mb-2 font-bold text-gray-700 dark:text-gray-300">{$LL.contactFieldAdd()}</h4>
      {@render editor(added)}
      <div class="mt-2 text-right">
        <SolidButton type="submit" testid="contact-field-add">{$LL.contactFieldAdd()}</SolidButton>
      </div>
    </form>
  </div>
</Modal>

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = undefined)}
    handleDelete={remove}
    confirmText={$LL.contactFieldDeleteConfirm()}
    confirmBtnText={$LL.contactFieldDelete({ name: deleting.name })}
  />
{/if}
