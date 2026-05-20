# w-popularity-parser-marketmaker-auth

Tracks the registered-user count of [auth.marketmaker.cc](https://auth.marketmaker.cc) — a project-level "audience" metric for w_popularity.

## Endpoint

`GET https://auth.marketmaker.cc/api/v1/stats/users-count` → `{"count": N}`

Public, no auth needed, 30-second cache on the upstream side.

## Field mapping

| Source | `ChannelSnapshot` |
|---|---|
| `count` | `Followers` |
| `endpoint`, `metric=registered_users` | `Raw` |

`PostsCount`, `TotalLikes`, etc. are zero — this is a single aggregate
number, not a posting account.

## Usage

```go
import parser "github.com/suenot/w-popularity-parser-marketmaker-auth"

p := parser.New(parser.Config{})
snap, err := p.FetchChannel(ctx, "marketmaker")
// snap.Followers == total registered users on auth.marketmaker.cc
```

The `handle` argument is a label only; the API call is the same regardless.

## License

MIT
