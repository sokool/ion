# ion

A Go toolkit for common backend tasks: HTTP clients, JSON, SQL, caching, background jobs,
logging, metrics, pub/sub, and LLM integrations. The toolkit lives in the `ion` package,
language models in `ion/llm`.

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/sokool/ion
```

## Quick start

Make an HTTP request and read the JSON response:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/sokool/ion"
)

func main() {
	ctx, cancel := context.WithTimeout(ion.Shutdown, 10*time.Second)
	defer cancel()

	api, err := ion.APIFromURL("https://jsonplaceholder.typicode.com")
	if err != nil {
		log.Fatal(err)
	}

	post, err := api.Endpoint("/posts/%d", 1).Context(ctx).Get()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(post.Text("title"))
}
```

`API.Endpoint` uses `ion.Meta` request bodies and `ion.JSON` responses. For typed request
and response values, use `ion.NewEndpoint[Request, Response](url)`.

Endpoints support headers, query parameters, custom methods, response caching, and custom
error handlers. Set a context deadline explicitly; the HTTP client has no default timeout.

## Features

| Area | Main APIs |
| --- | --- |
| HTTP clients | `APIFromURL`, `NewAPI`, `NewEndpoint`, `JSONEndpoint` |
| JSON | `JSON`, `Meta`, path selection, decoding, mutation, merging, iteration |
| SQL | `SQL[T]`, `RDBMS.Connection`, `RDBMS.Transaction`, `RDBMS.SQLWrapVars` |
| Storage | `Store`, `UseStore`, `Get`, `Set`, global `Cache` |
| Asynchronous tasks | `NewJobs`, global `Tasks`, `Batch`, `ErrFatal` |
| Logging | `NewLogger`, backed by [`sokool/log`](https://github.com/sokool/log) |
| Metrics | `NewMetrics`, global `Metrics`, Prometheus-compatible HTTP handler |
| Messaging | `Topic[T]`, `NewTopic`, `PubSub`, `UsePubSub` |
| Coordination | `Locker`, `UseLocker`, `Limiter`, `UseLimiter` |
| LLMs | package `llm`: `Agent`, `Chat`, `Tools`, `Vendors`, `Completer` |
| Other helpers | `URL`, `Text`, `Errorf`, `UUID`, `Reflect`, `Cast` |

## JSON

`JSON` wraps JSON bytes and provides path-based access without defining a struct first.
Paths support dot notation and GJSON queries.

The following snippets assume the `ion` import and run inside a function.

```go
data := ion.JSON(`{"user":{"name":"Ada"},"tags":["go","backend"]}`)

fmt.Println(data.Text("user.name")) // Ada
fmt.Println(data.Select("tags.0"))  // "go"

if err := data.Set("user.active", true); err != nil {
	return err
}

var user struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}
if err := data.Select("user").To(&user); err != nil {
	return err
}
```

Use `ion.Meta` for JSON objects built in Go:

```go
body := ion.Meta{"name": "Ada", "active": true}
fmt.Println(body.JSON().Text("name")) // Ada
```

## Storage and adapters

`ion.Set` JSON-encodes values; `ion.Get` decodes them into a destination pointer.
`Set` returns the byte count or `-1` on error. `Get` returns the byte count, `0` for
a missing key, or `-1` on error.

```go
ctx := ion.Shutdown
if ion.Set(ctx, "user:42", ion.Meta{"name": "Ada"}) < 0 {
	return fmt.Errorf("could not store user")
}

var user ion.Meta
if n := ion.Get(ctx, "user:42", &user); n > 0 {
	fmt.Println(user["name"])
}
```

The default store is an in-memory map. It **does not expire entries or synchronize
concurrent access**. Register a suitable `Store` with `ion.UseStore` before using caching
in concurrent applications or relying on TTLs.

Other infrastructure can also be replaced through `UsePubSub`, `UseLocker`, and
`UseLimiter`. Configure these global adapters at startup, before starting workers.
The default locker creates a new local mutex per call; it does not coordinate separate
calls or processes. Cross-worker locking requires a custom adapter.

## Asynchronous tasks

Register tasks during initialization, then start the application with `Execute`.
Tasks use `ion.JobFunc` (`func(ion.Context) error`) and should stop on cancellation.

```go
func init() {
	ion.Tasks.
		Add("consumer", consume).
		Add("heartbeat", heartbeat, "30m").
		Add("cleanup", cleanup, "Monday 08:00", "Friday 16:00")
}

func main() {
	if err := ion.Tasks.Execute(); err != nil {
		log.Fatal(err)
	}
}
```

- Without events, a task runs once per application instance, without a distributed lock.
- Schedules run immediately when no previous state exists. Busy slots are skipped;
  executions of the same task never overlap within a manager.
- Ordinary errors are logged. Return `ion.ErrFatal.New("consumer: %w", err)` to cancel
  all tasks and return the error from `Execute` after shutdown.
- `Terminate("name")` stops selected tasks; `Terminate()` stops all.
  `Execute` waits for them to finish.

Scheduled tasks require a concurrency-safe store. Coordination across application
instances also requires a custom locker adapter.

Use `ion.NewJobs(ctx)` for a registry with its own lifetime. For a one-off group of
concurrent calls, `Batch` collects successful results and joins errors without registration:

```go
results, err := ion.Tasks.Batch(ctx, fetchPrimary, fetchReplica)
```

## Metrics

Record counters, histograms, and summaries, and expose them over HTTP:

```go
ion.Metrics.Count(`requests_total{service=%q}`, 1, "example")
ion.Metrics.Histogram("request_duration_seconds", 0.025)

mux := http.NewServeMux()
mux.Handle("/metrics", ion.Metrics)
```

The handler exports Prometheus-compatible application and process metrics.

## SQL

`SQL[T]` represents a query with typed results. Parameters use `${Field}` markers by
default; ion resolves them from the supplied value and replaces them with `$1`, `$2`,
and so on. Use `RDBMS.SQLWrapVars` to change the marker delimiters.

- Register a `database/sql` driver in your application; ion does not bundle drivers.
- `RDBMS.Connection(ctx)` looks for `POSTGRES_URL`, then `MYSQL_URL`. An explicit name
  such as `RDBMS.Connection(ctx, "analytics")` selects `ANALYTICS_URL`.
- The URL scheme must match the registered SQL driver name.
- Typed reads expect one JSON column per row, decoded into `T`, rather than one column
  per struct field.
- Queries use PostgreSQL-style numbered placeholders; changing marker delimiters does
  not change the generated placeholder syntax.
- SQL query methods and transaction callbacks are no-ops in Go test binaries; reads return
  empty results and streams close immediately.
- `RDBMS.Transaction(ctx, fn, "analytics")` runs `fn` in a transaction on
  `ANALYTICS_URL`. The callback receives a transaction context; ordinary `Read` and
  `Write` calls using that context participate in the transaction. A query-level
  `connection=` directive must match the transaction connection.

## LLM integrations

Package `llm` addresses every model as `vendor/model`. Import the adapters you need; each
one registers its vendor when its URL variable is set.

| Vendor | Package | Variable | Example URL |
| --- | --- | --- | --- |
| `openai` | `llm/openai` | `OPENAI_URL` | `https://bearer:KEY@api.openai.com` |
| `anthropic` | `llm/anthropic` | `ANTHROPIC_URL` | `https://x-api-key:KEY@api.anthropic.com` |
| `google` | `llm/google` | `GEMINI_URL` | `https://x-goog-api-key:KEY@generativelanguage.googleapis.com` |
| `xai` | `llm/xai` | `XAI_URL` | `https://bearer:KEY@api.x.ai` |
| `opencode` | `llm/opencode` | `OPENCODE_URL` | `https://bearer:KEY@opencode.ai/inference` |

`llm/xai` and `llm/opencode` reuse the other adapters, so importing them also registers
those vendors whose variables are set.

```go
import (
	"github.com/sokool/ion"
	"github.com/sokool/ion/llm"
	_ "github.com/sokool/ion/llm/openai"
)

type City struct {
	Name string `json:"name" jsonschema_description:"city name"`
}

type Forecast struct {
	Celsius int `json:"celsius"`
}

var tools llm.Tools
tools.Use("weather", "Current weather", func(ctx ion.Context, c City) (Forecast, error) {
	return Forecast{Celsius: 4}, nil
})

agent := llm.Agent{Model: "openai/gpt-5.2", Instruction: "Answer briefly.", Tools: &tools}

answer, err := agent.Ask[string](ctx, "What is the weather in Gdansk?") // text
forecast, err := agent.Ask[Forecast](ctx, "And in Sopot?")             // structured
reply, err := agent.Chat("user-42").Ask[string](ctx, "Thanks!")         // remembered
```

- Tool arguments and structured answers follow the `json` tags of the struct. Fields are
  required unless tagged `omitempty`; `jsonschema_description` and `jsonschema:"enum=a"`
  describe them further. An error returned by a tool is reported to the model.
- `Agent.Steps` limits model calls per question (10 by default). `Agent.Cache` reuses
  replies to identical prompts. `Agent.Options` adds vendor specific request fields.
- `Chat` keeps its history in `ion.Cache` and saves it after every tool round. Register a
  persistent `Store` with `UseStore` to keep it across restarts.
- Errors match `llm.ErrTruncated`, `llm.ErrRefused` and `llm.ErrSteps` with `errors.Is`.
- Token counts are exposed as the `llm_tokens` metric.
- Another service speaking one of these APIs can be added under its own name, for example
  `llm.Vendors.Use("proxy", openai.NewCompleter(ion.MustAPI("PROXY_URL")))`.

## Runtime configuration

| Variable | Purpose |
| --- | --- |
| `APP_NAME` | Tag for the package-level logger. |
| `ION_ENVIRONMENT` | `production` or `demo` makes `InProduction()` return true. |
| `WEBSITE` | Base string prepended by `Website(path, args...)`. |
| `POSTGRES_URL`, `MYSQL_URL` | Default SQL connection URLs. |
| `OPENAI_URL`, `ANTHROPIC_URL`, `GEMINI_URL`, `XAI_URL`, `OPENCODE_URL` | LLM API connection settings. |

`NewAPI("SERVICE_URL")` reads any application-defined environment variable containing
an API URL. API URLs can include options such as `Cache=5m`, `Name=Service`, and
`Header.Accept=application/json`. Bearer authentication can be specified using URL
credentials in the form `https://bearer:TOKEN@api.example.com`.

## Development

```sh
go test ./...
```

See the [package reference](https://pkg.go.dev/github.com/sokool/ion) for exported APIs.
