# prouter-cli

Prompt requests get routed to named handlers by prefix, and every decision lands in one JSON line.

```
$ prouter route --rules routes.ini --prompt "/billing refund please"
{
  "prompt": "/billing refund please",
  "handler": "billing-bot",
  "prefix": "/billing",
  "fallback": false,
  "at": "2024-05-02T09:14:03Z"
}
```

Rules live in `routes.ini`, one `prefix => handler` per line; `default => triage` catches the rest. For HTTP, run `prouter serve --rules routes.ini --addr 127.0.0.1:8080` and POST `{"prompt": "..."}` to `/route`.

Source: https://github.com/ladislamov/prouter-cli
