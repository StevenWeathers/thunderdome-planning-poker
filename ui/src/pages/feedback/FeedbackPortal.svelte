<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { ChevronUp } from '@lucide/svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import FeedbackStatusBadge from '../../components/feedback/FeedbackStatusBadge.svelte';
  import FeedbackHeader from '../../components/feedback/FeedbackHeader.svelte';
  import { saveEmail, savedEmail, voterId } from '../../components/feedback/feedback';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    FeedbackPublicPage,
    FeedbackPublicPortal,
    FeedbackPublicPost,
    FeedbackSubmission,
  } from '../../types/feedback';
  import { feedbackStatuses } from '../../types/feedback';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the address of the portal, from the link */
    slug: string;
  }

  let { xfetch, notifications, slug }: Props = $props();

  const pageSize = 20;
  const prefix = $derived(`/api/shared/feedback/${encodeURIComponent(slug)}`);

  let portal = $state<FeedbackPublicPortal | null>(null);
  let missing = $state(false);
  let posts = $state<FeedbackPublicPost[]>([]);
  let total = $state(0);
  let loading = $state(false);

  let sort = $state('votes');
  let search = $state('');
  let categoryId = $state('');
  let status = $state('');

  let title = $state('');
  let body = $state('');
  let postCategory = $state('');
  let authorName = $state('');
  let email = $state(savedEmail());
  // people never see this field, so whoever fills it in is a program
  let website = $state('');
  // signed by the server when the portal loads, and sent back to show a post or vote came from this form
  let formToken = '';
  let tokenAt = 0;
  let submitting = $state(false);
  let submitted = $state<'' | 'posted' | 'pending'>('');

  const signedIn = $derived(!!$user.id && !!validateUserIsRegistered($user));
  // the server decides, this only spares a signed out visitor a form that would be refused
  const needsSignIn = $derived(!!portal?.requireLogin && !signedIn);
  // a signed in person posts as their account, so the details of it are already there
  const useAccount = $derived(!!portal?.requireLogin && signedIn);
  const signInLink = $derived(`${appRoutes.login}/feedback/${encodeURIComponent(slug)}`);

  $effect(() => {
    if (useAccount) {
      authorName = $user.name ?? '';
      email = $user.email ?? '';
    }
  });

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older response must not replace a newer one
  let request = 0;

  const dateText = (iso: string) => new Intl.DateTimeFormat($locale, { dateStyle: 'medium' }).format(new Date(iso));
  const statusName = (key: string) =>
    ({
      under_review: $LL.feedbackStatusUnderReview(),
      planned: $LL.feedbackStatusPlanned(),
      in_progress: $LL.feedbackStatusInProgress(),
      shipped: $LL.feedbackStatusShipped(),
      declined: $LL.feedbackStatusDeclined(),
    })[key] ?? key;

  function failure(error: any, fallback: string) {
    const code = error?.[1]?.status;
    if (code === 401) {
      notifications.danger($LL.feedbackSignInRequired());
      return;
    }
    if (code === 429) {
      notifications.danger($LL.feedbackRateLimited());
    } else {
      notifications.danger(fallback);
    }
  }

  function queryString(offset: number) {
    return new URLSearchParams({
      sort,
      search: search.trim(),
      categoryId,
      status,
      limit: String(pageSize),
      offset: String(offset),
      voterId: voterId(),
    });
  }

  function load(more = false) {
    const current = ++request;
    loading = true;

    xfetch(`${prefix}/posts?${queryString(more ? posts.length : 0)}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        const page: FeedbackPublicPage = result.data;
        posts = more ? [...posts, ...page.posts] : page.posts;
        total = page.total;
      })
      .catch(error => {
        if (current === request) {
          failure(error, $LL.feedbackLoadError());
        }
      })
      .finally(() => {
        if (current === request) {
          loading = false;
        }
      });
  }

  function reload() {
    clearTimeout(timer);
    load();
  }

  function handleSearch() {
    clearTimeout(timer);
    timer = setTimeout(load, 250);
  }

  function replace(updated: FeedbackPublicPost) {
    posts = posts.map(post => (post.id === updated.id ? updated : post));
  }

  function loadPortal() {
    return xfetch(`${prefix}`)
      .then(res => res.json())
      .then(result => {
        portal = result.data;
        formToken = result.data.formToken ?? '';
        tokenAt = Date.now();
      });
  }

  // a token is good for a day, so a page left open that long gets a new one
  async function freshToken() {
    if (Date.now() - tokenAt > 12 * 60 * 60 * 1000) {
      await loadPortal().catch(() => {});
    }
    return formToken;
  }

  async function vote(post: FeedbackPublicPost) {
    const body = { voterId: voterId(), email: email.trim(), website: '', token: await freshToken() };
    saveEmail(body.email);

    xfetch(`${prefix}/posts/${post.id}/vote`, { method: post.voted ? 'DELETE' : 'PUT', body, skip401Redirect: true })
      .then(res => res.json())
      .then(result => replace(result.data))
      .catch(error => failure(error, $LL.feedbackVoteError()));
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!title.trim() || submitting) {
      return;
    }
    submitting = true;
    saveEmail(email.trim());
    const token = await freshToken();
    // a post sent sooner than a person could write it is refused, so a fast one waits out the rest unseen
    const wait = tokenAt + (portal?.formMinSeconds ?? 0) * 1000 + 250 - Date.now();
    if (wait > 0) {
      await new Promise(resolve => setTimeout(resolve, wait));
    }

    xfetch(`${prefix}/posts`, {
      method: 'POST',
      skip401Redirect: true,
      body: {
        title: title.trim(),
        body: body.trim(),
        categoryId: postCategory,
        authorName: authorName.trim(),
        authorEmail: email.trim(),
        voterId: voterId(),
        website,
        token,
      },
    })
      .then(res => res.json())
      .then(result => {
        const submission: FeedbackSubmission = result.data;
        submitted = submission.pending ? 'pending' : 'posted';
        title = '';
        body = '';
        postCategory = '';
        if (!submission.pending) {
          load();
        }
      })
      .catch(error => failure(error, $LL.feedbackSubmitError()))
      .finally(() => {
        submitting = false;
      });
  }

  onMount(() => {
    loadPortal()
      .then(() => load())
      .catch(() => {
        missing = true;
      });
  });

  onDestroy(() => clearTimeout(timer));

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const textareaClass =
    'block w-full rounded border border-gray-300 px-5 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400';
</script>

<svelte:head>
  <title>{portal?.title || portal?.projectName || $LL.feedback()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-4xl text-gray-800 dark:text-gray-200">
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="feedback-missing">
        {$LL.feedbackPortalNotFound()}
      </p>
    {:else if portal}
      <FeedbackHeader {portal} active="ideas" />

      <section class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="feedback-share">
        <h2 id="feedback-share" class="mb-3 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
          {$LL.feedbackShareIdea()}
        </h2>

        {#if submitted}
          <p class="mb-3 rounded bg-green-50 p-3 text-green-800 dark:bg-green-900 dark:text-green-200" role="status" data-testid="feedback-submitted">
            {submitted === 'pending' ? $LL.feedbackSubmittedPending() : $LL.feedbackSubmitted()}
          </p>
        {:else if portal.moderated}
          <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackModeratedNotice()}</p>
        {/if}

        {#if needsSignIn}
          <div
            class="flex flex-wrap items-center justify-between gap-3 rounded bg-blue-50 p-3 text-blue-900 dark:bg-gray-700 dark:text-gray-100"
            data-testid="feedback-sign-in"
          >
            <p>{$LL.feedbackSignInRequired()}</p>
            <SolidButton href={signInLink} testid="feedback-sign-in-link">{$LL.feedbackSignIn()}</SolidButton>
          </div>
        {:else}
        {#if useAccount}
          <p class="mb-3 text-sm text-gray-600 dark:text-gray-400" data-testid="feedback-posting-as">
            {$LL.feedbackPostingAs()}
          </p>
        {/if}
        <form onsubmit={submit} data-testid="feedback-form">
          <div class="mb-4">
            <label class={labelClass} for="feedback-title">{$LL.feedbackIdeaTitle()}</label>
            <TextInput
              id="feedback-title"
              bind:value={title}
              maxlength="120"
              required
              data-testid="feedback-title"
              oninput={() => (submitted = '')}
            />
          </div>
          <div class="mb-4">
            <label class={labelClass} for="feedback-body">{$LL.feedbackDetails()} {$LL.optional()}</label>
            <textarea
              id="feedback-body"
              class={textareaClass}
              rows="3"
              maxlength="2000"
              bind:value={body}
              data-testid="feedback-body"
            ></textarea>
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            {#if portal.categories.length}
              <div>
                <label class={labelClass} for="feedback-category">{$LL.feedbackCategory()}</label>
                <SelectInput id="feedback-category" bind:value={postCategory} data-testid="feedback-category">
                  <option value="">{$LL.feedbackNoCategory()}</option>
                  {#each portal.categories as category (category.id)}
                    <option value={category.id}>{category.name}</option>
                  {/each}
                </SelectInput>
              </div>
            {/if}
            <div>
              <label class={labelClass} for="feedback-name">{$LL.feedbackYourName()} {$LL.optional()}</label>
              <TextInput id="feedback-name" bind:value={authorName} maxlength="60" autocomplete="name" />
            </div>
            <div>
              <label class={labelClass} for="feedback-email">{$LL.feedbackYourEmail()} {$LL.optional()}</label>
              <TextInput
                id="feedback-email"
                type="email"
                bind:value={email}
                maxlength="254"
                readonly={useAccount}
                autocomplete="email"
                aria-describedby="feedback-email-help"
                data-testid="feedback-email"
              />
            </div>
          </div>
          <p id="feedback-email-help" class="mt-1 text-sm text-gray-600 dark:text-gray-400">
            {$LL.feedbackEmailHelp()}
          </p>
          <!-- inert keeps the field from keyboard, pointer and screen readers, a program still sees and fills it -->
          <div class="absolute -start-[9999px]" aria-hidden="true" inert data-testid="feedback-honeypot">
            <label for="feedback-website">Website</label>
            <input id="feedback-website" type="text" tabindex="-1" autocomplete="off" bind:value={website} />
          </div>
          <div class="mt-4 text-end">
            <SolidButton type="submit" disabled={submitting || !title.trim()} testid="feedback-submit">
              {$LL.feedbackSubmit()}
            </SolidButton>
          </div>
        </form>
        {/if}
      </section>

      <section aria-labelledby="feedback-ideas">
        <h2 id="feedback-ideas" class="mb-3 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
          {$LL.feedbackIdeas()}
        </h2>

        <div class="mb-4 grid gap-3 md:grid-cols-4">
          <TextInput
            type="search"
            bind:value={search}
            placeholder={$LL.search()}
            aria-label={$LL.feedbackSearchLabel()}
            data-testid="feedback-search"
            oninput={handleSearch}
          />
          <SelectInput bind:value={sort} aria-label={$LL.feedbackSortLabel()} data-testid="feedback-sort" onchange={reload}>
            <option value="votes">{$LL.feedbackSortVotes()}</option>
            <option value="recent">{$LL.feedbackSortRecent()}</option>
          </SelectInput>
          <SelectInput
            bind:value={categoryId}
            aria-label={$LL.feedbackCategory()}
            data-testid="feedback-filter-category"
            onchange={reload}
          >
            <option value="">{$LL.feedbackAllCategories()}</option>
            {#each portal.categories as category (category.id)}
              <option value={category.id}>{category.name}</option>
            {/each}
          </SelectInput>
          <SelectInput
            bind:value={status}
            aria-label={$LL.feedbackStatusLabel()}
            data-testid="feedback-filter-status"
            onchange={reload}
          >
            <option value="">{$LL.feedbackAllStatuses()}</option>
            {#each feedbackStatuses as key (key)}
              <option value={key}>{statusName(key)}</option>
            {/each}
          </SelectInput>
        </div>

        {#if !posts.length && !loading}
          <p class="py-6 text-center text-gray-600 dark:text-gray-400" data-testid="feedback-empty">
            {$LL.feedbackNoPosts()}
          </p>
        {/if}

        <ul class="space-y-3">
          {#each posts as post (post.id)}
            <li class="flex gap-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="feedback-post">
              {#if needsSignIn}
                <a
                  href={signInLink}
                  class="flex h-16 w-14 shrink-0 flex-col items-center justify-center rounded border-2 border-gray-300 font-semibold text-gray-700 transition hover:border-green-500 dark:border-gray-600 dark:text-gray-300"
                  aria-label={$LL.feedbackSignInToVote({ title: post.title })}
                  data-testid="feedback-vote-sign-in"
                >
                  <ChevronUp class="h-5 w-5" aria-hidden="true" />
                  <span data-testid="feedback-vote-count">{post.voteCount}</span>
                </a>
              {:else}
              <button
                type="button"
                class="flex h-16 w-14 shrink-0 flex-col items-center justify-center rounded border-2 font-semibold transition
                  {post.voted
                  ? 'border-green-500 bg-green-50 text-green-700 dark:bg-green-900 dark:text-green-200'
                  : 'border-gray-300 text-gray-700 hover:border-green-500 dark:border-gray-600 dark:text-gray-300'}
                  disabled:cursor-not-allowed disabled:opacity-50"
                aria-pressed={post.voted}
                aria-label={post.voted ? $LL.feedbackVoteRemove({ title: post.title }) : $LL.feedbackVoteFor({ title: post.title })}
                disabled={post.closed}
                data-testid="feedback-vote"
                onclick={() => vote(post)}
              >
                <ChevronUp class="h-5 w-5" aria-hidden="true" />
                <span data-testid="feedback-vote-count">{post.voteCount}</span>
              </button>
              {/if}
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="break-words text-lg font-semibold dark:text-white" dir="auto">{post.title}</h3>
                  <FeedbackStatusBadge status={post.status} />
                  {#if post.closed}
                    <span class="text-xs font-semibold uppercase text-gray-500 dark:text-gray-400">
                      {$LL.feedbackStateClosed()}
                    </span>
                  {/if}
                </div>
                {#if post.body}
                  <p class="mt-1 line-clamp-4 whitespace-pre-line break-words text-gray-700 dark:text-gray-300" dir="auto">
                    {post.body}
                  </p>
                {/if}
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                  {$LL.feedbackBy({ name: post.authorName || $LL.feedbackAnonymous() })} · {dateText(post.createdAt)}
                  {#if post.categoryName}· {post.categoryName}{/if}
                </p>
                {#if post.releaseNotesId}
                  <a
                    class="mt-1 inline-block text-sm font-semibold text-blue-600 hover:underline dark:text-sky-400"
                    href="{appRoutes.feedbackPortal}/{encodeURIComponent(slug)}/whats-new/{post.releaseNotesId}"
                    data-testid="feedback-shipped-link"
                  >
                    {$LL.feedbackWhatShipped()}
                  </a>
                {/if}
              </div>
            </li>
          {/each}
        </ul>

        {#if posts.length < total}
          <div class="mt-4 text-center">
            <SolidButton color="blue" disabled={loading} testid="feedback-more" onClick={() => load(true)}>
              {$LL.feedbackLoadMore()}
            </SolidButton>
          </div>
        {/if}
      </section>
    {/if}
  </div>
</PageLayout>
