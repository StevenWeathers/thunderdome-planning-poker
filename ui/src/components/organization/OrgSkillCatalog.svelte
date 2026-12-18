<script lang="ts">
  import { onMount } from 'svelte';

  import ProfileTransfer from './ProfileTransfer.svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationSkill, OrganizationSkillCatalog } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let catalog = $state<OrganizationSkillCatalog>();
  let search = $state('');
  let busy = $state(false);

  // which dialog is open, and what it holds
  let dialog = $state<'skill' | 'merge' | 'reject' | 'category' | ''>('');
  let selected = $state<OrganizationSkill | null>(null);
  let name = $state('');
  let category = $state('');
  let intoId = $state('');

  const skills = $derived(catalog?.skills ?? []);
  const categories = $derived([...new Set(skills.map(s => s.category).filter(Boolean))]);
  const groups = $derived.by(() => {
    const term = search.trim().toLocaleLowerCase();
    const found = new Map<string, OrganizationSkill[]>();
    for (const skill of skills) {
      if (term && !`${skill.name} ${skill.category}`.toLocaleLowerCase().includes(term)) continue;
      const group = found.get(skill.category);
      if (group) group.push(skill);
      else found.set(skill.category, [skill]);
    }

    return [...found];
  });
  const mergeTargets = $derived(skills.filter(s => s.status === 'active' && s.id !== selected?.id));

  function load() {
    return xfetch(`${apiPrefix}/skills`)
      .then(res => res.json())
      .then(result => {
        catalog = result.data;
      })
      .catch(() => {
        notifications.danger($LL.skillGetError());
      });
  }

  function close() {
    dialog = '';
    selected = null;
  }

  function openSkill(skill: OrganizationSkill | null) {
    selected = skill;
    name = skill?.name ?? '';
    category = skill?.category ?? '';
    dialog = 'skill';
  }

  function openMerge(skill: OrganizationSkill) {
    selected = skill;
    intoId = '';
    dialog = 'merge';
  }

  function openCategory(current: string) {
    name = current;
    category = current;
    dialog = 'category';
  }

  async function errorMessage(error: any) {
    // apiclient rejects with [error, response]
    if (error?.[1]?.status !== 409) return $LL.skillSaveError();
    const code = await error[1]
      .json()
      .then((body: { error?: string }) => body.error)
      .catch(() => '');
    if (code === 'ORGANIZATION_SKILL_RETIRED') return $LL.skillIsRetired();
    if (code === 'ORGANIZATION_SKILL_LIMIT') return $LL.skillLimit();

    return $LL.skillDuplicate();
  }

  // every change reloads the catalog, which others may have changed too
  function send(path: string, method: string, body?: object, message = () => $LL.skillSaved()) {
    busy = true;

    return xfetch(`${apiPrefix}${path}`, { method, body })
      .then(res => res.json())
      .then(result => {
        notifications.success(result.data?.status === 'pending' ? $LL.skillSentForApproval() : message());
        close();
      })
      .catch(async error => {
        notifications.danger(await errorMessage(error));
      })
      .then(load)
      .finally(() => {
        busy = false;
      });
  }

  function saveSkill(event: Event) {
    event.preventDefault();
    send(selected ? `/skills/${selected.id}` : '/skills', selected ? 'PUT' : 'POST', { name, category });
  }

  onMount(() => {
    load();
  });

  const labelClasses = 'mb-2 block font-bold text-gray-700 dark:text-gray-400';
  const actionClasses = 'text-sm font-medium text-blue-600 hover:underline disabled:opacity-50 dark:text-sky-400';
  const dangerClasses = 'text-sm font-medium text-red-600 hover:underline disabled:opacity-50 dark:text-red-400';
</script>

