<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { appRoutes } from '../../config';

  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="receiving-feedback"
  title="Receiving Feedback"
  intro="Hearing it without defending, finding what is useful in it and doing something about it is a skill you can practise."
  featureEnabled={true}
  cta={{
    title: 'Ready to ask for some?',
    text: 'Ask up to ten colleagues at once, and keep what they say between you.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: “your reviews are harsh”', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Receiving feedback well means understanding what someone saw and how it affected them, then choosing what to do. It
      doesn't mean agreeing with everything.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Whenever someone offers it, and before they do. Ask people who see different sides of your work: a teammate, someone
      you support, your lead.
    </p>
    <h3>Asking well</h3>
    <ul>
      <li>Ask about something specific: "How did I run that planning session?"</li>
      <li>Ask for one thing to change: easier to answer than "any feedback?".</li>
      <li>Give people time to think, and a way to answer in writing.</li>
    </ul>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Listen to the end.</strong> Notice the urge to explain, and wait.</li>
      <li>
        <strong>Ask for examples:</strong> "When did you see that?" turns a label into a
        <a href={guidePath('soia-feedback')} class={linkClass}>situation and an observation</a>.
      </li>
      <li><strong>Say it back</strong> to check you understood.</li>
      <li><strong>Thank them.</strong> It took some nerve.</li>
      <li><strong>Decide later</strong> what to act on: what recurs, what matters, what you can change.</li>
      <li><strong>Follow up:</strong> tell them what you will do, and ask again in a while.</li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>You see what you can't see yourself.</strong></li>
      <li><strong>People keep telling you</strong> when it goes well the first time.</li>
      <li><strong>A team learns faster</strong> where its senior people visibly ask.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Separate how it was said from what was said.</li>
      <li>Look for patterns across several people.</li>
      <li>Pick one thing and work on it.</li>
      <li>Say when you have decided not to act, and why.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>Arguing the point.</strong> You may win, and you will not be told again.</li>
      <li>
        <strong>Agreeing and doing nothing.</strong> A warm thank you followed by no change teaches people not to bother.
      </li>
      <li><strong>Trying to fix everything at once.</strong></li>
      <li><strong>Hunting for who said it</strong> when it was given without a name.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>Private feedback</strong>, on <em>My Growth</em>, holds what you received, sent and asked for. Only the
        two of you see it, unless the sender also shares it with who you report to.
      </li>
      <li><em>Ask for feedback</em> from up to ten people, saying what about.</li>
      <li>Received feedback stays closed until you open it, so you can read it when you are ready.</li>
    </ul>
    <p>Private feedback is free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Taylor is told that their code reviews are harsh. They ask for an example, and hear about a comment that said "this
    makes no sense" to a new colleague.
  </p>
  <GuideShot name="receiving_feedback_guide" alt="A list of private feedback received from colleagues">
    Private feedback in Thunderdome.
  </GuideShot>
  <p>
    Taylor meant the code, and can see how it read. They start phrasing doubts as questions, say so to the person, and a
    month later ask whether it has changed.
  </p>
{/snippet}
