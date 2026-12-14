// Runs the generated client against a stubbed fetch and fails on the first wrong request or result.
import assert from "node:assert/strict";
import { api, ApiError, createClient } from "./api.ts";

let sent;
let reply;

globalThis.fetch = async (url, init) => {
  sent = { url, init };

  return reply;
};

const json = (value, status = 200) => new Response(JSON.stringify(value), { status });
const text = (value, status = 200) => new Response(value, { status });

async function call(response, run) {
  reply = response;
  const result = await run();

  return { result, ...sent, headers: sent.init.headers };
}

const user = await call(json({ id: "a b" }), () => api("GET /users/[id]", { params: { id: "a b/c?" } }));
assert.equal(user.url, "/users/a%20b%2Fc%3F");
assert.equal(user.init.method, "GET");
assert.deepEqual(user.result, { id: "a b" });

const files = await call(text('{"not":"parsed"}'), () => api("GET /files/[...path]", { params: { path: ["a b", "c/d"] } }));
assert.equal(files.url, "/files/a%20b/c%2Fd");
assert.equal(files.result, '{"not":"parsed"}');

const docs = await call(json({ slug: null }), () => api("GET /docs/[[...slug]]"));
assert.equal(docs.url, "/docs");
assert.deepEqual(docs.result, { slug: null });

const deepDocs = await call(json({ slug: ["x", "y"] }), () => api("GET /docs/[[...slug]]", { params: { slug: ["x", "y"] } }));
assert.equal(deepDocs.url, "/docs/x/y");

const home = await call(text("home"), () => api("GET /"));
assert.equal(home.url, "/");
assert.equal(home.result, "home");

const search = await call(json({}), () => api("GET /search", { query: { query: "a&b", tag: undefined } }));
assert.equal(search.url, "/search?query=a%26b");

const tags = await call(json({}), () => api("GET /search", { query: { tag: ["go", "next", undefined] } }));
assert.equal(tags.url, "/search?tag=go&tag=next");

const client = createClient({ baseUrl: "https://example.com", headers: { "x-default": "1", "x-both": "default" } });
const based = await call(json({}), () => client("GET /search", { init: { headers: { "x-both": "call" } } }));
assert.equal(based.url, "https://example.com/search");
assert.equal(based.headers.get("x-default"), "1");
assert.equal(based.headers.get("x-both"), "call");

const items = await call(json({ name: "x" }, 201), () => api("POST /items", { body: { name: "x" } }));
assert.equal(items.init.method, "POST");
assert.equal(items.init.body, '{"name":"x"}');
assert.equal(items.headers.get("content-type"), "application/json");

const login = await call(text("ann"), () => api("POST /login", { form: { user: "ann smith" } }));
assert.ok(login.init.body instanceof URLSearchParams);
assert.equal(login.init.body.toString(), "user=ann+smith");
assert.equal(login.headers.has("content-type"), false);

const upload = await call(text("ok"), () => api("POST /upload", { form: { name: "a", file: new Blob(["data"]) } }));
assert.ok(upload.init.body instanceof FormData);
assert.equal(upload.init.body.get("name"), "a");
assert.equal(await upload.init.body.get("file").text(), "data");

// The handler needs multipart even when no value is a Blob.
const nameOnly = await call(text("ok"), () => api("POST /upload", { form: { name: "a" } }));
assert.ok(nameOnly.init.body instanceof FormData);

const logins = await call(text("ann"), () => api("POST /login", { form: { user: ["a", "b"], none: undefined } }));
assert.equal(logins.init.body.toString(), "user=a&user=b");

const many = await call(text("ok"), () =>
  api("POST /upload", { form: { name: ["a", "b"], file: [new Blob(["1"]), new Blob(["2"])], none: undefined } }),
);
assert.ok(many.init.body instanceof FormData);
assert.deepEqual(many.init.body.getAll("name"), ["a", "b"]);
assert.deepEqual(await Promise.all(many.init.body.getAll("file").map((file) => file.text())), ["1", "2"]);
assert.equal(many.init.body.has("none"), false);

const blobs = await call(text("ann"), () => api("POST /login", { form: { user: [new Blob(["x"])] } }));
assert.ok(blobs.init.body instanceof FormData);

const download = await call(text("bytes"), () => api("GET /download"));
assert.ok(download.result instanceof Blob);

const healthJSON = await call(json({ ok: true }), () => api("GET /health"));
assert.deepEqual(healthJSON.result, { ok: true });

const healthText = await call(text("ok"), () => api("GET /health"));
assert.equal(healthText.result, "ok");

const removed = await call(new Response(null, { status: 204 }), () => api("DELETE /users/[id]", { params: { id: "1" } }));
assert.equal(removed.result, undefined);

const empty = await call(text(""), () => api("GET /search"));
assert.equal(empty.result, undefined);

reply = json({ message: "no such user" }, 404);
await assert.rejects(api("GET /users/[id]", { params: { id: "1" } }), (error) => {
  assert.ok(error instanceof ApiError);
  assert.equal(error.status, 404);
  assert.deepEqual(error.body, { message: "no such user" });

  return true;
});

reply = text("invalid body\n", 400);
await assert.rejects(api("POST /items", { body: { name: "" } }), { name: "ApiError", status: 400, body: "invalid body\n" });

reply = text("123", 400);
await assert.rejects(api("POST /items", { body: { name: "" } }), { name: "ApiError", status: 400, body: "123" });

console.log("ok");
