// Parses samples with the generated schemas and prints one line per sample: its name and whether it passed.
const orders = require("./out/validated/api/orders/route.zod.js");
const order = require("./out/validated/api/orders/[id]/route.zod.js");

const line = { sku: "123e4567-e89b-42d3-a456-426614174000", quantity: 2, price: 1.5 };
const valid = {
  customer: { name: "Ann", email: "ann@example.com", address: { street: "Main 1", city: "Oslo", country: "NO" } },
  contact: "ann@example.com",
  priority: "low",
  level: 2,
  lines: [line],
  codes: ["a", "b", "c"],
  accepted: true,
  confirm: "x",
  note: "",
  website: "",
  category: { name: "root", children: [{ name: "leaf" }] },
  lines2: { items: [line], total: 1 },
  hierarchy: { anything: true },
};

const samples = {
  "valid order": [orders.POSTBodySchema, valid],
  "empty note is allowed by omitempty": [orders.POSTBodySchema, { ...valid, note: "" }],
  "bad email": [orders.POSTBodySchema, { ...valid, customer: { ...valid.customer, email: "nope" } }],
  "null contact with required": [orders.POSTBodySchema, { ...valid, contact: null }],
  "priority outside oneof": [orders.POSTBodySchema, { ...valid, priority: "urgent" }],
  "no lines": [orders.POSTBodySchema, { ...valid, lines: [] }],
  "quantity above lte": [orders.POSTBodySchema, { ...valid, lines: [{ ...line, quantity: 100 }] }],
  "accepted false with required": [orders.POSTBodySchema, { ...valid, accepted: false }],
  "recursive child without name": [orders.POSTBodySchema, { ...valid, category: { name: "a", children: [{}] } }],
  "note longer than max": [orders.POSTBodySchema, { ...valid, note: "x".repeat(201) }],
  "update status with a space": [order.PUTBodySchema, { status: "in transit" }],
  "update status outside oneof": [order.PUTBodySchema, { status: "lost" }],
  "params": [order.ParamsSchema, { id: "o_1" }],
  "query": [order.PUTQuerySchema, {}],
};

for (const [name, [schema, value]] of Object.entries(samples)) {
  console.log(name + "\t" + schema.safeParse(value).success);
}
