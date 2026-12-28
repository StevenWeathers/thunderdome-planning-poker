<script lang="ts">
  import { ShieldAlert } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { impactLabel, likelihoodLabel, ratings, sourcePrefix } from './riskLabels';
  import { useRiskCapture } from './riskCapture';

  import type { RiskSource } from '../../types/risk';

  interface Props {
    /** the retro item or storyboard story */
    itemId: string;
    /** what it says, which the risk is titled from */
    title: string;
  }

  let { itemId, title }: Props = $props();

  const capture = useRiskCapture();

  let open = $state(false);
  let registers = $state.raw<RiskSource[] | null>(null);
  let choice = $state('');
  let riskTitle = $state('');
  let likelihood = $state(3);
  let impact = $state(3);
  let saving = $state(false);

  const value = (register: RiskSource) => `${register.kind}:${register.id}`;
  const kindLabels = $derived({
    organization: $LL.organization(),
    department: $LL.department(),
    team: $LL.team(),
    project: $LL.project(),
  });

  function start() {
    // as long as a title may be, by characters rather than code units
    riskTitle = Array.from(title.trim().replace(/\s+/g, ' ')).slice(0, 200).join('');
    likelihood = 3;
    impact = 3;
    saving = false;
    open = true;

    capture
      ?.xfetch('/api/risk-registers')
      .then(res => res.json())
      .then(result => {
        const found: RiskSource[] = result.data ?? [];
        registers = found;
        if (!found.some(register => value(register) === choice)) {
          choice = found.length === 1 ? value(found[0]) : '';
        }
      })
      .catch(() => capture.notifications().danger($LL.risksError()));
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    const register = registers?.find(found => value(found) === choice);
    if (!capture || !register) {
      return;
    }
    saving = true;

    capture
      .xfetch(`${sourcePrefix(register)}/risks`, {
        method: 'POST',
        body: {
          title: riskTitle,
          description: '',
          likelihood: Number(likelihood),
          impact: Number(impact),
          response: '',
          mitigationPlan: '',
          ownerId: '',
          reviewDate: '',
          origin: { type: capture.type, sessionId: capture.sessionId(), itemId },
        },
      })
      .then(() => {
        capture.notifications().success($LL.riskCreated({ name: register.name }));
        open = false;
      })
      .catch(() => {
        saving = false;
        capture.notifications().danger($LL.riskSaveError());
      });
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

{#if capture && validateUserIsRegistered($user)}
  <button
    type="button"
    class="inline-flex items-center gap-1 text-sm text-gray-700 transition-colors duration-200 hover:text-blue-500 dark:text-gray-300 dark:hover:text-sky-400"
    onclick={start}
    data-testid="item-create-risk"
  >
    <ShieldAlert class="h-4 w-4" aria-hidden="true" />
    {$LL.riskCreateFromItem()}
  </button>

  {#if open}
    <Modal closeModal={() => (open = false)} ariaLabel={$LL.riskCreateFromItem()} widthClasses="md:w-1/2 lg:w-1/3">
      <form onsubmit={onSubmit} name="riskFromItem" class="space-y-4 text-gray-800 dark:text-gray-200">
        {#if registers && registers.length === 0}
          <p>{$LL.riskRegistersNone()}</p>
        {:else if registers}
          <div>
            <label class={labelClass} for="riskFromItemTitle">{$LL.riskTitle()}</label>
            <TextInput bind:value={riskTitle} id="riskFromItemTitle" name="riskFromItemTitle" maxlength={200} required />
          </div>
          <div>
            <label class={labelClass} for="riskFromItemRegister">{$LL.riskRegisterChoice()}</label>
            <SelectInput bind:value={choice} id="riskFromItemRegister" name="riskFromItemRegister">
              <option value="" disabled></option>
              {#each registers as register (register.id)}
                <option value={value(register)}>{kindLabels[register.kind]}: {register.name}</option>
              {/each}
            </SelectInput>
          </div>
          <div class="grid gap-4 sm:grid-cols-2">
            <div>
              <label class={labelClass} for="riskFromItemLikelihood">{$LL.riskLikelihood()}</label>
              <SelectInput bind:value={likelihood} id="riskFromItemLikelihood" name="riskFromItemLikelihood">
                {#each ratings as rating (rating)}
                  <option value={rating}>{rating}. {likelihoodLabel($LL, rating)}</option>
                {/each}
              </SelectInput>
            </div>
            <div>
              <label class={labelClass} for="riskFromItemImpact">{$LL.riskImpact()}</label>
              <SelectInput bind:value={impact} id="riskFromItemImpact" name="riskFromItemImpact">
                {#each ratings as rating (rating)}
                  <option value={rating}>{rating}. {impactLabel($LL, rating)}</option>
                {/each}
              </SelectInput>
            </div>
          </div>
          <div class="text-end">
            <SolidButton
              type="submit"
              disabled={saving || choice === '' || riskTitle.trim() === ''}
              testid="risk-from-item-save"
            >
              {$LL.save()}
            </SolidButton>
          </div>
        {/if}
      </form>
    </Modal>
  {/if}
{/if}
