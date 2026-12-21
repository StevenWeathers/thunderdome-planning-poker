<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import RetrospectiveExample from '../../components/guides/RetrospectiveExample.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureRetro;
  // self-hosted instances without subscriptions include everything
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="retrospectives"
  title="Retrospectives"
  intro="A team that only ever looks at what it is building rarely improves how it builds it. A retrospective is the time set aside to do that, and to leave with something to change."
  {featureEnabled}
  cta={{
    title: 'Ready to run a retro?',
    text: 'Bring the team, and the actions you agreed last time.',
    label: 'Start a retro',
    href: appRoutes.retros,
  }}
  example={{ title: 'A worked example: from one theme to one action', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A retrospective, or retro, is a regular meeting where a team looks back on a stretch of work, says what helped and
      what got in the way, and agrees what to try next. It is about <strong>how the team works</strong>, not about
      showing what it built. That is what a review or demo is for.
    </p>
    <p>
      Esther Derby and Diana Larsen described a well known shape for it in <em>Agile Retrospectives</em>: set the stage,
      gather data, generate insights, decide what to do and close. The stages below follow the same arc.
    </p>
    <h3>Common formats</h3>
    <p>
      A format is the set of columns or questions people answer. Each one points the conversation somewhere different, so
      choose it for what the team needs now.
    </p>
    <ul>
      <li>
        <strong>Worked, needs improvement, questions.</strong> A plain default, and a good first retro.
      </li>
      <li>
        <strong>Start, Stop, Continue.</strong> Asks directly for changes in behavior. Use it when the team wants to act
        more than to reflect.
      </li>
      <li>
        <strong>Mad, Sad, Glad.</strong> Asks how people feel. Use it after a hard or tense iteration.
      </li>
      <li>
        <strong>4Ls: Liked, Learned, Lacked, Longed for.</strong> Good at the end of a project or after trying something
        new.
      </li>
      <li>
        <strong>Drop, Add, Keep, Improve.</strong> A review of the team's habits and tools.
      </li>
      <li>
        <strong>Sailboat.</strong> Wind pushes the team on, anchors hold it back, rocks are risks ahead and the island is
        the goal. Use it to look forward as well as back.
      </li>
      <li>
        <strong>Starfish.</strong> Keep doing, less of, more of, stop doing and start doing. Finer than Start, Stop,
        Continue when most things need adjusting rather than switching on or off.
      </li>
      <li>
        <strong>Rose, Bud, Thorn.</strong> What went well, what shows promise and what hurts. Short, and gentle for a new
        team.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Hold one at the end of every iteration, while memories are fresh. Scrum caps it at three hours for a one month
      sprint, and an hour is common for a two week one. Teams without sprints can pick a rhythm, such as every two weeks,
      and add one after a release or an incident.
    </p>
    <p>
      Invite the people who do the work: developers, testers, designers, the product owner and whoever facilitates.
      Managers who aren't part of the team change what people are willing to say, so ask the team before inviting one.
    </p>
    <p>
      The facilitator keeps time and makes room for quieter people. Rotating the role keeps retros from becoming one
      person's meeting, and lets that person take part in the next one.
    </p>
    <h3>Psychological safety and anonymity</h3>
    <p>
      <strong>Psychological safety</strong>, a term Amy Edmondson's research made widely known, is the shared belief that
      you can raise a problem, ask a question or admit a mistake without being punished or embarrassed for it. A retro
      without it gets polite answers about tools and silence about everything else.
    </p>
    <ul>
      <li>
        Many teams open with Norm Kerth's <strong>Prime Directive</strong>, which asks everyone to assume that people did
        the best they could with what they knew at the time.
      </li>
      <li>
        <strong>Anonymous feedback</strong> lowers the cost of saying something unwelcome. It helps new and divided teams,
        but it also makes it harder to ask what someone meant, and it is no substitute for trust. Say at the start whether
        cards are anonymous, and don't change it afterwards.
      </li>
      <li>What is said in the retro stays with the team. Share the actions, not who said what.</li>
    </ul>
  {/snippet}

  {#snippet process()}
    <ol>
      <li>
        <strong>Set the stage</strong>
        <p>
          Say what period you are looking at, check last time's actions, and give everyone a reason to speak early, such
          as a quick question to answer out loud.
        </p>
      </li>
      <li>
        <strong>Gather</strong>
        <p>
          Everyone writes their own cards, quietly, one point to a card. Writing before talking stops the first opinion
          from setting the agenda.
        </p>
      </li>
      <li>
        <strong>Group</strong>
        <p>Put cards that are about the same thing together and give each group a name, so you discuss themes.</p>
      </li>
      <li>
        <strong>Vote</strong>
        <p>Each person has a few votes to spend on what matters most. Talk about the top themes first.</p>
      </li>
      <li>
        <strong>Decide actions</strong>
        <p>
          Discuss why a theme happens before how to fix it. Then agree one to three actions, each small enough to finish
          before the next retro, with a named owner and a date.
        </p>
      </li>
      <li>
        <strong>Close</strong>
        <p>Read the actions back, thank people, and ask whether the hour was worth it.</p>
      </li>
    </ol>
    <h3>Facilitation and timeboxes</h3>
    <p>
      Giving each stage a time limit stops gathering from eating the time meant for deciding. As a starting point for an
      hour with a team of five to nine:
    </p>
    <ul>
      <li>setting the stage, 5 minutes,</li>
      <li>writing cards, 10 minutes,</li>
      <li>grouping and voting, 10 minutes,</li>
      <li>discussion, 20 minutes,</li>
      <li>actions, 10 minutes, and</li>
      <li>closing, 5 minutes.</li>
    </ul>
    <p>
      The facilitator asks open questions, summarizes and moves on, and avoids arguing a side. If a theme needs more time
      than it has, make finding out more one of the actions.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li>
        <strong>Small problems are fixed early</strong>, while they are still small and someone remembers what happened.
      </li>
      <li>
        <strong>The team owns how it works.</strong> People keep to changes they chose more readily than to ones handed to
        them.
      </li>
      <li><strong>Good habits are noticed</strong> and kept on purpose instead of drifting away.</li>
      <li>
        <strong>Trust grows</strong> each time someone raises something awkward and sees the team treat it well.
      </li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>
        <strong>Give every action item an owner</strong> and a date. "We should" belongs to nobody.
      </li>
      <li>
        <strong>Start the next retro by reviewing them.</strong> Finish each one, keep it or drop it, and say why.
      </li>
      <li>Put actions where the team plans its work, so they compete openly for time with everything else.</li>
      <li>Bring facts as well as memories, such as what was finished, what slipped and what broke.</li>
      <li>Change the format now and then, and try letting someone else facilitate.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>The same format every time.</strong> The same three columns draw the same answers, and people stop
        thinking before they write.
      </li>
      <li>
        <strong>Blame.</strong> "Who broke the build?" ends honest answers. Ask what made it easy to break, and what would
        have caught it.
      </li>
      <li>
        <strong>Actions nobody follows up.</strong> A few forgotten lists teach the team that the retro changes nothing.
      </li>
      <li>
        <strong>Too many actions.</strong> Ten good intentions get less done than one finished change.
      </li>
      <li>
        <strong>Complaining about what the team can't change.</strong> Name it, decide who to take it to, and spend the
        rest of the time on what the team controls.
      </li>
      <li><strong>Using what people said to judge them.</strong> They will not say it again.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>
      In Thunderdome a session is a <strong>retro</strong>, and whoever creates it is its facilitator. It moves through
      phases, and only a facilitator can change the phase by hand.
    </p>
    <ol>
      <li>
        <strong>Create a retro.</strong> Pick a template: the formats above are all built in, and picking a
        template shows its columns. Run the retro for a team to carry action items from one retro to the next.
      </li>
      <li>
        <strong>Choose the settings.</strong> Feedback is anonymous unless you turn that off. A facilitator can change it
        later, and turning it off then shows who wrote the cards already there. Set feedback visibility to hidden so that
        people can't read each other's cards while writing. You can also set the votes per person, hide vote totals until
        voting ends, and give phases a time limit.
      </li>
      <li>
        <strong>Open with the Prime Directive</strong>, and an icebreaker question if you like. Open action items from the
        team's earlier retros are listed here to mark done, keep or drop.
      </li>
      <li>
        <strong>Brainstorm.</strong> Everyone adds cards to the columns and marks themselves ready.
      </li>
      <li>
        <strong>Group and vote.</strong> Drag cards together, or use <em>Move to…</em>, name the groups, then spend votes
        on them. Unless you turn off automatic advancing, brainstorming ends once everyone is ready, voting ends once
        everyone has voted, and running out of time moves these phases on too.
      </li>
      <li>
        <strong>Discuss.</strong> Take the groups with the most votes first. The facilitator's choice shows on everyone's
        screen, and a time limit starts over for each group. This phase can be turned off.
      </li>
      <li>
        <strong>Add action items</strong> with assignees, a due date and the group they came from{AppConfig.FeatureProject
          ? ', and turn one into a work item of a project'
          : ''}.
      </li>
      <li>
        <strong>Finish.</strong> Everyone scores the return on time invested from 1 to 5, without names. Export the
        results to PDF or Markdown, or start the next retro from this one.
      </li>
    </ol>
    <p>
      A team's page shows the trend across its latest completed retros, and which action items are still open or
      overdue.
    </p>
    <p>
      Retros, the built-in templates, action items and the team reports are free. Your team's or organization's own
      templates{planNote}, feedback tags{planNote} and default retro settings{planNote}, creating Jira issues from action items{paidNote} and
      publishing a retro to Confluence or a GitLab wiki{paidNote} are extras.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team running Worked, needs improvement, questions finds four cards about the same thing: pull requests sit for two
    days before anyone looks at them. They group the cards as "Reviews wait too long", and it gets the most votes.
  </p>
  <p>
    "Review faster" would be a wish, not an action. The discussion turns up why it happens: nobody knows a review is
    waiting until they are asked, and large changes get put off. The team agrees that Jordan will try a fixed review time
    each morning for one sprint, and report back.
  </p>
  <RetrospectiveExample />
  <p>
    Because this is the team's retro, the action is listed again when the next one opens. Reviews now start the same day,
    so it is marked done, and the team keeps the habit.
  </p>
{/snippet}
