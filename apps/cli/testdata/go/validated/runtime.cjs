// Parses samples with the generated schemas and prints one line per sample: its name and whether it passed.
const schemas = require("./out/validated/api.zod.js");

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

const member = {
  id: 1, active: false, age: 0, alias: "", avatar: "",
  kind: "user", role: "admin", fallback: "", second: "member",
};
const withMember = (changes) => [schemas.MemberSchema, { ...member, ...changes }];

const samples = {
  "valid order": [schemas.CreateOrderRequestSchema, valid],
  "empty note is allowed by omitempty": [schemas.CreateOrderRequestSchema, { ...valid, note: "" }],
  "bad email": [schemas.CreateOrderRequestSchema, { ...valid, customer: { ...valid.customer, email: "nope" } }],
  "null contact with required": [schemas.CreateOrderRequestSchema, { ...valid, contact: null }],
  "priority outside oneof": [schemas.CreateOrderRequestSchema, { ...valid, priority: "urgent" }],
  "no lines": [schemas.CreateOrderRequestSchema, { ...valid, lines: [] }],
  "quantity above lte": [schemas.CreateOrderRequestSchema, { ...valid, lines: [{ ...line, quantity: 100 }] }],
  "accepted false with required": [schemas.CreateOrderRequestSchema, { ...valid, accepted: false }],
  "recursive child without name": [schemas.CreateOrderRequestSchema, { ...valid, category: { name: "a", children: [{}] } }],
  "note longer than max": [schemas.CreateOrderRequestSchema, { ...valid, note: "x".repeat(201) }],
  "update status with a space": [schemas.UpdateOrderRequestSchema, { status: "in transit" }],
  "update status outside oneof": [schemas.UpdateOrderRequestSchema, { status: "lost" }],
  "zero values behind pointers with required": withMember({}),
  "null pointer with required": withMember({ active: null }),
  "zero behind a pointer with omitempty and min": withMember({ seats: 0 }),
  "absent pointer with omitempty and min": withMember({ seats: undefined }),
  "empty string behind a pointer with omitempty and email": withMember({ backup: "" }),
  "empty enum with required": withMember({ kind: "" }),
  "empty enum with required and oneof": withMember({ role: "" }),
  "enum outside oneof": withMember({ role: "owner" }),
  "empty omitted enum with required": withMember({ second: "" }),
  "params": [schemas.PutApiOrdersIdParamsSchema, { id: "o_1" }],
  "query": [schemas.PutApiOrdersIdQuerySchema, {}],
};

for (const [name, [schema, value]] of Object.entries(samples)) {
  console.log(name + "\t" + schema.safeParse(value).success);
}
