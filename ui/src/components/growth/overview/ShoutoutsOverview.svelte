<script lang="ts">
  import LL from '../../../i18n/i18n-svelte';
  import Overview from './Overview.svelte';
  import { fetchData } from './fetchData';

  import type { ApiClient } from '../../../types/apiclient';
  import type { Shoutout } from '../../../types/shoutout';

  interface Props {
    xfetch: ApiClient;
  }

  let { xfetch }: Props = $props();

  // a kudo's message is rich text, of which the words are enough here
  const words = ({ kind, message }: Shoutout) =>
    kind === 'kudo' ? (new DOMParser().parseFromString(message, 'text/html').body.textContent ?? '') : message;
</script>

<Overview load={() => fetchData<Shoutout[]>(xfetch, '/api/shoutouts?aboutMe=true&limit=3')}>
  {#snippet children(shoutouts)}
    {#if shoutouts.length === 0}
      <p>{$LL.myGrowthShoutoutsNone()}</p>
    {:else}
      <ul class="space-y-1">
        {#each shoutouts as shoutout (shoutout.id)}
          <li class="line-clamp-2 break-words" dir="auto">
            <span class="font-semibold">{shoutout.author?.name ?? $LL.shoutoutFormerMember()}:</span>
            {words(shoutout)}
          </li>
        {/each}
      </ul>
    {/if}
  {/snippet}
</Overview>
