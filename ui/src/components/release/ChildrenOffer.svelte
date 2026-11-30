<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    question: string;
    /** leaves those under the item as they are */
    onOnly: () => void;
    onInclude: () => void;
    toggleClose: () => void;
  }

  let { question, onOnly, onInclude, toggleClose }: Props = $props();
</script>

<Modal closeModal={toggleClose} ariaLabel={question} widthClasses="md:w-1/2">
  <p class="mb-4 text-lg text-gray-800 dark:text-gray-200">{question}</p>
  <div class="flex flex-wrap justify-end gap-2">
    <HollowButton onClick={onOnly} testid="release-only">{$LL.releaseChildrenNo()}</HollowButton>
    <SolidButton onClick={onInclude} testid="release-include">{$LL.releaseChildrenYes()}</SolidButton>
  </div>
</Modal>
