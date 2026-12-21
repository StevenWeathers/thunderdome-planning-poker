<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="scrum"
  title="Scrum"
  intro="A small team works in short, fixed length sprints, and ends each with something usable and a better idea of what to do next."
  {featureEnabled}
  cta={{
    title: 'Ready to run your first sprint?',
    text: 'Keep the backlog, the sprints and the board in one place.',
    label: 'Start a Scrum project',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a two week sprint', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Scrum is a lightweight framework for building something complex a slice at a time. Work is done in
      <strong>sprints</strong> of one month or less, one straight after another. It is defined in
      <a href="https://scrumguides.org" class={linkClass} target="_blank" rel="noopener noreferrer">The Scrum Guide</a>
      by Ken Schwaber and Jeff Sutherland, which this page summarizes in its own words.
    </p>
    <h3>Three accountabilities</h3>
    <ul>
      <li>
        <strong>Product Owner:</strong> one person who decides what is most valuable to work on next, and keeps the
        product backlog in that order.
      </li>
      <li>
        <strong>Scrum Master:</strong> helps the team and the organization use Scrum well, and works to remove what gets
        in the way. It is a service to the team, not authority over it.
      </li>
      <li>
        <strong>Developers:</strong> everyone who does the work of making each increment, whatever their job title. They
        plan the sprint's work and own its quality.
      </li>
    </ul>
    <h3>Three artifacts, each with a commitment</h3>
    <ul>
      <li>
        <strong>Product Backlog</strong>, the ordered list of what might be done. Its commitment is the
        <strong>Product Goal</strong>: what the product is heading towards next.
      </li>
      <li>
        <strong>Sprint Backlog</strong>, the work chosen for this sprint and the plan for it. Its commitment is the
        <strong>Sprint Goal</strong>: why the sprint is worth doing.
      </li>
      <li>
        <strong>Increment</strong>, the usable result so far. Its commitment is the
        <strong>Definition of Done</strong>: what has to be true before work counts.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Scrum suits work where you learn as you go: requirements move, the solution isn't obvious, and it is worth putting
      something in front of people every few weeks. It fits less well where requests arrive all day and can't wait for a
      sprint, such as support, where <a href={guidePath('kanban')} class={linkClass}>Kanban</a> is often easier.
    </p>
    <p>
      A Scrum team is one Product Owner, one Scrum Master and the developers, usually ten people or fewer, with all the
      skills needed to finish work without waiting on another team. Stakeholders join the Sprint Review.
    </p>
  {/snippet}

  {#snippet process()}
    <p>The sprint holds the other events. The longest times below are for a one month sprint.</p>
    <ol>
      <li>
        <strong><a href={guidePath('sprint-planning')} class={linkClass}>Sprint Planning</a></strong> (up to eight hours):
        agree the Sprint Goal, choose the work and plan how to start.
      </li>
      <li>
        <strong><a href={guidePath('daily-standup')} class={linkClass}>Daily Scrum</a></strong> (15 minutes): the developers
        check progress towards the goal and adjust the day's plan.
      </li>
      <li>
        <strong><a href={guidePath('sprint-review')} class={linkClass}>Sprint Review</a></strong> (up to four hours): look
        at the increment with stakeholders and decide what to do about it.
      </li>
      <li>
        <strong><a href={guidePath('retrospectives')} class={linkClass}>Sprint Retrospective</a></strong> (up to three
        hours): improve how the team works.
      </li>
    </ol>
    <p>
      Alongside these, the team keeps the backlog ready by
      <a href={guidePath('backlog-refinement')} class={linkClass}>refining it</a>. That is ongoing work and not one of
      Scrum's events. Estimating with <a href={guidePath('planning-poker')} class={linkClass}>Planning Poker</a> and
      writing story points are common too, and Scrum asks for neither.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Feedback comes early</strong>, while changing direction is still cheap.</li>
      <li><strong>Risk is bounded.</strong> A wrong turn costs one sprint at most.</li>
      <li><strong>Problems show.</strong> Short cycles make slow handoffs and unfinished work hard to hide.</li>
      <li><strong>Focus is protected.</strong> The Sprint Goal gives a reason to say "not this sprint".</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Write a Sprint Goal that says what will be different, not a list of tickets.</li>
      <li>Hold a Definition of Done that includes testing and whatever else release needs.</li>
      <li>Keep sprints the same length, so the team learns what fits.</li>
      <li>Change the plan during a sprint as you learn, while keeping the goal.</li>
      <li>Show working software, or the real thing whatever it is, at the review.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Ceremonies without the goals.</strong> Every meeting is held, yet nobody can say what the sprint or the
        product is for, so there is nothing to inspect or adapt against.
      </li>
      <li>
        <strong>The Scrum Master as manager.</strong> Assigning tasks and collecting status turns the team's own events
        into reports, and it stops deciding for itself.
      </li>
      <li><strong>"Done" that isn't.</strong> Testing left for later becomes a pile nobody planned for.</li>
      <li>
        <strong>A Product Owner who can't say no.</strong> A backlog ordered by whoever asked last has no direction.
      </li>
      <li><strong>Small waterfalls.</strong> Design one sprint, build the next, test a third, and feedback comes late.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>A <strong>Project</strong> holds a Scrum team's backlog, sprints and board.</p>
    <ol>
      <li>
        <strong>Create a project</strong> and pick <em>Scrum</em>, which starts with every feature on.
      </li>
      <li>
        <strong>Order the backlog</strong> on the <em>Backlog</em> page, create a sprint with its goal and drag work into
        it.
      </li>
      <li>
        <strong>Write a Definition of Done</strong> in the project's settings, and choose whether moving an unfinished item
        to done warns or is blocked.
      </li>
      <li><strong>Start the sprint</strong> and work from the board, which shows its goal and days left.</li>
      <li>
        <strong>Complete it.</strong> Unfinished work goes to another sprint, back to the backlog, or is dropped, and the
        sprint keeps what was committed and what was completed.
      </li>
    </ol>
    {#if AppConfig.FeaturePoker || AppConfig.FeatureRetro}
      <p>
        {#if AppConfig.FeaturePoker}Estimates from a Planning Poker game are saved back on the work items.{/if}
        {#if AppConfig.FeatureRetro}Retrospectives keep their action items in view until they are done.{/if}
      </p>
    {/if}
    <p>
      Projects, sprints, reports and definitions of done are free. Recording time off and holidays for sprint capacity
      {planNote ? `is an extra${planNote}` : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team of five builds an online store. Its Product Goal is "shoppers can buy again without starting over". For this
    sprint the Sprint Goal is "a returning customer can pay with a saved card".
  </p>
  <GuideShot name="scrum_guide" alt="A board showing a sprint's goal and its work spread over to do, in progress and done">
    The sprint on its board in Thunderdome.
  </GuideShot>
  <p>
    Midway, saving cards turns out to need an extra security check. The developers agree with the Product Owner to leave
    removing a card for later. The plan changed and the goal didn't, which is what the goal is for.
  </p>
{/snippet}
