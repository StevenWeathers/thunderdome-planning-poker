<script lang="ts">
  import { X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import BugLink from './BugLink.svelte';
  import ItemSearch from './ItemSearch.svelte';
  import { bugDescription } from './bugDescription';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestLinkedItem, TestResult } from '../../types/testing';
  import type { ItemAssignee, ItemLookups } from '../../types/workitem';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** where the result's bugs are */
    basePath: string;
    result: TestResult;
    /** the plan's, which a new bug starts in */
    releaseId?: string;
    sprintId?: string;
    readOnly?: boolean;
    onChange: () => void;
  }

  let {
    xfetch,
    notifications,
    projectId,
    basePath,
    result,
    releaseId = '',
    sprintId = '',
    readOnly = false,
    onChange,
  }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  type Form = {
    ItemForm: typeof import('../workitem/ItemForm.svelte').default;
    lookups: ItemLookups;
    users: ItemAssignee[];
    releases: Release[];
    sprints: Sprint[];
  };
  // read and loaded when a bug is first raised
  let form = $state.raw<Form | null>(null);

  const failed = () => notifications.danger($LL.testLinkError());
  const data = (path: string) =>
    xfetch(`${projectPrefix}${path}`)
      .then(res => res.json())
      .then(found => found.data);

  function create() {
    Promise.all([
      import('../workitem/ItemForm.svelte'),
      data('/item-lookups'),
      data('/assignable-users'),
      data('/releases'),
      data('/sprints'),
    ])
      .then(([module, lookups, users, releases, sprints]) => {
        form = { ItemForm: module.default, lookups, users, releases, sprints };
      })
      .catch(failed);
  }

  function link(item: { id: string }) {
    xfetch(basePath, { method: 'POST', body: { itemId: item.id } })
      .then(onChange)
      .catch(failed);
  }

  function unlink(bug: TestLinkedItem) {
    xfetch(`${basePath}/${bug.id}`, { method: 'DELETE' }).then(onChange).catch(failed);
  }

  // the form's own default stands in where the project hides bugs
  const bugTypeId = $derived(
    form?.lookups.types.find(type => type.isGlobal && type.key === 'bug' && !type.hidden)?.id ?? '',
  );
</script>

<div class="space-y-2" data-testid="test-result-bugs">
  {#if result.bugs.length}
    <ul>
      {#each result.bugs as bug (bug.id)}
        <li class="flex items-center gap-2">
          <BugLink {projectId} item={bug} />
          {#if !readOnly}
            <button
              type="button"
              class="rounded p-1 text-gray-500 hover:text-red-700 dark:hover:text-red-300"
              aria-label={$LL.testUnlink({ name: bug.title })}
              onclick={() => unlink(bug)}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if !readOnly}
    <div class="flex flex-wrap items-start gap-3">
      <HollowButton color="red" onClick={create} testid="test-bug-create">{$LL.testBugCreate()}</HollowButton>
      <div class="min-w-60 flex-1">
        <ItemSearch
          {xfetch}
          {notifications}
          {projectPrefix}
          label={$LL.testBugLink()}
          linked={result.bugs.map(bug => bug.id)}
          onSelect={link}
        />
      </div>
    </div>
  {/if}
</div>

{#if form}
  <form.ItemForm
    lookups={form.lookups}
    users={form.users}
    releases={form.releases}
    sprints={form.sprints}
    {projectPrefix}
    {xfetch}
    {notifications}
    initialTypeId={bugTypeId}
    initialTitle={result.title}
    initialDescription={bugDescription(result, {
      preconditions: $LL.testPreconditions(),
      steps: $LL.testSteps(),
      expected: $LL.testStepExpected(),
      note: $LL.testResultNote(),
    })}
    initialReleaseId={releaseId}
    initialSprintId={sprintId}
    toggleClose={() => (form = null)}
    handleSaved={item => {
      form = null;
      link(item);
    }}
  />
{/if}
