<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { catalogServiceHref } from '../catalog/catalogScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { DiagramLink } from '../../types/diagram';

  interface Props {
    xfetch: ApiClient;
    projectId: string;
    link: DiagramLink | undefined;
    onChange: (link: DiagramLink | undefined) => void;
  }

  let { xfetch, projectId, link, onChange }: Props = $props();

  let kind = $state<DiagramLink['type']>('workItem');
  let search = $state('');
  let results = $state.raw<DiagramLink[]>([]);
  let services = $state.raw<any[] | null>(null);

  const json = (path: string) => xfetch(path).then(res => res.json());
  const loadServices = () =>
    services
      ? Promise.resolve(services)
      : json(`/api/projects/${projectId}/services`).then(result => (services = result.data ?? []));

  let asked = 0;
  function find() {
    const ask = ++asked;
    const words = search.trim();
    const found =
      kind === 'service'
        ? loadServices().then(all =>
            all!
              .filter(s => s.name.toLocaleLowerCase().includes(words.toLocaleLowerCase()))
              .map(s => ({ type: kind, id: s.id, label: s.name })),
          )
        : json(`/api/projects/${projectId}/items?limit=8&search=${encodeURIComponent(words)}`).then(result =>
            (result.data ?? []).map((item: any) => ({ type: kind, id: item.id, label: item.itemKey })),
          );
    found
      // an answer to what is no longer asked is dropped
      .then(list => ask === asked && (results = list.slice(0, 8)))
      .catch(() => (results = []));
  }

  // where the linked thing is, once it can be told
  const href = $derived.by(() => {
    if (!link) return '';
    if (link.type === 'workItem') return `${appRoutes.projects}/${projectId}/items/${link.id}`;
    const service = services?.find(s => s.id === link.id);
    return service ? catalogServiceHref(service) : '';
  });

  $effect(() => {
    if (link?.type === 'service') void loadServices().catch(() => {});
  });

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white p-2 text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<fieldset data-testid="diagram-link">
  <legend class="mb-1 font-semibold">{$LL.diagramLink()}</legend>
  {#if link}
    <div class="flex items-center justify-between gap-2">
      {#if href}
        <a class="truncate text-blue-600 hover:underline dark:text-sky-400" {href} target="_blank" rel="noopener">
          {link.label}
        </a>
      {:else}
        <span class="truncate">{link.label}</span>
      {/if}
      <button type="button" class="text-red-600 hover:underline dark:text-red-400" onclick={() => onChange(undefined)}>
        {$LL.diagramUnlink()}
      </button>
    </div>
  {:else}
    <select
      class="{fieldClass} mb-1"
      aria-label={$LL.diagramLinkKind()}
      bind:value={kind}
      onchange={() => {
        results = [];
        search = '';
      }}
    >
      <option value="workItem">{$LL.diagramLinkWorkItem()}</option>
      <option value="service">{$LL.diagramLinkService()}</option>
    </select>
    <input
      type="search"
      class={fieldClass}
      placeholder={$LL.diagramLinkSearch()}
      aria-label={$LL.diagramLinkSearch()}
      data-testid="diagram-link-search"
      bind:value={search}
      onfocus={find}
      oninput={find}
    />
    <ul class="mt-1 max-h-40 overflow-y-auto">
      {#each results as result (result.id)}
        <li>
          <button
            type="button"
            class="w-full truncate rounded px-2 py-1 text-start hover:bg-gray-100 dark:hover:bg-gray-800"
            data-testid="diagram-link-result"
            onclick={() => {
              onChange(result);
              results = [];
              search = '';
            }}
          >
            {result.label}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</fieldset>
