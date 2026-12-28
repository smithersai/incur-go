// @ts-ignore -- bun:test types are not a dependency of this package
import { afterEach, expect, test } from "bun:test";
import { collectDiffContext, inputSchema, postCheckRun } from "../workflows/ai-review";

const realFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = realFetch;
});

const patch = "@@ -1 +1 @@\n-old\n+new";
const small = (filename: string) => ({ filename, status: "modified", changes: 2, patch });

async function review(files: Array<Record<string, unknown>>, limits = {}) {
  globalThis.fetch = (async (_url: unknown, init: { body: string }) => {
    const call = JSON.parse(init.body) as { method: string; path: string };
    if (call.method === "POST") return new Response(JSON.stringify({ id: 1 }));
    if (call.path.includes("/files")) return new Response(JSON.stringify(files));
    const pullRequest = { head: { sha: "abc" }, changed_files: files.length };
    return new Response(JSON.stringify(pullRequest));
  }) as unknown as typeof fetch;

  const diff = await collectDiffContext(
    inputSchema.parse({ owner: "o", repo: "r", pullRequestNumber: 7, ...limits }),
  );
  return postCheckRun(diff, { summary: "Looks fine", fileReviews: [] });
}

test("files beyond maxFiles prevent a success conclusion", async () => {
  const result = await review([small("a.ts"), small("b.ts")], { maxFiles: 1 });

  expect(result.conclusion).toBe("neutral");
  expect(result.filesChanged).toBe(2);
  expect(result.filesReviewed).toBe(1);
  expect(result.summary).toContain("Incomplete review: 1 changed file(s)");
});

test("files beyond the line budget prevent a success conclusion", async () => {
  const large = { ...small("b.ts"), changes: 60 };
  const result = await review([small("a.ts"), large], { maxChangedLines: 50 });

  expect(result.conclusion).toBe("neutral");
});

test("a complete review still succeeds with removed and binary files", async () => {
  const result = await review([
    small("a.ts"),
    { filename: "gone.ts", status: "removed", changes: 5, patch: "@@ -1,5 +0,0 @@" },
    { filename: "logo.png", status: "modified", changes: 0 },
  ]);

  expect(result.conclusion).toBe("success");
  expect(result.summary).not.toContain("Incomplete review");
});
