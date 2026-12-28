<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  interface Person {
    id: string;
    name: string;
    color: string;
  }

  interface Props {
    /** the others here now */
    people: Person[];
    /** whose view is being kept to */
    following?: string | null;
    /** left out where no one can be followed */
    onFollow?: (id: string | null) => void;
    testid?: string;
    personTestid?: string;
  }

  let { people, following = null, onFollow, testid = 'presence', personTestid = 'presence-person' }: Props = $props();

  const avatar = 'flex h-7 w-7 items-center justify-center rounded-full text-xs font-bold text-white';
</script>

{#if people.length}
  <ul class="flex flex-wrap items-center gap-1" aria-label={$LL.presenceAlsoHere()} data-testid={testid}>
    {#each people as person (person.id)}
      {@const initials = person.name.slice(0, 2).toUpperCase()}
      <li>
        {#if onFollow}
          {@const followed = following === person.id}
          {@const label = followed
            ? $LL.presenceStopFollowing({ name: person.name })
            : $LL.presenceFollow({ name: person.name })}
          <button
            type="button"
            class="{avatar} ring-offset-2 hover:ring-2 dark:ring-offset-gray-900"
            class:ring-2={followed}
            style:background-color={person.color}
            title={label}
            aria-label={label}
            aria-pressed={followed}
            onclick={() => onFollow(followed ? null : person.id)}
            data-testid={personTestid}
          >
            {initials}
          </button>
        {:else}
          <span
            class={avatar}
            style:background-color={person.color}
            role="img"
            title={person.name}
            aria-label={person.name}
            data-testid={personTestid}
          >
            {initials}
          </span>
        {/if}
      </li>
    {/each}
  </ul>
{/if}
