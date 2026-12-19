
<script lang="ts">
  import { X } from '@lucide/svelte';
  import { control, optionClass, plain } from './itemFieldStyles';
  import { ITEM_MAX_SKILLS } from './itemSkills';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemSkill } from '../../types/workitem';

  interface Props {
    skills: ItemSkill[];
    /** the catalog skills that can be added */
    choices: ItemSkill[];
    id: string;
    readOnly?: boolean;
    onChange: (skillIds: string[]) => void;
  }

  let { skills, choices, id, readOnly = false, onChange }: Props = $props();

  const offered = $derived(choices.filter(choice => !skills.some(skill => skill.id === choice.id)));
  const categories = $derived([...new Set(offered.map(choice => choice.category))].sort());

  function add(event: Event) {
    const select = event.target as HTMLSelectElement;
    const skillId = select.value;
    select.value = '';
    if (skillId) {
      onChange([...skills.map(skill => skill.id), skillId]);
    }
  }

  let root = $state<HTMLElement>();

  function remove(skillId: string) {
    // the button goes with the skill, so the focus is put somewhere that stays, the list to add from can't be when
    // it is full or empty
    root?.focus();
    onChange(skills.filter(skill => skill.id !== skillId).map(skill => skill.id));
  }
</script>

{#snippet option(choice: ItemSkill)}
  <option class={optionClass} value={choice.id}>{choice.name}</option>
{/snippet}

<div bind:this={root} tabindex="-1" data-testid="item-skills">
  {#if skills.length}
    <ul class="flex flex-wrap gap-1 px-2 py-1">
      {#each skills as skill (skill.id)}
        <li
          class="flex items-center gap-1 rounded-full border border-gray-300 bg-gray-100 px-2 py-0.5 text-sm text-gray-800 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-100"
        >
          <bdi>{skill.name}</bdi>
          {#if skill.retired}
            <span class="text-gray-500 dark:text-gray-400">({$LL.workItemSkillRetired()})</span>
          {/if}
          {#if !readOnly}
            <button
              type="button"
              class="rounded-full p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600"
              aria-label={$LL.workItemSkillRemove({ skill: skill.name })}
              onclick={() => remove(skill.id)}
            >
              <X class="h-3 w-3" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {:else if readOnly}
    <div class={plain}>{$LL.workItemNone()}</div>
  {/if}
  {#if !readOnly}
    {#if skills.length < ITEM_MAX_SKILLS}
      <select {id} class={control} value="" onchange={add} disabled={!offered.length}>
        <option class={optionClass} value="">{$LL.workItemSkillAdd()}</option>
        {#each categories as category (category)}
          {#if category}
            <optgroup class={optionClass} label={category}>
              {#each offered.filter(choice => choice.category === category) as choice (choice.id)}
                {@render option(choice)}
              {/each}
            </optgroup>
          {:else}
            {#each offered.filter(choice => !choice.category) as choice (choice.id)}
              {@render option(choice)}
            {/each}
          {/if}
        {/each}
      </select>
    {/if}
  {/if}
</div>
