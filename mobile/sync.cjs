const nacl = require("tweetnacl");
const {
  encodeBase64: b64,
  decodeBase64: decode,
  encodeUTF8: text,
  decodeUTF8: utf8,
} = require("tweetnacl-util");

function parse(token) {
  const [version, ip, key, ...extra] = token.trim().split(":");
  if (
    version !== "tp1" ||
    extra.length ||
    !ip ||
    !key ||
    !/^\d{1,3}(\.\d{1,3}){3}$/.test(ip)
  )
    throw Error("Invalid invitation");
  const [a, b, ...tail] = ip.split(".").map(Number);
  if (
    [a, b, ...tail].join(".") !== ip ||
    [a, b, ...tail].some((x) => x > 255) ||
    !(
      a === 10 ||
      (a === 192 && b === 168) ||
      (a === 172 && b >= 16 && b < 32)
    ) ||
    decode(key).length !== 32
  )
    throw Error("Invalid private address or key");
  return { url: "http://" + ip + ":47632/v1/pull", key: decode(key) };
}
function valid(f) {
  return (
    f &&
    /^[a-f0-9]{32}$/.test(f.ID) &&
    typeof f.Name === "string" &&
    f.Name.length > 0 &&
    f.Name.length <= 80 &&
    [f.Curiosity, f.Sleepiness].every(
      (x) => Number.isInteger(x) && x >= 0 && x <= 100,
    )
  );
}
async function pull(token, nonce, send) {
  const { url, key } = parse(token);
  const packet = new Uint8Array(44);
  packet.set(nonce);
  packet.set(nacl.secretbox(utf8("pull"), nonce, key), 24);
  const response = await send(url, b64(packet));
  if (response.length > 4096) throw Error("Unexpected reply");
  const bytes = decode(response);
  const plain = nacl.secretbox.open(bytes.slice(24), bytes.slice(0, 24), key);
  if (!plain) throw Error("Cannot authenticate");
  const msg = JSON.parse(text(plain));
  if (msg.Version !== 1 || msg.Challenge !== b64(nonce) || !valid(msg.Friend))
    throw Error("Stale or invalid snapshot");
  return msg.Friend;
}
module.exports = { parse, pull, valid };
