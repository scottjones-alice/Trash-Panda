const test = require("node:test"),
  assert = require("node:assert/strict");
const { parse, pull, valid } = require("./sync.cjs");
const key = Buffer.alloc(32).toString("base64");
test("restrict invitations to LAN", () => {
  for (const host of [
    "127.0.0.1",
    "8.8.8.8",
    "192.168.1.256",
    "169.254.1.2",
    "10.00.0.1",
    "172.32.0.1",
    "10.0.0.1@bad",
  ])
    assert.throws(() => parse("tp1:" + host + ":" + key));
  assert.equal(parse("tp1:10.1.2.3:" + key).key.length, 32);
});
test("reject unauthenticated data", async () => {
  await assert.rejects(
    pull("tp1:10.0.0.1:" + key, new Uint8Array(24), async () =>
      Buffer.alloc(70).toString("base64"),
    ),
  );
  assert.ok(
    !valid({ ID: "a".repeat(32), Name: "Pip", Curiosity: 101, Sleepiness: 1 }),
  );
});
if (process.env.TEST_PAIR)
  test("Go sender interoperates with JS client", async () => {
    const f = await pull(
      process.env.TEST_PAIR,
      require("node:crypto").randomBytes(24),
      async (_, body) => {
        const r = await fetch(process.env.TEST_URL + "/v1/pull", {
          method: "POST",
          body,
        });
        return r.text();
      },
    );
    assert.equal(f.Name, "Pip");
  });
const { nextAction } = require("./behavior.cjs");
test("quiet mode, wake sequence, reactions and curiosity", () => {
  const p = { friend: { Sleepiness: 60, Curiosity: 30 } };
  assert.equal(nextAction(0, { ...p, quiet: true }), 10);
  assert.equal(nextAction(10, { ...p, quiet: true }), 0);
  let a = nextAction(0, p, () => 0);
  for (const expected of [15, 2, 6, 0]) {
    assert.equal(a, expected);
    a = nextAction(a, p);
  }
  assert.equal(nextAction(3, p), 0);
  assert.equal(nextAction(12, p), 0);
  assert.equal(
    nextAction(0, p, () => 0.25),
    4,
  );
  assert.equal(
    nextAction(0, p, () => 0.8),
    11,
  );
});
