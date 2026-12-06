<script lang="ts">
  // provides what the storyboard page does to send stories to a game, for testing the components below it
  import { provideSendToPoker } from './sendToPoker';
  import { provideBoardView } from './boardView.svelte';

  let { send, view, component: Component, componentProps = {} }: any = $props();

  provideSendToPoker(() => send);
  provideBoardView(view);
</script>

<Component {...componentProps} />
