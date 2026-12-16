import http from "http";
import type { AddressInfo } from "net";
import { tinyPng } from "@fixtures/fake-jira";
import type { FakeRequest } from "@fixtures/fake-jira";

export type FakeGitHubIssue = {
  number: number;
  title: string;
  /** the markdown, and GitHub's rendering of it */
  body?: string;
  bodyHtml?: string;
  state?: "open" | "closed";
  stateReason?: "completed" | "not_planned" | "duplicate";
  labels?: string[];
  type?: string;
  author?: string;
  assignee?: string;
  milestone?: { number: number; title: string; description?: string; state?: "open" | "closed" };
  comments?: { id: number; body: string; bodyHtml?: string; author?: string }[];
  /** a pull request, which GitHub lists among the issues of a repository */
  pullRequest?: boolean;
  /** the issue it is a part of */
  parent?: number;
};

export const fakeRepository = "acme/widgets";

const defaultIssues = (): FakeGitHubIssue[] => [
  {
    number: 1,
    title: "Fix the login page",
    body: "Steps: open the page",
    bodyHtml:
      '<p dir="auto">Steps: <strong>open</strong> the page, see <a href="/acme/widgets/issues/9">#9</a></p>' +
      '<ul class="contains-task-list"><li class="task-list-item"><input type="checkbox" disabled checked> reproduced</li></ul>' +
      '<p><img src="/acme/widgets/assets/shot.png" alt="shot"><script>window.pwned=1</script></p>',
    labels: ["bug", "priority: high"],
    author: "rae",
  },
  { number: 2, title: "Speed up search", labels: ["enhancement"], author: "rae" },
  { number: 3, title: "Add dark mode", labels: [], type: "Task", author: "rae" },
  { number: 4, title: "Rework the search page", pullRequest: true, author: "rae" },
];

/**
 * A GitHub Enterprise Server that tests start for themselves, so that what Thunderdome sends can be checked. It answers
 * on a free port, with its API under /api/v3 as the real one does. The app has to reach it, which
 * E2E_FAKE_JIRA_HOST sets for an app that doesn't run on this machine, as it does for the fake Jira.
 */
export class FakeGitHub {
  readonly issues: FakeGitHubIssue[] = defaultIssues();
  /** every request made, in order */
  readonly requests: FakeRequest[] = [];
  /** the token that is accepted */
  token = "ghp_good-token";
  /** the labels each issue is given by estimates, and the comments they make, by issue number */
  readonly written = new Map<
    number,
    { labels: string[]; comments: { id: number; body: string; author: string }[] }
  >();

  private server: http.Server;

  address = "";

  async start() {
    this.server = http.createServer((req, res) => {
      let body = "";
      req.on("data", (chunk) => (body += chunk));
      req.on("end", () => this.handle(req, res, body));
    });
    await new Promise<void>((resolve) => this.server.listen(0, "127.0.0.1", resolve));
    const { port } = this.server.address() as AddressInfo;
    this.address = `http://${process.env.E2E_FAKE_JIRA_HOST || "127.0.0.1"}:${port}`;

    return this;
  }

  async stop() {
    await new Promise<void>((resolve) => {
      this.server.close(() => resolve());
      // the app keeps connections open, which would hold close() until the test times out
      this.server.closeAllConnections();
    });
  }

  /** what was sent to GitHub with a method, to a path that ends as given */
  sent(method: string, pathEnd: string) {
    return this.requests.filter((r) => r.method === method && r.path.endsWith(pathEnd));
  }

  private handle(req: http.IncomingMessage, res: http.ServerResponse, body: string) {
    const url = new URL(req.url ?? "/", "http://fake");
    const request = {
      method: req.method ?? "GET",
      path: url.pathname,
      query: url.searchParams,
      body,
      authorization: req.headers.authorization ?? "",
    };
    this.requests.push(request);

    const reply = (status: number, data: unknown = {}) => {
      res.writeHead(status, { "Content-Type": "application/json" });
      res.end(JSON.stringify(data));
    };
    if (req.headers.authorization !== `Bearer ${this.token}`) {
      return reply(401, { message: "Bad credentials" });
    }
    // pictures are served from the site, to anyone with the token
    if (url.pathname === "/acme/widgets/assets/shot.png") {
      res.writeHead(200, { "Content-Type": "image/png" });
      return res.end(tinyPng);
    }

    const path = url.pathname.replace(/^\/api\/v3/, "");
    if (path === "/user") {
      return reply(200, { id: 42, login: "octo" });
    }
    if (path === "/user/repos") {
      return reply(200, [
        { full_name: fakeRepository, has_issues: true },
        { full_name: "acme/archive", has_issues: false },
      ]);
    }
    if (path === `/repos/${fakeRepository}`) {
      return reply(200, { full_name: fakeRepository, has_issues: true });
    }
    if (path === "/search/issues") {
      return reply(200, this.search(url.searchParams));
    }
    const one = new RegExp(`^/repos/${fakeRepository}/issues/(\\d+)$`).exec(path);
    if (one) {
      const found = this.issues.find((i) => i.number === Number(one[1]));
      return found ? reply(200, this.issue(found)) : reply(404, { message: "Not Found" });
    }
    const write = this.write(req.method ?? "GET", path, body);
    if (write) {
      return reply(write.status, write.data);
    }
    const comments = new RegExp(`^/repos/${fakeRepository}/issues/(\\d+)/comments$`).exec(path);
    if (comments) {
      const found = this.issues.find((i) => i.number === Number(comments[1]));
      return reply(
        200,
        [
          ...(found?.comments ?? []),
          ...(this.written.get(Number(comments[1]))?.comments ?? []),
        ].map((c: { id: number; body: string; bodyHtml?: string; author?: string }, i) => ({
          id: c.id,
          body: c.body,
          body_html: c.bodyHtml ?? `<p>${c.body}</p>`,
          user: { id: 7, login: c.author ?? "rae" },
          created_at: `2026-01-02T03:0${i}:05Z`,
          updated_at: `2026-01-02T03:0${i}:05Z`,
        })),
      );
    }
    if (path === `/repos/${fakeRepository}/issues`) {
      // the pull requests are among them, oldest first
      return reply(
        200,
        this.issues.map((i) => this.issue(i)),
      );
    }

    return reply(404, { message: "Not Found" });
  }

