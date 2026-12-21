<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClasses = 'text-indigo-600 dark:text-indigo-400 hover:underline';
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="backlog-refinement"
  title="Backlog Refinement"
  intro="Before a team can estimate or plan a story, it has to be small enough to finish and clear enough to agree on."
  {featureEnabled}
  cta={{
    title: 'Ready to tidy your backlog?',
    text: 'Split, clarify and estimate your work where you will plan it.',
    label: 'Keep a backlog with Projects',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: one big story becomes three', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Refinement, once often called grooming, is the ongoing work of getting backlog items ready: explaining them,
      splitting the big ones, writing down how you will know they work, estimating them and putting them in order. In
      Scrum it is an activity rather than one of the events.
    </p>
    <h3>Definition of Ready and INVEST</h3>
    <p>
      A <strong>Definition of Ready</strong> is a team's short checklist for an item about to be planned. Bill Wake's
      <strong>INVEST</strong> is a useful test of a user story:
    </p>
    <ul>
      <li><strong>Independent</strong> of other stories, as far as it can be.</li>
      <li><strong>Negotiable:</strong> it describes a need, and leaves room for how.</li>
      <li><strong>Valuable</strong> to a user or customer.</li>
      <li><strong>Estimable:</strong> understood well enough to size.</li>
      <li><strong>Small:</strong> finished well within a sprint.</li>
      <li><strong>Testable:</strong> you can tell whether it works.</li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Refine a little and often. A common rhythm is one or two sessions a week of 45 to 60 minutes. Many teams keep it
      within about a tenth of their time.
    </p>
    <p>
      The product owner and the people who will build and test the work attend. Bring a designer or a specialist when an
      item needs one. Three people with different views, sometimes called the "three amigos", can prepare a hard item
      before the whole team sees it.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Pick the items</strong> near the top of the backlog, enough for a sprint or two.</li>
      <li><strong>Say who needs it and why.</strong> Agree the outcome before the solution.</li>
      <li><strong>Split</strong> whatever is too big to finish in a few days.</li>
      <li><strong>Write acceptance criteria</strong> for each piece.</li>
      <li><strong>Note questions and dependencies</strong>, and give each question an owner.</li>
      <li><strong>Estimate and reorder.</strong></li>
    </ol>
    <h3>Splitting stories</h3>
    <p>
      Split so that each piece still does something a user would notice. Splitting by layer, database then interface,
      leaves nothing usable until the last piece. Better cuts are:
    </p>
    <ul>
      <li>by step in the user's journey,</li>
      <li>by rule or case: one payment method now, others later,</li>
      <li>the simple path first, errors and edge cases after,</li>
      <li>or a time-boxed investigation, a <strong>spike</strong>, when too little is known to split at all.</li>
    </ul>
    <h3>Writing acceptance criteria</h3>
    <p>
      Criteria are the checks that tell you the story works. Keep them about behaviour, not implementation. The
      Given / When / Then form helps: "Given a saved card, when the customer checks out, then the card is offered first."
    </p>
    <h3>Where Planning Poker and Story Mapping fit</h3>
    <p>
      <a href={guidePath('story-mapping')} class={linkClasses}>Story Mapping</a> comes first, laying out the whole journey
      so you can see what is missing and slice a release. Refinement makes the next slice ready.
      <a href={guidePath('planning-poker')} class={linkClasses}>Planning Poker</a> then sizes it, and a wide spread of
      votes is a sign the item needs more refining.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Planning gets shorter</strong>, because the questions have been answered.</li>
      <li><strong>Fewer surprises mid-sprint</strong>, as gaps are found before work starts.</li>
      <li><strong>Small stories finish</strong>, and give feedback sooner.</li>
      <li><strong>Knowledge spreads</strong> across the team instead of sitting with whoever wrote the ticket.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Send the items round beforehand so people can think.</li>
      <li>Time-box each item. Park it with an owner if it stalls.</li>
      <li>Keep detail in step with distance: the next items precise, later ones rough.</li>
      <li>Record decisions on the item itself, not only in people's heads.</li>
      <li>Delete or archive what you will never do.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Refining too far ahead.</strong> Detail written months early goes stale, and is work thrown away when
        priorities change.
      </li>
      <li>
        <strong>One person doing it alone.</strong> A product owner or lead who writes everything hands over assumptions
        nobody has questioned.
      </li>
      <li><strong>Designing the whole solution</strong> in the session instead of agreeing what is needed.</li>
      <li><strong>Splitting into technical tasks</strong> that deliver nothing on their own.</li>
      <li><strong>Treating ready as a contract.</strong> Questions during the sprint are normal.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>Refinement happens on a <strong>Project's</strong> work items and backlog.</p>
    <ol>
      <li>
        <strong>Split large work</strong> into stories under an epic, each with its own description. A story's sub-tasks
        hold the steps of doing it.
      </li>
      <li>
        <strong>Add acceptance criteria</strong>, with Given / When / Then if you like, and tick them off as they are
        met.
      </li>
      <li>
        <strong>Write a definition of ready.</strong> Project admins set it per item type, and can have it warn or block
        when an item that doesn't meet it is planned into a sprint.
      </li>
      {#if AppConfig.FeaturePoker}
        <li>
          <strong>Estimate with Planning Poker.</strong> <em>Create Planning Poker game</em> takes items and their
          criteria into a game, and the final points are saved back on them.
        </li>
      {/if}
      {#if AppConfig.FeatureStoryboard}
        <li>
          <strong>Start from a story map.</strong> A story on a storyboard can be made into a work item with
          <em>Create work item</em>.
        </li>
      {/if}
      <li><strong>Order the backlog</strong> by dragging, ready for Sprint Planning.</li>
    </ol>
    <p>
      Work items, acceptance criteria and definitions of ready are free. Item templates, which start a new item with its
      criteria in place, {planNote ? `are an extra${planNote}` : 'are included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    "As a returning customer I want my card remembered" is too big to estimate with confidence. The team splits it into
    saving a card at checkout, paying with the saved card and removing it.
  </p>
  <GuideShot
    name="backlog_refinement_guide"
    alt="A story with its description and acceptance criteria written as Given, When and Then"
  >
    One of the three stories, with its acceptance criteria, in Thunderdome.
  </GuideShot>
  <p>
    Writing the criteria raises a question nobody had asked: what happens when the saved card has expired? The product
    owner decides it isn't offered, the team writes that down as a criterion, and only then estimates.
  </p>
{/snippet}
