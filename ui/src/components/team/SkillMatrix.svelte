<script lang="ts">
  import { onMount } from 'svelte';
  import { Download } from '@lucide/svelte';

  import SelectInput from '../forms/SelectInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes, PathPrefix } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { SkillMatrix, SkillMatrixCell, SkillMatrixSkill } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the team, department or organization API path the matrix is of */
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  const peopleSize = 50;
  const skillSize = 20;
  // no category is a choice of its own, so it needs a value no category has
  const anyCategory = '\u0000';

  let matrix = $state<SkillMatrix>();
  let category = $state(anyCategory);
  let focus = $state('');
  let peopleOffset = $state(0);
  let skillOffset = $state(0);
  // only the last request fills the table
  let request = 0;

  const organizationId = $derived(apiPrefix.match(/^\/api\/organizations\/([^/]+)/)?.[1] ?? '');
  const levels = $derived<Record<string, string>>({
    beginner: $LL.skillLevelBeginner(),
    intermediate: $LL.skillLevelIntermediate(),
    advanced: $LL.skillLevelAdvanced(),
    expert: $LL.skillLevelExpert(),
  });

  function narrowing() {
    const params = new URLSearchParams();
    if (category !== anyCategory) params.set('category', category);
    if (focus) params.set('focus', focus);
    return params;
  }

  const exportUrl = $derived.by(() => {
    const query = narrowing().toString();
    return `${PathPrefix}${apiPrefix}/directory/matrix/export${query && `?${query}`}`;
  });

  function load() {
    const sent = ++request;
    const params = narrowing();
    params.set('limit', String(peopleSize));
    params.set('offset', String(peopleOffset));
    params.set('skillLimit', String(skillSize));
    params.set('skillOffset', String(skillOffset));

    xfetch(`${apiPrefix}/directory/matrix?${params}`)
      .then(res => res.json())
      .then(result => {
        if (sent === request) matrix = result.data;
      })
      .catch(() => {
        notifications.danger($LL.directoryGetError());
      });
  }

  function narrow() {
    peopleOffset = 0;
    skillOffset = 0;
    load();
  }

  // the people of one page of skills are those of every page, so only the skills move
  function pageSkills(step: number) {
    skillOffset += step * skillSize;
    load();
  }

  function pagePeople(step: number) {
    peopleOffset += step * peopleSize;
    load();
  }

  const cellFor = (cells: SkillMatrixCell[], skill: SkillMatrixSkill) => cells.find(c => c.skillId === skill.id);

  onMount(() => {
    load();
  });

  const badgeClasses = 'inline-block whitespace-nowrap rounded-full px-2 text-xs font-medium';
</script>

