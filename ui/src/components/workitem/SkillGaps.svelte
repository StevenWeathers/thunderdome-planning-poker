<script lang="ts">
  import { untrack } from 'svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SkillGap, SkillGaps } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the sprint or release, such as /api/projects/{id}/releases/{id} */
    path: string;
    projectId: string;
    /** the gaps are read again when this changes, such as with the items shown */
    revision?: unknown;
  }

  let { xfetch, notifications, path, projectId, revision }: Props = $props();

  let report = $state.raw<SkillGaps | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  $effect(() => {
    void revision;
    const url = `${path}/skill-gaps`;
    const request = ++latest;
    untrack(() =>
      xfetch(url)
        .then(res => res.json())
        .then(result => {
          if (request === latest) report = result.data;
        })
        .catch(() => {
          if (request === latest) notifications.danger($LL.skillGapsError());
        }),
    );
  });

  const coverage = (gap: SkillGap) =>
    ({ none: $LL.skillGapNobody(), learners: $LL.skillGapLearners(), one: $LL.skillGapOne() })[gap.coverage];
  const tone: Record<SkillGap['coverage'], string> = {
    none: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-100',
    learners: 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-100',
    one: 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-100',
  };
</script>

{#if report?.enabled && report.needed > 0}
  <section
    class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
    aria-labelledby="skill-gaps"
    data-testid="skill-gaps"
  >
    <h2 id="skill-gaps" class="mb-3 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.skillGaps()}
    </h2>
    {#if report.gaps.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.skillGapsNone()}</p>
    {:else}
      <ul class="divide-y divide-gray-200 dark:divide-gray-700">
        {#each report.gaps as gap (gap.id)}
          <li class="py-2" data-testid="skill-gap">
            <div class="flex flex-wrap items-center gap-2">
              <span class="break-words font-semibold">
                <bdi>{gap.name}</bdi>
                {#if gap.retired}
                  <span class="font-normal text-gray-500 dark:text-gray-400">({$LL.workItemSkillRetired()})</span>
                {/if}
              </span>
              <span class="rounded px-2 py-0.5 text-xs font-semibold {tone[gap.coverage]}">{coverage(gap)}</span>
            </div>
            <ul class="mt-1 text-sm">
              {#each gap.items as item (item.id)}
                <li class="break-words">
                  <a
                    class="text-blue-600 hover:underline dark:text-sky-400"
                    href="{appRoutes.projects}/{projectId}/items/{item.id}"
                  >
                    <bdi>{item.itemKey}</bdi>
                    <bdi>{item.title}</bdi>
                  </a>
                </li>
              {/each}
            </ul>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
