<script lang="ts">
  import { previewSources } from '../landing/previews';

  // opens a guide's picture at its own size, in the theme on screen
  let { name }: { name: string } = $props();

  const sources = $derived(previewSources(name));
  const classes = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<a href={sources.light} target="_blank" class="{classes} dark:hidden">View full size</a>
<a href={sources.dark} target="_blank" class="{classes} hidden dark:inline">View full size</a>
