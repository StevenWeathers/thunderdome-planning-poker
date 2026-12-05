<script lang="ts">
  import BrowserMock from '../global/BrowserMock.svelte';
  import { previewSources, type Shot } from './previews';

  interface Props extends Shot {
    // load straight away, for a picture seen without scrolling
    eager?: boolean;
  }

  let { name, alt, eager = false }: Props = $props();

  const sources = $derived(previewSources(name));
  const loading = $derived(eager ? 'eager' : 'lazy');
</script>

<BrowserMock class="border-gray-300 dark:border-gray-700 bg-white dark:bg-gray-900 overflow-hidden">
  <img class="w-full rounded-b-lg dark:hidden" src={sources.light} {alt} {loading} />
  <img class="w-full rounded-b-lg hidden dark:block" src={sources.dark} {alt} {loading} />
</BrowserMock>
