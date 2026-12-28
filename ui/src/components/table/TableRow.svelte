<script lang="ts">
  interface Props {
    itemIndex?: number;
    children?: import('svelte').Snippet;
    testid?: string;
    class?: string;
    onclick?: (e: MouseEvent) => void;
  }

  let { itemIndex = 0, children, testid, class: className = '', onclick }: Props = $props();
</script>

<tr
  data-testid={testid}
  {onclick}
  class="border-b dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-700 {className}"
>
  {@render children?.()}
</tr>
