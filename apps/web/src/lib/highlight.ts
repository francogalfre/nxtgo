export type Lang = "go" | "ts";

// A tiny regex highlighter for the landing page snippets. It escapes HTML, then
// wraps comments, strings, keywords, type names and numbers in spans. It is
// intentionally small; the code samples are short and fixed.

const GRAMMARS: Record<Lang, RegExp> = {
  go: /(\/\/[^\n]*)|(`[^`]*`|"(?:[^"\\]|\\.)*")|\b(package|import|type|struct|interface|func|var|const|return|if|else|for|range|map|chan|go|defer|nil|true|false)\b|\b(string|int|int8|int16|int32|int64|uint|uint64|float32|float64|bool|byte|rune|error|any|comparable)\b|(\b[A-Z][A-Za-z0-9_]*\b)|(\b\d+\b)/g,
  ts: /(\/\/[^\n]*)|(`[^`]*`|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')|\b(export|import|type|interface|const|let|var|function|return|from|extends|implements|new|await|async|as|if|else|for|of|in|true|false|null)\b|\b(string|number|boolean|void|any|unknown|never|object|bigint|symbol)\b|(\b[A-Z][A-Za-z0-9_]*\b)|(\b\d+\b)/g,
};

// Group index (1-based) maps to a token class. Unlisted groups keep no class.
const CLASS_BY_GROUP: Record<Lang, Record<number, string>> = {
  go: { 1: "tok-comment", 2: "tok-string", 3: "tok-keyword", 4: "tok-type", 5: "tok-type", 6: "tok-number" },
  ts: { 1: "tok-comment", 2: "tok-string", 3: "tok-keyword", 4: "tok-type", 5: "tok-type", 6: "tok-number" },
};

function escapeHtml(text: string): string {
  return text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

export function highlight(code: string, lang: Lang): string {
  const grammar = GRAMMARS[lang];
  const classes = CLASS_BY_GROUP[lang];

  let output = "";
  let last = 0;

  for (const match of code.matchAll(grammar)) {
    const start = match.index ?? 0;

    output += escapeHtml(code.slice(last, start));

    let tokenClass = "";
    const groups = match.slice(1);
    for (let i = 0; i < groups.length; i++) {
      if (groups[i] !== undefined) {
        tokenClass = classes[i + 1] ?? "";
        break;
      }
    }

    output += `<span class="${tokenClass}">${escapeHtml(match[0])}</span>`;
    last = start + match[0].length;
  }

  output += escapeHtml(code.slice(last));

  return output;
}
