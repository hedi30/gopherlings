# 118 kv_store

An in-memory key-value store with per-key TTLs and a JSON HTTP API.
Think of it as a toy Redis.

```
$ curl -X PUT localhost:8080/kv/session -d '{"value": "abc", "ttl_seconds": 10}'
$ curl localhost:8080/kv/session
{"key":"session","value":"abc","ttl_seconds":10}
$ curl localhost:8080/kv
{"keys":["session"]}
```

## Store (`store.go`)

| method                 | behaviour                                                             |
|------------------------|-----------------------------------------------------------------------|
| `NewStore(now)`        | nil `now` means `time.Now` (given)                                    |
| `item.expired(now)`    | true when there is an expiry and `now >= expires`                     |
| `Set(k, v, ttl)`       | replaces value **and** expiry; `ttl <= 0` means "never expires"       |
| `Get(k)`               | value, found; expired = not found                                     |
| `TTL(k)`               | time left (0 = no expiry), found                                      |
| `Delete(k)`            | true only if the key was there **and alive**; always removes it       |
| `Keys()`               | live keys, sorted, never nil                                          |
| `Sweep()`              | removes expired entries from the map, returns how many                |

Expiry is lazy: expired entries linger in the map until `Sweep`, but no method may
ever return them. Use `RLock` for reads and `Lock` for writes.

## HTTP API (`api.go`)

All responses with a body are `Content-Type: application/json`.
Errors are `{"error": "<message>"}`.

| request                | success                                              | errors |
|------------------------|------------------------------------------------------|--------|
| `GET /kv`              | 200 `{"keys": [...]}` (empty array, not null)        | - |
| `GET /kv/{key}`        | 200 `{"key", "value", "ttl_seconds"?}`               | 404 `key not found` |
| `PUT /kv/{key}`        | 204, no body                                         | 400, see below |
| `DELETE /kv/{key}`     | 204, no body                                         | 404 `key not found` |
| any other method       | 405 with an `Allow` header - the mux does this for you | |

`ttl_seconds` in GET responses is the remaining time **rounded up** to whole seconds,
omitted for keys without expiry.

### PUT body

```json
{"value": "some string", "ttl_seconds": 1.5}
```

`ttl_seconds` is optional (0 or absent = no expiry) and may be fractional. Rejections (400):

| problem                                           | error message starts with            |
|---------------------------------------------------|--------------------------------------|
| not JSON, wrong types, unknown fields, > 1 MiB    | `invalid JSON`                       |
| no `"value"` field                                | `missing "value"`                    |
| negative `ttl_seconds`                            | `ttl_seconds must not be negative`   |

## Tips

- `mux.HandleFunc("GET /kv/{key}", ...)` + `r.PathValue("key")`.
- `json.NewDecoder(r.Body)` + `dec.DisallowUnknownFields()`; wrap the body in
  `http.MaxBytesReader` first.
- A `*string` field is nil when the key was absent from the JSON.
- `writeJSON` and `writeError` are done: set headers, then the status, then the body.
