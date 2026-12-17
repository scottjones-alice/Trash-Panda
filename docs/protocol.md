# Local snapshot protocol v1

This prototype supports a user-initiated refresh from Windows to one phone. Each invocation issues fresh credentials. There is no trust database, discovery, live stream, travel, merge or mobile-to-desktop write.

## Shared data

A snapshot is UTF-8 JSON with case-sensitive names. Version is integer 1. Challenge is the standard padded base64 of the 24-byte request nonce. Friend contains ID (32 lowercase hexadecimal digits), Name (1 to 80 UTF-16 code units), Curiosity and Sleepiness (integers from 0 to 100). Device placement, quiet mode, mood, current action and screen size stay local. The receiver validates the data before presenting a replacement confirmation. Cancel preserves local data. A refresh replaces local edits to the imported fields. The receiver sets local mood to Curious.

## Exchange

1. Start Pair.exe after creating the Windows profile. The helper snapshots the file once, binds one private IPv4 interface on TCP 47632, and displays a QR and text invitation formatted as `tp1:<address>:<base64 key>`. The 32-byte random key is a bearer secret. Keep the screen and terminal history private.
2. The client restricts the destination to canonical RFC1918 IPv4. Generate a fresh 24-byte random nonce. POST standard base64 of nonce followed by NaCl secretbox output for UTF-8 `pull` to `http://<address>:47632/v1/pull`. Use XSalsa20-Poly1305 with the 16-byte tag before the ciphertext. Never send the invitation or key in the HTTP request.
3. After authenticating the request, atomically consume the session. Return base64 of a fresh 24-byte response nonce followed by secretbox output over the snapshot under the same key. Verify authentication, version and exact challenge before import. Unauthenticated requests cannot claim the session. The helper closes after one successful request or 120 seconds. A dropped response requires a new invitation.
4. The trusted display and scan act as the out-of-band channel. HTTP exposes endpoints, timing and lengths. Anyone who sees the invitation can race the intended phone. Recorded traffic can be decrypted if the invitation leaks. No forward secrecy, denial-of-service protection or independent security audit. Use only on a trusted private LAN. Never port-forward. Do not relax system network security to enable the preview.

The embedded interface consumes the same identity fields. Its transport is deferred. Future durable pairing needs mutually authenticated device keys, user approval, revocation, replay counters and deletion semantics before bidirectional updates.
