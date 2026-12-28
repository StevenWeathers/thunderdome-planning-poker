<script lang="ts">
  import { onMount } from 'svelte';
  import { Eye, EyeOff } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import RiskComments from './RiskComments.svelte';
  import RiskItems from './RiskItems.svelte';
  import RiskHistory from './RiskHistory.svelte';
  import ItemAttachments from '../workitem/ItemAttachments.svelte';
  import RiskInitiatives from './RiskInitiatives.svelte';
  import RiskLabelChip from './RiskLabelChip.svelte';
  import RiskMove from './RiskMove.svelte';
  import { AppConfig } from '../../config';
  import { bandClasses, bandLabel, impactLabel, likelihoodLabel, responseLabel, riskPath, riskSourcePrefix } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk, RiskOrigin } from '../../types/risk';

  interface Props {
    risk: Risk;
    apiPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onClose: () => void;
    onEdit: () => void;
    /** after a close, reopen, move or delete, null for a risk no longer here */
    onChanged: (risk: Risk | null) => void;
  }

  let { risk, apiPrefix, xfetch, notifications, onClose, onEdit, onChanged }: Props = $props();

  let confirmingDelete = $state(false);
  let moving = $state(false);
  let origin = $state.raw<RiskOrigin | null>(null);

  // what rolled up is watched and read where it is registered
  const registered = $derived(risk.rolledUp ? riskSourcePrefix(risk) : apiPrefix);

  function setWatching(watching: boolean) {
    xfetch(`${registered}/risks/${risk.id}/watch`, { method: watching ? 'PUT' : 'DELETE' })
      .then(() => onChanged({ ...risk, watching }))
      .catch(() => notifications.danger($LL.riskWatchError()));
  }

  onMount(() => {
    xfetch(`${registered}/risks/${risk.id}/origin`)
      .then(res => res.json())
      .then(result => {
        origin = result.data?.path ? result.data : null;
      })
      // the risk reads fine without where it came from
      .catch(() => {});
  });

  function setClosed(closed: boolean) {
    xfetch(`${apiPrefix}/risks/${risk.id}/${closed ? 'close' : 'reopen'}`, { method: 'POST' })
      .then(res => res.json())
      .then(result => onChanged(result.data))
      .catch(() => notifications.danger($LL.riskSaveError()));
  }

  function remove() {
    xfetch(`${apiPrefix}/risks/${risk.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.riskDeleted());
        onChanged(null);
      })
      .catch(() => notifications.danger($LL.riskDeleteError()));
  }

  const termClass = 'text-sm font-semibold uppercase text-gray-500 dark:text-gray-400';
</script>

<Modal closeModal={onClose} ariaLabel={risk.title} widthClasses="md:w-2/3 lg:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="risk-detail">
    <h2 class="break-words text-2xl font-semibold font-rajdhani">{risk.title}</h2>
    {#if risk.rolledUp}
      <p class="text-sm">
        {$LL.riskFrom()}:
        <a class="text-blue-700 underline dark:text-blue-300" href={riskPath(risk)}>{risk.source.name}</a>
      </p>
    {/if}
    <p>
      <span class="rounded px-2 py-1 text-sm font-semibold {bandClasses[risk.band]}">
        {bandLabel($LL, risk.band)} · {risk.score}
      </span>
      {#if risk.closedAt}
        <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">
          {$LL.riskClosedBy({
            name: risk.closedByName,
            date: new Date(risk.closedAt).toLocaleDateString($locale),
          })}
        </span>
      {/if}
    </p>
    {#if risk.labels?.length}
      <div class="flex flex-wrap gap-1">
        {#each risk.labels as label (label.id)}
          <RiskLabelChip {label} />
        {/each}
      </div>
    {/if}
    {#if origin}
      <p class="text-sm" data-testid="risk-origin">
        {$LL.riskOrigin()}:
        <a class="break-words text-blue-700 underline dark:text-blue-300" href="{AppConfig.PathPrefix}{origin.path}">
          {origin.name}
        </a>
      </p>
    {/if}
    <dl class="grid gap-3 sm:grid-cols-2">
      <div>
        <dt class={termClass}>{$LL.riskLikelihood()}</dt>
        <dd>{risk.likelihood}. {likelihoodLabel($LL, risk.likelihood)}</dd>
      </div>
      <div>
        <dt class={termClass}>{$LL.riskImpact()}</dt>
        <dd>{risk.impact}. {impactLabel($LL, risk.impact)}</dd>
      </div>
      <div>
        <dt class={termClass}>{$LL.owner()}</dt>
        <dd>
          {risk.ownerId ? risk.ownerName : $LL.riskOwnerNone()}
          {#if risk.ownerId && !risk.ownerHasAccess}
            <span class="text-red-700 dark:text-red-400">({$LL.riskOwnerNoAccess()})</span>
          {/if}
        </dd>
      </div>
      <div>
        <dt class={termClass}>{$LL.riskResponse()}</dt>
        <dd>{responseLabel($LL, risk.response)}</dd>
      </div>
      {#if risk.reviewDate}
        <div>
          <dt class={termClass}>{$LL.riskReviewDate()}</dt>
          <dd>{new Date(`${risk.reviewDate}T00:00:00`).toLocaleDateString($locale)}</dd>
        </div>
      {/if}
    </dl>
    {#if risk.description}
      <div>
        <h3 class={termClass}>{$LL.description()}</h3>
        <p class="whitespace-pre-wrap break-words">{risk.description}</p>
      </div>
    {/if}
    {#if risk.mitigationPlan}
      <div>
        <h3 class={termClass}>{$LL.riskMitigationPlan()}</h3>
        <p class="whitespace-pre-wrap break-words">{risk.mitigationPlan}</p>
      </div>
    {/if}

    <!-- without Projects there are no work items. What rolled up is read where it is registered, and linked there. -->
    {#if AppConfig.FeatureProject}
      <RiskItems
        {xfetch}
        {notifications}
        prefix={`${registered}/risks/${risk.id}`}
        readOnly={risk.rolledUp}
      />
    {/if}

    {#if AppConfig.FeatureProject}
      <RiskInitiatives
        {xfetch}
        {notifications}
        prefix={`${registered}/risks/${risk.id}`}
        readOnly={risk.rolledUp}
      />
    {/if}

    <ItemAttachments
      {xfetch}
      {notifications}
      basePath={`${registered}/risks/${risk.id}/attachments`}
      available={AppConfig.FeatureRiskAttachments === true}
      version={risk.updatedAt}
      isAdmin={risk.canReopen}
      compact
      usage={risk.source.kind === 'project' ? undefined : $LL.riskAttachmentUsage}
      readOnly={risk.rolledUp || !risk.canEdit}
    />

    <RiskHistory {xfetch} {notifications} prefix={`${registered}/risks/${risk.id}`} updatedAt={risk.updatedAt} />

    <div class="flex flex-wrap justify-end gap-2">
      <HollowButton color="blue" onClick={() => setWatching(!risk.watching)} testid="risk-watch">
        {#if risk.watching}
          <EyeOff class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.riskUnwatch()}
        {:else}
          <Eye class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.riskWatch()}
        {/if}
      </HollowButton>
      {#if risk.canDelete}
        <HollowButton color="red" onClick={() => (confirmingDelete = true)} testid="risk-delete">
          {$LL.delete()}
        </HollowButton>
      {/if}
      {#if risk.canMove}
        <HollowButton color="blue" onClick={() => (moving = true)} testid="risk-move">{$LL.riskMove()}</HollowButton>
      {/if}
      {#if !risk.closedAt && risk.canEdit}
        <HollowButton color="teal" onClick={() => setClosed(true)} testid="risk-close">{$LL.riskClose()}</HollowButton>
      {:else if risk.closedAt && risk.canReopen}
        <HollowButton color="teal" onClick={() => setClosed(false)} testid="risk-reopen">
          {$LL.riskReopen()}
        </HollowButton>
      {/if}
      {#if risk.canEdit}
        <SolidButton onClick={onEdit} testid="risk-edit">{$LL.edit()}</SolidButton>
      {/if}
    </div>

    <RiskComments
      {xfetch}
      {notifications}
      apiPrefix={registered}
      riskId={risk.id}
      readOnly={risk.rolledUp}
    />
  </div>
</Modal>

{#if moving}
  <RiskMove
    {risk}
    {apiPrefix}
    {xfetch}
    {notifications}
    onClose={() => (moving = false)}
    onMoved={() => onChanged(null)}
  />
{/if}

{#if confirmingDelete}
  <DeleteConfirmation
    toggleDelete={() => (confirmingDelete = false)}
    handleDelete={remove}
    confirmText={$LL.riskDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
