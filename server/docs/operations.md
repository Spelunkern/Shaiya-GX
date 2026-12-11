# Server accounts, TLS and limits

Structured JSON logs rotate with three backups (16 MiB by default;
`RAPTURE_LOG_MAX_MB` changes this). Debug opcode logs require `RAPTURE_DEBUG=1`.
Remote plaintext requires an explicit `RAPTURE_ALLOW_INSECURE=1`.

## Accounts and TLS

From the server directory, use `build/gx_console account create NAME [--admin]`
or `build/gx_console account password NAME`. Passwords are read without terminal
echo; automation can supply RAPTURE_ACCOUNT_PASSWORD or stdin. Do not place them
in command arguments. Names accept 1–18 UTF-8 bytes, passwords 1–128. Existing
short-password login packets remain compatible; GX adds a bounded authentication
opcode for longer passwords, implemented in both client and server.

Generate certificates with:

```
build/gx_console tls-init -out /private/gx-tls -dns gx.example -ip 127.0.0.1
```

The destination must not exist. Keep CA/server private keys private. Configure
RAPTURE_TLS_CERT and RAPTURE_TLS_KEY using the generated server.env paths in both
services. Certificates expire after 90 days; rotate them before expiry. The CA
lasts five years. Copy only the generated client/network.json and gx-ca.pem to
client data/. The config supports tls, ca_file and server_name. Relative CA paths
resolve beside the configuration file. GX_NETWORK_CONFIG selects another file;
GX_TLS, GX_TLS_CA and GX_TLS_SERVER_NAME override its fields. System trust works
with GX_TLS=1. Invalid certificates never fall back to plaintext. GX_TLS=0 selects development plaintext only when no CA or server name is
configured; configured trust always requires TLS. Existing loopback installations need no changes.

## Limits

All policy values are validated at startup. Defaults are 200 login connections,
1,200 world connections, 32 concurrent connections/IP, 120 new connections/IP/minute,
30 login attempts/IP/minute and 10/account/minute. World input allows 512 frames
and 1 MiB/second; ordered output allows 256 packets and 1 MiB including in-flight
bytes. Economy commands allow 20/second per world connection, including trade,
market, social, PvP reward claims, and shortcut updates. The server ends the
connection when the budget is exceeded and discards remaining buffered commands.
Slow clients disconnect on output overflow.

Overrides: RAPTURE_LOGIN_MAX_CONNECTIONS, RAPTURE_WORLD_MAX_CONNECTIONS,
RAPTURE_CONNECTIONS_PER_IP, RAPTURE_CONNECTIONS_PER_IP_PER_MINUTE,
RAPTURE_LOGIN_ATTEMPTS_PER_IP, RAPTURE_LOGIN_ATTEMPTS_PER_ACCOUNT,
RAPTURE_INPUT_FRAMES_PER_SECOND, RAPTURE_INPUT_BYTES_PER_SECOND,
RAPTURE_OUTPUT_PACKETS, RAPTURE_OUTPUT_BYTES and
RAPTURE_ECONOMY_ACTIONS_PER_SECOND. Adjust shared-NAT limits using measurements.
These are resource limits, not a measured maximum player capacity.
