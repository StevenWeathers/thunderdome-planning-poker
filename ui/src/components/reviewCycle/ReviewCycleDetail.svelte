<script lang="ts">
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import Checkbox from '../forms/Checkbox.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import ReviewCompletion from './ReviewCompletion.svelte';
  import { anonymousMinimum, cycleTypes, formatDay, periodName, statusName } from './reviewCycles';

  import type { ReviewCycleDetail, ReviewPairing, ReviewPerson, ReviewSharing } from '../../types/reviewCycle';

  interface Props {
    cycle: ReviewCycleDetail;
    /** who can be named an HR reviewer, none where the reader can't name them */
    members: ReviewPerson[] | null;
    onRemove: (pairing: ReviewPairing) => void;
    onAdd: (pairings: ReviewPairing[]) => void;
    onSetHR: (userIds: string[]) => void;
    onReassign: (pairing: ReviewPairing, reviewerId: string) => void;
    onSetClosed: (closed: boolean) => void;
    onRelease: () => void;
    onReopen: (pairing: ReviewPairing) => void;
    /** a project peer review has no HR reviewers, reporting lines or sharing by leads */
    project?: boolean;
  }

  let { cycle, members, onRemove, onAdd, onSetHR, onReassign, onSetClosed, onRelease, onReopen, project = false }: Props = $props();

  let hr = $state('');
  let releasing = $state(false);
  let selected = $state<Record<string, boolean>>({});
  let next = $state<Record<string, string>>({});

  let peerSubject = $state('');
  let peerReviewer = $state('');

  function addPeer(e: Event) {
    e.preventDefault();
    const find = (people: ReviewPerson[], id: string) => people.find(p => p.id === id)!;
    onAdd([
      {
        type: 'peer',
        reviewer: find(cycle.peerChoices, peerReviewer),
        subject: find(cycle.peerSubjects, peerSubject),
      },
    ]);
    peerReviewer = '';
  }

  const key = (p: ReviewPairing) => `${p.type} ${p.reviewer.id} ${p.subject.id}`;
  const describe = (p: ReviewPairing) => ({
    type: reviewTypeName($LL, p.type),
    reviewer: p.reviewer.name,
    subject: p.subject.name,
  });
  const subjects = $derived.by(() => {
    const bySubject = new Map<string, { person: ReviewPerson; pairings: ReviewPairing[] }>();
    for (const pairing of cycle.pairings) {
      const entry = bySubject.get(pairing.subject.id) ?? { person: pairing.subject, pairings: [] };
      entry.pairings.push(pairing);
      bySubject.set(pairing.subject.id, entry);
    }

    return [...bySubject.values()];
  });
  const nameable = $derived((members ?? []).filter(m => !cycle.hrReviewers.some(r => r.id === m.id)));
  const hrIds = $derived(cycle.hrReviewers.map(r => r.id));

  const chosen = $derived(cycle.available.filter(p => selected[key(p)]));

  /** the leads a reporting line review not yet submitted can go to */
  const successors = (pairing: ReviewPairing) =>
    !cycle.closedDate &&
    pairing.type === 'reporting' &&
    pairing.status !== 'submitted' &&
    pairing.subject.id !== $user.id
      ? cycle.available.filter(p => p.type === 'reporting' && p.subject.id === pairing.subject.id)
      : [];
  const reviewerName = (p: ReviewPairing) => p.reviewer.name || $LL.commentDeletedUser();

  // an upward review's progress isn't told, so reopening is always offered
  const reopenable = (p: ReviewPairing) =>
    !cycle.closedDate &&
    p.subject.id !== $user.id &&
    Boolean(p.reviewer.id || p.type === 'upward') &&
    (p.type === 'upward' || p.status === 'submitted');
  const leaderless = $derived(cycle.sharing.some(s => !s.shared && !s.leads.length));
  const sharingState = (s: ReviewSharing) => {
    if (s.acknowledged) return $LL.reviewResultsAcknowledged();
    if (s.shared) return $LL.reviewResultsShared();

    return s.leads.length
      ? $LL.reviewSharingBy({ names: s.leads.map(l => l.name).join(', ') })
      : $LL.reviewSharingNoLead();
  };

  /** those whose peer reviews would be too few to show without telling whose they are */
  const fewPeers = $derived(
    cycle.anonymous && !cycle.releasedDate
      ? subjects.filter(s => s.pairings.filter(p => p.type === 'peer').length < anonymousMinimum).map(s => s.person.name)
      : [],
  );

  function add() {
    onAdd(chosen);
    selected = {};
  }

  const card = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const heading = 'mb-2 text-xl font-semibold text-gray-900 dark:text-white';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
