<script lang="ts">
  import { untrack } from 'svelte';
  import { X } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SprintChoice } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    value?: string;
    /** true while the list is asked for, when the value may be out of date */
    loading?: boolean;
    /** only the sprints of this team */
    teamId?: string;
    /** only the sprints of this project */
    projectId?: string;
    /** the sprint already set, listed even when it can't be picked anew */
    current?: SprintChoice;
    /** the sprint to select until one is picked or cleared, empty for none */
    suggest?: (choices: SprintChoice[]) => string;
    onchange?: (sprint: SprintChoice | undefined) => void;
  }

  let {
    xfetch,
    notifications,
    value = $bindable(''),
    loading = $bindable(false),
    teamId = '',
    projectId = '',
    current,
    suggest = () => '',
    onchange = () => {},
  }: Props = $props();

  const enabled = AppConfig.FeatureProject && AppConfig.FeatureRetro;

  let choices = $state<SprintChoice[]>([]);
  let loaded = $state(false);
  // once picked or cleared nothing else is selected for the user
  let touched = false;
  // only the latest request may change the list, earlier ones can answer late
  let latestRequest = 0;
  let selected: SprintChoice | undefined;

  const listed = $derived(current && !choices.some(c => c.id === current.id) ? [current, ...choices] : choices);

  function load(url: string) {
    const request = ++latestRequest;
    loaded = false;
    loading = true;
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (request === latestRequest) {
          choices = result.data;
          loaded = true;
          loading = false;
        }
      })
      .catch(() => {
        if (request === latestRequest) {
          loading = false;
          notifications.danger($PL.retroSprintLoadError());
        }
      });
  }

  function select(id: string) {
    value = id;
    const sprint = listed.find(c => c.id === id);
    if (sprint?.id !== selected?.id) {
      selected = sprint;
      onchange(sprint);
    }
  }

  $effect(() => {
    // guests have no projects
    if (!enabled || !$user.id || $user.rank === 'GUEST') {
      return;
    }
    const params = new URLSearchParams();
    if (teamId) {
      params.set('teamId', teamId);
    }
    if (projectId) {
      params.set('projectId', projectId);
    }
    const query = params.size ? `?${params}` : '';
    const url = `/api/users/${$user.id}/sprint-choices${query}`;
    untrack(() => load(url));
  });

  $effect(() => {
    if (!loaded) {
      return;
    }
    const wanted = touched ? value : suggest(listed) || (current ? value : '');
    const available = listed.some(c => c.id === wanted);
    untrack(() => select(available ? wanted : ''));
  });

  function pick(event: Event) {
    touched = true;
    select((event.target as HTMLSelectElement).value);
  }

  function clear() {
    touched = true;
    select('');
  }
</script>

{#if listed.length > 0}
  <div class="mb-4" data-testid="sprint-picker">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="retroSprint">
      {$PL.retroSprintLabel()}
      {$LL.optional()}
    </label>
    <div class="flex items-center gap-2">
      <div class="min-w-0 flex-1">
        <SelectInput {value} id="retroSprint" name="retroSprint" onchange={pick}>
          <option value="">{$PL.retroSprintNone()}</option>
          {#each listed as sprint (sprint.id)}
            <option value={sprint.id}>{$LL.retroSprintOption({ name: sprint.name, project: sprint.projectName })}</option>
          {/each}
        </SelectInput>
      </div>
      {#if value}
        <button
          type="button"
          class="rounded p-2 text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-white"
          aria-label={$PL.retroSprintClear()}
          title={$PL.retroSprintClear()}
          data-testid="sprint-clear"
          onclick={clear}
        >
          <X class="h-4 w-4" aria-hidden="true" />
        </button>
      {/if}
    </div>
    <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.retroSprintHelp()}</p>
  </div>
{/if}
