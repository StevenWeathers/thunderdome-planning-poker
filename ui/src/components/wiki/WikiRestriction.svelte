<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiRestriction } from '../../types/wiki';

  interface Props {
    // the page's restriction API
    path: string;
    // the API of those who can open the wiki, who may be let in
    peoplePath: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onChange: (restricted: boolean) => void;
    toggleClose: () => void;
  }

  let { path, peoplePath, xfetch, notifications, onChange, toggleClose }: Props = $props();

  let people = $state.raw<{ id: string; name: string }[]>([]);
  let loaded = $state(false);
  let saving = $state(false);
  let readRestricted = $state(false);
  let editRestricted = $state(false);
  let inherited = $state<WikiRestriction['inherited']>(null);
  // who is let in, and whether they may change the page, by person
  let letIn = $state<Record<string, { name: string; canEdit: boolean }>>({});

  // those who can open the wiki, and any let in before who can't be picked now, so that saving doesn't drop them
  const everyone = $derived.by(() => {
    const known = new Map(people.map(person => [person.id, person.name]));
    for (const [id, person] of Object.entries(letIn)) {
      if (!known.has(id)) {
        known.set(id, person.name);
      }
    }

    return [...known].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
  });
  const restricted = $derived(readRestricted || editRestricted);

  function toggle(id: string, name: string, on: boolean) {
    if (on) {
      letIn = { ...letIn, [id]: { name, canEdit: letIn[id]?.canEdit ?? false } };
    } else {
      const { [id]: _removed, ...rest } = letIn;
      letIn = rest;
    }
  }

  function toggleEdit(id: string, canEdit: boolean) {
    letIn = { ...letIn, [id]: { ...letIn[id], canEdit } };
  }

  function save() {
    saving = true;
    xfetch(path, {
      method: 'PUT',
      body: {
        readRestricted,
        editRestricted,
        people: restricted ? Object.entries(letIn).map(([userId, person]) => ({ userId, canEdit: person.canEdit })) : [],
      },
    })
      .then(() => {
        notifications.success($LL.wikiRestrictionSaved());
        onChange(restricted);
        toggleClose();
      })
      .catch(error =>
        notifications.danger(
          error?.[1]?.status === 403 ? $LL.wikiRestrictionSubscription() : $LL.wikiRestrictionError(),
        ),
      )
      .finally(() => (saving = false));
  }

  onMount(() => {
    Promise.all([xfetch(path).then(res => res.json()), xfetch(peoplePath).then(res => res.json())])
      .then(([result, mentionable]) => {
        people = mentionable.data ?? [];
        const restriction: WikiRestriction = result.data;
        readRestricted = restriction.readRestricted;
        editRestricted = restriction.editRestricted;
        inherited = restriction.inherited;
        letIn = Object.fromEntries(
          restriction.people.map(person => [person.userId, { name: person.name, canEdit: person.canEdit }]),
        );
        loaded = true;
      })
      .catch(() => notifications.danger($LL.wikiRestrictionError()));
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.wikiRestrictions()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="wiki-restriction">
    <h2 class="text-xl font-semibold">{$LL.wikiRestrictions()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiRestrictionsHint()}</p>

    {#if loaded}
      {#if inherited}
        <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="wiki-restriction-inherited">
          {$LL.wikiRestrictionInherited({ title: inherited.title })}
        </p>
      {/if}

      <fieldset class="space-y-2">
        <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiRestrictionRead()}</legend>
        <label class="flex items-center gap-2">
          <input
            type="radio"
            name="wikiRestrictionRead"
            data-testid="wiki-restriction-read-everyone"
            checked={!readRestricted}
            onchange={() => (readRestricted = false)}
          />
          {$LL.wikiRestrictionReadEveryone()}
        </label>
        <label class="flex items-center gap-2">
          <input
            type="radio"
            name="wikiRestrictionRead"
            data-testid="wiki-restriction-read-people"
            checked={readRestricted}
            onchange={() => (readRestricted = true)}
          />
          {$LL.wikiRestrictionReadPeople()}
        </label>
        {#if readRestricted}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiRestrictionShareEnds()}</p>
        {/if}
      </fieldset>

      <fieldset class="space-y-2">
        <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiRestrictionEdit()}</legend>
        <label class="flex items-center gap-2">
          <input
            type="radio"
            name="wikiRestrictionEdit"
            data-testid="wiki-restriction-edit-everyone"
            checked={!editRestricted}
            onchange={() => (editRestricted = false)}
          />
          {$LL.wikiRestrictionEditEveryone()}
        </label>
        <label class="flex items-center gap-2">
          <input
            type="radio"
            name="wikiRestrictionEdit"
            data-testid="wiki-restriction-edit-people"
            checked={editRestricted}
            onchange={() => (editRestricted = true)}
          />
          {$LL.wikiRestrictionEditPeople()}
        </label>
      </fieldset>

      {#if restricted}
        <fieldset class="space-y-2" data-testid="wiki-restriction-people">
          <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiRestrictionPeople()}</legend>
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiRestrictionPeopleHint()}</p>
          {#if everyone.length === 0}
            <p class="text-sm">{$LL.wikiRestrictionNoPeople()}</p>
          {/if}
          <ul class="max-h-60 space-y-1 overflow-y-auto">
            {#each everyone as person (person.id)}
              <li class="flex items-center justify-between gap-2">
                <label class="flex items-center gap-2">
                  <input
                    type="checkbox"
                    aria-label={$LL.wikiRestrictionLetIn({ name: person.name })}
                    checked={person.id in letIn}
                    onchange={event => toggle(person.id, person.name, event.currentTarget.checked)}
                  />
                  {person.name}
                </label>
                {#if person.id in letIn}
                  <label class="flex items-center gap-2 text-sm">
                    <input
                      type="checkbox"
                      aria-label={$LL.wikiRestrictionCanEdit({ name: person.name })}
                      checked={letIn[person.id].canEdit}
                      onchange={event => toggleEdit(person.id, event.currentTarget.checked)}
                    />
                    {$LL.edit()}
                  </label>
                {/if}
              </li>
            {/each}
          </ul>
        </fieldset>
      {/if}

      <div class="flex justify-end gap-2">
        <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
        <SolidButton onClick={save} disabled={saving} testid="wiki-restriction-save">{$LL.save()}</SolidButton>
      </div>
    {/if}
  </div>
</Modal>
