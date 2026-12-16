<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import LabelInput from '../../components/workitem/LabelInput.svelte';
  import CustomFieldInputs from '../../components/workitem/CustomFieldInputs.svelte';
  import { apiErrorCode, itemLookupName } from '../../components/workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { CustomField, CustomFieldValue, ItemFormSubmission, ItemLookup, ItemTemplate, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    templateId: string;
  }

  let { xfetch, router, notifications, projectId, templateId }: Props = $props();

  const editorModule = import('../../components/forms/RichTextEditor.svelte');

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let form = $state<ItemTemplate | null>(null);
  let priorities = $state<ItemLookup[]>([]);
  let loaded = $state(false);
  let saving = $state(false);
  // the work item made, once the form is sent
  let sent = $state<WorkItem | null>(null);
  // starts the fields over for the next form
  let round = $state(0);

  let title = $state('');
  let description = $state('');
  let priorityId = $state('');
  let labels = $state<string[]>([]);
  let storyPoints = $state('');
  let techDebt = $state(false);
  // the custom fields the form asks for, and what was given for them
  let customFields = $state<CustomField[]>([]);
  let customValues = $state<Record<string, CustomFieldValue>>({});

  const asks = (field: string) => form?.formFields.includes(field as never) ?? false;
  const subscribed = $derived(meta.paid !== false);
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  function load() {
    Promise.all([
      xfetch(`/api/projects/${projectId}`).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/item-templates`).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/item-options`).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/custom-fields`)
        .then(res => res.json())
        // a form can be filled in without them
        .catch(() => ({ data: [] })),
    ])
      .then(([project, templates, options, fields]) => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        form = (templates.data as ItemTemplate[]).find(entry => entry.id === templateId && entry.isForm) ?? null;
        priorities = (options.data?.priorities ?? []).filter((entry: ItemLookup) => !entry.hidden);
        customFields = ((fields.data ?? []) as CustomField[]).filter(field => field.type !== 'person' && asks('cf.' + field.id));
        loaded = true;
      })
      .catch(() => notifications.danger($LL.itemFormLoadError()));
  }

  async function failed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'ITEM_FORM_RATE_LIMITED'
        ? $LL.itemFormRateLimited()
        : code === 'ITEM_TEMPLATE_NOT_FOUND'
          ? $LL.itemFormUnavailable()
          : $LL.itemFormSendError(),
    );
  }

  function send(event: SubmitEvent) {
    event.preventDefault();
    if (saving || title.trim() === '') {
      return;
    }
    saving = true;

    // only what the form asks for is sent
    const body: ItemFormSubmission = { title: title.trim() };
    if (asks('description')) body.description = description;
    if (asks('priority')) body.priorityId = priorityId;
    if (asks('labels')) body.labels = $state.snapshot(labels);
    if (asks('storyPoints')) body.storyPoints = storyPoints;
    if (asks('techDebt')) body.techDebt = techDebt;
    if (customFields.length) body.customFields = $state.snapshot(customValues);

    xfetch(`/api/projects/${projectId}/item-forms/${templateId}`, { method: 'POST', body })
      .then(res => res.json())
      .then(result => {
        sent = result.data;
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function another() {
    sent = null;
    title = '';
    description = '';
    priorityId = '';
    labels = [];
    storyPoints = '';
    techDebt = false;
    customValues = {};
    round++;
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    load();
  });
</script>

<svelte:head>
  <title>{form?.name ?? $LL.itemFormsTitle()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="project" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto max-w-3xl px-4 py-4 md:py-6 lg:py-8" data-testid="item-form-page">
    {#if loaded}
      {#if !form}
        <p class="text-gray-700 dark:text-gray-300" data-testid="item-form-unavailable">{$LL.itemFormUnavailable()}</p>
      {:else if !subscribed}
        <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white break-words">{form.name}</h1>
        <FeatureSubscribeBanner salesPitch={$LL.itemFormSubscribe()} />
      {:else if sent}
        <div class="rounded-lg bg-white p-6 shadow dark:bg-gray-800" data-testid="item-form-sent" role="status">
          <h1 class="mb-3 text-3xl font-semibold font-rajdhani dark:text-white break-words">{form.name}</h1>
          <p class="mb-4 dark:text-gray-300">{$LL.itemFormSent({ key: sent.itemKey })}</p>
          <div class="flex flex-wrap gap-3">
            <a
              class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href="{appRoutes.projects}/{projectId}/items/{sent.id}"
              data-testid="item-form-view">{$LL.itemFormViewItem()}</a
            >
            <HollowButton onClick={another} testid="item-form-another">{$LL.itemFormSendAnother()}</HollowButton>
          </div>
        </div>
      {:else}
        <form onsubmit={send} class="space-y-4 rounded-lg bg-white p-6 shadow dark:bg-gray-800" data-testid="item-form">
          <h1 class="text-3xl font-semibold font-rajdhani dark:text-white break-words" data-testid="item-form-name">
            {form.name}
          </h1>
          {#if form.formIntro}
            <p class="whitespace-pre-line text-gray-700 dark:text-gray-300" data-testid="item-form-intro">
              {form.formIntro}
            </p>
          {/if}

          <div>
            <label class={labelClass} for="formTitle">{$LL.workItemTitle()}</label>
            <TextInput
              bind:value={title}
              id="formTitle"
              maxlength={255 - form.titlePrefix.length}
              required
              data-testid="item-form-title"
            />
            {#if form.titlePrefix}
              <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{form.titlePrefix}…</p>
            {/if}
          </div>

          {#if asks('description')}
            <div>
              <div class={labelClass}>{$LL.description()}</div>
              {#await editorModule}
                <div class="min-h-40"></div>
              {:then { default: RichTextEditor }}
                {#key round}
                  <RichTextEditor
                    content=""
                    label={$LL.description()}
                    id="formDescription"
                    onChange={(html: string) => (description = html)}
                  />
                {/key}
              {/await}
            </div>
          {/if}

          {#if asks('priority')}
            <div>
              <label class={labelClass} for="formPriority">{$LL.workItemPriority()}</label>
              <SelectInput bind:value={priorityId} id="formPriority" data-testid="item-form-priority">
                <option value="">{$LL.workItemNone()}</option>
                {#each priorities as entry (entry.id)}
                  <option value={entry.id}>{itemLookupName(entry, 'priorities', $LL)}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}

          {#if asks('labels')}
            <div>
              <label class={labelClass} for="formLabels">{$LL.workItemLabels()}</label>
              <LabelInput id="formLabels" {labels} suggestions={[]} onChange={value => (labels = value)} />
            </div>
          {/if}

          {#if asks('storyPoints')}
            <div>
              <label class={labelClass} for="formPoints">{$LL.workItemStoryPoints()}</label>
              <TextInput bind:value={storyPoints} id="formPoints" maxlength={8} data-testid="item-form-points" />
            </div>
          {/if}

          {#if asks('techDebt')}
            <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
              <input type="checkbox" bind:checked={techDebt} data-testid="item-form-tech-debt" />
              {$LL.techDebtFormAsk()}
            </label>
          {/if}

          {#if customFields.length}
            {#key round}
              <CustomFieldInputs
                fields={customFields}
                values={customValues}
                idPrefix="formCustom"
                onChange={next => (customValues = next)}
              />
            {/key}
          {/if}

          <div class="flex justify-end">
            <SolidButton type="submit" disabled={saving || title.trim() === ''} testid="item-form-submit">
              {$LL.itemFormSubmit()}
            </SolidButton>
          </div>
        </form>
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
