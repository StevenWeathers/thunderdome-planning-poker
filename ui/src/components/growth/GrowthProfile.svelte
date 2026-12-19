<script lang="ts">
  import { onMount } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { formatDay } from '../reviewCycle/reviewCycles';
  import RelatedSkills from '../competency/RelatedSkills.svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { GrowthAction, GrowthCompetency, GrowthProfile } from '../../types/growth';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    /** whose, the person looking when empty */
    userId?: string;
  }

  let { xfetch, notifications, organizationId, userId = '' }: Props = $props();

  let profile = $state.raw<GrowthProfile | null>(null);
  let roleId = $state('');
  let title = $state('');
  let competencyId = $state('');
  let skillId = $state('');
  let dueDate = $state('');
  let note = $state('');
  let removing = $state.raw<GrowthAction | null>(null);
  let chosen = false;
  let adding = $state(false);

  const path = $derived(`/api/organizations/${organizationId}/growth`);
  const role = $derived(profile?.roles.find(r => r.id === roleId));
  const open = $derived(profile?.actions.filter(a => !a.doneDate) ?? []);
  const done = $derived(profile?.actions.filter(a => a.doneDate) ?? []);

  const expected = (id: string) => role?.expected.find(e => e.competencyId === id)?.level ?? 0;
  const levelName = (level: number) => (level ? `${$LL.competencyLevel()} ${level}` : '–');
  const forThem = () => (userId ? { userId } : {});

  /** the competency an action is for, and when it was done or is due */
  const about = (action: GrowthAction) =>
    [
      action.competencyName,
      action.doneDate
        ? `${$LL.growthDone()} ${formatDay($locale, action.doneDate)}`
        : action.dueDate && `${$LL.growthDue()} ${formatDay($locale, action.dueDate)}`,
    ]
      .filter(Boolean)
      .join(' · ');

  function show(found: GrowthProfile) {
    profile = found;
    // one chosen for the next action may have been retired meanwhile
    if (!found.skills?.some(skill => skill.id === skillId)) skillId = '';
    // their own role to begin with
    if (!chosen) {
      chosen = true;
      roleId = found.roles.find(r => r.mine)?.id ?? '';
    }
  }

  function send(url: string, method: string, body?: object) {
    return xfetch(url, { method, body })
      .then(res => res.json())
      .then(result => {
        show(result.data);
        return true;
      })
      .catch(() => {
        notifications.danger($LL.growthSaveError());
        return false;
      });
  }

  /** the level the reader rated someone else, 0 where not */
  const mine = (competency: GrowthCompetency) => competency.ratings.find(r => r.mine)?.level ?? 0;

  function rate(competency: GrowthCompetency, select: HTMLSelectElement) {
    const before = profile!.own ? competency.self : mine(competency);
    send(`${path}/ratings`, 'PUT', {
      ...forThem(),
      competencyId: competency.id,
      level: Number(select.value),
    }).then(saved => {
      if (!saved) select.value = String(before);
    });
  }

  function add(event: Event) {
    event.preventDefault();
    if (adding) return;
    adding = true;
    const skill = skillId ? { skillId } : {};
    send(`${path}/actions`, 'POST', { ...forThem(), title, note, competencyId, ...skill, dueDate }).then(saved => {
      if (saved) title = note = competencyId = skillId = dueDate = '';
      adding = false;
    });
  }

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const card = 'rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800';
  const heading = 'text-xl font-semibold uppercase font-rajdhani dark:text-white';

  onMount(() => {
    xfetch(`${path}${userId ? `?userId=${userId}` : ''}`)
      .then(res => res.json())
      .then(result => show(result.data))
      .catch(() => notifications.danger($LL.growthLoadError()));
  });
</script>

