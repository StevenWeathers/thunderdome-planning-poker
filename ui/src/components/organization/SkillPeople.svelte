<script lang="ts">
  import { onMount } from 'svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationSkill, SkillPerson } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    skillId: string;
  }

  let { xfetch, notifications, organizationId, skillId }: Props = $props();

  const url = $derived(`/api/organizations/${organizationId}/skills/${skillId}`);
  const levels = $derived<Record<string, string>>({
    beginner: $LL.skillLevelBeginner(),
    intermediate: $LL.skillLevelIntermediate(),
    advanced: $LL.skillLevelAdvanced(),
    expert: $LL.skillLevelExpert(),
  });

  let skill = $state<OrganizationSkill>();
  let missing = $state(false);
  // those who have it and those who want to learn it, each paged on its own
  let lists = $state<{ learning: boolean; people: SkillPerson[]; total: number; loaded: boolean }[]>([
    { learning: false, people: [], total: 0, loaded: false },
    { learning: true, people: [], total: 0, loaded: false },
  ]);

  function getPeople(index: number) {
    const list = lists[index];
    xfetch(`${url}/people?learning=${list.learning}&limit=30&offset=${list.people.length}`)
      .then(res => res.json())
      .then(result => {
        const listed = new Set(list.people.map(p => p.id));
        list.people = [...list.people, ...result.data.filter((p: SkillPerson) => !listed.has(p.id))];
        list.total = result.meta.count;
        list.loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.skillGetError());
      });
  }

  onMount(() => {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        skill = result.data;
        getPeople(0);
        getPeople(1);
      })
      .catch(() => {
        missing = true;
        notifications.danger($LL.skillGetError());
      });
  });

  const badgeClasses = 'rounded-full bg-gray-100 px-2 text-xs text-gray-700 dark:bg-gray-700 dark:text-gray-300';
</script>

{#if missing}
  <p class="text-gray-600 dark:text-gray-400" data-testid="skill-missing">{$LL.skillNone()}</p>
{:else if skill}
  <div class="mb-4 flex flex-wrap items-center gap-3">
    <h2 class="text-2xl font-semibold font-rajdhani dark:text-white" dir="auto" data-testid="skill-title">
      {skill.name}
    </h2>
    {#if skill.category}<span class={badgeClasses}>{skill.category}</span>{/if}
    {#if skill.status === 'retired'}<span class={badgeClasses}>{$LL.skillRetired()}</span>{/if}
  </div>

  <div class="grid gap-4 lg:grid-cols-2">
    {#each lists as list, index (list.learning)}
      <section
        class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800"
        data-testid={list.learning ? 'skill-learners' : 'skill-holders'}
      >
        <h3 class="mb-2 text-xl font-semibold uppercase font-rajdhani dark:text-white">
          {list.learning ? $LL.memberSkillWantsToLearn() : $LL.skillPageHas()}
          {#if list.loaded}<span class="ms-1 text-gray-500 dark:text-gray-400">({list.total})</span>{/if}
        </h3>
        {#if list.loaded && list.people.length === 0}
          <p class="text-gray-500 dark:text-gray-400">{$LL.skillPageNobody()}</p>
        {/if}
        <ul class="divide-y divide-gray-100 dark:divide-gray-700">
          {#each list.people as person (person.id)}
            <li class="flex flex-wrap items-center gap-2 py-2" data-testid="skill-person">
              <UserAvatar
                warriorId={person.id}
                avatar={person.avatar}
                gravatarHash={person.gravatarHash}
                pictureUrl={person.pictureUrl}
                userName={person.name}
                width={32}
                class="h-8 w-8 shrink-0 rounded-full"
              />
              <a
                class="text-gray-900 hover:underline dark:text-gray-100"
                href="{appRoutes.organization}/{organizationId}/people/{person.id}"
              >
                {person.name}
              </a>
              {#if person.level}<span class={badgeClasses}>{levels[person.level]}</span>{/if}
              {#if person.mentor}<span class={badgeClasses}>{$LL.memberSkillMentor()}</span>{/if}
            </li>
          {/each}
        </ul>
        {#if list.people.length < list.total}
          <div class="mt-3 text-center">
            <HollowButton onClick={() => getPeople(index)}>{$LL.directoryShowMore()}</HollowButton>
          </div>
        {/if}
        {#if !list.learning && list.people.some(p => p.level)}
          <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">{$LL.memberSkillSelfReported()}</p>
        {/if}
      </section>
    {/each}
  </div>
{/if}
