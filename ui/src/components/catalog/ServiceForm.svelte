<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { Plus, Trash2 } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { catalogErrorKey, lifecycleKey, linkKindKey } from './catalogLabels';
  import { catalogLifecycles, catalogLinkKinds, catalogTiers, type CatalogTeam } from './catalogScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogLink, CatalogService, CatalogServiceDetail } from '../../types/catalog';

  interface Props {
    /** the service being edited, null to create one */
    service?: CatalogServiceDetail | null;
    /** the API path of the owner of the services */
    apiPrefix: string;
    /** the teams that can own a service, and the services it can depend on */
    teams: CatalogTeam[];
    services: CatalogService[];
    toggleClose: () => void;
    handleSaved: (service: CatalogService) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { service = null, apiPrefix, teams, services, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => service);
  let name = $state(initial?.name ?? '');
  let description = $state(initial?.description ?? '');
  let lifecycle = $state<string>(initial?.lifecycle ?? 'experimental');
  let tier = $state<string>(String(initial?.tier ?? 0));
  let ownerTeamId = $state(initial?.ownerTeamId ?? '');
  let labels = $state((initial?.labels ?? []).join(', '));
  let links = $state<CatalogLink[]>((initial?.links ?? []).map(link => ({ ...link })));
  let dependsOn = $state<string[]>((initial?.dependsOn ?? []).map(ref => ref.id));
  let saving = $state(false);
  let focusInput: any;

  const candidates = $derived(services.filter(other => other.id !== initial?.id));

  function addLink() {
    links.push({ kind: 'repository', name: '', url: '' });
  }

  function toggleDependency(id: string, on: boolean) {
    dependsOn = on ? [...dependsOn, id] : dependsOn.filter(existing => existing !== id);
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${apiPrefix}/services/${initial.id}` : `${apiPrefix}/services`, {
      method: initial ? 'PUT' : 'POST',
      body: {
        name,
        description,
        lifecycle,
        tier: Number(tier),
        ownerTeamId,
        labels: labels
          .split(',')
          .map(label => label.trim())
          .filter(Boolean),
        links,
        dependsOn,
      },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.serviceSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const key = catalogErrorKey(await apiErrorCode(error));
        notifications.danger(key ? $LL[key]() : $LL.serviceSaveError());
      });
  }

  const formTitle = $derived(service ? $LL.serviceEdit() : $LL.serviceCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="service" class="space-y-4">
    <div>
      <label class={labelClass} for="serviceName">{$LL.serviceName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="serviceName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="serviceDescription">{$LL.description()}</label>
      <textarea class={fieldClass} bind:value={description} id="serviceDescription" rows="3" maxlength="2000"
      ></textarea>
    </div>
    <div class="grid gap-4 md:grid-cols-3">
      <div>
        <label class={labelClass} for="serviceLifecycle">{$LL.serviceLifecycle()}</label>
        <SelectInput bind:value={lifecycle} id="serviceLifecycle">
          {#each catalogLifecycles as option (option)}
            <option value={option}>{$LL[lifecycleKey(option)]()}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="serviceTier">{$LL.serviceTier()}</label>
        <SelectInput bind:value={tier} id="serviceTier">
          <option value="0">{$LL.serviceTierNone()}</option>
          {#each catalogTiers as option (option)}
            <option value={String(option)}>{$LL.serviceTierValue({ tier: option })}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="serviceOwnerTeam">{$LL.serviceOwnerTeam()}</label>
        <SelectInput bind:value={ownerTeamId} id="serviceOwnerTeam">
          <option value="">{$LL.serviceNoOwner()}</option>
          {#each teams as team (team.id)}
            <option value={team.id}>{team.name}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <div>
      <label class={labelClass} for="serviceLabels">{$LL.serviceLabels()}</label>
      <TextInput bind:value={labels} id="serviceLabels" placeholder={$LL.serviceLabelsHint()} />
    </div>

    <fieldset>
      <legend class={labelClass}>{$LL.serviceLinks()}</legend>
      <ul class="space-y-2">
        {#each links as link, index (index)}
          <li class="grid gap-2 md:grid-cols-[10rem_1fr_2fr_auto]" data-testid="service-link-row">
            <SelectInput bind:value={link.kind} aria-label={$LL.serviceLinkKind()}>
              {#each catalogLinkKinds as kind (kind)}
                <option value={kind}>{$LL[linkKindKey(kind)]()}</option>
              {/each}
            </SelectInput>
            <input
              class={fieldClass}
              bind:value={link.name}
              aria-label={$LL.serviceLinkName()}
              placeholder={$LL.serviceLinkName()}
              maxlength="100"
              required
            />
            <input
              class={fieldClass}
              type="url"
              bind:value={link.url}
              aria-label={$LL.serviceLinkUrl()}
              placeholder="https://"
              required
            />
            <button
              type="button"
              class="px-2 text-gray-600 hover:text-red-600 dark:text-gray-400"
              aria-label={$LL.remove()}
              onclick={() => links.splice(index, 1)}
            >
              <Trash2 class="h-4 w-4" />
            </button>
          </li>
        {/each}
      </ul>
      <button
        type="button"
        class="mt-2 inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
        onclick={addLink}
        data-testid="service-link-add"
      >
        <Plus class="h-4 w-4" />
        {$LL.serviceLinkAdd()}
      </button>
    </fieldset>

    {#if candidates.length}
      <fieldset>
        <legend class={labelClass}>{$LL.serviceDependsOn()}</legend>
        <ul
          class="max-h-40 space-y-1 overflow-y-auto rounded border border-gray-300 p-2 dark:border-gray-700"
          data-testid="service-dependencies"
        >
          {#each candidates as other (other.id)}
            <li>
              <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
                <input
                  type="checkbox"
                  checked={dependsOn.includes(other.id)}
                  onchange={event => toggleDependency(other.id, event.currentTarget.checked)}
                />
                {other.name}
              </label>
            </li>
          {/each}
        </ul>
      </fieldset>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="service-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
