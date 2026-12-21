<script lang="ts">
  import { previewSources } from '../landing/previews';
  import { guidePath } from './guides';
  import type { Guide } from './guides';

  interface Props {
    guides: Guide[];
  }

  let { guides }: Props = $props();
</script>

<ul class="mt-4 grid gap-4 sm:grid-cols-2">
  {#each guides as guide (guide.slug)}
    {@const picture = previewSources(guide.picture)}
    <li>
      <a
        href={guidePath(guide.slug)}
        class="block h-full rounded-2xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden shadow-sm transition hover:border-indigo-300 hover:shadow-md dark:hover:border-indigo-500"
      >
        <img class="aspect-video w-full object-cover object-left-top dark:hidden" src={picture.light} alt="" />
        <img class="aspect-video w-full object-cover object-left-top hidden dark:block" src={picture.dark} alt="" />
        <span class="block px-5 pt-4 text-2xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
          {guide.title}
        </span>
        <span class="mt-2 block px-5 pb-5 text-gray-600 dark:text-gray-400">{guide.summary}</span>
      </a>
    </li>
  {/each}
</ul>
