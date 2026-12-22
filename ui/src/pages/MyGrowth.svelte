<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ClipboardCheck, GraduationCap, MessageSquareLock, PartyPopper, Sprout, Target, Users } from '@lucide/svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import SelectInput from '../components/forms/SelectInput.svelte';
  import MyGrowthCard from '../components/growth/MyGrowthCard.svelte';
  import PrivateFeedbackOverview from '../components/growth/overview/PrivateFeedbackOverview.svelte';
  import ShoutoutsOverview from '../components/growth/overview/ShoutoutsOverview.svelte';
  import OneOnOnesOverview from '../components/growth/overview/OneOnOnesOverview.svelte';
  import GoalsOverview from '../components/growth/overview/GoalsOverview.svelte';
  import GrowthOverview from '../components/growth/overview/GrowthOverview.svelte';
  import ReviewResultsOverview from '../components/growth/overview/ReviewResultsOverview.svelte';
  import { fetchData } from '../components/growth/overview/fetchData';
  import { withOrganization } from '../components/growth/myGrowth';

  import type { ApiClient } from '../types/apiclient';
  import type { ReviewResultCycle } from '../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    router: any;
  }

  let { xfetch, router }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  type Kind = 'goal' | 'growth' | 'competency';
  type Organization = { id: string; name: string };

  /** the organizations offering each, null where that couldn't be read, unset until it is known */
  let lists = $state.raw<Record<Kind, Organization[] | null>>();
  let chosen = $state('');
  /** the person's review results, null where they couldn't be read */
  let results = $state.raw<ReviewResultCycle[] | null>([]);
  const latest = $derived([...(results ?? [])].sort((a, b) => b.periodEnd.localeCompare(a.periodEnd))[0]);

  const organizations = $derived(
    [
      ...new Map(
        Object.values(lists ?? {})
          .flatMap(list => list ?? [])
          .map(organization => [organization.id, organization]),
      ).values(),
    ].sort((a, b) => a.name.localeCompare(b.name)),
  );
  const organizationId = $derived(chosen || (organizations[0]?.id ?? ''));
  // where it is not known, the card stays and its page says what is wrong
  const offers = (kind: Kind) =>
    !!lists && (lists[kind] === null || lists[kind].some(organization => organization.id === organizationId));

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
      return;
    }
    const list = (kind: Kind) =>
      fetchData<Organization[]>(xfetch, `/api/${kind}-organizations`).catch(() => null);
    Promise.all([list('goal'), list('growth'), list('competency')]).then(([goal, growth, competency]) => {
      lists = { goal, growth, competency };
    });
    fetchData<ReviewResultCycle[]>(xfetch, '/api/my-review-results').then(
      found => (results = found),
      () => (results = null),
    );
  });

  const development = $derived(offers('goal') || offers('growth') || offers('competency'));
  const heading = 'mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white';
  const cards = 'grid gap-3 sm:grid-cols-2';
</script>

<svelte:head>
  <title>{$LL.myGrowth()} | {$LL.appName()}</title>
</svelte:head>

<!-- where no organization could be read there is none to ask about -->
{#snippet unread()}
  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{$LL.myGrowthLoadError()}</p>
{/snippet}

<PageLayout>
  {#if signedIn}
    <div class="mx-auto max-w-3xl space-y-6">
      <h1 class="text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.myGrowth()}</h1>

      <section aria-labelledby="my-growth-feedback">
        <h2 id="my-growth-feedback" class={heading}>{$LL.myGrowthFeedback()}</h2>
        <div class={cards}>
          <MyGrowthCard
            title={$LL.privateFeedback()}
            href={appRoutes.privateFeedback}
            icon={MessageSquareLock}
            testid="private-feedback"
          >
            <PrivateFeedbackOverview {xfetch} />
          </MyGrowthCard>
          <MyGrowthCard title={$LL.shoutouts()} href={appRoutes.shoutouts} icon={PartyPopper} testid="shoutouts">
            <ShoutoutsOverview {xfetch} />
          </MyGrowthCard>
          {#if latest || results === null}
            <MyGrowthCard
              title={$LL.reviewResultsTitle()}
              href={appRoutes.reviewResults}
              icon={ClipboardCheck}
              testid="review-results"
            >
              <div class="mt-2 space-y-1 text-sm text-gray-700 dark:text-gray-300">
                {#if latest}
                  <ReviewResultsOverview cycle={latest} />
                {:else}
                  <p class="text-gray-500 dark:text-gray-400">{$LL.myGrowthLoadError()}</p>
                {/if}
              </div>
            </MyGrowthCard>
          {/if}
        </div>
      </section>

      <section aria-labelledby="my-growth-conversations">
        <h2 id="my-growth-conversations" class={heading}>{$LL.myGrowthConversations()}</h2>
        <div class={cards}>
          <MyGrowthCard title={$LL.oneOnOnes()} href={appRoutes.oneOnOnes} icon={Users} testid="one-on-ones">
            <OneOnOnesOverview {xfetch} />
          </MyGrowthCard>
        </div>
      </section>

      {#if development}
        <section aria-labelledby="my-growth-development">
          <h2 id="my-growth-development" class={heading}>{$LL.myGrowthDevelopment()}</h2>
          {#if organizations.length > 1}
            <div class="mb-3 max-w-sm">
              <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="myGrowthOrganization">
                {$LL.organization()}
              </label>
              <SelectInput
                value={organizationId}
                onchange={(event: Event) => (chosen = (event.target as HTMLSelectElement).value)}
                id="myGrowthOrganization"
              >
                {#each organizations as organization (organization.id)}
                  <option value={organization.id}>{organization.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          {#key organizationId}
            <div class={cards}>
              {#if offers('goal')}
                <MyGrowthCard title={$LL.goals()} href={withOrganization(appRoutes.goals, organizationId)} icon={Target} testid="goals">
                  {#if organizationId}
                    <GoalsOverview {xfetch} {organizationId} />
                  {:else}
                    {@render unread()}
                  {/if}
                </MyGrowthCard>
              {/if}
              {#if offers('growth')}
                <MyGrowthCard title={$LL.growth()} href={withOrganization(appRoutes.growth, organizationId)} icon={Sprout} testid="growth">
                  {#if organizationId}
                    <GrowthOverview {xfetch} {organizationId} />
                  {:else}
                    {@render unread()}
                  {/if}
                </MyGrowthCard>
              {/if}
              {#if offers('competency')}
                <MyGrowthCard
                  title={$LL.competencies()}
                  href={withOrganization(appRoutes.competencies, organizationId)}
                  icon={GraduationCap}
                  testid="competencies"
                />
              {/if}
            </div>
          {/key}
        </section>
      {/if}
    </div>
  {/if}
  <GuideLink slug="reviews-and-growth" label={$LL.reviewsGuideLink()} />
</PageLayout>
