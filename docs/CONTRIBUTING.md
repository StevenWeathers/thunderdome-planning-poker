# Contributing to Thunderdome

We want to make contributing to this project as easy and transparent as possible, whether it's:

Reporting a bug
Discussing the current state of the code
Submitting a fix
Proposing new features
Becoming a maintainer

## Table of Contents

1. [Code of Conduct](#code-of-conduct)
2. [We Develop with GitHub](#we-develop-with-github)
  - [Report bugs using GitHub's issues](#report-bugs-using-githubs-issues)
  - [We Use Github Flow](#we-use-github-flow)
3. [Versioning](#versioning)
4. [Coding Conventions](#coding-conventions)
  - [Use of AI Agents](#use-of-ai-agents) 
  - [Go code conventions](#go-code-conventions)
  - [UI code conventions](#ui-code-conventions)
  - [End-to-End tests](#end-to-end-tests)
5. [Authors](#authors)
6. [License](#license)

## Code of Conduct

Please read the [Code of Conduct](CODE_OF_CONDUCT.md) document.

Before proposing a feature, check that it fits the project's [mission, goals and non-goals](MISSION.md).

## We Develop with GitHub

We use GitHub to host code, to track issues and feature requests, as well as accept pull requests.

### Report bugs using GitHub's [issues](https://github.com/StevenWeathers/thunderdome-planning-poker/issues)

We use GitHub issues to track public bugs. Report a bug by [opening a new issue](); it's that easy!

### We Use [Github Flow](https://docs.github.com/en/get-started/quickstart/github-flow)

Pull requests are the best way to propose changes to the codebase we
use [GitHub Flow](https://docs.github.com/en/get-started/quickstart/github-flow). We actively welcome your pull
requests:

1. Fork the repo and create your branch from `main`.
2. If you've added code that should be tested, add tests.
3. If you've changed/added APIs, update the documentation.
4. Ensure the test suite passes.
5. Make sure your code lints.
6. Issue that pull request!

## Versioning

We use [SemVer](http://semver.org/) for versioning. For the versions available, see
the [tags on this repository](https://github.com/StevenWeathers/thunderdome-planning-poker/tags).

We prefer frequent, smaller releases to reduce the scope and risk of individual deployments. Major version bumps are reserved for significant changes such as breaking changes to the public REST API or drastic changes to dependencies that affect deployments.

## Coding Conventions

- Thunderdome's priorities in architectural design are SaaS first, self-hosted second, always open-source.
    - Avoid vendor lock-in, use open standards such as open telemetry.
    - Keep the infrastructure requirements minimal, e.g. only requires Postgres, no cloud specific features.
    - Everything should be able to be bundled in the compiled Go binary
        - This includes the UI assets and content

### Use of AI Agents

AI agents and code generation tools may be used thoughtfully to produce quality contributions. However:
- Generated code must adhere to the established codebase standards and conventions outlined in this guide.
- Pull requests must not include unnecessary artifacts, verbose comments, or boilerplate that is typical byproducts of AI generation processes.
- Do not use AI to "vibe code" entire features without careful understanding and review of the generated implementation.
- All code, whether AI-assisted or manually written, must be reviewed carefully for correctness, maintainability, and alignment with the project's architectural principles.
- Contributors are responsible for ensuring the quality and appropriateness of any AI-generated code they submit.

### Go code conventions

- Follow [Effective Go](https://go.dev/doc/effective_go)
  and [Code Review Comments Guide](https://go.dev/wiki/CodeReviewComments) from the Go project as much as
  possible within reason.
- Go is not an Object-Oriented Programming language, we favor simplicity.
- Use standard library packages as much as possible, new dependencies should come with a valid reason for adding
  another dependency.
- All Go code is linted with `golangci-lint` on every commit.

### UI code conventions

- The Javascript framework is [Svelte](https://svelte.dev/) transpiled
  with [Typescript](https://www.typescriptlang.org/)
- CSS framework is [Tailwind](https://tailwindcss.com/)
- All UI and End-to-End test code is formatted with [oxfmt](https://oxc.rs/docs/guide/usage/formatter), and CI checks
  the formatting on every pull request. Run `npm run format` in `ui` or `e2e` to fix formatting, or `npm run prettier`
  to check it (the script keeps its old name but runs `oxfmt`).
- All UI unit tests must pass on every PR before merging.

### End-to-End tests

End-to-End testing utilizes [Playwright](https://playwright.dev/) and aid in validating that Thunderdome's primary
features continue to work with every code change.

- End-to-End tests run on every pull-request commit, in parallel jobs (`.github/workflows/e2e.yml`) against the binary
  the build workflow made. The UI tests are split into groups of similar run time, each with a Postgres and server of its own, since the global
  setup and teardown replace and delete shared seeded users.
- Write end-to-end tests that can be run in parallel.
- Tests of the Jira integrations (`@integration`) start a fake Jira Data Center of their own, `e2e/fixtures/fake-jira.ts`,
  on a free local port, which the app calls. If the app doesn't run on the same machine, for example in a container, set
  `E2E_FAKE_JIRA_HOST` to the address the app reaches this machine at. Jira Cloud is covered by Go tests only, since it
  has to be served over HTTPS.
- The tests expect the app on `localhost:8080`. Set `E2E_HOST` and `E2E_PORT` to run them against an app somewhere else.
  The database they seed is set with `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER` and `DB_PASS`.

## Authors

* **[Steven Weathers](https://github.com/StevenWeathers)** - *Creator and maintainer*

See also the list of [contributors](https://github.com/StevenWeathers/thunderdome-planning-poker/contributors) who
participated in
this project.

## License

When you submit code changes, your submissions are understood to be under the
same [Apache 2.0 License](http://www.apache.org/licenses/LICENSE-2.0) that covers the project. Feel free to contact the
maintainers if that's a concern.
