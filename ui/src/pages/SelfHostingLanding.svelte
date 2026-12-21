<script lang="ts">
  import { onMount } from 'svelte';
  import type { Component } from 'svelte';
  import { Check, Database, KeyRound, Server, Settings, ShieldCheck, Users, Wallet, Wrench } from '@lucide/svelte';
  import HeroSection from '../components/landing/HeroSection.svelte';
  import ProductShot from '../components/landing/ProductShot.svelte';
  import { AppConfig, appRoutes } from '../config';
  import LL from '../i18n/i18n-svelte';

  onMount(() => window.scrollTo(0, 0));

  const { FeatureMCP, FeatureProjectWebhooks, OrganizationsEnabled, OrgSSOEnabled, RepoURL } = AppConfig;

  const installGuide = `${RepoURL}/blob/main/docs/INSTALLATION.md`;
  const configReference = `${RepoURL}/blob/main/docs/CONFIGURATION.md`;
  const donateURL = 'https://paypal.me/smweathers?locale.x=en_US';

  const linkClasses =
    'font-bold text-indigo-600 dark:text-indigo-300 underline hover:text-yellow-thunder dark:hover:text-yellow-thunder';
  // both next steps look the same, so that neither is pushed
  const nextStepClasses =
    'inline-block bg-indigo-600 hover:bg-indigo-700 text-white font-semibold py-3 px-8 rounded-full transition duration-300 shadow-lg';
  const cardClasses = 'bg-white dark:bg-gray-800 rounded-2xl shadow-lg p-8';

  interface Topic {
    id: string;
    icon: Component;
    title: string;
    points: string[];
  }

  const topics: Topic[] = $derived([
    {
      id: 'cost',
      icon: Wallet,
      title: $LL.selfHostingCostTitle(),
      points: [
        $LL.selfHostingCostFeatures(),
        $LL.selfHostingCostFees(),
        $LL.selfHostingCostLicense(),
        $LL.selfHostingCostOptIn(),
      ],
    },
    {
      id: 'data',
      icon: Database,
      title: $LL.selfHostingDataTitle(),
      points: [
        $LL.selfHostingDataStorage(),
        $LL.selfHostingDataBackups(),
        $LL.selfHostingDataAvatars(),
        $LL.selfHostingDataServices(),
      ],
    },
    {
      id: 'infrastructure',
      icon: Server,
      title: $LL.selfHostingInfraTitle(),
      points: [
        $LL.selfHostingInfraDeploy(),
        $LL.selfHostingInfraPostgres(),
        $LL.selfHostingInfraInstances(),
        $LL.selfHostingInfraTracing(),
      ],
    },
    {
      id: 'sign-in',
      icon: KeyRound,
      title: $LL.selfHostingSignInTitle(),
      points: [
        $LL.selfHostingSignInMethods(),
        $LL.selfHostingSignInExtras(),
        ...(OrgSSOEnabled ? [$LL.selfHostingSignInOrgSso()] : []),
        $LL.selfHostingSignInTwoFactor(),
      ],
    },
    {
      id: 'administration',
      icon: Users,
      title: $LL.selfHostingAdminTitle(),
      points: [
        OrganizationsEnabled ? $LL.selfHostingAdminPeopleOrgs() : $LL.selfHostingAdminPeople(),
        $LL.selfHostingAdminTemplates(),
        $LL.selfHostingAdminAlerts(),
        $LL.selfHostingAdminInsight(),
      ],
    },
    {
      id: 'configuration',
      icon: Settings,
      title: $LL.selfHostingConfigTitle(),
      points: [
        $LL.selfHostingConfigFeatures(),
        $LL.selfHostingConfigServices(),
        ...(FeatureProjectWebhooks ? [$LL.selfHostingConfigWebhooks()] : []),
        ...(FeatureMCP ? [$LL.selfHostingConfigMcp()] : []),
        $LL.selfHostingConfigBranding(),
      ],
    },
  ]);

  const shots = $derived([
    { name: 'selfhost_admin_dashboard', alt: $LL.selfHostingShotDashboard() },
    { name: 'selfhost_system_status', alt: $LL.selfHostingShotStatus() },
    { name: 'selfhost_configuration', alt: $LL.selfHostingShotConfig() },
  ]);

  const responsibilities = $derived([
    $LL.selfHostingTakeOnHosting(),
    $LL.selfHostingTakeOnUpgrades(),
    $LL.selfHostingTakeOnBackups(),
    $LL.selfHostingTakeOnEmail(),
    $LL.selfHostingTakeOnMonitoring(),
    $LL.selfHostingTakeOnCredentials(),
  ]);

  const rows = $derived([
    { topic: $LL.selfHostingRowHosting(), self: $LL.selfHostingSelfHosting(), hosted: $LL.selfHostingHostedHosting() },
    {
      topic: $LL.selfHostingRowUpgrades(),
      self: $LL.selfHostingSelfUpgrades(),
      hosted: $LL.selfHostingHostedUpgrades(),
    },
    { topic: $LL.selfHostingRowBackups(), self: $LL.selfHostingSelfBackups(), hosted: $LL.selfHostingHostedBackups() },
    { topic: $LL.selfHostingRowEmail(), self: $LL.selfHostingSelfEmail(), hosted: $LL.selfHostingHostedEmail() },
    {
      topic: $LL.selfHostingRowSso(),
      self: OrgSSOEnabled ? $LL.selfHostingSelfSsoOrg() : $LL.selfHostingSelfSso(),
      hosted: OrgSSOEnabled ? $LL.selfHostingHostedSsoOrg() : $LL.selfHostingHostedSso(),
    },
    {
      topic: $LL.selfHostingRowCredentials(),
      self: $LL.selfHostingSelfCredentials(),
      hosted: $LL.selfHostingHostedCredentials(),
    },
    { topic: $LL.selfHostingRowData(), self: $LL.selfHostingSelfData(), hosted: $LL.selfHostingHostedData() },
    { topic: $LL.selfHostingRowSupport(), self: $LL.selfHostingSelfSupport(), hosted: $LL.selfHostingHostedSupport() },
    {
      topic: $LL.selfHostingRowCost(),
      self: $LL.selfHostingSelfCost(),
      hosted: $LL.selfHostingHostedCost(),
      href: appRoutes.subscriptionPricing,
    },
  ]);

  const questions = $derived([
    { question: $LL.selfHostingFaqMoveQuestion(), answer: $LL.selfHostingFaqMoveAnswer() },
    { question: $LL.selfHostingFaqExportQuestion(), answer: $LL.selfHostingFaqExportAnswer() },
  ]);