{#if catalog}
  <div class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.skillsHelp()}</p>
      <div class="flex flex-wrap items-center gap-2">
        {#if catalog.isAdmin}
          <ProfileTransfer
            {xfetch}
            {notifications}
            path="{apiPrefix}/skills"
            title={$LL.skills()}
            help={$LL.skillImportHelp()}
            testid="skill-transfer"
            handleImported={load}
          />
          <HollowButton onClick={() => send('/skills/starter', 'POST')} disabled={busy} testid="skill-starter">
            {$LL.skillStarterAdd()}
          </HollowButton>
        {/if}
        <SolidButton onClick={() => openSkill(null)} testid="skill-add">{$LL.skillAdd()}</SolidButton>
      </div>
    </div>

    {#if catalog.isAdmin}
      <label class="mb-4 flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
        <input
          type="checkbox"
          class="rounded border-indigo-400"
          checked={catalog.openCatalog}
          disabled={busy}
          onchange={event => send('/skill-settings', 'PUT', { openCatalog: event.currentTarget.checked })}
        />
        {$LL.skillOpenCatalog()}
      </label>
    {/if}

    <div class="mb-4 max-w-sm">
      <TextInput bind:value={search} id="skill-search" aria-label={$LL.skillSearch()} placeholder={$LL.skillSearch()} />
    </div>

    {#each groups as [group, inGroup] (group)}
      <section class="mb-5" data-testid="skill-category">
        <div class="mb-1 flex flex-wrap items-baseline gap-3 border-b border-gray-200 pb-1 dark:border-gray-700">
          <h2 class="text-xl font-semibold font-rajdhani dark:text-white">{group || $LL.skillUncategorized()}</h2>
          {#if catalog.isAdmin && group}
            <button type="button" class={actionClasses} onclick={() => openCategory(group)}>
              {$LL.skillCategoryRename()}<span class="sr-only">: {group}</span>
            </button>
          {/if}
        </div>
        <ul class="divide-y divide-gray-100 dark:divide-gray-700">
          {#each inGroup as skill (skill.id)}
            <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="skill">
              <div class="flex flex-wrap items-center gap-2">
                {#if skill.status === 'pending'}
                  <span class="text-gray-900 dark:text-gray-100" data-testid="skill-name">{skill.name}</span>
                {:else}
                  <a
                    class="text-gray-900 hover:underline dark:text-gray-100"
                    href="{appRoutes.organization}/{apiPrefix.split('/').pop()}/skills/{skill.id}"
                    data-testid="skill-name"
                  >
                    {skill.name}
                  </a>
                {/if}
                {#if skill.status === 'pending'}
                  <span
                    class="rounded-full bg-yellow-100 px-2 text-xs text-yellow-800 dark:bg-yellow-900 dark:text-yellow-100"
                  >
                    {$LL.skillPending()}
                  </span>
                  {#if skill.suggestedByName}
                    <span class="text-sm text-gray-500 dark:text-gray-400">
                      {$LL.skillSuggestedBy({ name: skill.suggestedByName })}
                    </span>
                  {/if}
                {:else if skill.status === 'retired'}
                  <span
                    class="rounded-full bg-gray-100 px-2 text-xs text-gray-700 dark:bg-gray-700 dark:text-gray-300"
                  >
                    {$LL.skillRetired()}
                  </span>
                {/if}
              </div>
              {#if catalog.isAdmin}
                <div class="flex flex-wrap gap-3">
                  {#if skill.status === 'pending'}
                    <button
                      type="button"
                      class={actionClasses}
                      disabled={busy}
                      aria-label="{$LL.skillApprove()}: {skill.name}"
                      onclick={() => send(`/skills/${skill.id}/approve`, 'POST')}
                    >
                      {$LL.skillApprove()}
                    </button>
                  {/if}
                  <button
                    type="button"
                    class={actionClasses}
                    aria-label="{$LL.skillEdit()}: {skill.name}"
                    onclick={() => openSkill(skill)}
                  >
                    {$LL.edit()}
                  </button>
                  <button
                    type="button"
                    class={actionClasses}
                    aria-label="{$LL.skillMerge()}: {skill.name}"
                    onclick={() => openMerge(skill)}
                  >
                    {$LL.skillMerge()}
                  </button>
                  {#if skill.status === 'active'}
                    <button
                      type="button"
                      class={dangerClasses}
                      disabled={busy}
                      aria-label="{$LL.skillRetire()}: {skill.name}"
                      onclick={() => send(`/skills/${skill.id}/retire`, 'POST')}
                    >
                      {$LL.skillRetire()}
                    </button>
                  {:else if skill.status === 'retired'}
                    <button
                      type="button"
                      class={actionClasses}
                      disabled={busy}
                      aria-label="{$LL.skillRestore()}: {skill.name}"
                      onclick={() => send(`/skills/${skill.id}/restore`, 'POST')}
                    >
                      {$LL.skillRestore()}
                    </button>
                  {:else}
                    <button
                      type="button"
                      class={dangerClasses}
                      aria-label="{$LL.skillReject()}: {skill.name}"
                      onclick={() => {
                        selected = skill;
                        dialog = 'reject';
                      }}
                    >
                      {$LL.skillReject()}
                    </button>
                  {/if}
                </div>
              {/if}
            </li>
          {/each}
        </ul>
      </section>
    {:else}
      <p class="text-gray-600 dark:text-gray-400" data-testid="skill-none">{$LL.skillNone()}</p>
    {/each}
  </div>
{/if}

{#if dialog === 'skill'}
  <Modal closeModal={close} ariaLabel={selected ? $LL.skillEdit() : $LL.skillAdd()}>
    <form class="space-y-4" onsubmit={saveSkill}>
      <div>
        <label class={labelClasses} for="skill-name">{$LL.skillName()}</label>
        <TextInput bind:value={name} id="skill-name" maxlength={64} autocomplete="off" required />
      </div>
      <div>
        <label class={labelClasses} for="skill-category">{$LL.skillCategory()}</label>
        <TextInput
          bind:value={category}
          id="skill-category"
          maxlength={64}
          list="skill-categories"
          autocomplete="off"
        />
        <datalist id="skill-categories">
          {#each categories as option (option)}
            <option value={option}></option>
          {/each}
        </datalist>
      </div>
      <div class="text-end">
        <SolidButton type="submit" disabled={busy || name.trim() === ''} testid="skill-save">
          {$LL.skillSave()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{:else if dialog === 'category'}
  <Modal closeModal={close} ariaLabel={$LL.skillCategoryRename()}>
    <form
      class="space-y-4"
      onsubmit={event => {
        event.preventDefault();
        send('/skill-categories', 'PUT', { from: name, to: category });
      }}
    >
      <div>
        <label class={labelClasses} for="skill-category-name">{$LL.skillCategory()}</label>
        <TextInput bind:value={category} id="skill-category-name" maxlength={64} autocomplete="off" />
      </div>
      <div class="text-end">
        <SolidButton type="submit" disabled={busy} testid="skill-category-save">{$LL.skillSave()}</SolidButton>
      </div>
    </form>
  </Modal>
{:else if dialog === 'merge' && selected}
  <Modal closeModal={close} ariaLabel={$LL.skillMerge()}>
    <form
      class="space-y-4"
      onsubmit={event => {
        event.preventDefault();
        send(`/skills/${selected?.id}/merge`, 'POST', { intoId });
      }}
    >
      <div>
        <label class={labelClasses} for="skill-merge-into">{$LL.skillMergeInto({ skill: selected.name })}</label>
        <SelectInput bind:value={intoId} id="skill-merge-into">
          <option value="" disabled>{$LL.skillChoose()}</option>
          {#each mergeTargets as target (target.id)}
            <option value={target.id}>{target.name}</option>
          {/each}
        </SelectInput>
      </div>
      <div class="text-end">
        <SolidButton type="submit" disabled={busy || !intoId} testid="skill-merge-confirm">
          {$LL.skillMerge()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{:else if dialog === 'reject' && selected}
  <DeleteConfirmation
    toggleDelete={close}
    handleDelete={() => send(`/skills/${selected?.id}`, 'DELETE')}
    permanent={true}
    confirmText={$LL.skillRejectConfirm({ skill: selected.name })}
    confirmBtnText={$LL.skillReject()}
    ariaLabel={$LL.skillReject()}
  />
{/if}
