<script lang="ts">
  import ItemAssignees from './ItemAssignees.svelte';
  import { heldSkills } from './itemSkills';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemAssignee, ItemSkill, ItemSkillHolder } from '../../types/workitem';

  interface Props {
    assignees: ItemAssignee[];
    /** who can be assigned */
    users: ItemAssignee[];
    id: string;
    /** the skills the item needs */
    skills?: ItemSkill[];
    /** who has them, which only informs the choice */
    holders?: ItemSkillHolder[];
    /** after the list is closed with a different choice */
    onChange: (userIds: string[]) => void;
  }

  let { assignees, users, id, skills = [], holders = [], onChange }: Props = $props();

  let open = $state(false);
  let chosen = $state<string[]>([]);

  // someone already assigned stays selectable after losing access to the project
  const choices = $derived([...users, ...assignees.filter(assignee => !users.some(u => u.id === assignee.id))]);

  function show() {
    chosen = assignees.map(assignee => assignee.id);
    open = true;
  }

  function close() {
    if (!open) {
      return;
    }
    open = false;
    const before = new Set(assignees.map(assignee => assignee.id));
    if (chosen.length !== before.size || chosen.some(userId => !before.has(userId))) {
      onChange([...chosen]);
    }
  }

  function handleKey(event: KeyboardEvent) {
    if (open && event.key === 'Escape') {
      // only the list closes, not what is around it
      event.preventDefault();
      event.stopPropagation();
      close();
    }
  }

  // closes once the focus has left the list and its button
  function handleFocusOut(event: FocusEvent) {
    const next = event.relatedTarget as Node | null;
    if (!next || !(event.currentTarget as Node).contains(next)) {
      close();
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="relative" onkeydown={handleKey} onfocusout={handleFocusOut}>
  <button
    {id}
    type="button"
    class="flex min-h-8 w-full items-center rounded border border-transparent px-2 py-1 text-start hover:border-gray-300 dark:hover:border-gray-600"
    aria-expanded={open}
    aria-label={$LL.workItemAssignees()}
    data-testid="item-assignees"
    onclick={() => (open ? close() : show())}
  >
    {#if assignees.length}
      <ItemAssignees {assignees} showNames={true} />
    {:else}
      <span class="text-gray-500 dark:text-gray-400">{$LL.workItemNone()}</span>
    {/if}
  </button>
  {#if open}
    <!-- keeps the focus inside while a name's row is clicked, which would otherwise close the list -->
    <div
      class="absolute z-20 mt-1 {skills.length ? 'max-h-80' : 'max-h-60'} w-full overflow-y-auto rounded-lg border border-gray-300 bg-white p-2 shadow-lg dark:border-gray-600 dark:bg-gray-800"
      role="group"
      aria-label={$LL.workItemAssignees()}
      tabindex="-1"
    >
      {#each choices as person (person.id)}
        {@const held = heldSkills(person.id, skills, holders, $LL)}
        <label class="flex cursor-pointer items-center gap-2 rounded px-2 py-1">
          <input
            type="checkbox"
            value={person.id}
            bind:group={chosen}
            aria-describedby={held.length ? `${id}-skills-${person.id}` : undefined}
          />
          {person.name}
        </label>
        {#if held.length}
          <!-- outside the label, so that the checkbox is still named for the person alone -->
          <p id="{id}-skills-{person.id}" class="mb-1 ps-7 pe-2 text-sm text-gray-600 dark:text-gray-400">
            {#each held as skill, index (skill.id)}
              <!-- each part has its own direction, so that a left to right name doesn't reorder the level -->
              {index ? ' · ' : ''}<bdi>{skill.name}</bdi>{#if skill.level}: <bdi>{skill.level}</bdi>{/if}
            {/each}
          </p>
        {/if}
      {/each}
    </div>
  {/if}
</div>
