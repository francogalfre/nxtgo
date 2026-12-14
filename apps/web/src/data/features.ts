import type { Lang } from "../lib/highlight";

export interface Feature {
  title: string;
  text: string;
  file: string;
  /** Left out for terminal output, which is shown with its own markup. */
  lang?: Lang;
  code: string;
  /** Spans three of five columns on desktop instead of two. */
  wide?: boolean;
}

export const features: Feature[] = [
  {
    title: "Types from your structs",
    text: "Every body, param, query and response, read straight from your Go code. No annotations.",
    file: "types/go/api.ts",
    lang: "ts",
    wide: true,
    code: `export interface Note {
  id: string;
  title: string;
  body?: string;
  status: Status;
}
export type Status = "" | "draft" | "published";`,
  },
  {
    title: "A typed fetch client",
    text: "Plain fetch with no dependencies. Wrong calls fail before you run them.",
    file: "page.tsx",
    lang: "ts",
    code: `import { api } from "@/types/go/api";

const note = await api(
  "GET /api/notes/[id]",
  { params: { id: "n_1" } },
);
note.title; // string`,
  },
  {
    title: "Zod schemas",
    text: "Optional, built from the validate tags you already wrote.",
    file: "types/go/api.zod.ts",
    lang: "ts",
    code: `export const CreateNoteRequestSchema = z.object({
  title: z.string().min(1).max(120),
  body: z.string().optional(),
  status: z.enum([
    "draft",
    "published",
  ]),
});`,
  },
  {
    title: "Always in sync",
    text: "Watch while you code, and check in CI so stale types never ship.",
    file: "terminal",
    wide: true,
    code: `$ npx nxtgo --watch
  Watching app and the Go packages
  it imports, press ctrl+c to stop

$ npx nxtgo --check
✓ Types in types/go are up to date`,
  },
];
