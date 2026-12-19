<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { skillLevelName } from '../global/skillLevels';

  import type { CompetencySkill } from '../../types/competency';

  interface Props {
    skills: CompetencySkill[];
  }

  let { skills }: Props = $props();
</script>

{#if skills.length > 0}
  <div class="mt-2 flex flex-wrap items-center gap-1 text-sm text-gray-600 dark:text-gray-400">
    <span class="font-semibold">{$LL.competencySkills()}</span>
    <ul class="flex flex-wrap gap-1" data-testid="competency-skills">
      {#each skills as skill (skill.id)}
        <li
          class="rounded-full border border-gray-300 bg-gray-100 px-2 py-0.5 text-gray-800 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-100"
        >
          <bdi>{skill.name}</bdi>
          {#if skill.level}· <bdi>{skillLevelName(skill.level, $LL)}</bdi>{/if}
          {#if skill.retired}({$LL.workItemSkillRetired()}){/if}
        </li>
      {/each}
    </ul>
  </div>
{/if}
