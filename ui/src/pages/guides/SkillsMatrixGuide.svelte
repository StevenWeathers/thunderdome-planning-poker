<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  // the skills pages are served with Projects
  const featureEnabled: boolean = !!AppConfig.OrganizationsEnabled && !!AppConfig.FeatureProject;
</script>

<GuideLayout
  slug="skills-matrix"
  title="Skills Matrices"
  intro="See who knows what, find the skills that rest on one person and plan who learns them next."
  {featureEnabled}
  cta={{
    title: 'Ready to see your skills?',
    text: 'Members list what they know and want to learn; the matrix puts it together.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: the only payments person', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A <strong>skills matrix</strong> is a table of people against skills, with a level in each cell. Its use is not
      grading people but seeing risk and opportunity in a team.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Make one when planning hiring or training, when someone is about to leave, or when the same person is always the
      bottleneck. Team members fill in their own rows.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Choose the skills</strong> the team's work needs now and soon. Twenty is plenty.</li>
      <li>
        <strong>Define a few levels</strong>: for example beginner, intermediate, advanced, expert, each in terms of what
        someone can do alone.
      </li>
      <li><strong>Self assess</strong>, including what each person wants to learn.</li>
      <li><strong>Find the gaps:</strong> skills nobody has, only one person has, or many want.</li>
      <li><strong>Plan who learns what</strong>, pairing learners with those happy to mentor.</li>
      <li><strong>Update it</strong> a few times a year.</li>
    </ol>
    <h3>Certifications and renewal</h3>
    <p>
      Where certificates matter, record when each was earned and when it expires, and start renewals early enough to sit
      the course or exam.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Single points of failure show early.</strong></li>
      <li><strong>Training goes where it is wanted and needed.</strong></li>
      <li><strong>People can find help</strong> across teams.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Let people own their entries and choose what to share.</li>
      <li>Count wanting to learn as a plus.</li>
      <li>Act on one or two gaps at a time.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Ranking people.</strong> Totals per person turn an honest self assessment into a sales pitch.
      </li>
      <li><strong>A matrix never updated</strong>, which misleads whoever trusts it.</li>
      <li><strong>Too many skills</strong> and levels to fill in.</li>
      <li><strong>Finding gaps and planning nothing.</strong></li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>An organization keeps a <strong>Skill catalog</strong>, and members add skills to their profile.</li>
      <li>The <em>Skills matrix</em> view of a directory marks skills only one person has and those many want to learn.</li>
      <li>Members record certifications with expiry dates, and are reminded before they lapse.</li>
      <li>Hidden skills are left out, for admins too.</li>
    </ul>
    <p>The catalog, profiles, certifications and the matrix are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>The team's matrix shows one person with Payments, at intermediate level, and two who want to learn it.</p>
  <GuideShot name="org_skills" alt="A skills matrix of people against skills with their levels">
    A skills matrix in Thunderdome.
  </GuideShot>
  <p>
    The team gives the next two payment items to a learner paired with the one who knows it. In three months, a holiday no
    longer stops payment work.
  </p>
{/snippet}
