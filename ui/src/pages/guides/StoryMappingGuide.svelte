<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import StoryMapExample from '../../components/guides/StoryMapExample.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureStoryboard;
  // self-hosted instances without subscriptions include everything
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';
</script>

<GuideLayout
  slug="story-mapping"
  title="Story Mapping"
  intro="A flat backlog tells you what to build next. A story map also tells you who it is for, where it fits in their day, and what is still missing."
  {featureEnabled}
  cta={{
    title: 'Ready to map your product?',
    text: 'Start with the journey your users take, and fill in the rest together.',
    label: 'Start a story map',
    href: appRoutes.storyboards,
  }}
  example={{ title: 'A worked example: online store checkout', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Story Mapping, popularized by
      <a
        href="https://jpattonassociates.com/story-mapping/"
        class="text-indigo-600 dark:text-indigo-400 hover:underline"
        target="_blank"
        rel="noopener noreferrer">Jeff Patton</a
      >, arranges user stories on two axes instead of in one long list. Across
      the top, left to right, is what people do with your product, in roughly the order they do it. Down from each of
      those are the stories that would let them do it, with the most essential at the top.
    </p>
    <h3>Activities, steps and stories</h3>
    <ul>
      <li>
        <strong>User activities</strong> are the big things someone sets out to do, such as finding a product or checking
        out.
      </li>
      <li>
        <strong>Steps</strong> (often called user tasks) break an activity into what a person does along the way, such as
        searching and then viewing a product.
      </li>
      <li><strong>Stories</strong> are the things you could build to support a step, small and large.</li>
    </ul>
    <p>
      Activities and steps together are the <strong>backbone</strong>. Reading only the backbone should tell the whole
      story of the product. Everything below it is detail that you can add, drop or postpone.
    </p>
    <h3>Personas and the journey</h3>
    <p>
      A <strong>persona</strong> is a short description of a kind of user: what they are trying to do and what gets in
      their way. A map follows a persona's <strong>journey</strong>. A first-time shopper and a warehouse clerk use the
      same store very differently, so say whose journey each part of the map describes. Noting how that person feels at
      each step, and where it hurts, shows where effort will matter most.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>Story Mapping earns its time when:</p>
    <ul>
      <li>you are starting a product or a large feature and need a shared picture of it,</li>
      <li>a long backlog has lost the thread, and nobody can say what the next release is for,</li>
      <li>you have to decide what the smallest useful first release is, or</li>
      <li>several teams build parts of one journey and need to see where the parts meet.</li>
    </ul>
    <p>It is rarely worth it for a bug fix or a small change to something that already works.</p>
    <p>
      Invite the people who know the users and the people who will build the thing: product, design, development and
      testing, plus support or sales when they hear from customers. Five to eight people keep a conversation going. Name
      one facilitator, who keeps time and keeps the group talking about users rather than solutions.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li>
        <strong>Frame the problem.</strong> In a few sentences, write down what you are trying to change, for whom, and
        how you will know it worked. Keep it in sight.
      </li>
      <li>
        <strong>Pick the personas.</strong> Choose the one or two whose journey matters most for that outcome. Map them
        first.
      </li>
      <li>
        <strong>Tell the story.</strong> Have someone walk through the persona's journey from start to finish. Write each
        activity and step as it is mentioned and lay them out left to right. Don't discuss solutions yet.
      </li>
      <li>
        <strong>Walk the backbone.</strong> Read it back aloud, left to right. Gaps, steps in the wrong order and
        differences in understanding show up here, while they are cheap to fix.
      </li>
      <li>
        <strong>Add stories under each step.</strong> Now collect ideas. Writing silently first gets more out of a group
        than the loudest voice would. Include what happens when things go wrong.
      </li>
      <li>
        <strong>Order each column.</strong> Put the stories a person can't do without at the top, and the nice ones
        lower.
      </li>
      <li>
        <strong>Slice releases.</strong> Draw lines across the whole map. See below.
      </li>
      <li>
        <strong>Note the open questions.</strong> Record risks, assumptions and dependencies on the stories they belong
        to, and give the important ones an owner.
      </li>
    </ol>
    <h3>Slicing releases and finding the smallest useful one</h3>
    <p>
      A release is a horizontal slice of the map. A good first slice reaches across the whole journey, thinly: someone
      can get from the first activity to the last, even if every step is plain. It is better than a slice that makes one
      activity excellent and leaves the next one impossible.
    </p>
    <p>
      To find it, give the slice a goal in one sentence, then go column by column and ask, "Can the person still reach
      that goal without this story?" If they can, move it down. What is left is your smallest useful release. Estimate it
      only then: there is no point sizing stories you have already decided to postpone.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li>
        <strong>One shared picture.</strong> People discover they meant different things before anything is built.
      </li>
      <li><strong>Gaps show.</strong> A missing step is easy to see in a journey and nearly invisible in a list.</li>
      <li><strong>Priorities have context.</strong> A story is weighed against the others that serve the same step.</li>
      <li>
        <strong>Releases that work.</strong> Slicing across the journey gives you something people can use early, and
        feedback while you can still act on it.
      </li>
      <li><strong>A better conversation about scope.</strong> Moving a story down a slice is easier than saying no.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Start every story with the user in mind: who does this, and why?</li>
      <li>Go wide before going deep. Finish the backbone before detailing any one part of it.</li>
      <li>Keep activities and steps as verbs ("Pay", "Track delivery"), not names of screens or systems.</li>
      <li>Time-box the workshop. Two focused hours beat a whole day, and you can meet again.</li>
      <li>Bring evidence where you have it: interviews, support requests and usage data.</li>
      <li>Revisit the map at each release. Mark what shipped, and re-slice what is left with what you learned.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>A flat backlog dressed as a map.</strong> Columns named after components ("API", "Database") or teams
        lose the journey. If the top row doesn't read as something a user does, it is a list in columns.
      </li>
      <li>
        <strong>Too much detail early.</strong> Writing acceptance criteria for stories three releases away spends the
        workshop on things that will change. Detail the next slice only.
      </li>
      <li>
        <strong>Letting the map go stale.</strong> A map made once and then copied into a tracker is a photograph. Keep
        one place up to date, or the team goes back to working from the list.
      </li>
      <li>
        <strong>Only the happy path.</strong> Declined cards, empty searches and forgotten passwords are part of the
        journey.
      </li>
      <li><strong>Mapping for users who aren't in the room in any form.</strong> Guesses deserve to be marked as such.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>
      In Thunderdome a map is a <strong>storyboard</strong>. Its goals hold columns, and its columns hold stories. Use a
      goal for a journey, a column for each step along it, activities to group the steps, and releases for your slices.
    </p>
    <ol>
      <li>
        <strong>Create a storyboard.</strong> The <em>Start from</em> list offers built-in templates, including
        <em>Story map</em> (columns across the top to rename to your steps) and <em>User journey</em>. Share its link with the people you invited.
      </li>
      <li>
        <strong>Add personas.</strong> Open <em>Storyboard Settings → Personas</em>, then tag the columns each persona
        takes from the column’s menu.
      </li>
      <li>
        <strong>Build the backbone.</strong> Choose <em>Add Goal</em>, add a column for each step, and add stories below.
        Everyone sees changes as they happen. Group neighbouring steps under an <em>activity</em> from a column’s
        <em>Edit</em> menu, so the top row reads as the backbone. A facilitator can turn on journey rows in
        <em>Storyboard Settings → Journey and templates</em> to record the step, emotion, pain point and opportunity of
        each column.
      </li>
      <li>
        <strong>Run the workshop.</strong> A facilitator opens <em>Storyboard Settings → Workshop</em> for a countdown
        timer, a brainstorm that hides new stories until they are revealed, dot voting and a shared view.
      </li>
      <li>
        <strong>Slice.</strong> Add releases in <em>Storyboard Settings → Manage releases</em>, then turn on
        <em>Release swimlanes</em> in the <em>Goals</em> view. Each goal's columns split into a row for each release and
        one for unscheduled stories, so you can drag stories into a slice and read it across the map. The
        <em>Releases</em> view lists each release with its points and progress.
      </li>
      <li>
        <strong>Estimate and keep it current.</strong> A facilitator can send stories to Planning Poker, where that is
        turned on, and the final points come back to the cards. Mark stories done as you ship.
      </li>
    </ol>
    <p>
      A facilitator can also import stories from CSV, JSON or XML, and the map exports as data, a picture or a PDF.
    </p>
    <p>
      Mapping and the built-in templates are free. Your team's or organization's own storyboard, persona and color legend
      templates{paidNote}, file attachments on stories{paidNote} (where the server has them turned on) and creating Jira
      issues from stories{paidNote} are extras.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A small shop wants to sell online. The persona is Sam, a returning customer of the physical shop who is ordering on a
    phone. The outcome: "Sam can buy a product and know it is coming."
  </p>
  <StoryMapExample />
  <p>
    <strong>Release 1</strong> goes all the way across. Search is basic, the cart is plain and there is no tracking page,
    yet Sam can find something, pay for it and get a receipt. Nothing under <em>Track delivery</em> is needed for that,
    so its cell in that row is empty.
  </p>
  <p>
    <strong>Release 2</strong> has a different goal, making a second purchase easy, so saved addresses and order history
    come in. Everything else waits in <strong>Later</strong> until real orders say which of it matters.
  </p>
{/snippet}
