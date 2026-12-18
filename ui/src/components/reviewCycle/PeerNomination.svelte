<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewPeers } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    cycleId: string;
  }

  let { xfetch, notifications, cycleId }: Props = $props();

  let view = $state.raw<ReviewPeers | null>(null);
  let failed = $state(false);
  let chosen = $state('');
  let saving = $state(false);

  const path = $derived(`/api/my-review-cycles/${cycleId}`);

  function load() {
    return xfetch(`${path}/peers`)
      .then(res => res.json())
      .then(result => {
        view = result.data;
      })
      .catch(() => {
        view = null;
        failed = true;
      });
  }

  /** sends a change, then reads everything back, as the limits may have moved */
  function change(url: string, method: string, body?: unknown) {
    saving = true;
    xfetch(url, { method, body })
      .catch(() => {
        notifications.danger($LL.reviewPeersError());
      })
      .then(load)
      .finally(() => {
        saving = false;
      });
  }

  function add(e: Event) {
    e.preventDefault();
    change(`${path}/peers/${chosen}`, 'PUT');
    chosen = '';
  }

  onMount(() => {
    load();
  });

  const card = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const heading = 'mb-2 text-xl font-semibold text-gray-900 dark:text-white';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const row = 'flex flex-wrap items-center gap-3 text-gray-800 dark:text-gray-200';
</script>

<a class="text-blue-600 hover:underline dark:text-sky-400" href={appRoutes.myWork}>{$LL.reviewBack()}</a>

{#if failed}
  <p class="mt-4 text-gray-600 dark:text-gray-400">{$LL.reviewPeersLoadError()}</p>
{:else if view}
  <div class="mt-4 space-y-4">
    <header>
      <h1 class="text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.reviewPeersTitle()}</h1>
      <p class="break-words text-gray-700 dark:text-gray-300">
        {view.cycleName}
        {#if view.closed}· {$LL.reviewCycleClosed()}{/if}
      </p>
    </header>

    {#if view.toApprove.length}
      <section class={card} aria-labelledby="peers-to-approve">
        <h2 id="peers-to-approve" class={heading}>{$LL.reviewPeersApproveHeading()}</h2>
        {#each view.toApprove as { subject, peers } (subject.id)}
          <div class="mt-3" data-testid="peer-approval">
            <h3 class="font-semibold text-gray-900 dark:text-white">{$LL.reviewPeersFor({ name: subject.name })}</h3>
            <ul class="my-2 space-y-1">
              {#each peers as peer (peer.id)}
                <li class={row}>
                  {peer.name}
                  <span class={muted}>{$LL.reviewPeersLoad({ load: peer.load, cap: view.cap })}</span>
                  {#if !view.closed}
                    <HollowButton
                      color="red"
                      size="small"
                      disabled={saving}
                      options={{ 'aria-label': $LL.reviewPeersDeclineNamed({ name: peer.name, subject: subject.name }) }}
                      onClick={() => change(`${path}/approvals/${subject.id}/${peer.id}`, 'DELETE')}
                    >
                      {$LL.reviewPeersDecline()}
                    </HollowButton>
                  {/if}
                </li>
              {/each}
            </ul>
            {#if !view.closed}
              <HollowButton
                disabled={saving}
                options={{ 'aria-label': $LL.reviewPeersApproveFor({ name: subject.name }) }}
                onClick={() => change(`${path}/approvals/${subject.id}`, 'POST', { peerIds: peers.map(p => p.id) })}
              >
                {$LL.reviewPeersApprove()}
              </HollowButton>
            {/if}
          </div>
        {/each}
      </section>
    {/if}

    {#if view.canName}
      <section class={card} aria-labelledby="my-peers">
        <h2 id="my-peers" class={heading}>{$LL.reviewPeersMine()}</h2>
        <p class={muted}>{$LL.reviewPeersAbout({ count: view.count })}</p>
        <ul class="my-3 space-y-1">
          {#each view.named as peer (peer.id)}
            <li class={row} data-testid="named-peer">
              {peer.name}
              <span class={muted}>{peer.approved ? $LL.reviewPeersApproved() : $LL.reviewPeersPending()}</span>
              {#if !peer.approved && !view.closed}
                <HollowButton
                  color="red"
                  size="small"
                  disabled={saving}
                  options={{ 'aria-label': $LL.reviewPeersRemoveNamed({ name: peer.name }) }}
                  onClick={() => change(`${path}/peers/${peer.id}`, 'DELETE')}
                >
                  {$LL.remove()}
                </HollowButton>
              {/if}
            </li>
          {:else}
            <li class={muted}>{$LL.reviewPeersNone()}</li>
          {/each}
        </ul>
        {#if !view.closed && view.named.length < view.count}
          <form class="flex max-w-lg flex-wrap items-center gap-2" onsubmit={add}>
            <div class="min-w-48 grow">
              <SelectInput bind:value={chosen} aria-label={$LL.reviewPeersChooseSomeone()}>
                <option value="">{$LL.reviewPeersChooseSomeone()}</option>
                {#each view.choices as person (person.id)}
                  <option value={person.id} disabled={person.load >= view.cap}>
                    {person.name} ({$LL.reviewPeersLoad({ load: person.load, cap: view.cap })})
                  </option>
                {/each}
              </SelectInput>
            </div>
            <HollowButton type="submit" disabled={!chosen || saving}>{$LL.reviewPeersAdd()}</HollowButton>
          </form>
        {/if}
      </section>
    {/if}
  </div>
{/if}