</script>

<div class="space-y-4">
  <section class={card}>
    <h2 class="text-2xl font-semibold break-words text-gray-900 dark:text-white">{cycle.name}</h2>
    <p class={muted}>
      {#if project}
        {cycle.anonymous ? $LL.projectReviewAnonymous() : $LL.projectReviewNamed()}
      {:else}
        {periodName($LL, cycle.periodKind)} ·
        {formatDay($locale, cycle.startDate)} – {formatDay($locale, cycle.endDate)}
      {/if}
      · {$LL.reviewCycleQuestionsFrom({ name: cycle.templateName })}
    </p>
    <dl class="mt-2 text-gray-800 dark:text-gray-200">
      {#each cycleTypes.filter(type => cycle.dueDates[type]) as type (type)}
        <div class="flex gap-2">
          <dt class="font-semibold">{reviewTypeName($LL, type)}</dt>
          <dd>{$LL.reviewCycleDueOn({ date: formatDay($locale, cycle.dueDates[type]!) })}</dd>
        </div>
      {/each}
    </dl>
    <p class="mt-3 text-gray-800 dark:text-gray-200">
      {$LL.reviewCycleProgress({ submitted: cycle.submittedCount, total: cycle.pairingCount })}
      {#if cycle.closedDate}· {$LL.reviewCycleClosed()}{/if}
    </p>
    <div class="mt-2">
      <HollowButton onClick={() => onSetClosed(!cycle.closedDate)}>
        {cycle.closedDate ? $LL.reviewCycleReopen() : $LL.reviewCycleClose()}
      </HollowButton>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-2 text-gray-800 dark:text-gray-200">
      {#if cycle.releasedDate}
        <p>
          {$LL.reviewReleased({
            date: new Date(cycle.releasedDate).toLocaleDateString($locale, { dateStyle: 'medium' }),
          })}
        </p>
      {:else if releasing}
        <p class="grow">{project ? $LL.projectReviewReleaseConfirm() : $LL.reviewReleaseConfirm()}</p>
        <HollowButton onClick={() => (releasing = false)}>{$LL.cancel()}</HollowButton>
        <SolidButton
          onClick={() => {
            releasing = false;
            onRelease();
          }}
        >
          {$LL.reviewReleaseNow()}
        </SolidButton>
      {:else}
        <SolidButton onClick={() => (releasing = true)}>{$LL.reviewRelease()}</SolidButton>
      {/if}
    </div>
  </section>

  {#if cycle.completion?.types.length}
    <ReviewCompletion completion={cycle.completion} />
  {/if}

  {#if cycle.releasedDate}
    <section class={card} aria-labelledby="cycle-sharing">
      <h3 id="cycle-sharing" class={heading}>{$LL.reviewSharing()}</h3>
      <ul class="space-y-1">
        {#each cycle.sharing as row (row.subject.id)}
          <li class="flex flex-wrap items-center gap-3 text-gray-800 dark:text-gray-200" data-testid="review-sharing">
            <span class="font-semibold">{row.subject.name}</span>
            <span class={muted}>{sharingState(row)}</span>
          </li>
        {/each}
      </ul>
      {#if leaderless}
        <div class="mt-2">
          <HollowButton onClick={onRelease}>{$LL.reviewReleaseLeaderless()}</HollowButton>
        </div>
      {/if}
    </section>
  {/if}

  {#if !project}
    <section class={card} aria-labelledby="cycle-hr">
      <h3 id="cycle-hr" class={heading}>{$LL.reviewCycleHR()}</h3>
      <p class={muted}>{$LL.reviewCycleHRAbout()}</p>
      <ul class="my-2 space-y-1">
        {#each cycle.hrReviewers as person (person.id)}
          <li class="flex items-center gap-3 text-gray-800 dark:text-gray-200">
            {person.name}
            {#if members}
              <HollowButton
                color="red"
                options={{ 'aria-label': $LL.reviewCycleRemoveHR({ name: person.name }) }}
                onClick={() => onSetHR(hrIds.filter(id => id !== person.id))}
              >
                {$LL.remove()}
              </HollowButton>
            {/if}
          </li>
        {:else}
          <li class={muted}>{$LL.reviewCycleHRNone()}</li>
        {/each}
      </ul>
      {#if members && cycle.submittedCount}
        <p class={muted}>{$LL.reviewCycleHRLate()}</p>
      {:else if members}
        <div class="flex max-w-md flex-wrap items-center gap-2">
          <div class="min-w-48 grow">
            <SelectInput bind:value={hr} aria-label={$LL.reviewCycleHRChoose()}>
              <option value="">{$LL.reviewCycleHRChoose()}</option>
              {#each nameable as person (person.id)}
                <option value={person.id}>{person.name}</option>
              {/each}
            </SelectInput>
          </div>
          <HollowButton
            disabled={!hr}
            onClick={() => {
              onSetHR([...hrIds, hr]);
              hr = '';
            }}
          >
            {$LL.reviewCycleHRAdd()}
          </HollowButton>
        </div>
      {/if}
    </section>

  {/if}

  <section class={card} aria-labelledby="cycle-pairings">
    <h3 id="cycle-pairings" class={heading}>{$LL.reviewCyclePairings()}</h3>
    <p class={muted}>{project ? $LL.projectReviewPairingsAbout() : $LL.reviewCyclePairingsAbout()}</p>
    {#if fewPeers.length}
      <p class="mt-2 text-sm font-semibold text-amber-700 dark:text-amber-300" role="status">
        {$LL.projectReviewFewPeers({ names: fewPeers.join(', ') })}
      </p>
    {/if}
    <ul class="mt-3 space-y-3">
      {#each subjects as { person, pairings } (person.id)}
        <li data-testid="review-subject">
          <h4 class="font-semibold text-gray-900 dark:text-white">{person.name}</h4>
          <ul class="space-y-1">
            {#each pairings as pairing (pairing.id)}
              <li class="flex flex-wrap items-center gap-3 text-gray-700 dark:text-gray-300">
                <span>{reviewTypeName($LL, pairing.type)}: {reviewerName(pairing)}</span>
                {#if pairing.status}
                  <span class={muted}>{statusName($LL, pairing.status)}</span>
                {/if}
                {#if pairing.overdue}
                  <span class="text-sm font-semibold text-red-600 dark:text-red-400">{$LL.reviewOverdueLabel()}</span>
                {/if}
                {#if reopenable(pairing)}
                  <HollowButton
                    size="small"
                    options={{ 'aria-label': $LL.reviewReopenLabel({ pairing: $LL.reviewCyclePairing(describe(pairing)) }) }}
                    onClick={() => onReopen(pairing)}
                  >
                    {$LL.reviewReopen()}
                  </HollowButton>
                {/if}
                {#if successors(pairing).length}
                  <SelectInput
                    aria-label={$LL.reviewCycleReassign({ reviewer: reviewerName(pairing), subject: person.name })}
                    bind:value={next[pairing.id!]}
                  >
                    <option value={undefined} disabled>{$LL.reviewCycleReassignTo()}</option>
                    {#each successors(pairing) as successor (successor.reviewer.id)}
                      <option value={successor.reviewer.id}>{successor.reviewer.name}</option>
                    {/each}
                  </SelectInput>
                  <HollowButton
                    size="small"
                    disabled={!next[pairing.id!]}
                    onClick={() => onReassign(pairing, next[pairing.id!])}
                  >
                    {$LL.reviewCycleReassignButton()}
                  </HollowButton>
                {/if}
                <!-- nobody changes who reviews themselves, and submitted reviews stay -->
                {#if !cycle.closedDate && pairing.subject.id !== $user.id && pairing.status !== 'submitted' && !(project && pairing.type === 'self')}
                  <HollowButton
                    color="red"
                    size="small"
                    options={{ 'aria-label': $LL.reviewCycleRemovePairing(describe(pairing)) }}
                    onClick={() => onRemove(pairing)}
                  >
                    {$LL.remove()}
                  </HollowButton>
                {/if}
              </li>
            {/each}
          </ul>
        </li>
      {:else}
        <li class={muted}>{$LL.reviewCycleNoPairings()}</li>
      {/each}
    </ul>
  </section>

  {#if cycle.peerSubjects.length}
    <section class={card} aria-labelledby="cycle-peers">
      <h3 id="cycle-peers" class={heading}>{$LL.reviewCyclePeerAdd()}</h3>
      <p class={muted}>{$LL.reviewCyclePeerNote()}</p>
      <form class="mt-3 flex flex-wrap items-center gap-2" onsubmit={addPeer}>
        <div class="min-w-48">
          <SelectInput bind:value={peerSubject} aria-label={$LL.reviewCyclePeerSubject()}>
            <option value="">{$LL.reviewCyclePeerSubject()}</option>
            {#each cycle.peerSubjects as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </SelectInput>
        </div>
        <div class="min-w-48">
          <SelectInput bind:value={peerReviewer} aria-label={$LL.reviewCyclePeerReviewer()}>
            <option value="">{$LL.reviewCyclePeerReviewer()}</option>
            {#each cycle.peerChoices.filter(p => p.id !== peerSubject) as person (person.id)}
              <option value={person.id}>
                {person.name} ({$LL.reviewPeersLoad({ load: person.load, cap: cycle.peerCap })})
              </option>
            {/each}
          </SelectInput>
        </div>
        <HollowButton type="submit" disabled={!peerSubject || !peerReviewer || peerSubject === peerReviewer}>
          {$LL.reviewPeersAdd()}
        </HollowButton>
      </form>
      {#if cycle.peerPending.length}
        <h4 class="mt-4 font-semibold text-gray-900 dark:text-white">{$LL.reviewPeersPending()}</h4>
        <ul class="my-2 space-y-1">
          {#each cycle.peerPending as pairing (key(pairing))}
            <li class="flex flex-wrap items-center gap-3 text-gray-700 dark:text-gray-300" data-testid="pending-peer">
              {$LL.reviewCyclePairing(describe(pairing))}
              <HollowButton
                size="small"
                options={{ 'aria-label': $LL.reviewCyclePeerApprove(describe(pairing)) }}
                onClick={() => onAdd([pairing])}
              >
                {$LL.reviewPeersApprove()}
              </HollowButton>
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  {/if}

  {#if cycle.available.length && !cycle.closedDate}
    <section class={card} aria-labelledby="cycle-available">
      <h3 id="cycle-available" class={heading}>{$LL.reviewCycleAvailable()}</h3>
      <p class={muted}>{project ? $LL.projectReviewAvailableAbout() : $LL.reviewCycleAvailableAbout()}</p>
      <ul class="my-3 space-y-1">
        {#each cycle.available as pairing (key(pairing))}
          <li>
            <Checkbox bind:checked={selected[key(pairing)]} label={$LL.reviewCyclePairing(describe(pairing))} />
          </li>
        {/each}
      </ul>
      <HollowButton disabled={!chosen.length} onClick={add}>{$LL.reviewCycleAddSelected()}</HollowButton>
    </section>
  {/if}
</div>
