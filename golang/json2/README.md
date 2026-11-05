Here’s a complete runnable Go example using `encoding/json/v2` for a VM management API. It demonstrates:

- Strict JSON parsing (reject duplicate keys and invalid UTF-8)

- Rejecting unknown request fields

- Nil slices serialized as `[]`

- `omitempty` vs `omitzero`

- Streaming JSON directly to an HTTP response

- Custom streaming marshaling for a VM type

Requires Go 1.25+ with the `jsonv2` experiment enabled (the v2 packages are experimental in Go 1.25/1.26; Go 1.27 makes them generally available).

```sh
export GOEXPERIMENT=jsonv2
```

### 1. List VMs

```
curl http://localhost:8080/vms
```

Response:

```
{
  "data": [
    {
      "id": "vm-001",
      "name": "monitoring-01",
      "flavor": "c2.large",
      "status": "ACTIVE",
      "labels": {
        "team": "observability"
      }
    }
  ]
}
```

### 2. Create a VM

```
curl -X POST http://localhost:8080/vms \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "worker-01",
    "flavor": "c4.xlarge",
    "labels": {
      "team": "platform",
      "env": "production"
    }
  }'
```

Response:

```
{
  "data": {
    "id": "vm-002",
    "name": "worker-01",
    "flavor": "c4.xlarge",
    "status": "BUILD",
    "labels": {
      "team": "platform",
      "env": "production"
    }
  }
}
```

### 3. Test strict JSON validation

Unknown field:

```
curl -X POST http://localhost:8080/vms \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "vm-01",
    "flavor": "c2.large",
    "is_admin": true
  }'
```

Returns `400 Bad Request` because `is_admin` is not defined in `CreateVMRequest`.

Duplicate field:

```
{
  "name": "vm-01",
  "name": "vm-02",
  "flavor": "c2.large"
}
```

Also rejected by v2.

## What this example demonstrates

|                                   |                                |
| --------------------------------- | ------------------------------ |
| Code                              | JSON v2 benefit                |
| `json.UnmarshalRead`              | Decode from `io.Reader`        |
| `json.MarshalWrite`               | Encode to `io.Writer`          |
| `json.RejectUnknownMembers(true)` | Strict request schema          |
| Nil `[]VM`                        | Serializes as `[]`, not `null` |
| Duplicate JSON names              | Rejected by default            |
| `omitempty`                       | Omits empty JSON values        |
