// @ts-ignore -- bun:test types are not a dependency of this package
import { afterEach, expect, test } from "bun:test";
import {
  buildDescriptionPrompt,
  collectDescriptionContext,
  inputSchema,
  publishDescription,
} from "../workflows/pr-description";

type Call = { method: string; path: string; body?: { body?: string } };

const realFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = realFetch;
});

function stubProxy(respond: (call: Call) => unknown): Call[] {
  const calls: Call[] = [];
  globalThis.fetch = (async (_url: unknown, init: { body: string }) => {
    const call = JSON.parse(init.body) as Call;
    calls.push(call);
    return new Response(JSON.stringify(respond(call)));
  }) as unknown as typeof fetch;
  return calls;
}

const emptyBodyContext = {
  owner: "o",
  repo: "r",
  pullRequestNumber: 7,
  installationId: null,
  pullRequestTitle: "Title",
  pullRequestBody: null,
  pullRequestUrl: null,
  baseRef: null,
  headRef: null,
  files: [],
  commits: [],
  totalFiles: 0,
  totalChangedLines: 0,
};

const generated = { summary: "Generated", whatChanged: ["a"], why: ["b"] };

test("keeps a description the author added during generation", async () => {
  const calls = stubProxy((call) => {
    if (call.method === "POST") return { html_url: "https://example.test/c/1" };
    return call.path.includes("/comments") ? [] : { body: "Author text" };
  });

  const result = await publishDescription(emptyBodyContext, generated);

  expect(result.action).toBe("posted_comment");
  expect(calls.filter((call) => call.method === "PATCH")).toHaveLength(0);
  const posts = calls.filter((call) => call.method === "POST");
  expect(posts.map((call) => call.path)).toEqual(["/repos/o/r/issues/7/comments"]);
});

test("fills the description when the body is still empty", async () => {
  const calls = stubProxy(() => ({ body: null }));

  const result = await publishDescription(emptyBodyContext, generated);

  expect(result.action).toBe("updated_pr_body");
  expect(calls.map((call) => call.method)).toEqual(["GET", "PATCH"]);
  expect(calls[1]?.body?.body).toContain("Generated");
});

test("tells the model which context was omitted", async () => {
  stubProxy((call) => {
    if (call.path.includes("/commits")) return [];
    if (call.path.includes("/files")) {
      return [
        { filename: "a.ts", changes: 1, patch: "x".repeat(1200) },
        { filename: "b.ts", changes: 1, patch: "+b" },
        { filename: "c.ts", changes: 1, patch: "+c" },
      ];
    }
    return { title: "Title", body: null, changed_files: 3 };
  });

  const context = await collectDescriptionContext(
    inputSchema.parse({
      owner: "o",
      repo: "r",
      pullRequestNumber: 7,
      maxFiles: 2,
      maxPatchChars: 1000,
    }),
  );
  const prompt = buildDescriptionPrompt(context);

  expect(context.files.map((file) => file.patchOmitted)).toEqual([false, true]);
  expect(prompt).toContain("1 of 3 changed files are not listed");
  expect(prompt).toContain("patches for 1 listed file(s) were omitted");
  expect(prompt).toContain("_Patch omitted: context size limit reached._");
  expect(prompt).not.toContain("_No patch available._");
});
