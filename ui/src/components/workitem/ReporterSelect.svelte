<script lang="ts">
  import { onDestroy } from 'svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemAssignee } from '../../types/workitem';

  interface Props {
    /** who is chosen, null for no one */
    selected: { id: string; name: string } | null;
    projectPrefix: string;
    id: string;
    onSelect: (person: ItemAssignee) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { selected, projectPrefix, id, onSelect, xfetch, notifications }: Props = $props();

  // there can be far more people than a dropdown holds, so they are searched on the server
  let open = $state(false);
  let query = $state('');
  let results = $state<ItemAssignee[]>([]);
  let active = $state(0);
  let searched = $state(false);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  function search(term: string) {
    const current = ++request;
    xfetch(`${projectPrefix}/reporter-candidates?${new URLSearchParams({ search: term })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          results = result.data;
          active = 0;
          searched = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemReporterError());
      });
  }

  function show() {
    if (!open) {
      open = true;
      query = '';
      searched = false;
      results = [];
      search('');
    }
  }

  function handleInput(event: Event) {
    const term = (event.target as HTMLInputElement).value;
    open = true;
    query = term;
    clearTimeout(timer);
    timer = setTimeout(() => search(term.trim()), 200);
  }

  function close() {
    clearTimeout(timer);
    request++;
    open = false;
  }

  function choose(person: ItemAssignee) {
    onSelect(person);
    close();
  }

  // the keys must not reach the form and modal around this while the list is open
  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (!open) {
        show();
      } else if (results.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : results.length - 1)) % results.length;
      }
    } else if (open && event.key === 'Enter') {
      event.preventDefault();
      if (results[active]) {
        choose(results[active]);
      }
    } else if (open && event.key === 'Escape') {
      event.preventDefault();
      close();
    }
  }

  onDestroy(() => clearTimeout(timer));
</script>

<div class="relative">
  <TextInput
    {id}
    value={open ? query : (selected?.name ?? '')}
    role="combobox"
    aria-expanded={open}
    aria-controls="{id}-list"
    aria-autocomplete="list"
    aria-activedescendant={open && results[active] ? `${id}-${results[active].id}` : undefined}
    autocomplete="off"
    placeholder={$LL.workItemReporterSearch()}
    onclick={show}
    oninput={handleInput}
    onkeydown={handleKey}
    onblur={close}
  />
  <ul
    id="{id}-list"
    role="listbox"
    aria-label={$LL.workItemReporter()}
    class="absolute z-20 mt-1 max-h-60 w-full overflow-y-auto rounded-lg border border-gray-300 bg-white shadow-lg dark:border-gray-600 dark:bg-gray-800"
    class:hidden={!open}
  >
    {#each results as person, index (person.id)}
      <!-- the keyboard works through the input above, which keeps the focus -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <li
        id="{id}-{person.id}"
        role="option"
        aria-selected={index === active}
        class="flex cursor-pointer items-center gap-2 px-3 py-2 text-gray-800 dark:text-gray-200 {index === active
          ? 'bg-indigo-100 dark:bg-indigo-900'
          : ''}"
        onmousedown={event => event.preventDefault()}
        onmouseenter={() => (active = index)}
        onclick={() => choose(person)}
      >
        <UserAvatar
          warriorId={person.id}
          avatar={person.avatar}
          gravatarHash={person.gravatarHash}
          pictureUrl={person.pictureUrl}
          userName={person.name}
          width={24}
          class="h-6 w-6 rounded-full"
        />
        {person.name}
      </li>
    {/each}
  </ul>
  {#if open && searched && results.length === 0}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400" role="status">{$LL.workItemReporterNone()}</p>
  {:else if open && results.length === 20}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemReporterMore()}</p>
  {/if}
</div>
