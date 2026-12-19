<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { SKILL_LEVELS, skillLevelName } from '../global/skillLevels';

  import type { Competency, CompetencyInput, SkillChoice } from '../../types/competency';

  interface Props {
    competency: Competency | null;
    /** the catalog skills that can be related to it */
    choices?: SkillChoice[];
    toggleClose: () => void;
    save: (input: CompetencyInput) => void;
  }

  let { competency, choices = [], toggleClose, save }: Props = $props();

  // the form is mounted anew for each competency
  // svelte-ignore state_referenced_locally
  let name = $state(competency?.name ?? '');
  // svelte-ignore state_referenced_locally
  let description = $state(competency?.description ?? '');
  // svelte-ignore state_referenced_locally
  let levels = $state<string[]>(competency ? [...competency.levels] : ['', '']);

  // svelte-ignore state_referenced_locally
  let skills = $state((competency?.skills ?? []).map(({ id, name, retired, level }) => ({ id, name, retired, level })));
  const offered = $derived(choices.filter(choice => !skills.some(skill => skill.id === choice.id)));
  // without skills to show or offer they are left as they are
  // svelte-ignore state_referenced_locally
  const linking = choices.length > 0 || skills.length > 0;
  let skillsGroup = $state<HTMLElement>();

  function addSkill(event: Event) {
    const select = event.target as HTMLSelectElement;
    const choice = offered.find(entry => entry.id === select.value);
    select.value = '';
    if (!choice) return;
    skills.push({ id: choice.id, name: choice.name, retired: false, level: '' });
    // the list goes with the last choice, so the focus is put somewhere that stays
    if (skills.length >= 10 || offered.length === 0) skillsGroup?.focus();
  }

  function removeSkill(id: string) {
    // the button goes with the skill, so the focus is put somewhere that stays
    skillsGroup?.focus();
    skills = skills.filter(skill => skill.id !== id);
  }

  function submit(event: Event) {
    event.preventDefault();
    save({
      name,
      description,
      levels,
      ...(linking ? { skills: skills.map(skill => ({ skillId: skill.id, level: skill.level })) } : {}),
    });
  }

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={competency ? $LL.competencyEdit() : $LL.competencyAdd()}>
  <form class="space-y-3 pt-6" onsubmit={submit}>
    <div>
      <label class={labelClass} for="competencyName">{$LL.competencyName()}</label>
      <TextInput id="competencyName" bind:value={name} maxlength="128" required />
    </div>
    <div>
      <label class={labelClass} for="competencyDescription">{$LL.competencyDescription()}</label>
      <textarea class={fieldClass} id="competencyDescription" rows="2" maxlength="2000" bind:value={description}
      ></textarea>
    </div>
    {#each levels as _, i}
      <div>
        <label class={labelClass} for="competencyLevel{i}">{$LL.competencyLevel()} {i + 1}</label>
        <textarea class={fieldClass} id="competencyLevel{i}" rows="2" maxlength="2000" bind:value={levels[i]} required
        ></textarea>
      </div>
    {/each}
    <div class="flex gap-2">
      {#if levels.length < 10}
        <HollowButton color="blue" onClick={() => levels.push('')}>{$LL.competencyLevelAdd()}</HollowButton>
      {/if}
      {#if levels.length > 1}
        <HollowButton color="red" onClick={() => levels.pop()}>{$LL.competencyLevelRemove()}</HollowButton>
      {/if}
    </div>
    {#if linking}
      <fieldset bind:this={skillsGroup} tabindex="-1" class="space-y-2">
        <legend class={labelClass}>{$LL.competencySkills()}</legend>
        {#each skills as skill (skill.id)}
          <div class="flex flex-wrap items-center gap-2" data-testid="competency-skill">
            <span class="min-w-0 grow break-words text-gray-800 dark:text-gray-200">
              <bdi>{skill.name}</bdi>
              {#if skill.retired}({$LL.workItemSkillRetired()}){/if}
            </span>
            <div class="w-44">
              <SelectInput bind:value={skill.level} aria-label={$LL.competencySkillLevel({ skill: skill.name })}>
                <option value="">{$LL.competencySkillAnyLevel()}</option>
                {#each SKILL_LEVELS as level (level)}
                  <option value={level}>{skillLevelName(level, $LL)}</option>
                {/each}
              </SelectInput>
            </div>
            <HollowButton
              color="red"
              onClick={() => removeSkill(skill.id)}
              options={{ 'aria-label': $LL.workItemSkillRemove({ skill: skill.name }) }}>×</HollowButton
            >
          </div>
        {/each}
        {#if skills.length < 10 && offered.length > 0}
          <SelectInput aria-label={$LL.workItemSkillAdd()} value="" onchange={addSkill}>
            <option value="">{$LL.workItemSkillAdd()}</option>
            {#each offered as choice (choice.id)}
              <option value={choice.id}>{choice.name}</option>
            {/each}
          </SelectInput>
        {/if}
      </fieldset>
    {/if}
    <div class="text-right">
      <SolidButton type="submit">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
