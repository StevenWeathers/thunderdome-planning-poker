<script lang="ts">
  import { onMount } from 'svelte';
  import { GraduationCap, MessageSquareLock, PartyPopper, Sprout, Target, Users } from '@lucide/svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import MyGrowthCard from '../components/growth/MyGrowthCard.svelte';

  import type { ApiClient } from '../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
  }

  let { xfetch, router }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  /** whether an organization of the person's offers each, not yet known at first */
  const offered = $state({ goal: false, growth: false, competency: false });

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
      return;
    }
    for (const kind of ['goal', 'growth', 'competency'] as const) {
      xfetch(`/api/${kind}-organizations`)
        .then(res => res.json())
        .then(result => {
          offered[kind] = result.data.length > 0;
        })
        // the page itself says what is wrong
        .catch(() => {
          offered[kind] = true;
        });
    }
  });

  const development = $derived(offered.goal || offered.growth || offered.competency);
  const heading = 'mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white';
  const cards = 'grid gap-3 sm:grid-cols-2';
</script>

<svelte:head>
  <title>{$LL.myGrowth()} | {$LL.appName()}</title>
</svelte:head>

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
          />
          <MyGrowthCard title={$LL.shoutouts()} href={appRoutes.shoutouts} icon={PartyPopper} testid="shoutouts" />
        </div>
      </section>

      <section aria-labelledby="my-growth-conversations">
        <h2 id="my-growth-conversations" class={heading}>{$LL.myGrowthConversations()}</h2>
        <div class={cards}>
          <MyGrowthCard title={$LL.oneOnOnes()} href={appRoutes.oneOnOnes} icon={Users} testid="one-on-ones" />
        </div>
      </section>

      {#if development}
        <section aria-labelledby="my-growth-development">
          <h2 id="my-growth-development" class={heading}>{$LL.myGrowthDevelopment()}</h2>
          <div class={cards}>
            {#if offered.goal}
              <MyGrowthCard title={$LL.goals()} href={appRoutes.goals} icon={Target} testid="goals" />
            {/if}
            {#if offered.growth}
              <MyGrowthCard title={$LL.growth()} href={appRoutes.growth} icon={Sprout} testid="growth" />
            {/if}
            {#if offered.competency}
              <MyGrowthCard
                title={$LL.competencies()}
                href={appRoutes.competencies}
                icon={GraduationCap}
                testid="competencies"
              />
            {/if}
          </div>
        </section>
      {/if}
    </div>
  {/if}
</PageLayout>