{#snippet rating(competency: GrowthCompetency, level: number, editable: boolean, label: string)}
  <div>
    <div class={labelClass}>{label}</div>
    {#if editable}
      <SelectInput
        value={level}
        onchange={(e: Event) => rate(competency, e.target as HTMLSelectElement)}
        aria-label="{label}: {competency.name}"
      >
        <option value={0}>{$LL.growthNotRated()}</option>
        {#each competency.levels as _, i}
          <option value={i + 1}>{$LL.competencyLevel()} {i + 1}</option>
        {/each}
      </SelectInput>
    {:else}
      <span class="text-gray-800 dark:text-gray-200">{levelName(level)}</span>
    {/if}
  </div>
{/snippet}

{#snippet actions(list: GrowthAction[])}
  <ul class="space-y-2">
    {#each list as action (action.id)}
      <li class="flex items-start gap-2 text-gray-800 dark:text-gray-200" data-testid="growth-action">
        <input
          type="checkbox"
          class="mt-1"
          checked={!!action.doneDate}
          disabled={!profile!.canWrite}
          aria-label="{$LL.growthDone()}: {action.title}"
          onchange={e => {
            const box = e.currentTarget;
            send(`${path}/actions/${action.id}`, 'PUT', { ...forThem(), done: box.checked }).then(saved => {
              if (!saved) box.checked = !!action.doneDate;
            });
          }}
        />
        <div class="grow break-words" dir="auto">
          <div class:line-through={!!action.doneDate}>{action.title}</div>
          <div class={muted}>{about(action)}</div>
          {#if action.note}<p class="{muted} whitespace-pre-line">{action.note}</p>{/if}
          {#if action.skillId}
            <div class={muted} data-testid="growth-action-skill">
              <span class="font-semibold"><bdi>{action.skillName}</bdi></span> ·
              {#if action.mentors?.length}
                {$LL.growthMentors()}
                {#each action.mentors as mentor, i (mentor.id)}
                  {i > 0 ? ', ' : ''}<a
                    class="text-blue-600 hover:underline dark:text-sky-400"
                    href="{appRoutes.organization}/{organizationId}/people/{mentor.id}"><bdi>{mentor.name}</bdi></a
                  >
                {/each}
              {:else}
                {$LL.growthNoMentors()}
              {/if}
            </div>
          {/if}
        </div>
        {#if action.canDelete}
          <button
            type="button"
            class="text-sm text-red-600 hover:underline dark:text-red-400"
            aria-label="{$LL.delete()} {action.title}"
            onclick={() => (removing = action)}>{$LL.delete()}</button
          >
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

{#if profile}
  {#if profile.competencies.length > 0}
    <section class="{card} mt-4" aria-label={$LL.growthRatings()}>
      <h2 class={heading}>{$LL.growthRatings()}</h2>
      {#if profile.roles.length > 0}
        <label class="{labelClass} mt-2" for="growthRole">{$LL.growthCompare()}</label>
        <SelectInput bind:value={roleId} id="growthRole">
          <option value="">{$LL.growthNoRole()}</option>
          {#each profile.roles as option (option.id)}
            <option value={option.id}>
              {option.name}{option.departmentName ? ` · ${option.departmentName}` : ''}{option.mine
                ? ` (${$LL.growthCurrentRole()})`
                : ''}
            </option>
          {/each}
        </SelectInput>
      {/if}
      <ul class="mt-4 divide-y divide-gray-200 dark:divide-gray-700">
        {#each profile.competencies as competency (competency.id)}
          <li class="py-3" data-testid="growth-competency">
            <h3 class="font-semibold text-gray-900 dark:text-white break-words" dir="auto">{competency.name}</h3>
            <div class="mt-1 grid gap-3 sm:grid-cols-3">
              <div>
                <div class={labelClass}>{$LL.growthExpected()}</div>
                <span class="text-gray-800 dark:text-gray-200" data-testid="growth-expected">
                  {levelName(expected(competency.id))}
                </span>
              </div>
              {@render rating(
                competency,
                competency.self,
                profile.own && profile.canRate,
                $LL.growthSelfRating(),
              )}
              <div>
                {#if !profile.own && profile.canRate}
                  {@render rating(competency, mine(competency), true, $LL.growthLeadRating())}
                {:else}
                  <div class={labelClass}>{$LL.growthLeadRating()}</div>
                  {#if competency.ratings.length === 0}
                    <span class="text-gray-800 dark:text-gray-200">–</span>
                  {/if}
                {/if}
                {#each competency.ratings.filter(r => profile!.own || !r.mine) as other}
                  <p class="text-gray-800 dark:text-gray-200" data-testid="growth-rating">
                    {levelName(other.level)}
                    <span class={muted}>{other.raterName}</span>
                  </p>
                {/each}
              </div>
            </div>
            <details class="mt-1 {muted}">
              <summary class="cursor-pointer">{$LL.growthLevels()}</summary>
              <ol class="mt-1 list-decimal ps-6">
                {#each competency.levels as text}
                  <li class="whitespace-pre-line break-words" dir="auto">{text}</li>
                {/each}
              </ol>
            </details>
            <RelatedSkills skills={competency.skills ?? []} />
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  <section class="{card} mt-4" aria-label={$LL.growthPlan()}>
    <h2 class={heading}>{$LL.growthPlan()}</h2>
    {#if profile.actions.length === 0}
      <p class={muted}>{$LL.growthNoActions()}</p>
    {/if}
    {@render actions(open)}
    {#if done.length > 0}
      <h3 class="mb-1 mt-4 font-semibold text-gray-900 dark:text-white">{$LL.growthCompleted()}</h3>
      {@render actions(done)}
    {/if}

    {#if profile.canWrite}
      <form class="mt-4 space-y-3" onsubmit={add}>
        <div>
          <label class={labelClass} for="growthTitle">{$LL.growthNewAction()}</label>
          <TextInput id="growthTitle" bind:value={title} maxlength="200" required />
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          {#if profile.competencies.length > 0}
            <div>
              <label class={labelClass} for="growthCompetency">{$LL.growthFor()}</label>
              <SelectInput bind:value={competencyId} id="growthCompetency">
                <option value="">{$LL.growthNoCompetency()}</option>
                {#each profile.competencies as competency (competency.id)}
                  <option value={competency.id}>{competency.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          {#if profile.skills?.length}
            <div>
              <label class={labelClass} for="growthSkill">{$LL.growthSkill()}</label>
              <SelectInput bind:value={skillId} id="growthSkill">
                <option value="">{$LL.growthNoSkill()}</option>
                {#each profile.skills as skill (skill.id)}
                  <option value={skill.id}>{skill.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          <div>
            <label class={labelClass} for="growthDue">{$LL.growthDueDate()}</label>
            <input class={fieldClass} type="date" id="growthDue" bind:value={dueDate} />
          </div>
        </div>
        <div>
          <label class={labelClass} for="growthNote">{$LL.growthNote()}</label>
          <textarea class={fieldClass} id="growthNote" rows="2" maxlength="2000" bind:value={note}></textarea>
        </div>
        <div class="text-end">
          <SolidButton type="submit" disabled={adding || !title.trim()} testid="growth-action-add">
            {$LL.growthAddAction()}
          </SolidButton>
        </div>
      </form>
    {/if}
  </section>
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.growthDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => {
      const { id } = removing!;
      removing = null;
      send(`${path}/actions/${id}${userId ? `?userId=${userId}` : ''}`, 'DELETE');
    }}
  />
{/if}
