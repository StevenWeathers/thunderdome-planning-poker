<script lang="ts">
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { formatDay } from '../../reviewCycle/reviewCycles';
  import { localDay } from '../../report/reportCsv';
  import Overview from './Overview.svelte';
  import { fetchData } from './fetchData';

  import type { ApiClient } from '../../../types/apiclient';
  import type { OneOnOne } from '../../../types/oneOnOne';

  interface Props {
    xfetch: ApiClient;
  }

  let { xfetch }: Props = $props();

  function summarize(all: OneOnOne[]) {
    // one that has ended has nothing left to do, and a request is not yet a meeting
    const running = all.filter(one => one.canWrite && !one.requested);
    const planned = running.filter(one => one.nextDate).sort((a, b) => a.nextDate.localeCompare(b.nextDate));
    // a meeting stays open until closed, so an old one only shows where none is to come
    const today = localDay(new Date());
    const next = planned.find(one => one.nextDate >= today) ?? planned.at(-1);
    const last = all.filter(one => one.lastDate).sort((a, b) => b.lastDate.localeCompare(a.lastDate))[0];

    return {
      next,
      last,
      topics: running.reduce((sum, one) => sum + one.openTopics, 0),
      actions: running.reduce((sum, one) => sum + one.openActions, 0),
      requests: all.filter(one => one.requested && !one.requestedByMe).length,
    };
  }

  const name = (one: OneOnOne) => one.otherName || $LL.oneOnOneDeletedPerson();
</script>

<Overview load={() => fetchData<OneOnOne[]>(xfetch, '/api/one-on-ones').then(summarize)}>
  {#snippet children({ next, last, topics, actions, requests })}
    {#if requests}
      <p class="font-semibold">{$LL.myGrowthOneOnOneRequests({ count: requests })}</p>
    {/if}
    {#if next}
      <p>{$LL.myGrowthNextMeeting({ name: name(next), date: formatDay($locale, next.nextDate) })}</p>
    {:else if last}
      <p>{$LL.myGrowthLastMeeting({ name: name(last), date: formatDay($locale, last.lastDate) })}</p>
    {:else}
      <p>{$LL.myGrowthNoMeetings()}</p>
    {/if}
    {#if topics}
      <p>{$LL.myGrowthOpenTopics({ count: topics })}</p>
    {/if}
    {#if actions}
      <p>{$LL.myGrowthOpenActions({ count: actions })}</p>
    {/if}
  {/snippet}
</Overview>
