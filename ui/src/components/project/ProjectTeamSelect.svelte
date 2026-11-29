<script lang="ts">
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ProjectTeam } from '../../types/project';

  interface Props {
    teams: ProjectTeam[];
    value?: string;
    onchange?: () => void;
  }

  let { teams, value = $bindable(''), onchange = () => {} }: Props = $props();
</script>

{#if teams.length > 0}
  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="projectTeam">
      {$LL.projectSessionTeam()}
    </label>
    <SelectInput bind:value id="projectTeam" name="projectTeam" {onchange}>
      <option value="">{$LL.projectSessionNoTeam()}</option>
      {#each teams as team (team.id)}
        <option value={team.id}>{team.name}</option>
      {/each}
    </SelectInput>
  </div>
{/if}
