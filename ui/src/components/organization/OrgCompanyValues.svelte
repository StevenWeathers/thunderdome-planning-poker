<script lang="ts">
  import { onMount } from 'svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useScopeFeatures } from '../settings/featureVisibility.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CompanyValue } from '../../types/shoutout';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  const visible = useScopeFeatures(() => apiPrefix);
  const path = $derived(`${apiPrefix}/company-values`);

  let values = $state.raw<CompanyValue[]>([]);
  let name = $state('');
  let editing = $state('');
  let renamed = $state('');
  let removing = $state.raw<CompanyValue | null>(null);
  let loaded = $state(false);

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        values = result.data;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.companyValueLoadError());
      });
  }

  /** sends a change to the list, then reads it back */
  function change(url: string, options: { method: string; body?: unknown }, done: () => void) {
    xfetch(url, options)
      .then(() => {
        done();
        return load();
      })
      .catch(error => {
        // the other refusals are of the name itself
        notifications.danger(error?.[1]?.status === 400 ? $LL.companyValueNameError() : $LL.companyValueSaveError());
      });
  }

  function add(event: Event) {
    event.preventDefault();
    if (name.trim()) change(path, { method: 'POST', body: { name } }, () => (name = ''));
  }

  function rename(event: Event) {
    event.preventDefault();
    if (renamed.trim()) {
      change(`${path}/${editing}`, { method: 'PUT', body: { name: renamed } }, () => (editing = ''));
    }
  }

  onMount(load);
</script>

{#if visible('shoutouts') && visible('companyValues')}
  <div class="my-8 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="org-company-values">
    <h2 class="mb-1 text-2xl font-semibold font-rajdhani dark:text-white">{$LL.companyValues()}</h2>
    <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{$LL.companyValuesHelp()}</p>
    {#if loaded}
      <ul class="mb-4 max-w-xl space-y-2">
        {#each values as value (value.id)}
          <li class="text-gray-800 dark:text-gray-200" data-testid="company-value">
            {#if editing === value.id}
              <form class="flex flex-wrap items-center gap-2" onsubmit={rename}>
                <div class="min-w-48 grow">
                  <TextInput bind:value={renamed} maxlength="64" aria-label={$LL.companyValueName()} />
                </div>
                <SolidButton type="submit">{$LL.save()}</SolidButton>
                <HollowButton onClick={() => (editing = '')}>{$LL.cancel()}</HollowButton>
              </form>
            {:else}
              <div class="flex flex-wrap items-center gap-2">
                <span class="grow break-words">{value.name}</span>
                <HollowButton
                  options={{ 'aria-label': $LL.companyValueRename({ name: value.name }) }}
                  onClick={() => {
                    editing = value.id;
                    renamed = value.name;
                  }}
                >
                  {$LL.edit()}
                </HollowButton>
                <HollowButton
                  color="red"
                  options={{ 'aria-label': $LL.companyValueRemove({ name: value.name }) }}
                  onClick={() => (removing = value)}
                >
                  {$LL.remove()}
                </HollowButton>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
      <form class="flex max-w-xl flex-wrap items-center gap-2" onsubmit={add}>
        <div class="min-w-48 grow">
          <TextInput bind:value={name} maxlength="64" aria-label={$LL.companyValueNew()} placeholder={$LL.companyValueNew()} />
        </div>
        <SolidButton type="submit" disabled={!name.trim()}>{$LL.companyValueAdd()}</SolidButton>
      </form>
    {/if}
  </div>
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={() => {
      change(`${path}/${removing!.id}`, { method: 'DELETE' }, () => {});
      removing = null;
    }}
    confirmText={$LL.companyValueRemoveConfirm({ name: removing.name })}
    confirmBtnText={$LL.remove()}
  />
{/if}
