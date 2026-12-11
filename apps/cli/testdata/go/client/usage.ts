// Type checks of the generated client: the good calls must compile and every @ts-expect-error must fail.
import { api, ApiError, createClient, type ResponseOf } from "./api";
import { ItemSchema } from "./api.zod";

export async function correct() {
  const client = createClient({ baseUrl: "https://example.com", headers: { authorization: "token" } });

  const home: string = await client("GET /");
  const user = await api("GET /users/[id]", { params: { id: "1" } });
  const name: string = user.name;
  await api("DELETE /users/[id]", { params: { id: "1" } });
  await api("GET /search");
  await api("GET /search", { query: { tag: "go" }, init: { cache: "no-store" } });
  await api("GET /docs/[[...slug]]");
  await api("GET /docs/[[...slug]]", { params: { slug: ["a", "b"] } });
  await api("GET /files/[...path]", { params: { path: ["a"] } });
  const item: ResponseOf<"POST /items"> = await api("POST /items", { body: ItemSchema.parse({ name: "x" }) });
  await api("POST /login", { form: { user: "ann" } });
  await api("POST /upload", { form: { name: "a", file: new Blob(["x"]) } });
  const file: Blob = await api("GET /download");
  const nothing: void = await api("GET /redirect");
  const status: number = new ApiError(404, null).status;

  return { home, name, item, file, nothing, status };
}

export async function wrong() {
  // @ts-expect-error unknown route
  await api("GET /nope");
  // @ts-expect-error missing required arguments
  await api("POST /items");
  // @ts-expect-error missing required body
  await api("POST /items", {});
  // @ts-expect-error missing required params
  await api("GET /users/[id]");
  // @ts-expect-error missing required form
  await api("POST /login", {});
  // @ts-expect-error extra key: the route takes no body
  await api("GET /search", { body: {} });
  // @ts-expect-error extra key inside the query
  await api("GET /search", { query: { nope: "x" } });
  // @ts-expect-error extra key inside the body
  await api("POST /items", { body: { name: "x", nope: 1 } });
  // @ts-expect-error wrong response type
  const home: number = await api("GET /");

  return home;
}
