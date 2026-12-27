<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import LockPublicLink from '../../components/publicLink/LockPublicLink.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import HeadCol from '../../components/table/HeadCol.svelte';
  import RowCol from '../../components/table/RowCol.svelte';
  import Table from '../../components/table/Table.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableRow from '../../components/table/TableRow.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { PublicLink, PublicLinkType } from '../../types/publicLink';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const pageLimit = 25;
  const publicPages: Record<PublicLinkType, string> = {
    wiki_page: appRoutes.sharedWikiPage,
    storyboard: appRoutes.sharedStoryboard,
    roadmap: appRoutes.sharedRoadmap,
    diagram: appRoutes.sharedDiagram,
    sketchboard: appRoutes.sharedSketchboard,
    feedback_portal: appRoutes.feedbackPortal,
  };

  let links = $state<PublicLink[]>([]);
  let count = $state(0);
  let page = $state(1);
  let type = $state('');
  let locked = $state('');
  let search = $state('');
  let loaded = $state(false);
  let locking = $state<PublicLink | null>(null);
  let saving = $state(false);
  // only the answer to the latest request is shown
  let request = 0;

  const typeLabel = (value: PublicLinkType) =>
    ({
      wiki_page: $LL.publicLinkTypeWikiPage(),
      storyboard: $LL.publicLinkTypeStoryboard(),
      roadmap: $LL.publicLinkTypeRoadmap(),
      diagram: $LL.publicLinkTypeDiagram(),
      sketchboard: $LL.publicLinkTypeSketchboard(),
      feedback_portal: $LL.publicLinkTypeFeedbackPortal(),
    })[value];

  const ownerLabel = (value: PublicLink['ownerType']) =>
    ({
      organization: $LL.publicLinkOwnerOrganization(),
      department: $LL.publicLinkOwnerDepartment(),
      team: $LL.publicLinkOwnerTeam(),
      user: $LL.publicLinkOwnerUser(),
    })[value];

  function load() {
    const current = ++request;
    const query = new URLSearchParams({ limit: `${pageLimit}`, offset: `${(page - 1) * pageLimit}` });
    if (type) query.set('type', type);
    if (locked) query.set('locked', locked);
    if (search) query.set('search', search);
    xfetch(`/api/admin/public-links?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) return;
        // unlocking the only one on the last page leaves it empty
        if (result.data.length === 0 && page > 1) {
          page -= 1;
          load();
          return;
        }
        links = result.data;
        count = result.meta.count || 0;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.publicLinksError()));
  }

  function filter() {
    page = 1;
    load();
  }

  function lock(reason: string) {
    if (!locking) return;
    saving = true;
    xfetch(`/api/admin/public-links/${locking.type}/${locking.id}/lock`, { method: 'PUT', body: { reason } })
      .then(() => {
        locking = null;
        notifications.success($LL.publicLinkLockSuccess());
        load();
      })
      .catch(() => notifications.danger($LL.publicLinkLockError()))
      .finally(() => (saving = false));
  }

  function unlock(link: PublicLink) {
    saving = true;
    xfetch(`/api/admin/public-links/${link.type}/${link.id}/lock`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.publicLinkUnlockSuccess());
        load();
      })
      .catch(() => notifications.danger($LL.publicLinkUnlockError()))
      .finally(() => (saving = false));
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    load();
  });
</script>

<svelte:head>
  <title>{$LL.publicLinks()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="public-links">
  <TableContainer>
    <TableNav
      title={$LL.publicLinks()}
      createBtnEnabled={false}
      searchEnabled={true}
      searchPlaceholder={$LL.publicLinkSearch()}
      searchHandler={(term: string) => {
        search = term.trim();
        filter();
      }}
    >
      <SelectInput bind:value={type} onchange={filter} aria-label={$LL.type()} data-testid="public-link-type">
        <option value="">{$LL.publicLinkAllTypes()}</option>
        <option value="wiki_page">{$LL.publicLinkTypeWikiPage()}</option>
        <option value="storyboard">{$LL.publicLinkTypeStoryboard()}</option>
        <option value="roadmap">{$LL.publicLinkTypeRoadmap()}</option>
        {#if AppConfig.FeatureDiagram}
          <option value="diagram">{$LL.publicLinkTypeDiagram()}</option>
        {/if}
        {#if AppConfig.FeatureProject}
          <option value="sketchboard">{$LL.publicLinkTypeSketchboard()}</option>
        {/if}
        <option value="feedback_portal">{$LL.publicLinkTypeFeedbackPortal()}</option>
      </SelectInput>
      <SelectInput bind:value={locked} onchange={filter} aria-label={$LL.publicLinkStatus()} data-testid="public-link-locked">
        <option value="">{$LL.publicLinkAllStatuses()}</option>
        <option value="true">{$LL.publicLinkLocked()}</option>
        <option value="false">{$LL.publicLinkUnlocked()}</option>
      </SelectInput>
    </TableNav>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.name()}</HeadCol>
          <HeadCol>{$LL.type()}</HeadCol>
          <HeadCol>{$LL.owner()}</HeadCol>
          <HeadCol>{$LL.publicLinkLink()}</HeadCol>
          <HeadCol>{$LL.publicLinkStatus()}</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each links as link, i (link.id)}
            <TableRow itemIndex={i}>
              <RowCol>
                <span class="break-words">{link.name}</span>
                {#if link.portal}
                  <span class="block max-w-xs whitespace-normal break-words text-sm" dir="auto">{link.portal.title}</span>
                  <span class="flex flex-wrap gap-x-3 text-sm text-gray-500 dark:text-gray-400">
                    {#if link.portal.requireLogin}
                      <span>{$LL.publicLinkRequiresLogin()}</span>
                    {/if}
                    {#if link.portal.moderated}
                      <span>{$LL.publicLinkModerated()}</span>
                    {/if}
                    <span>{$LL.publicLinkPosts({ count: link.portal.posts })}</span>
                  </span>
                {/if}
              </RowCol>
              <RowCol>{typeLabel(link.type)}</RowCol>
              <RowCol>
                {link.ownerName}
                <span class="block text-sm text-gray-500 dark:text-gray-400">{ownerLabel(link.ownerType)}</span>
              </RowCol>
              <RowCol>
                {#if link.token}
                  <a
                    href="{publicPages[link.type]}/{link.token}"
                    target="_blank"
                    rel="noopener noreferrer"
                    title={$LL.publicLinkOpen()}
                    class="block max-w-xs break-all whitespace-normal text-sm text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  >
                    {window.location.origin}{publicPages[link.type]}/{link.token}
                  </a>
                  {#if link.subpages}
                    <span class="block text-sm text-gray-500 dark:text-gray-400">{$LL.publicLinkSubpages()}</span>
                  {/if}
                {:else}
                  <span class="italic text-gray-500 dark:text-gray-400">{$LL.publicLinkNone()}</span>
                {/if}
              </RowCol>
              <RowCol>
                {#if link.lock}
                  <span class="font-bold text-red-700 dark:text-red-300">{$LL.publicLinkLocked()}</span>
                  <span class="block max-w-xs whitespace-normal break-words text-sm">{link.lock.reason}</span>
                  <span class="block text-sm text-gray-500 dark:text-gray-400">
                    {$LL.publicLinkLockedBy({
                      name: link.lockedByName || $LL.commentDeletedUser(),
                      date: new Date(link.lock.lockedAt).toLocaleString(),
                    })}
                  </span>
                {:else}
                  {$LL.publicLinkUnlocked()}
                {/if}
              </RowCol>
              <RowCol type="action">
                {#if link.lock}
                  <HollowButton onClick={() => unlock(link)} disabled={saving} testid="public-link-unlock">
                    {$LL.publicLinkUnlock()}
                  </HollowButton>
                {:else}
                  <HollowButton onClick={() => (locking = link)} color="red" testid="public-link-lock">
                    {$LL.publicLinkLock()}
                  </HollowButton>
                {/if}
              </RowCol>
            </TableRow>
          {:else}
            {#if loaded}
              <TableRow>
                <RowCol colspan={6} class="text-center">{$LL.publicLinksEmpty()}</RowCol>
              </TableRow>
            {/if}
          {/each}
        </tbody>
      {/snippet}
    </Table>
    <TableFooter
      bind:current={page}
      num_items={count}
      per_page={pageLimit}
      on:navigate={(event: CustomEvent) => {
        page = event.detail;
        load();
      }}
    />
  </TableContainer>

  {#if locking}
    <LockPublicLink name={locking.name} {saving} handleLock={lock} toggleClose={() => (locking = null)} />
  {/if}
</AdminPageLayout>
