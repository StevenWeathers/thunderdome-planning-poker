<script lang="ts">
  import { untrack } from 'svelte';
  import { Copy, Pencil, Plus, Trash2, X, Check } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import ShareLockNotice from '../publicLink/ShareLockNotice.svelte';
  import { isShareLocked } from '../publicLink/shareLock';
  import { PathPrefix } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FeedbackCategory, FeedbackPortalSettings } from '../../types/feedback';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    portal: FeedbackPortalSettings;
    onChange: (portal: FeedbackPortalSettings) => void;
  }

  let { xfetch, notifications, projectPrefix, portal, onChange }: Props = $props();

  let enabled = $state(untrack(() => portal.enabled));
  let slug = $state(untrack(() => portal.slug));
  let title = $state(untrack(() => portal.title));
  let description = $state(untrack(() => portal.description));
  let moderate = $state(untrack(() => portal.moderate));
  let requireLogin = $state(untrack(() => portal.requireLogin));
  let saving = $state(false);

  let newCategory = $state('');
  let editing = $state('');
  let editName = $state('');

  const blockedReasons = $derived(
    [
      ['honeypot', $LL.feedbackBlockHoneypot()],
      ['token', $LL.feedbackBlockToken()],
      ['too_fast', $LL.feedbackBlockTooFast()],
      ['links', $LL.feedbackBlockLinks()],
      ['blocked_terms', $LL.feedbackBlockTerms()],
      ['duplicate', $LL.feedbackBlockDuplicate()],
      ['voter_limit', $LL.feedbackBlockVoter()],
    ].filter(([reason]) => (portal.blocked?.[reason] ?? 0) > 0),
  );

  const link = $derived(portal.slug ? `${window.location.origin}${PathPrefix}/feedback/${portal.slug}` : '');

  function errorText(error: any, fallback: string) {
    return error?.[1]?.status === 403 ? $LL.feedbackSubscriptionRequired() : fallback;
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    saving = true;

    xfetch(`${projectPrefix}/feedback/portal`, {
      method: 'PUT',
      body: { enabled, slug: slug.trim(), title: title.trim(), description: description.trim(), moderate, requireLogin },
    })
      .then(res => res.json())
      .then(result => {
        onChange(result.data);
        slug = result.data.slug;
        notifications.success($LL.feedbackPortalSaved());
      })
      .catch(async error => {
        // locked since the page was opened
        if (await isShareLocked(error)) {
          enabled = false;
          notifications.danger($LL.feedbackPortalLocked());
          // for the notice with its reason
          return xfetch(`${projectPrefix}/feedback/portal`)
            .then(res => res.json())
            .then(result => onChange(result.data))
            .catch(() => {});
        }
        notifications.danger(
          error?.[1]?.status === 409 ? $LL.feedbackSlugTaken() : errorText(error, $LL.feedbackPortalSaveError()),
        );
      })
      .finally(() => {
        saving = false;
      });
  }

  function addCategory(event: SubmitEvent) {
    event.preventDefault();
    const name = newCategory.trim();
    if (!name) {
      return;
    }

    xfetch(`${projectPrefix}/feedback/categories`, { method: 'POST', body: { name } })
      .then(res => res.json())
      .then(result => {
        onChange({ ...portal, categories: [...portal.categories, result.data] });
        newCategory = '';
      })
      .catch(error => notifications.danger(errorText(error, $LL.feedbackCategoryError())));
  }

  function rename(category: FeedbackCategory) {
    const name = editName.trim();
    if (!name) {
      return;
    }

    xfetch(`${projectPrefix}/feedback/categories/${category.id}`, { method: 'PUT', body: { name } })
      .then(res => res.json())
      .then(result => {
        onChange({
          ...portal,
          categories: portal.categories.map(other => (other.id === category.id ? result.data : other)),
        });
        editing = '';
      })
      .catch(error => notifications.danger(errorText(error, $LL.feedbackCategoryError())));
  }

  function remove(category: FeedbackCategory) {
    xfetch(`${projectPrefix}/feedback/categories/${category.id}`, { method: 'DELETE' })
      .then(() => {
        onChange({ ...portal, categories: portal.categories.filter(other => other.id !== category.id) });
      })
      .catch(error => notifications.danger(errorText(error, $LL.feedbackCategoryError())));
  }

  function copy() {
    navigator.clipboard
      .writeText(link)
      .then(() => notifications.success($LL.feedbackLinkCopied()))
      .catch(() => notifications.danger($LL.feedbackLinkCopyError()));
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const textareaClass =
    'block w-full rounded border border-gray-300 px-5 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400';
  const iconButton = 'p-1 text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white';
</script>

<section class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="feedback-settings">
  <h2 id="feedback-settings" class="mb-3 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
    {$LL.feedbackPortal()}
  </h2>

  {#if portal.lock}
    <div class="mb-4">
      <ShareLockNotice reason={portal.lock.reason} title={$LL.feedbackPortalLocked()} />
    </div>
  {/if}

  <form onsubmit={save} data-testid="feedback-settings-form">
    <div class="mb-4">
      <!-- one that is locked can be turned off, but not on -->
      <Checkbox
        id="feedback-enabled"
        bind:checked={enabled}
        disabled={!!portal.lock && !portal.enabled}
        label={$LL.feedbackPortalEnable()}
      />
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackPortalEnableHelp()}</p>
    </div>

    <div class="mb-4 grid gap-4 md:grid-cols-2">
      <div>
        <label class={labelClass} for="feedback-slug">{$LL.feedbackAddress()}</label>
        <TextInput
          id="feedback-slug"
          bind:value={slug}
          maxlength="40"
          autocomplete="off"
          aria-describedby="feedback-slug-help"
          data-testid="feedback-slug"
        />
        <p id="feedback-slug-help" class="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {$LL.feedbackAddressHelp()}
        </p>
      </div>
      <div>
        <label class={labelClass} for="feedback-portal-title">{$LL.feedbackPortalTitle()}</label>
        <TextInput id="feedback-portal-title" bind:value={title} maxlength="100" data-testid="feedback-portal-title" />
      </div>
    </div>

    <div class="mb-4">
      <label class={labelClass} for="feedback-portal-description">{$LL.feedbackPortalIntro()}</label>
      <textarea
        id="feedback-portal-description"
        class={textareaClass}
        rows="2"
        maxlength="1000"
        bind:value={description}
      ></textarea>
    </div>

    <div class="mb-4">
      <Checkbox id="feedback-moderate" bind:checked={moderate} label={$LL.feedbackModerate()} />
    </div>

    {#if blockedReasons.length}
      <div class="mb-4 text-sm text-gray-700 dark:text-gray-300" data-testid="feedback-blocked">
        <h4 class="font-bold">{$LL.feedbackBlockedTitle()}</h4>
        <p class="text-gray-600 dark:text-gray-400">{$LL.feedbackBlockedHelp()}</p>
        <ul class="mt-1">
          {#each blockedReasons as [reason, label] (reason)}
            <li>{label}: <span data-testid="feedback-blocked-{reason}">{portal.blocked?.[reason]}</span></li>
          {/each}
        </ul>
      </div>
    {/if}
    <div class="mb-4">
      <!-- when the instance asks for it, the portal's own choice is kept and the box shows what is in force -->
      {#if portal.requireLoginLocked}
        <Checkbox id="feedback-require-login" checked={true} disabled label={$LL.feedbackRequireLogin()} />
      {:else}
        <Checkbox id="feedback-require-login" bind:checked={requireLogin} label={$LL.feedbackRequireLogin()} />
      {/if}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="feedback-require-login-help">
        {portal.requireLoginLocked ? $LL.feedbackRequireLoginLocked() : $LL.feedbackRequireLoginHelp()}
      </p>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      {#if link && portal.enabled && !portal.lock}
        <div class="flex min-w-0 items-center gap-2 text-sm">
          <a
            class="break-all text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href={link}
            target="_blank"
            rel="noopener"
            data-testid="feedback-link"
          >
            {link}
          </a>
          <button type="button" class={iconButton} aria-label={$LL.feedbackCopyLink()} onclick={copy}>
            <Copy class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      {:else}
        <span></span>
      {/if}
      <SolidButton type="submit" disabled={saving} testid="feedback-save">{$LL.save()}</SolidButton>
    </div>
  </form>

  <div class="mt-6 border-t border-gray-200 pt-4 dark:border-gray-700">
    <h3 class="mb-2 text-lg font-semibold dark:text-white">{$LL.feedbackCategories()}</h3>
    <ul class="mb-3 flex flex-wrap gap-2" data-testid="feedback-categories">
      {#each portal.categories as category (category.id)}
        <li class="flex items-center gap-1 rounded-full bg-gray-100 px-3 py-1 dark:bg-gray-700" data-testid="feedback-category-item">
          {#if editing === category.id}
            <TextInput
              bind:value={editName}
              maxlength="40"
              aria-label={$LL.feedbackCategoryName()}
              onkeydown={(event: KeyboardEvent) => event.key === 'Enter' && (event.preventDefault(), rename(category))}
            />
            <button type="button" class={iconButton} aria-label={$LL.save()} onclick={() => rename(category)}>
              <Check class="h-4 w-4" aria-hidden="true" />
            </button>
            <button type="button" class={iconButton} aria-label={$LL.cancel()} onclick={() => (editing = '')}>
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {:else}
            <span dir="auto">{category.name}</span>
            <button
              type="button"
              class={iconButton}
              aria-label="{$LL.edit()} {category.name}"
              onclick={() => {
                editing = category.id;
                editName = category.name;
              }}
            >
              <Pencil class="h-4 w-4" aria-hidden="true" />
            </button>
            <button type="button" class={iconButton} aria-label="{$LL.delete()} {category.name}" onclick={() => remove(category)}>
              <Trash2 class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
    <form class="flex max-w-md items-center gap-2" onsubmit={addCategory}>
      <TextInput
        bind:value={newCategory}
        maxlength="40"
        placeholder={$LL.feedbackCategoryName()}
        aria-label={$LL.feedbackCategoryName()}
        data-testid="feedback-category-name"
      />
      <SolidButton type="submit" disabled={!newCategory.trim()} testid="feedback-category-add">
        <Plus class="inline h-4 w-4" aria-hidden="true" />
        {$LL.feedbackCategoryAdd()}
      </SolidButton>
    </form>
  </div>
</section>
