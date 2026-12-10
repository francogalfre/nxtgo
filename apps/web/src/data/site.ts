export const site = {
  name: "nxtgo",
  title: "nxtgo: TypeScript types from your Go routes",
  description:
    "nxtgo reads your route.go handlers and generates a typed client and Zod schemas. One command, no annotations, no runtime package.",
  github: "https://github.com/francogalfre/nxtgo",
  install: "npx nxtgo",
};

export const nav = [
  { href: "#features", label: "Features" },
  { href: "#how-it-works", label: "How it works" },
];

export interface Feature {
  title: string;
  description: string;
}

export const features: Feature[] = [
  {
    title: "Zero annotations",
    description:
      "It reads the standard net/http you already write: decoders, encoders and your own helpers. Nothing to learn, no runtime package.",
  },
  {
    title: "One command",
    description:
      "Run npx nxtgo once. A short wizard on first use, then it just regenerates.",
  },
  {
    title: "Never silently wrong",
    description:
      "When a type cannot be inferred, it emits unknown and a warning with the file, method and reason. It never guesses.",
  },
  {
    title: "Zod included",
    description:
      "Runtime schemas generated from the validate tags you already wrote.",
  },
  {
    title: "Understands Next routes",
    description:
      "Dynamic [id], catch-all [...slug] and (group) folders, anywhere under app/.",
  },
  {
    title: "Correct JSON semantics",
    description:
      "null, omitempty, int64, enums and generics, matched to how Go actually serializes.",
  },
];

export interface Step {
  title: string;
  description: string;
}

export const steps: Step[] = [
  {
    title: "Run npx nxtgo",
    description:
      "A short wizard asks where your routes live and where the types should go. Answer once, then it just generates.",
  },
  {
    title: "It reads your handlers",
    description:
      "Each route.go is analyzed: body, response, params and query are inferred from the net/http code you wrote.",
  },
  {
    title: "Types land in types/go",
    description:
      "One typed client and one file per route. Use --watch while developing and --check to fail CI when types are stale.",
  },
];
