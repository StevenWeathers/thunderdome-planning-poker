<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="daily-standup"
  title="Daily Standup"
  intro="A few minutes each day for a team to check how close it is to its goal, and to change the plan while changing it is still cheap."
  featureEnabled={true}
  cta={{
    title: 'Ready to run a better standup?',
    text: 'Start with your team, live or at whatever hour suits each person.',
    label: 'See the daily standup in Thunderdome',
    href: appRoutes.dailyStandup,
  }}
  example={{ title: 'A worked example: a blocker that is two days old', content: example }}
>
  {#snippet whatItIs()}
    <p>
      The daily standup, called the Daily Scrum in Scrum, is a short meeting in which the people doing the work
      coordinate the next day of it. It is named after the habit of standing, which keeps it short.
    </p>
    <p>
      Its purpose is <strong>coordination towards the sprint goal</strong>, not reporting status. The question behind it
      is "what do we need to do differently today to still get there?" If nothing anyone says could change what someone
      else does, it has turned into a report.
    </p>
    <h3>Three questions, or walk the board</h3>
    <ul>
      <li>
        <strong>Three questions.</strong> Each person says what they did yesterday, what they will do today and what is
        in their way. It is easy to learn and makes sure everyone speaks, but it centres on people, and invites a
        recital of activity. The 2020 Scrum Guide no longer prescribes it.
      </li>
      <li>
        <strong>Walking the board.</strong> The team goes through the work instead, starting with what is closest to done,
        and asks what each item needs to move. Stuck and forgotten work shows up sooner, though someone with nothing on
        the board may not get a word in.
      </li>
    </ul>
    <p>
      Many teams mix the two: walk the board, then ask whether anyone has something the board doesn't show.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Hold it every working day, at the same time, for no more than 15 minutes. It belongs to the people building the
      work. A product owner or Scrum Master may take part, and others may listen, but it isn't run for them.
    </p>
    <p>
      It is worth less when one person's work never touches another's. A team like that may only need a shared list of
      blockers.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Start with the goal.</strong> Say what the sprint, or this week, is meant to achieve.</li>
      <li><strong>Go through the work or the people</strong>, finishing what is nearly done before starting more.</li>
      <li>
        <strong>Raise blockers.</strong> Say what is stopping you, not only that something is, and who you think can help.
      </li>
      <li><strong>Name a helper</strong> for each blocker before moving on. Solving it comes afterwards.</li>
      <li>
        <strong>Park everything else.</strong> A topic that needs more than a sentence goes on a
        <strong>parking lot</strong>, a list taken up after the standup by only the people it concerns.
      </li>
      <li><strong>End on time</strong>, then hold the conversations that were parked.</li>
    </ol>
    <h3>Live or asynchronous</h3>
    <p>
      <strong>Live</strong> suits a team that shares most of its working day and often needs to untangle something
      together. <strong>Asynchronous</strong> means each person writes their update when their day starts, and reads the
      others' and replies.
    </p>
    <p>
      Across time zones, look at the overlap. With a couple of shared hours, a short live standup in the overlap can
      work. With little or none, any live time costs someone their evening, so write it instead and keep a weekly call
      for talking. Written updates only work if people read them and blockers get an answer the same day.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Problems surface in a day</strong> rather than at the end of the sprint.</li>
      <li><strong>The plan adapts.</strong> The team can swap, pair or drop work to protect the goal.</li>
      <li><strong>It saves other meetings</strong>, because people learn who to talk to.</li>
      <li><strong>Nobody stays stuck quietly</strong>, including the newest person.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep the sprint goal in view.</li>
      <li>Let the team run it, and take turns leading.</li>
      <li>Talk about work that is stuck or ageing, not only what moved.</li>
      <li>Be specific about blockers: what, since when, and who could unblock it.</li>
      <li>Follow up on parked topics the same day, or decide to drop them.</li>
      <li>Ask now and then whether the format still helps.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Reporting to a manager.</strong> When people address one person, they list activity to look busy and hide
        trouble. The manager can stay quiet, stay away, or read the notes.
      </li>
      <li>
        <strong>Solving problems during the standup.</strong> Two people debugging while six wait. Park it and carry on.
      </li>
      <li>
        <strong>Running long.</strong> Long updates and side talk are the usual causes. Time each turn if it helps.
      </li>
      <li><strong>Saving blockers for the meeting.</strong> Ask for help when you are stuck, not the next morning.</li>
      <li><strong>Writing updates nobody reads.</strong> An asynchronous standup needs replies to stay alive.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>
      In Thunderdome a standup update is a <strong>check-in</strong> on your team's page. It works asynchronously, and can
      also run a live standup.
    </p>
    <ol>
      <li>
        <strong>Check in.</strong> Write what you did yesterday, what you'll do today, any blockers and anything to
        discuss, and whether you met your goals.{AppConfig.FeatureProject
          ? ' You can name the work items each part is about.'
          : ''} A team admin can turn on a daily reminder.
      </li>
      <li>
        <strong>Read and reply.</strong> Filter to the check-ins with blockers or things to discuss, comment on them, or
        choose <em>I can help</em> on a blocker.
      </li>
      <li>
        <strong>Meet live if you want to.</strong> <em>Start stand-up</em> takes everyone through the day's check-ins one
        person at a time, those with blockers or discussion topics first, with an optional timer.
      </li>
      <li>
        <strong>Use the parking lot</strong> for what mustn't be forgotten. Topics have a severity and an owner, and stay
        until they are resolved or dropped.
      </li>
    </ol>
    {#if AppConfig.FeatureProject}
      <p>
        To walk the board instead, open the project's board and filter to blocked or flagged work. The check-in page also
        summarizes the team's active sprint and the items that need attention.
      </p>
    {/if}
    <p>
      Check-ins, the guided stand-up and the parking lot are free.{AppConfig.FeatureProject && planNote
        ? ` Recording time off and holidays, so people who are away show as out, is an extra${planNote}.`
        : ''}
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team of six is two days from the end of a sprint whose goal is "returning customers can pay with a saved card".
    Sam's check-in says the payment provider's test account still rejects every card, as it did yesterday.
  </p>
  <GuideShot
    name="daily_standup_guide"
    alt="A team's check-ins for the day, showing what each person did, plans to do and is blocked by"
  >
    The team's check-ins in Thunderdome.
  </GuideShot>
  <p>
    Nobody debugs it in the meeting. Jordan, who knows the provider's support team, offers to help, and the two of them
    talk straight afterwards. Whether to release without saved cards if it isn't fixed tomorrow is a bigger question, so
    it goes to the parking lot, owned by the product owner.
  </p>
{/snippet}
