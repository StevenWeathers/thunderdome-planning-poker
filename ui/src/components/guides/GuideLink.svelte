<script lang="ts">
  import { guidePath } from './guides';

  // the way from a signed in page to the guide about it, the label is translated by the page
  interface Props {
    slug: string;
    label: string;
  }

  let { slug, label }: Props = $props();
</script>

<p class="mt-8 text-center">
  <a href={guidePath(slug)} class="text-indigo-600 dark:text-indigo-400 hover:underline">{label}</a>
</p>
