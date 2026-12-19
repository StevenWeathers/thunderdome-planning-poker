<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import CompetencyForm from './CompetencyForm.svelte';
  import RelatedSkills from './RelatedSkills.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Competency, CompetencyInput, CompetencyLibrary, CompetencyRole } from '../../types/competency';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  let library = $state.raw<CompetencyLibrary | null>(null);
  let roleId = $state('');
  /** the level chosen for each competency of the role, 0 for none */
  let chosen = $state<Record<string, number>>({});
  let editing = $state.raw<{ competency: Competency | null } | null>(null);
  let removing = $state.raw<Competency | null>(null);

  const path = $derived(`/api/organizations/${organizationId}`);
  const role = $derived(library?.roles.find(r => r.id === roleId));

  function choose(found: CompetencyRole | undefined) {
    chosen = Object.fromEntries(
      library!.competencies.map(c => [c.id, saved(found, c.id)]),
    );
  }

  const saved = (found: CompetencyRole | undefined, competencyId: string) =>
    found?.expected.find(e => e.competencyId === competencyId)?.level ?? 0;

  function show(found: CompetencyLibrary) {
    // levels picked and not yet saved stay
    const before = role;
    const picked = Object.entries(chosen).filter(([id, level]) => level !== saved(before, id));
    library = found;
    if (!found.roles.some(r => r.id === roleId)) {
      roleId = (found.roles.find(r => r.mine) ?? found.roles[0])?.id ?? '';
    }
    choose(found.roles.find(r => r.id === roleId));
    if (roleId !== before?.id) return;
    for (const [id, level] of picked) {
      const competency = found.competencies.find(c => c.id === id);
      if (competency && level <= competency.levels.length) chosen[id] = level;
    }
  }

  function send(url: string, method: string, body?: object) {
    return xfetch(url, { method, body })
      .then(res => res.json())
      .then(result => {
        show(result.data);
        return true;
      })
      .catch(error => {
        const code = apiErrorCode(error);
        notifications.danger(
          code === 'COMPETENCY_EXISTS'
            ? $LL.competencyExists()
            : code === 'COMPETENCY_LEVEL_IN_USE'
              ? $LL.competencyLevelInUse()
              : code === 'COMPETENCY_LIMIT'
                ? $LL.competencyLimit()
                : $LL.competencySaveError(),
        );
        return false;
      });
  }

  function save(input: CompetencyInput) {
    const id = editing?.competency?.id;
    send(`${path}/competencies${id ? `/${id}` : ''}`, id ? 'PUT' : 'POST', input).then(saved => {
      if (saved) editing = null;
    });
  }

  function saveExpected() {
    const scope = !library!.canManage && role!.departmentId ? `/departments/${role!.departmentId}` : '';
    const expected = Object.entries(chosen)
      .filter(([, level]) => level > 0)
      .map(([competencyId, level]) => ({ competencyId, level }));

    send(`${path}${scope}/roles/${roleId}/competencies`, 'PUT', { expected }).then(done => {
      if (done) notifications.success($LL.competencyExpectationsSaved());
    });
  }

  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const card = 'rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800';
  const heading = 'text-xl font-semibold uppercase font-rajdhani dark:text-white';

  onMount(() => {
    xfetch(`${path}/competencies`)
      .then(res => res.json())
      .then(result => show(result.data))
      .catch(() => notifications.danger($LL.competencyLoadError()));
  });
</script>

{#if library}
  {#if library.roles.length > 0 && library.competencies.length > 0}
    <section class="{card} mt-4" aria-label={$LL.competencyRoleExpectations()}>
      <h2 class={heading}>{$LL.competencyRoleExpectations()}</h2>
      <label class="sr-only" for="competencyRole">{$LL.competencyRole()}</label>
      <div class="mt-2">
        <SelectInput bind:value={roleId} onchange={() => choose(role)} id="competencyRole">
          {#each library.roles as option (option.id)}
            <option value={option.id}>
              {option.name}{option.departmentName ? ` · ${option.departmentName}` : ''}{option.mine
                ? ` (${$LL.competencyMyRole()})`
                : ''}
            </option>
          {/each}
        </SelectInput>
      </div>
      <dl class="mt-3 space-y-3">
        {#each library.competencies as competency (competency.id)}
          {@const level = chosen[competency.id] ?? 0}
          <div data-testid="role-expectation">
            <dt class="flex flex-wrap items-center gap-2 font-semibold text-gray-900 dark:text-white">
              <span class="grow break-words" dir="auto">{competency.name}</span>
              {#if role?.canManage}
                <div class="w-48 font-normal">
                  <SelectInput bind:value={chosen[competency.id]} aria-label="{$LL.competencyLevel()}: {competency.name}">
                    <option value={0}>{$LL.competencyNotExpected()}</option>
                    {#each competency.levels as _, i}
                      <option value={i + 1}>{$LL.competencyLevel()} {i + 1}</option>
                    {/each}
                  </SelectInput>
                </div>
              {:else}
                <span class={muted}>{level ? `${$LL.competencyLevel()} ${level}` : $LL.competencyNotExpected()}</span>
              {/if}
            </dt>
            {#if level}
              <dd class="{muted} whitespace-pre-line break-words" dir="auto">{competency.levels[level - 1]}</dd>
            {/if}
          </div>
        {/each}
      </dl>
      {#if role?.canManage}
        <div class="mt-3 text-right">
          <SolidButton onClick={saveExpected} testid="role-expectations-save">{$LL.save()}</SolidButton>
        </div>
      {/if}
    </section>
  {/if}

  <div class="mb-2 mt-6 flex items-center gap-3">
    <h2 class="{heading} grow">{$LL.competencies()}</h2>
    {#if library.canManage}
      <SolidButton onClick={() => (editing = { competency: null })} testid="competency-add">
        {$LL.competencyAdd()}
      </SolidButton>
    {/if}
  </div>
  {#if library.competencies.length === 0}
    <p class={muted}>{$LL.competenciesNone()}</p>
  {/if}
  <ul class="space-y-3">
    {#each library.competencies as competency (competency.id)}
      <li class={card} data-testid="competency">
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="grow break-words text-lg font-semibold text-gray-900 dark:text-white" dir="auto">
            {competency.name}
          </h3>
          {#if library.canManage}
            <HollowButton
              color="blue"
              onClick={() => (editing = { competency })}
              options={{ 'aria-label': `${$LL.edit()} ${competency.name}` }}>{$LL.edit()}</HollowButton
            >
            <HollowButton
              color="red"
              onClick={() => (removing = competency)}
              options={{ 'aria-label': `${$LL.delete()} ${competency.name}` }}>{$LL.delete()}</HollowButton
            >
          {/if}
        </div>
        {#if competency.description}
          <p class="whitespace-pre-line break-words text-gray-700 dark:text-gray-300" dir="auto">
            {competency.description}
          </p>
        {/if}
        <ol class="mt-2 list-decimal space-y-1 ps-6 {muted}">
          {#each competency.levels as text}
            <li class="whitespace-pre-line break-words" dir="auto">{text}</li>
          {/each}
        </ol>
        <RelatedSkills skills={competency.skills ?? []} />
      </li>
    {/each}
  </ul>
{/if}

{#if editing}
  <CompetencyForm
    competency={editing.competency}
    choices={library?.skills ?? []}
    toggleClose={() => (editing = null)}
    {save}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.competencyDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => {
      const { id } = removing!;
      removing = null;
      send(`${path}/competencies/${id}`, 'DELETE');
    }}
  />
{/if}