{#snippet pager(offset: number, size: number, total: number, page: (step: number) => void, label: string, testid: string)}
  {#if total > size}
    <div class="flex flex-wrap items-center gap-2 text-sm text-gray-600 dark:text-gray-400" data-testid={testid}>
      <span role="status">
        {label}: {offset + 1}–{Math.min(offset + size, total)} / {total}
      </span>
      <HollowButton onClick={() => page(-1)} disabled={offset === 0} testid="{testid}-previous">
        {$LL.skillMatrixPrevious()}
      </HollowButton>
      <HollowButton onClick={() => page(1)} disabled={offset + size >= total} testid="{testid}-next">
        {$LL.skillMatrixNext()}
      </HollowButton>
    </div>
  {/if}
{/snippet}

<div data-testid="skill-matrix">
  <div class="mb-4 flex flex-wrap items-center gap-4">
    <div>
      <SelectInput
        bind:value={category}
        id="skill-matrix-category"
        aria-label={$LL.skillCategory()}
        onchange={narrow}
      >
        <option value={anyCategory}>{$LL.skillMatrixAllCategories()}</option>
        {#each matrix?.categories ?? [] as name (name)}
          <option value={name}>{name || $LL.skillUncategorized()}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <SelectInput bind:value={focus} id="skill-matrix-focus" aria-label={$LL.skillMatrixFocus()} onchange={narrow}>
        <option value="">{$LL.skillMatrixAllSkills()}</option>
        <option value="single">{$LL.skillMatrixSingle()}</option>
        <option value="wanted">{$LL.skillMatrixWanted()}</option>
      </SelectInput>
    </div>
    {#if matrix?.canExport}
      <a
        href={exportUrl}
        download
        target="_blank"
        class="ms-auto inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
        data-testid="skill-matrix-export"
      >
        <Download class="h-4 w-4" />
        {$LL.profileExport()}
      </a>
    {/if}
  </div>

  <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">
    {$LL.skillMatrixHelp({ count: matrix?.manyLearners ?? 3 })}
  </p>

  {#if matrix}
    {#if matrix.skills.length === 0}
      <p class="text-gray-600 dark:text-gray-400" data-testid="skill-matrix-empty">{$LL.skillMatrixEmpty()}</p>
    {:else}
      <div class="mb-3 flex flex-wrap justify-between gap-3">
        {@render pager(skillOffset, skillSize, matrix.skillTotal, pageSkills, $LL.skills(), 'skill-matrix-skills')}
        {@render pager(
          peopleOffset,
          peopleSize,
          matrix.peopleTotal,
          pagePeople,
          $LL.skillMatrixPeople(),
          'skill-matrix-people',
        )}
      </div>
      <!-- a wide table scrolls on its own, so it can be reached by keyboard -->
      <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
      <div
        class="max-h-[70vh] overflow-auto rounded-lg bg-white shadow-lg dark:bg-gray-800"
        role="region"
        aria-label={$LL.skillMatrix()}
        tabindex="0"
      >
        <table class="min-w-full border-collapse text-sm">
          <caption class="sr-only">{$LL.skillMatrix()}</caption>
          <thead>
            <tr>
              <th
                scope="col"
                class="sticky start-0 top-0 z-20 bg-gray-50 p-2 text-start text-gray-700 dark:bg-gray-700 dark:text-gray-200"
              >
                {$LL.skillMatrixPeople()}
              </th>
              {#each matrix.skills as skill (skill.id)}
                <th
                  scope="col"
                  class="sticky top-0 z-10 min-w-32 bg-gray-50 p-2 text-center align-bottom text-gray-700 dark:bg-gray-700 dark:text-gray-200"
                  data-testid="skill-matrix-skill"
                >
                  <a class="hover:underline" href="{appRoutes.organization}/{organizationId}/skills/{skill.id}">
                    <bdi>{skill.name}</bdi>
                  </a>
                  <div class="text-xs font-normal text-gray-500 dark:text-gray-400">
                    {$LL.skillMatrixCounts({ holders: skill.holders, learners: skill.learners })}
                  </div>
                  {#if skill.holders === 1}
                    <span class="{badgeClasses} bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-100">
                      {$LL.skillMatrixSingle()}
                    </span>
                  {/if}
                  {#if skill.learners >= matrix.manyLearners}
                    <span class="{badgeClasses} bg-sky-100 text-sky-800 dark:bg-sky-900 dark:text-sky-100">
                      {$LL.skillMatrixWanted()}
                    </span>
                  {/if}
                </th>
              {/each}
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-gray-700">
            {#each matrix.people as person (person.id)}
              <tr data-testid="skill-matrix-person">
                <th
                  scope="row"
                  class="sticky start-0 z-10 max-w-48 truncate bg-white p-2 text-start font-semibold text-gray-900 dark:bg-gray-800 dark:text-gray-100"
                >
                  <a class="hover:underline" href="{appRoutes.organization}/{organizationId}/people/{person.id}">
                    <bdi>{person.name}</bdi>
                  </a>
                </th>
                {#each matrix.skills as skill (skill.id)}
                  {@const cell = cellFor(person.cells, skill)}
                  <td class="p-2 text-center text-gray-700 dark:text-gray-300" data-testid="skill-matrix-cell">
                    {#if cell?.learning}
                      <span class="italic text-gray-500 dark:text-gray-400">{$LL.memberSkillWantsToLearn()}</span>
                    {:else if cell}
                      <span
                        class="{badgeClasses} bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-100"
                      >
                        {levels[cell.level] ?? $LL.skillMatrixHas()}
                      </span>
                      {#if cell.mentor}
                        <div class="text-xs">{$LL.memberSkillMentor()}</div>
                      {/if}
                    {/if}
                  </td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</div>
