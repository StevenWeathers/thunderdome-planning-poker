<script lang="ts">
  // provides the workshop that the storyboard page does, for testing the components below it
  import { untrack } from 'svelte';
  import { provideWorkshop } from './workshop.svelte';

  let { workshop, component: Component, componentProps = {} }: any = $props();

  // the same for the life of the harness
  provideWorkshop(untrack(() => workshop));
</script>

<Component {...componentProps} />
