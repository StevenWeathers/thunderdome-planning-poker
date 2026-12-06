<script lang="ts">
  // provides the view that the storyboard page does, for testing the components below it
  import { provideBoardView } from './boardView.svelte';

  let { view, component: Component, componentProps = {} }: any = $props();

  provideBoardView(view);
</script>

<Component {...componentProps} />
