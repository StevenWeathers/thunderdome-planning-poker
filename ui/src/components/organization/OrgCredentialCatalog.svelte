<script lang="ts">
  import { onMount } from 'svelte';

  import OrgCredentialRecords from './OrgCredentialRecords.svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CredentialKind, OrganizationCredential } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let isAdmin = $state(false);
  let credentials = $state<OrganizationCredential[]>([]);
  let open = $state(false);
  let selected = $state<OrganizationCredential | null>(null);
  let removing = $state<OrganizationCredential | null>(null);
  let kind = $state<CredentialKind>('certification');
  let name = $state('');
  let issuer = $state('');
  let busy = $state(false);

  const kinds = $derived<Record<CredentialKind, string>>({
    certification: $LL.credentialKindCertification(),
    course: $LL.credentialKindCourse(),
    other: $LL.credentialKindOther(),
  });

  function load() {
    return xfetch(`${apiPrefix}/credentials`)
      .then(res => res.json())
      .then(result => {
        isAdmin = result.data.isAdmin;
        credentials = result.data.credentials;
      })
      .catch(() => {
        notifications.danger($LL.credentialGetError());
      });
  }

  function openForm(credential: OrganizationCredential | null) {
    selected = credential;
    kind = credential?.kind ?? 'certification';
    name = credential?.name ?? '';
    issuer = credential?.issuer ?? '';
    open = true;
  }

  function send(path: string, method: string, body?: object) {
    busy = true;
    return xfetch(`${apiPrefix}/credentials${path}`, { method, body })
      .then(() => {
        notifications.success($LL.skillSaved());
        open = false;
        removing = null;
      })
      .catch(error => {
        notifications.danger(error?.[1]?.status === 409 ? $LL.credentialKnownDuplicate() : $LL.skillSaveError());
      })
      .then(load)
      .finally(() => {
        busy = false;
      });
  }

  function save(event: Event) {
    event.preventDefault();
    void send(selected ? `/${selected.id}` : '', selected ? 'PUT' : 'POST', { kind, name, issuer });
  }

  onMount(() => {
    load();
  });

  const labelClasses = 'mb-2 block font-bold text-gray-700 dark:text-gray-400';
</script>

<!-- members are offered these names when they add a record, only admins manage them -->
{#if isAdmin}
  <section class="mt-6 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="credential-catalog">
    <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.credentialKnown()}</h2>
      <SolidButton onClick={() => openForm(null)} testid="credential-known-add">{$LL.credentialKnownAdd()}</SolidButton>
    </div>
    <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{$LL.credentialKnownHelp()}</p>
    <ul class="divide-y divide-gray-100 dark:divide-gray-700">
      {#each credentials as credential (credential.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="credential-known">
          <div class="min-w-0">
            <span class="break-words text-gray-900 dark:text-gray-100" dir="auto">{credential.name}</span>
            <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">
              {[credential.issuer, kinds[credential.kind]].filter(Boolean).join(' · ')}
            </span>
          </div>
          <div class="flex gap-3">
            <button
              type="button"
              class="text-sm font-medium text-blue-600 hover:underline dark:text-sky-400"
              aria-label="{$LL.credentialKnownEdit()}: {credential.name}"
              onclick={() => openForm(credential)}
            >
              {$LL.edit()}
            </button>
            <button
              type="button"
              class="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
              aria-label={$LL.credentialDelete({ name: credential.name })}
              onclick={() => (removing = credential)}
            >
              {$LL.memberProfileRemove()}
            </button>
          </div>
        </li>
      {:else}
        <li class="py-2 text-gray-600 dark:text-gray-400">{$LL.credentialKnownNone()}</li>
      {/each}
    </ul>
  </section>
  <OrgCredentialRecords {xfetch} {notifications} {apiPrefix} />
{/if}

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={selected ? $LL.credentialKnownEdit() : $LL.credentialKnownAdd()}>
    <form class="space-y-4 pt-6" onsubmit={save}>
      <div>
        <label class={labelClasses} for="credential-known-name">{$LL.credentialName()}</label>
        <TextInput bind:value={name} id="credential-known-name" maxlength={128} autocomplete="off" required />
      </div>
      <div>
        <label class={labelClasses} for="credential-known-issuer">{$LL.credentialIssuer()}</label>
        <TextInput bind:value={issuer} id="credential-known-issuer" maxlength={128} />
      </div>
      <div>
        <label class={labelClasses} for="credential-known-kind">{$LL.credentialKind()}</label>
        <SelectInput bind:value={kind} id="credential-known-kind">
          {#each Object.entries(kinds) as [value, label] (value)}
            <option {value}>{label}</option>
          {/each}
        </SelectInput>
      </div>
      <div class="text-end">
        <SolidButton type="submit" disabled={busy || name.trim() === ''} testid="credential-known-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.credentialKnownDeleteConfirm({ name: removing.name })}
    confirmBtnText={$LL.memberProfileRemove()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => send(`/${removing?.id}`, 'DELETE')}
  />
{/if}
