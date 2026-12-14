export type Route = keyof Routes;

export type ResponseOf<R extends Route> = Routes[R]["response"];

type RequiredKey<R extends Route> = {
  [K in keyof Routes[R]]: K extends "body" | "form"
    ? K
    : K extends "params"
      ? Record<never, never> extends Routes[R][K]
        ? never
        : K
      : never;
}[keyof Routes[R]];

type OptionalKey<R extends Route> = Exclude<Extract<keyof Routes[R], "params" | "query">, RequiredKey<R>>;

export type Args<R extends Route> = Pick<Routes[R], RequiredKey<R>> &
  Partial<Pick<Routes[R], OptionalKey<R>>> & { init?: RequestInit };

type Rest<R extends Route> = [RequiredKey<R>] extends [never] ? [args?: Args<R>] : [args: Args<R>];

type Sent = { params?: object; query?: object; body?: unknown; form?: object; init?: RequestInit };

export class ApiError extends Error {
  status: number;
  body: unknown;

  constructor(status: number, body: unknown) {
    super(`request failed with status ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.body = body;
  }
}

export function createClient(options: RequestInit & { baseUrl?: string } = {}) {
  const { baseUrl = "", ...defaults } = options;

  return async <R extends Route>(route: R, ...rest: Rest<R>): Promise<ResponseOf<R>> => {
    const key = String(route);
    const sent = ((rest as unknown[])[0] ?? {}) as Sent;
    const path = pathOf(key.slice(key.indexOf(" ") + 1), sent.params) + queryOf(sent.query);
    const response = await fetch(baseUrl + path, requestOf(key, defaults, sent));

    if (!response.ok) {
      throw new ApiError(response.status, errorBody(key, response.status, await response.text()));
    }

    return (await read(response, responseKinds[key])) as ResponseOf<R>;
  };
}

export const api = createClient();

function pathOf(pattern: string, params: object = {}): string {
  const values: { [name: string]: unknown } = { ...params };
  const segments = pattern.split("/").flatMap((segment) => {
    const name = /^\[+(?:\.\.\.)?([^\]]+)\]+$/.exec(segment)?.[1];

    if (name === undefined) return [segment];
    if (values[name] === undefined) return [];

    return [values[name]].flat().map((value) => encodeURIComponent(String(value)));
  });

  return segments.join("/") || "/";
}

function queryOf(query: object = {}): string {
  const search = new URLSearchParams();

  for (const [name, value] of pairsOf(query)) search.append(name, String(value));

  const text = search.toString();

  return text && `?${text}`;
}

// One pair per value, so an array repeats its key; undefined is left out.
function pairsOf(values: object): [string, unknown][] {
  return Object.entries(values).flatMap(([name, value]) =>
    [value]
      .flat()
      .filter((item) => item !== undefined)
      .map((item): [string, unknown] => [name, item]),
  );
}

function requestOf(route: string, defaults: RequestInit, sent: Sent): RequestInit {
  const headers = new Headers(defaults.headers);
  new Headers(sent.init?.headers).forEach((value, name) => headers.set(name, value));

  const method = route.slice(0, route.indexOf(" "));
  const init: RequestInit = { ...defaults, ...sent.init, method, headers };

  if (sent.body !== undefined) {
    if (!headers.has("content-type")) headers.set("content-type", "application/json");
    init.body = JSON.stringify(sent.body);
  }

  if (sent.form !== undefined) {
    // fetch writes the Content-Type of a form itself, including the multipart boundary.
    headers.delete("content-type");
    init.body = formOf(sent.form, multipartRoutes.includes(route));
  }

  return init;
}

function formOf(form: object, multipart: boolean): FormData | URLSearchParams {
  const entries = pairsOf(form);

  if (!multipart && !entries.some(([, value]) => value instanceof Blob)) {
    return new URLSearchParams(entries.map(([name, value]) => [name, String(value)]));
  }

  const data = new FormData();
  for (const [name, value] of entries) data.append(name, value instanceof Blob ? value : String(value));

  return data;
}

async function read(response: Response, kind: ResponseKind | undefined): Promise<unknown> {
  if (kind === "none" || response.status === 204) return undefined;

  const isJSON = response.headers.get("content-type")?.includes("json") ?? false;
  if (kind === "blob" || (kind === "blob|json" && !isJSON)) return response.blob();

  const text = await response.text();
  if (kind === "text") return text;
  if (kind === "text|json") return jsonOrText(text);

  return text === "" ? undefined : JSON.parse(text);
}

function errorBody(route: string, status: number, text: string): unknown {
  const kind = errorKinds[route]?.[status];

  if (kind === "text") return text;
  if (kind === "json") return JSON.parse(text);

  return jsonOrText(text);
}

function jsonOrText(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}