</script>

<svelte:head>
  <title>{$LL.selfHostingTitle()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900 text-gray-700 dark:text-gray-300">
  <HeroSection
    title={$LL.selfHostingTitle()}
    subtitle={$LL.selfHostingSubtitle()}
    primaryCta={$LL.selfHostingHeroCompare()}
    primaryHref="#compare"
    secondaryCta={$LL.selfHostingHeroTakeOn()}
    secondaryHref="#take-on"
    highlights={[
      $LL.selfHostingHighlightFeatures(),
      $LL.selfHostingHighlightFees(),
      $LL.selfHostingHighlightLicense(),
    ]}
  />

  <div class="container mx-auto px-4 py-16 space-y-16">
    <div class="grid gap-8 md:grid-cols-2 xl:grid-cols-3">
      {#each topics as topic (topic.id)}
        <section class={cardClasses} data-testid="self-hosting-{topic.id}">
          <span
            class="inline-flex w-12 h-12 items-center justify-center rounded-xl mb-4 bg-indigo-100 text-indigo-600 dark:bg-indigo-900/60 dark:text-indigo-300"
          >
            <topic.icon class="w-6 h-6" />
          </span>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-4">{topic.title}</h2>
          <ul class="space-y-3">
            {#each topic.points as point (point)}
              <li class="flex items-start gap-2">
                <Check class="w-5 h-5 mt-0.5 flex-shrink-0 text-green-600 dark:text-green-400" />
                <span>{point}</span>
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    </div>

    <section class="max-w-5xl mx-auto">
      <h2 class="text-3xl font-bold text-center text-gray-900 dark:text-white mb-8">{$LL.selfHostingShotsTitle()}</h2>
      <div class="space-y-12">
        {#each shots as shot (shot.name)}
          <figure>
            <ProductShot {...shot} />
            <figcaption class="mt-3 text-center">{shot.alt}</figcaption>
          </figure>
        {/each}
      </div>
    </section>

    <section id="take-on" class="{cardClasses} max-w-4xl mx-auto scroll-mt-8">
      <h2 class="flex items-center gap-3 text-3xl font-bold text-gray-900 dark:text-white mb-2">
        <Wrench class="w-8 h-8 flex-shrink-0 text-indigo-600 dark:text-indigo-300" />
        {$LL.selfHostingTakeOnTitle()}
      </h2>
      <p class="mb-6">{$LL.selfHostingTakeOnIntro()}</p>
      <ul class="grid gap-3 sm:grid-cols-2">
        {#each responsibilities as responsibility (responsibility)}
          <li class="flex items-start gap-2">
            <ShieldCheck class="w-5 h-5 mt-0.5 flex-shrink-0 text-indigo-600 dark:text-indigo-300" />
            <span>{responsibility}</span>
          </li>
        {/each}
      </ul>
    </section>

    <section id="compare" class="max-w-5xl mx-auto scroll-mt-8">
      <h2 class="text-3xl font-bold text-center text-gray-900 dark:text-white mb-6">
        {$LL.selfHostingCompareTitle()}
      </h2>
      <div class="overflow-x-auto rounded-2xl shadow-lg bg-white dark:bg-gray-800">
        <table class="w-full text-start">
          <thead class="bg-gray-50 dark:bg-gray-700 text-gray-900 dark:text-white">
            <tr>
              <th scope="col" class="p-4"><span class="sr-only">{$LL.selfHostingCompareTopic()}</span></th>
              <th scope="col" class="p-4 text-start">{$LL.selfHostingCompareSelf()}</th>
              <th scope="col" class="p-4 text-start">{$LL.selfHostingCompareHosted()}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
            {#each rows as row (row.topic)}
              <tr class="align-top">
                <th scope="row" class="p-4 text-start font-bold text-gray-900 dark:text-white">{row.topic}</th>
                <td class="p-4">{row.self}</td>
                <td class="p-4">
                  {row.hosted}
                  {#if row.href}
                    <a href={row.href} class={linkClasses}>{$LL.selfHostingSeePricing()}</a>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>

    <section class="max-w-4xl mx-auto text-center">
      <h2 class="text-3xl font-bold text-gray-900 dark:text-white mb-4">{$LL.selfHostingSupportTitle()}</h2>
      <p class="text-lg mb-3">{$LL.selfHostingSupportText()}</p>
      <p>
        {$LL.selfHostingDonatePrompt()}
        <a href={donateURL} class={linkClasses} target="_blank" rel="noopener">{$LL.selfHostingDonateLink()}</a>
      </p>
    </section>

    <section class="max-w-4xl mx-auto">
      <h2 class="text-3xl font-bold text-center text-gray-900 dark:text-white mb-6">{$LL.selfHostingFaqTitle()}</h2>
      <div class="space-y-6">
        {#each questions as item (item.question)}
          <div class={cardClasses}>
            <h3 class="text-xl font-bold text-gray-900 dark:text-white mb-2">{item.question}</h3>
            <p>{item.answer}</p>
          </div>
        {/each}
      </div>
    </section>

    <section class="max-w-4xl mx-auto text-center">
      <h2 class="text-3xl font-bold text-gray-900 dark:text-white mb-8">{$LL.selfHostingNextTitle()}</h2>
      <div class="grid gap-8 md:grid-cols-2">
        <div class="{cardClasses} flex flex-col items-center">
          <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">{$LL.selfHostingNextSelfTitle()}</h3>
          <p class="mb-6 grow">{$LL.selfHostingNextSelfText()}</p>
          <a href={installGuide} target="_blank" rel="noopener" class={nextStepClasses}>
            {$LL.selfHostingNextSelfLink()}
          </a>
        </div>
        <div class="{cardClasses} flex flex-col items-center">
          <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">{$LL.selfHostingNextHostedTitle()}</h3>
          <p class="mb-6 grow">{$LL.selfHostingNextHostedText()}</p>
          <a href={appRoutes.subscriptionPricing} class={nextStepClasses}>{$LL.selfHostingNextHostedLink()}</a>
        </div>
      </div>
      <p class="mt-8 flex flex-wrap justify-center gap-6">
        <a href={configReference} class={linkClasses} target="_blank" rel="noopener">
          {$LL.selfHostingConfigReference()}
        </a>
        <a href={RepoURL} class={linkClasses} target="_blank" rel="noopener">{$LL.selfHostingViewGithub()}</a>
      </p>
    </section>
  </div>
</main>
