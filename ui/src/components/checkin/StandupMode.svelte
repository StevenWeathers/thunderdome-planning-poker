<script lang="ts">
  import type { Snippet } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { Standup, TeamUser, TeamCheckin as BaseTeamCheckin } from '../../types/team';

  interface TeamCheckin extends Omit<BaseTeamCheckin, 'user'> {
    user: TeamUser;
  }

  interface Props {
    standup: Standup;
    people: TeamUser[];
    checkins: TeamCheckin[];
    /** viewers follow along and can't move the stand-up on */
    readOnly?: boolean;
    onStep: (position: number) => void;
    onEnd: () => void;
    onLeave: () => void;
    card: Snippet<[TeamCheckin]>;
    /** shown after the last person's turn */
    parkingLot: Snippet;
  }

  let { standup, people, checkins, readOnly = false, onStep, onEnd, onLeave, card, parkingLot }: Props = $props();

  const total = $derived(standup.userIds.length);
  const userId = $derived(standup.userIds[standup.position]);
  const person = $derived(people.find(member => member.id === userId));
  const checkin = $derived(checkins.find(entry => entry.user.id === userId));
  const name = $derived(person?.name ?? checkin?.user.name ?? '');

  // how long the turn has gone on, counted from what the server said when it was read
  let elapsed = $state(0);
  $effect(() => {
    const read = Date.now();
    const already = standup.elapsedSeconds;
    elapsed = already;
    const timer = setInterval(() => (elapsed = already + Math.floor((Date.now() - read) / 1000)), 500);
    return () => clearInterval(timer);
  });

  const left = $derived(standup.timerSeconds - elapsed);
  const clock = $derived(
    `${left < 0 ? '+' : ''}${Math.floor(Math.abs(left) / 60)}:${String(Math.abs(left) % 60).padStart(2, '0')}`,
  );
</script>

<section class="my-6" aria-labelledby="standup-title" data-testid="standup">
  <div
    class="mb-4 flex flex-wrap items-center gap-3 rounded-2xl border border-emerald-300 bg-emerald-50 px-4 py-3 dark:border-emerald-500/40 dark:bg-emerald-500/10"
  >
    <h2 id="standup-title" class="font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.standup()}
    </h2>

    <div class="flex items-center gap-2" aria-live="polite">
      {#if userId}
        {#if person}
          <UserAvatar
            warriorId={person.id}
            avatar={person.avatar}
            gravatarHash={person.gravatarHash}
            pictureUrl={person.pictureUrl || ''}
            userName={person.name}
            width={32}
            class="h-8 w-8 rounded-full"
          />
        {/if}
        <span class="font-semibold text-slate-900 dark:text-white" dir="auto" data-testid="standup-person">{name}</span>
        <span class="text-sm text-slate-600 dark:text-slate-300">
          {$LL.standupTurn({ current: standup.position + 1, total })}
        </span>
      {:else}
        <span class="font-semibold text-slate-900 dark:text-white">{$LL.standupParkingLot()}</span>
      {/if}
    </div>

    {#if userId && standup.timerSeconds > 0}
      <span
        role="timer"
        aria-label={left < 0 ? $LL.standupOverTime() : $LL.standupTimeLeft()}
        class="rounded-full px-3 py-1 font-mono text-lg font-bold {left < 0
          ? 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-200'
          : 'bg-white text-slate-800 dark:bg-gray-800 dark:text-slate-100'}"
      >
        {clock}
      </span>
    {/if}

    <div class="flex flex-wrap items-center gap-2 sm:ms-auto">
      {#if !readOnly}
        <HollowButton
          color="blue"
          testid="standup-previous"
          disabled={standup.position === 0}
          onClick={() => onStep(standup.position - 1)}
        >
          {$LL.standupPrevious()}
        </HollowButton>
        {#if userId}
          <SolidButton testid="standup-next" onClick={() => onStep(standup.position + 1)}>
            {standup.position + 1 === total ? $LL.standupToParkingLot() : $LL.standupNext()}
          </SolidButton>
        {/if}
        <HollowButton color="red" testid="standup-end" onClick={onEnd}>{$LL.standupEnd()}</HollowButton>
      {/if}
      <HollowButton color="purple" testid="standup-leave" onClick={onLeave}>{$LL.standupLeave()}</HollowButton>
    </div>
  </div>

  {#if !userId}
    {@render parkingLot()}
  {:else if checkin}
    {#key checkin.id}
      {@render card(checkin)}
    {/key}
  {:else}
    <p class="rounded-lg bg-white p-4 text-slate-600 shadow dark:bg-gray-800 dark:text-slate-300">
      {$LL.standupNotCheckedIn()}
    </p>
  {/if}
</section>