  /** the changes an estimate makes: labels and comments, which are kept for tests to look at */
  private write(method: string, path: string, body: string) {
    if (method === "GET") {
      return null;
    }
    const labels = new RegExp(`^/repos/${fakeRepository}/issues/(\\d+)/labels(?:/(.+))?$`).exec(
      path,
    );
    if (labels) {
      const state = this.stateOf(Number(labels[1]));
      if (labels[2]) {
        state.labels = state.labels.filter((l) => l !== decodeURIComponent(labels[2]));
      } else {
        state.labels.push(...JSON.parse(body).labels);
      }

      return { status: 200, data: state.labels.map((name) => ({ name })) };
    }
    const comment = new RegExp(
      `^/repos/${fakeRepository}/issues/(?:(\\d+)/comments|comments/(\\d+))$`,
    ).exec(path);
    if (comment) {
      const text = JSON.parse(body).body as string;
      if (comment[1]) {
        const state = this.stateOf(Number(comment[1]));
        state.comments.push({ id: 500 + state.comments.length, body: text, author: "octo" });

        return { status: 201, data: {} };
      }
      for (const state of this.written.values()) {
        const found = state.comments.find((c) => c.id === Number(comment[2]));
        if (found) {
          found.body = text;
        }
      }

      return { status: 200, data: {} };
    }

    return null;
  }

  private stateOf(number: number) {
    if (!this.written.has(number)) {
      this.written.set(number, { labels: [], comments: [] });
    }

    return this.written.get(number)!;
  }

  private search(params: URLSearchParams) {
    const query = params.get("q") ?? "";
    const words = query
      .split(/\s+/)
      .filter((w) => !/^[a-z-]+:/.test(w))
      .map((w) => w.toLowerCase());
    const found = this.issues
      .filter((i) => !i.pullRequest || query.includes("is:pr"))
      .filter((i) => !query.includes("is:open") || (i.state ?? "open") === "open")
      .filter((i) => words.every((w) => i.title.toLowerCase().includes(w)));

    return { total_count: found.length, items: found.map((i) => this.issue(i)) };
  }

  private issue(i: FakeGitHubIssue) {
    const state = i.state ?? "open";

    return {
      id: 1000 + i.number,
      number: i.number,
      title: i.title,
      body: i.body ?? null,
      body_html: i.bodyHtml,
      state,
      state_reason: state === "closed" ? (i.stateReason ?? "completed") : null,
      html_url: `${this.address}/${fakeRepository}/issues/${i.number}`,
      repository_url: `${this.address}/api/v3/repos/${fakeRepository}`,
      parent_issue_url: i.parent
        ? `${this.address}/api/v3/repos/${fakeRepository}/issues/${i.parent}`
        : null,
      comments: (i.comments ?? []).length,
      labels: [...(i.labels ?? []), ...(this.written.get(i.number)?.labels ?? [])].map((name) => ({
        name,
      })),
      type: i.type ? { name: i.type } : null,
      user: { id: 7, login: i.author ?? "rae" },
      assignee: i.assignee ? { id: 8, login: i.assignee } : null,
      milestone: i.milestone
        ? {
            number: i.milestone.number,
            title: i.milestone.title,
            description: i.milestone.description ?? "",
            state: i.milestone.state ?? "open",
            due_on: null,
          }
        : null,
      created_at: "2026-01-02T03:04:05Z",
      updated_at: "2026-02-03T04:05:06Z",
      closed_at: state === "closed" ? "2026-02-03T04:05:06Z" : null,
      pull_request: i.pullRequest ? {} : undefined,
    };
  }
}
