<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="soia-feedback"
  title="SOIA Feedback"
  intro="Situation, Observation, Impact, Action: four short steps that turn an opinion about a person into something they can use."
  featureEnabled={true}
  cta={{
    title: 'Ready to give some feedback?',
    text: 'Send a note to a colleague, or build a review from the SOIA questions.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: the demo that ran over', content: example }}
>
  {#snippet whatItIs()}
    <ul>
      <li><strong>Situation:</strong> when and where it happened.</li>
      <li><strong>Observation:</strong> what you saw or heard.</li>
      <li><strong>Impact:</strong> what effect it had.</li>
      <li><strong>Action:</strong> what should happen next, whether to keep doing it or to do something else.</li>
    </ul>
    <h3>Good and poor</h3>
    <ul>
      <li><strong>Poor:</strong> "You're careless with releases."</li>
      <li>
        <strong>Good:</strong> "Thursday's release (situation) went out without the migration note (observation), so
        support spent an hour finding the cause (impact). Could the note go on the release checklist (action)?"
      </li>
    </ul>
    <h3>Observation and judgement</h3>
    <p>
      An observation is something a camera could have recorded: "you joined ten minutes late". A judgement is what you
      made of it: "you don't care about the meeting". The first can be discussed; the second invites a defense.
    </p>
    <h3>SOIA and SBI</h3>
    <p>
      SBI stands for Situation, Behavior, Impact. It is close to SOIA without the last step. SBI suits simply saying what
      you saw and its effect; SOIA also asks what happens now.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Use it soon after something worth keeping or changing, one person to another. Praise works the same way, and tells
      someone exactly what to do again. It also structures written peer and manager reviews.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Check your aim:</strong> to help, not to vent.</li>
      <li><strong>Pick a moment</strong>, privately if it is about change.</li>
      <li><strong>Say the situation and what you observed</strong>, without adjectives about the person.</li>
      <li><strong>Say the impact</strong> on you, the team or the customer.</li>
      <li><strong>Agree an action</strong>, asking for their view first.</li>
    </ol>
    <h3>Receiving it</h3>
    <p>
      Listen to the end, ask about anything unclear and thank the person. You can decide later what to do. See
      <a href={guidePath('receiving-feedback')} class={linkClass}>Receiving Feedback</a>.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>It is harder to dispute</strong> than a label.</li>
      <li><strong>It is easier to say</strong>, because there is an order to follow.</li>
      <li><strong>It leads somewhere</strong>, thanks to the action.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep it to one thing at a time.</li>
      <li>Give much of it as praise.</li>
      <li>Write it down first when it is hard to say.</li>
      <li>Follow up, and say when you see the change.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>Saving it up.</strong> Six months later the situation is forgotten and the list feels like an ambush.</li>
      <li><strong>Vague praise.</strong> "Great job" doesn't say what to repeat.</li>
      <li>
        <strong>The feedback sandwich.</strong> Wrapping a problem between compliments hides it and cheapens the praise.
      </li>
      <li><strong>Feedback without a next step</strong>, which leaves a complaint behind.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>SOIA</strong> is one of the starter templates under <em>Review templates</em>, with a question for each
        step. SBI is another.
      </li>
      <li>
        <a href={guidePath('peer-feedback')} class={linkClass}>Private feedback</a> sends a named note to a colleague at
        any time. Follow the four steps in the message.
      </li>
    </ul>
    <p>
      Starters and private feedback are free. Saving review templates of your own {planNote
        ? `is an extra${planNote}`
        : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Riley wants to tell Sam about the sprint demo: "In Tuesday's demo, you answered questions for twenty minutes, and the
    last two items weren't shown. Their authors were disappointed. Next time, could we park long questions for after?"
  </p>
  <GuideShot name="soia_guide" alt="The SOIA review template with a question for each of its four steps">
    The SOIA starter template in Thunderdome.
  </GuideShot>
  <p>
    Sam hadn't noticed the time and suggests a visible timer as well. Nothing about Sam's character came up, so there was
    nothing to defend.
  </p>
{/snippet}
