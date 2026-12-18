<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { AppConfig } from '../../config';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ReviewTemplateBuilder from './ReviewTemplateBuilder.svelte';
  import ReviewTemplatePreview from './ReviewTemplatePreview.svelte';
  import { reviewTypeName, starterName } from './reviewTemplates';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Competency } from '../../types/competency';
  import type { ReviewStarter } from '../../types/reviewCycle';
  import type { ReviewTemplate, ReviewTemplateContent } from '../../types/reviewTemplate';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the organization, department or team */
    apiPrefix: string;
    /** whether it is subscribed, which making and changing templates needs on the hosted service */
    subscribed: boolean;
  }

  let { xfetch, notifications, apiPrefix, subscribed }: Props = $props();

  const canSave = $derived(!AppConfig.SubscriptionsEnabled || subscribed || $user.rank === 'ADMIN');

  let templates = $state<ReviewTemplate[]>([]);
  let competencies = $state.raw<Competency[]>([]);
  let starters = $state.raw<ReviewStarter[]>([]);
  let loaded = $state(false);
  let forbidden = $state(false);
  /** the template being made or changed, one without an id being new */
  let editing = $state.raw<{ id: string; content: ReviewTemplateContent } | null>(null);
  let previewing = $state.raw<ReviewTemplate | null>(null);
  let deleting = $state.raw<ReviewTemplate | null>(null);

  const path = $derived(`${apiPrefix}/review-templates`);
  const scopeName = (scope: ReviewTemplate['scope']) =>
    ({ organization: $LL.organization(), department: $LL.department(), team: $LL.team() })[scope];

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        templates = result.data;
        loaded = true;
      })
      .catch(error => {
        if (error?.[1]?.status === 403) {
          forbidden = true;
          return;
        }
        notifications.danger($LL.reviewTemplatesLoadError());
      });
  }

  function loadStarters() {
    xfetch(`/api/review-starters?locale=${$locale}`)
      .then(res => res.json())
      .then(result => {
        starters = result.data;
      })
      .catch(() => {
        notifications.danger($LL.reviewTemplatesLoadError());
      });
  }

  function save(content: ReviewTemplateContent) {
    const id = editing?.id;

    return xfetch(id ? `${path}/${id}` : path, { method: id ? 'PUT' : 'POST', body: content })
      .then(() => {
        editing = null;
        notifications.success($LL.reviewTemplateSaved());
        return load();
      })
      .catch(() => {
        notifications.danger($LL.reviewTemplateSaveError());
      });
  }

  function remove() {
    const template = deleting!;
    deleting = null;
    xfetch(`${path}/${template.id}`, { method: 'DELETE' })
      .then(load)
      .catch(() => {
        notifications.danger($LL.reviewTemplateDeleteError());
      });
  }

  onMount(() => {
    // competencies belong to the organization, which a team outside one doesn't have
    const organization = apiPrefix.match(/^.*\/organizations\/[^/]+/)?.[0];
    if (!organization) return;
    xfetch(`${organization}/competencies`)
      .then(res => res.json())
      .then(result => (competencies = result.data.competencies ?? []))
      // with competencies turned off there are none to ask about
      .catch(error => {
        if (error?.[1]?.status !== 404) notifications.danger($LL.competencyLoadError());
      });
  });

  onMount(() => {
    load();
    loadStarters();
  });
</script>

{#if forbidden}
  <p class="text-gray-600 dark:text-gray-400">{$LL.reviewTemplatesAdminsOnly()}</p>
{:else if editing}
  {#if !canSave}
    <FeatureSubscribeBanner salesPitch={$LL.reviewTemplatesSubscribePitch()} />
  {/if}
  <ReviewTemplateBuilder
    initial={editing.content}
    {competencies}
    {canSave}
    onSave={save}
    onCancel={() => (editing = null)}
  />
{:else if previewing}
  <div class="mb-4">
    <HollowButton onClick={() => (previewing = null)}>{$LL.reviewBackToTemplates()}</HollowButton>
  </div>
  <h2 class="mb-2 text-2xl font-semibold dark:text-white">{previewing.name}</h2>
  <ReviewTemplatePreview content={previewing} />
{:else if loaded}
  <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.reviewTemplatesAbout()}</p>
  {#if !canSave}
    <FeatureSubscribeBanner salesPitch={$LL.reviewTemplatesSubscribePitch()} />
  {/if}

  <section class="mb-6" aria-labelledby="review-starters">
    <h2 id="review-starters" class="mb-2 font-semibold text-gray-900 dark:text-white">{$LL.reviewStartFrom()}</h2>
    <div class="flex flex-wrap gap-2">
      {#each starters as starter (starter.key)}
        <HollowButton
          testid="review-starter-{starter.key}"
          onClick={() => (editing = { id: '', content: $state.snapshot(starter.content) })}
        >
          {starterName($LL, starter)}
        </HollowButton>
      {/each}
    </div>
  </section>

  <ul class="space-y-3">
    {#each templates as template (template.id)}
      <li
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
        data-testid="review-template"
      >
        <div class="min-w-0">
          <p class="break-words font-semibold text-gray-900 dark:text-white">{template.name}</p>
          {#if template.description}
            <p class="break-words text-sm text-gray-600 dark:text-gray-300">{template.description}</p>
          {/if}
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {template.reviewTypes.map(type => reviewTypeName($LL, type)).join(', ')}
            · {$LL.reviewQuestionCount({ count: template.questions.length })}
            {#if !template.own}· {$LL.reviewTemplateFrom({ scope: scopeName(template.scope) })}{/if}
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <HollowButton onClick={() => (previewing = template)}>{$LL.reviewPreview()}</HollowButton>
          {#if template.own}
            <HollowButton onClick={() => (editing = { id: template.id, content: template })}>{$LL.edit()}</HollowButton>
            <HollowButton color="red" onClick={() => (deleting = template)}>{$LL.delete()}</HollowButton>
          {/if}
        </div>
      </li>
    {:else}
      <li class="text-gray-600 dark:text-gray-400">{$LL.reviewTemplatesEmpty()}</li>
    {/each}
  </ul>
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={remove}
    confirmText={$LL.reviewTemplateDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
