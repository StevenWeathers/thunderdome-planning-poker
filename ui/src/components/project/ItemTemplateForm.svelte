<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LabelInput from '../workitem/LabelInput.svelte';
  import { apiErrorCode, itemLookupName } from '../workitem/itemLookups';
  import CustomFieldInputs from '../workitem/CustomFieldInputs.svelte';
  import { customFieldAppliesTo } from '../workitem/customFields';
  import { formatCriterion, parseCriterion } from '../workitem/acceptance';
  import LL from '../../i18n/i18n-svelte';
  import { onMount } from 'svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CustomField, CustomFieldValue, ItemFormField, ItemLookup, ItemTemplate } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the template being changed, a new one is made when left out */
    template?: ItemTemplate;
    types: ItemLookup[];
    priorities: ItemLookup[];
    onSaved: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, projectId, template, types, priorities, onSaved, onClose }: Props = $props();

  const editorModule = import('../forms/RichTextEditor.svelte');

  // the form starts from the template it was opened for
  // svelte-ignore state_referenced_locally
  let name = $state(template?.name ?? '');
  // svelte-ignore state_referenced_locally
  let typeId = $state(template?.typeId ?? '');
  // svelte-ignore state_referenced_locally
  let priorityId = $state(template?.priorityId ?? '');
  // svelte-ignore state_referenced_locally
  let titlePrefix = $state(template?.titlePrefix ?? '');
  // svelte-ignore state_referenced_locally
  let description = $state(template?.description ?? '');
  // svelte-ignore state_referenced_locally
  let storyPoints = $state(template?.storyPoints ?? '');
  // svelte-ignore state_referenced_locally
  let labels = $state<string[]>(template?.labels ?? []);
  // one sub-item to a line
  // svelte-ignore state_referenced_locally
  let subItems = $state((template?.subItems ?? []).join('\n'));
  // one checklist entry to a line
  // svelte-ignore state_referenced_locally
  let checklist = $state((template?.checklist ?? []).join('\n'));
  // one acceptance criterion to a line, its Given, When and Then after the text, parted by |
  // svelte-ignore state_referenced_locally
  let acceptance = $state((template?.acceptanceCriteria ?? []).map(formatCriterion).join('\n'));
  // svelte-ignore state_referenced_locally
  let isForm = $state(template?.isForm ?? false);
  // svelte-ignore state_referenced_locally
  let formIntro = $state(template?.formIntro ?? '');
  // svelte-ignore state_referenced_locally
  let formFields = $state<ItemFormField[]>(template?.formFields ?? []);
  // the project's custom fields, and the values a new item starts with
  let allCustomFields = $state<CustomField[]>([]);
  // a field limited to some item types is only for templates of those, and for any without a type
  const customFields = $derived(allCustomFields.filter(field => !typeId || customFieldAppliesTo(field, typeId)));
  // svelte-ignore state_referenced_locally
  let customValues = $state<Record<string, CustomFieldValue>>({ ...template?.customFields });
  let saving = $state(false);

  onMount(() => {
    xfetch(`/api/projects/${projectId}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        allCustomFields = Array.isArray(result.data) ? result.data : [];
        // values of fields since taken away would only be refused
        const known = new Set(allCustomFields.map(field => field.id));
        customValues = Object.fromEntries(Object.entries(customValues).filter(([id]) => known.has(id)));
        formFields = formFields.filter(field => !field.startsWith('cf.') || known.has(field.slice(3)));
      })
      .catch(() => {
        // a template can be saved without them
      });
  });

  // what was typed for a field the chosen type doesn't have is left out
  const customValuesSent = $derived(
    Object.fromEntries(Object.entries(customValues).filter(([id]) => customFields.some(field => field.id === id))),
  );
  const url = $derived(`/api/projects/${projectId}/item-templates`);
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const formFieldChoices: { field: ItemFormField; label: () => string }[] = [
    { field: 'description', label: () => $LL.description() },
    { field: 'priority', label: () => $LL.workItemPriority() },
    { field: 'labels', label: () => $LL.workItemLabels() },
    { field: 'storyPoints', label: () => $LL.workItemStoryPoints() },
    { field: 'techDebt', label: () => $LL.techDebt() },
  ];
  // hidden entries are only for what already uses them
  const offered = (entries: ItemLookup[], kept: string) => entries.filter(entry => !entry.hidden || entry.id === kept);

  async function failed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'ITEM_TEMPLATE_EXISTS'
        ? $LL.itemTemplateExists()
        : code === 'ITEM_TEMPLATE_LIMIT_REACHED'
          ? $LL.itemTemplateLimit()
          : code === 'ITEM_TEMPLATE_INVALID' || code === 'ITEM_LABEL_INVALID'
            ? $LL.itemTemplateInvalid()
            : $LL.itemTemplateSaveError(),
    );
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    saving = true;

    const body = {
      name: name.trim(),
      typeId,
      priorityId,
      titlePrefix,
      description,
      storyPoints,
      labels: $state.snapshot(labels),
      subItems: subItems.split('\n'),
      checklist: checklist.split('\n'),
      acceptanceCriteria: acceptance.split('\n').map(parseCriterion),
      isForm,
      formIntro,
      formFields: $state.snapshot(formFields),
      customFields: $state.snapshot(customValuesSent),
    };
    xfetch(template ? `${url}/${template.id}` : url, { method: template ? 'PUT' : 'POST', body })
      .then(() => {
        notifications.success($LL.itemTemplateSaved());
        onSaved();
      })
      .catch(failed)
      .finally(() => (saving = false));
  }
</script>

<Modal
  closeModal={onClose}
  widthClasses="md:w-3/4 lg:w-2/3"
  ariaLabel={template ? $LL.itemTemplateEdit() : $LL.itemTemplateAdd()}
>
  <form onsubmit={save} data-testid="item-template-form" class="space-y-4">
    <h3 class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {template ? $LL.itemTemplateEdit() : $LL.itemTemplateAdd()}
    </h3>

    <div>
      <label class={labelClass} for="templateName">{$LL.itemTemplateName()}</label>
      <TextInput bind:value={name} id="templateName" maxlength={60} required data-testid="template-name" />
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="templateType">{$LL.workItemType()}</label>
        <SelectInput bind:value={typeId} id="templateType" required={isForm} data-testid="template-type">
          <option value="">{$LL.workItemNone()}</option>
          {#each offered(types, typeId) as entry (entry.id)}
            <option value={entry.id}>{itemLookupName(entry, 'types', $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="templatePriority">{$LL.workItemPriority()}</label>
        <SelectInput bind:value={priorityId} id="templatePriority" data-testid="template-priority">
          <option value="">{$LL.workItemNone()}</option>
          {#each offered(priorities, priorityId) as entry (entry.id)}
            <option value={entry.id}>{itemLookupName(entry, 'priorities', $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="templatePrefix">{$LL.itemTemplateTitlePrefix()}</label>
        <TextInput bind:value={titlePrefix} id="templatePrefix" maxlength={50} placeholder="Bug: " data-testid="template-prefix" />
      </div>
      <div>
        <label class={labelClass} for="templatePoints">{$LL.workItemStoryPoints()}</label>
        <TextInput bind:value={storyPoints} id="templatePoints" maxlength={8} data-testid="template-points" />
      </div>
    </div>

    <div>
      <label class={labelClass} for="templateLabels">{$LL.workItemLabels()}</label>
      <LabelInput id="templateLabels" {labels} suggestions={[]} onChange={value => (labels = value)} />
    </div>

    <div>
      <div class={labelClass}>{$LL.description()}</div>
      {#await editorModule}
        <div class="min-h-40"></div>
      {:then { default: RichTextEditor }}
        <RichTextEditor
          content={description}
          label={$LL.description()}
          id="templateDescription"
          onChange={(html: string) => (description = html)}
        />
      {/await}
    </div>

    <div>
      <label class={labelClass} for="templateSubItems">{$LL.itemTemplateSubItems()}</label>
      <textarea
        id="templateSubItems"
        bind:value={subItems}
        rows="4"
        class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
        data-testid="template-sub-items"
      ></textarea>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.itemTemplateSubItemsHint()}</p>
    </div>

    <div>
      <label class={labelClass} for="templateChecklist">{$LL.workItemChecklist()}</label>
      <textarea
        id="templateChecklist"
        bind:value={checklist}
        rows="4"
        class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
        data-testid="template-checklist"
      ></textarea>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.itemTemplateChecklistHint()}</p>
    </div>

    <div>
      <label class={labelClass} for="templateAcceptance">{$LL.workItemAcceptance()}</label>
      <textarea
        id="templateAcceptance"
        bind:value={acceptance}
        rows="4"
        class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
        data-testid="template-acceptance"
      ></textarea>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.itemTemplateAcceptanceHint()}</p>
    </div>

    {#if customFields.length}
      <div class="space-y-4" data-testid="template-custom-fields">
        <CustomFieldInputs
          fields={customFields}
          values={customValues}
          idPrefix="templateCustom"
          onChange={next => (customValues = next)}
        />
      </div>
    {/if}

    <div class="space-y-3 rounded border border-gray-300 p-3 dark:border-gray-600">
      <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-400">
        <input type="checkbox" bind:checked={isForm} data-testid="template-is-form" />
        {$LL.itemTemplateIsForm()}
      </label>
      {#if isForm}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.itemTemplateIsFormHint()}</p>
        {#if !typeId}
          <p class="text-sm text-red-600 dark:text-red-400" data-testid="template-form-type-required">
            {$LL.itemFormTypeRequired()}
          </p>
        {/if}
        <div>
          <label class={labelClass} for="templateFormIntro">{$LL.itemTemplateFormIntro()}</label>
          <textarea
            id="templateFormIntro"
            bind:value={formIntro}
            rows="3"
            maxlength={1000}
            class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
            data-testid="template-form-intro"
          ></textarea>
        </div>
        <fieldset>
          <legend class={labelClass}>{$LL.itemTemplateFormFields()}</legend>
          <div class="flex flex-wrap gap-x-6 gap-y-2">
            {#each formFieldChoices as choice (choice.field)}
              <label class="flex items-center gap-2 dark:text-gray-300">
                <input
                  type="checkbox"
                  value={choice.field}
                  bind:group={formFields}
                  data-testid="template-field-{choice.field}"
                />
                {choice.label()}
              </label>
            {/each}
            <!-- a person is one the project knows, which the people who fill in a form may not be -->
            {#each customFields.filter(field => field.type !== 'person') as field (field.id)}
              <label class="flex items-center gap-2 dark:text-gray-300">
                <input
                  type="checkbox"
                  value={'cf.' + field.id}
                  bind:group={formFields}
                  data-testid="template-field-cf.{field.id}"
                />
                {field.name}
              </label>
            {/each}
          </div>
        </fieldset>
      {/if}
    </div>

    <div class="flex justify-end gap-3">
      <HollowButton onClick={onClose} testid="template-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || name.trim() === '' || (isForm && !typeId)} testid="template-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
