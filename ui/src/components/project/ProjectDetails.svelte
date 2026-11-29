<script lang="ts">
  import { ChevronRight } from '@lucide/svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ProjectMeta, ProjectOwner } from '../../types/project';

  interface Props {
    meta: Partial<ProjectMeta>;
    description?: string;
  }

  let { meta, description = '' }: Props = $props();

  const owners = $derived.by(() => {
    const { organization, department, team } = meta;
    const organizationPath = organization ? `${appRoutes.organization}/${organization.id}` : '';
    const departmentPath = department ? `${organizationPath}/department/${department.id}` : '';
    // a team's page lives under whatever it belongs to
    const teamPath = team
      ? departmentPath || organizationPath
        ? `${departmentPath || organizationPath}/team/${team.id}`
        : `${appRoutes.team}/${team.id}`
      : '';
    const levels: { label: string; owner?: ProjectOwner | null; href: string }[] = [
      { label: $LL.organization(), owner: organization, href: organizationPath },
      { label: $LL.department(), owner: department, href: departmentPath },
      { label: $LL.team(), owner: team, href: teamPath },
    ];

    return levels.filter(level => level.owner);
  });
</script>

{#if owners.length > 0}
  <nav class="mb-2 flex flex-wrap items-center gap-1 text-lg font-rajdhani dark:text-white" data-testid="project-owners">
    {#each owners as level, i (level.label)}
      {#if i > 0}
        <ChevronRight class="inline-block w-5 h-5" />
      {/if}
      <span class="uppercase font-semibold">{level.label}</span>
      {#if level.owner?.canView}
        <a class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600" href={level.href}>
          {level.owner.name}
        </a>
      {:else}
        <span>{level.owner?.name}</span>
      {/if}
    {/each}
  </nav>
{/if}

{#if description}
  <p class="mb-6 whitespace-pre-line break-words text-gray-700 dark:text-gray-300" data-testid="project-description">
    {description}
  </p>
{/if}
