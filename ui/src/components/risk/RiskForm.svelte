<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { impactLabel, likelihoodLabel, ratings, responseLabel, riskResponses } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk, RiskInput, RiskOwner } from '../../types/risk';

  interface Props {
    /** the risk being changed, none for a new one */
    risk?: Risk | null;
    apiPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onClose: () => void;
    onSaved: (saved: Risk) => void;
  }

  let { risk = null, apiPrefix, xfetch, notifications, onClose, onSaved }: Props = $props();

  let form = $state<RiskInput>(
    untrack(() => ({
      title: risk?.title ?? '',
      description: risk?.description ?? '',
      likelihood: risk?.likelihood ?? 3,
      impact: risk?.impact ?? 3,
      response: risk?.response ?? '',
      mitigationPlan: risk?.mitigationPlan ?? '',
      ownerId: risk?.ownerId ?? '',
      reviewDate: risk?.reviewDate ?? '',
    })),
  );
  let owners = $state.raw<RiskOwner[]>([]);
  let saving = $state(false);
  let titleInput: ReturnType<typeof TextInput> | undefined = $state();

  const heading = $derived(risk ? $LL.riskEdit() : $LL.riskAdd());
  // an owner who has lost access stays listed, so saving leaves them as they are
  const lostOwner = $derived(risk?.ownerId && !risk.ownerHasAccess ? risk : null);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(risk ? `${apiPrefix}/risks/${risk.id}` : `${apiPrefix}/risks`, {
      method: risk ? 'PUT' : 'POST',
      body: { ...form, likelihood: Number(form.likelihood), impact: Number(form.impact) },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.riskSaved());
        onSaved(result.data);
      })
      .catch(() => {
        saving = false;
        notifications.danger($LL.riskSaveError());
      });
  }

  onMount(() => {
    titleInput?.focus();
    xfetch(`${apiPrefix}/risk-owners`)
      .then(res => res.json())
      .then(result => {
        owners = result.data ?? [];
      })
      .catch(() => {
        notifications.danger($LL.riskOwnersError());
      });
  });

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const areaClass =
    'w-full rounded border-2 border-gray-300 bg-gray-100 px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
</script>

<Modal closeModal={onClose} ariaLabel={heading} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="riskForm" class="space-y-4">
    <div>
      <label class={labelClass} for="riskTitle">{$LL.riskTitle()}</label>
      <TextInput
        bind:value={form.title}
        bind:this={titleInput}
        id="riskTitle"
        name="riskTitle"
        maxlength={200}
        autocomplete="off"
        required
      />
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="riskLikelihood">{$LL.riskLikelihood()}</label>
        <SelectInput bind:value={form.likelihood} id="riskLikelihood" name="riskLikelihood">
          {#each ratings as rating (rating)}
            <option value={rating}>{rating}. {likelihoodLabel($LL, rating)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="riskImpact">{$LL.riskImpact()}</label>
        <SelectInput bind:value={form.impact} id="riskImpact" name="riskImpact">
          {#each ratings as rating (rating)}
            <option value={rating}>{rating}. {impactLabel($LL, rating)}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <div>
      <label class={labelClass} for="riskDescription">{$LL.description()}</label>
      <textarea
        id="riskDescription"
        class={areaClass}
        rows="3"
        maxlength="4000"
        bind:value={form.description}></textarea>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="riskOwner">{$LL.owner()}</label>
        <SelectInput bind:value={form.ownerId} id="riskOwner" name="riskOwner">
          <option value="">{$LL.riskOwnerNone()}</option>
          {#if lostOwner}
            <option value={lostOwner.ownerId}>{lostOwner.ownerName} ({$LL.riskOwnerNoAccess()})</option>
          {/if}
          {#each owners as owner (owner.id)}
            <option value={owner.id}>{owner.name}</option>
          {/each}
          <!-- keeps the owner chosen while those who may own it are still loading -->
          {#if risk?.ownerId && risk.ownerHasAccess && !owners.some(o => o.id === risk.ownerId)}
            <option value={risk.ownerId}>{risk.ownerName}</option>
          {/if}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="riskResponse">{$LL.riskResponse()}</label>
        <SelectInput bind:value={form.response} id="riskResponse" name="riskResponse">
          <option value="">{$LL.riskResponseNone()}</option>
          {#each riskResponses as response (response)}
            <option value={response}>{responseLabel($LL, response)}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <div>
      <label class={labelClass} for="riskMitigationPlan">{$LL.riskMitigationPlan()}</label>
      <textarea
        id="riskMitigationPlan"
        class={areaClass}
        rows="3"
        maxlength="4000"
        bind:value={form.mitigationPlan}></textarea>
    </div>
    <div>
      <label class={labelClass} for="riskReviewDate">{$LL.riskReviewDate()}</label>
      <input id="riskReviewDate" type="date" class={areaClass} bind:value={form.reviewDate} />
    </div>
    <div class="text-end">
      <SolidButton type="submit" disabled={saving || form.title.trim() === ''} testid="risk-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
