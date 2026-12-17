# typesense-go

[![Test](https://github.com/typesense/typesense-go/actions/workflows/tests.yml/badge.svg?branch=master)](https://github.com/typesense/typesense-go/actions/workflows/tests.yml)
[![GoReportCard Status](https://goreportcard.com/badge/github.com/typesense/typesense-go/v4)](https://goreportcard.com/report/github.com/typesense/typesense-go/v4)
[![Go Reference](https://pkg.go.dev/badge/github.com/typesense/typesense-go/v4.svg)](https://pkg.go.dev/github.com/typesense/typesense-go/v4)
[![GitHub release](https://img.shields.io/github/v/release/typesense/typesense-go)](https://github.com/typesense/typesense-go/releases/latest)
[![Gitter](https://badges.gitter.im/typesense-go/community.svg)](https://gitter.im/typesense-go/community)

Go client for the Typesense API: https://github.com/typesense/typesense

[Typesense](https://typesense.org) is an open source search engine for developers and AI agents. It combines typo-tolerant keyword search with vector, semantic, hybrid, and geo search through one REST API. The quickest way to get a server is [Typesense Cloud](https://cloud.typesense.org), which runs it as a managed cluster. The server is open source, so you can also self-host it.

## Documentation

- [Typesense API reference](https://typesense.org/docs/latest/api/): every endpoint, with Go examples.
- [Go client reference](https://pkg.go.dev/github.com/typesense/typesense-go/v4/typesense): the generated reference for this package on pkg.go.dev.
- [Build a search application](https://typesense.org/docs/guide/building-a-search-application.html): a walk-through from creating a collection to the first search.
- [llms.txt](https://typesense.org/docs/llms.txt): an index of the documentation for LLMs and coding agents. [llms-full.txt](https://typesense.org/docs/llms-full.txt) has the whole documentation in one file.
- Markdown with only Go samples: on docs pages that have code samples, replace `.html` with `.go.md`, for example [search.go.md](https://typesense.org/docs/latest/api/search.go.md).

## Installation

```
go get github.com/typesense/typesense-go/v4/typesense
```

typesense-go v4 supports Typesense Server 30.2. To upgrade from v3, follow the [migration guide](MIGRATION.md).

## Get a Typesense server

To use this client you need a Typesense host and an API key.

- **Typesense Cloud:** a managed cluster, with no servers to run or upgrade. [Create a cluster](https://cloud.typesense.org), then generate API keys from the cluster's page. Your nodes look like `xxx.a1.typesense.net`, on port `443` over `https`. A new account can start with a free-tier cluster.
- **Self-hosted:** run the open source server on your own infrastructure. With Docker:

  ```shell
  docker run -p 127.0.0.1:8108:8108 -v "$(pwd)/typesense-data:/data" typesense/typesense:30.2 \
    --data-dir /data --api-key=xyz --enable-cors
  ```

  Your node is then `localhost`, on port `8108` over `http`. See the [installation guide](https://typesense.org/docs/guide/install-typesense.html) for packages and binaries.

Both run the same server and API, so this client works the same with either.

## Usage

Import the package into your code:

```go
import "github.com/typesense/typesense-go/v4/typesense"
```

Create new client:

```go
client := typesense.NewClient(
	typesense.WithServer("https://xxx.a1.typesense.net:443"), // local server: "http://localhost:8108"
	typesense.WithAPIKey("YOUR_API_KEY"))
```

New client with advanced configuration options (see godoc):

```go
client := typesense.NewClient(
		typesense.WithServer("http://localhost:8108"),
		typesense.WithAPIKey("<API_KEY>"),
		typesense.WithConnectionTimeout(5*time.Second),
		typesense.WithCircuitBreakerMaxRequests(50),
		typesense.WithCircuitBreakerInterval(2*time.Minute),
		typesense.WithCircuitBreakerTimeout(1*time.Minute),
	)
```

New client with multi-node configuration options:

```go
client := typesense.NewClient(
		typesense.WithNearestNode("https://xxx.a1.typesense.net:443"),
		typesense.WithNodes([]string{
			"https://xxx-1.a1.typesense.net:443",
			"https://xxx-2.a1.typesense.net:443",
			"https://xxx-3.a1.typesense.net:443",
		}),
		typesense.WithAPIKey("<API_KEY>"),
		typesense.WithNumRetries(5),
		typesense.WithRetryInterval(1*time.Second),
		typesense.WithHealthcheckInterval(2*time.Minute),
	)
```

You can also find some examples in [integration tests](https://github.com/typesense/typesense-go/tree/master/typesense/test).

### Create a collection

```go
	schema := &api.CollectionSchema{
		Name: "companies",
		Fields: []api.Field{
			{
				Name: "company_name",
				Type: "string",
			},
			{
				Name: "num_employees",
				Type: "int32",
			},
			{
				Name:  "country",
				Type:  "string",
				Facet: pointer.True(),
			},
		},
		DefaultSortingField: pointer.String("num_employees"),
	}

	client.Collections().Create(context.Background(), schema)
```

### Typed document operations

In `v2.0.0`+, the client allows you to define a document struct to be used type for some of the document operations.

To do that, you've to use `typesense.GenericCollection`:

```go
type companyDocument struct {
    ID           string `json:"id"`
    CompanyName  string `json:"company_name"`
    NumEmployees int    `json:"num_employees"`
    Country      string `json:"country"`
}

// doc is a typed document
doc, err := typesense.GenericCollection[*companyDocument](client, "companies").Document("123").Retrieve(context.Background())
```

### Index a document

```go
	document := struct {
		ID           string `json:"id"`
		CompanyName  string `json:"company_name"`
		NumEmployees int    `json:"num_employees"`
		Country      string `json:"country"`
	}{
		ID:           "123",
		CompanyName:  "Stark Industries",
		NumEmployees: 5215,
		Country:      "USA",
	}

	client.Collection("companies").Documents().Create(context.Background(), document, &api.DocumentIndexParameters{})
```

### Upserting a document

```go
	newDocument := struct {
		ID           string `json:"id"`
		CompanyName  string `json:"company_name"`
		NumEmployees int    `json:"num_employees"`
		Country      string `json:"country"`
	}{
		ID:           "123",
		CompanyName:  "Stark Industries",
		NumEmployees: 5215,
		Country:      "USA",
	}

	client.Collection("companies").Documents().Upsert(context.Background(), newDocument, &api.DocumentIndexParameters{})
```

### Search a collection

```go
	searchParameters := &api.SearchCollectionParams{
		Q:        pointer.String("stark"),
		QueryBy:  pointer.String("company_name"),
		FilterBy: pointer.String("num_employees:>100"),
		SortBy:   pointer.String("num_employees:desc"),
	}

	client.Collection("companies").Documents().Search(context.Background(), searchParameters)
```

for the supporting multiple `QueryBy` params, you can add `,` after each field

```go
	searchParameters := &api.SearchCollectionParams{
		Q:        pointer.String("stark"),
		QueryBy:  pointer.String("company_name, country"),
		FilterBy: pointer.String("num_employees:>100"),
		SortBy:   pointer.String("num_employees:desc"),
	}

	client.Collection("companies").Documents().Search(context.Background(), searchParameters)
```

### Run several searches in one request

`Perform` returns one result per search, in request order. `PerformUnion` merges the hits of every search into one `*api.SearchResult`.

```go
	searches := api.MultiSearchSearchesParameter{
		Searches: []api.MultiSearchCollectionParameters{
			{
				Collection: pointer.String("companies"),
				Q:          pointer.String("stark"),
				QueryBy:    pointer.String("company_name"),
			},
			{
				Collection: pointer.String("companies"),
				Q:          pointer.String("wayne"),
				QueryBy:    pointer.String("company_name"),
			},
		},
	}

	client.MultiSearch.Perform(context.Background(), &api.MultiSearchParams{}, searches)

	client.MultiSearch.PerformUnion(context.Background(), &api.MultiSearchParams{PerPage: pointer.Int(10)}, searches)
```

A union follows these rules:

- The server reads `Page`, `PerPage`, `Offset`, `Limit` and `LimitHits` only from the common parameters in the second argument. It ignores them on each search.
- Every search sorts on the same number of fields, with the same types in the same order. Otherwise the server answers 400.

When `Union` is true, `Perform` returns an error without sending the request. See [federated and multi-search](https://typesense.org/docs/30.2/api/federated-multi-search.html) for more on unions.

### Retrieve a document

```go
client.Collection("companies").Document("123").Retrieve(context.Background())
```

### Update a document

```go
	document := struct {
		CompanyName  string `json:"company_name"`
		NumEmployees int    `json:"num_employees"`
	}{
		CompanyName:  "Stark Industries",
		NumEmployees: 5500,
	}

	client.Collection("companies").Document("123").Update(context.Background(), document, &api.DocumentIndexParameters{})
```

### Delete an individual document

```go
client.Collection("companies").Document("123").Delete(context.Background())
```

### Delete a bunch of documents

```go
filter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}
client.Collection("companies").Documents().Delete(context.Background(), filter)
```

### Retrieve a collection

```go
client.Collection("companies").Retrieve(context.Background())
```

### Export documents from a collection

```go
client.Collection("companies").Documents().Export(context.Background(), &api.ExportDocumentsParams{})
```

### Import documents into a collection

The documents to be imported can be either an array of document objects or be formatted as a newline delimited JSON string (see [JSONL](https://jsonlines.org)).

Import an array of documents:

```go
	documents := []interface{}{
		struct {
			ID           string `json:"id"`
			CompanyName  string `json:"company_name"`
			NumEmployees int    `json:"num_employees"`
			Country      string `json:"country"`
		}{
			ID:           "123",
			CompanyName:  "Stark Industries",
			NumEmployees: 5215,
			Country:      "USA",
		},
	}
	params := &api.ImportDocumentsParams{
		Action:    pointer.Any(api.IndexActionCreate),
		BatchSize: pointer.Int(40),
	}

	client.Collection("companies").Documents().Import(context.Background(), documents, params)
```

Import a JSONL file:

```go
	params := &api.ImportDocumentsParams{
		Action:    pointer.Any(api.IndexActionCreate),
		BatchSize: pointer.Int(40),
	}
	importBody, err := os.Open("documents.jsonl")
	// defer close, error handling ...

	client.Collection("companies").Documents().ImportJsonl(context.Background(), importBody, params)
```

### List all collections

```go
client.Collections().Retrieve(context.Background(), &api.GetCollectionsParams{})
```

### Create an analytics rule

An analytics rule tells the server which events to record for a collection. This rule records click events on `companies`:

```go
	rule := &api.AnalyticsRuleCreate{
		Name:       "company-clicks",
		Type:       api.AnalyticsRuleTypeLog,
		EventType:  "click",
		Collection: "companies",
	}
	client.Analytics().Rules().Create(context.Background(), rule)
```

When the server rejects the rule, `Create` returns `*typesense.HTTPError`. A second rule with the same name gets status 400 and `Rule already exists`.

`api.AnalyticsRuleTypeCounter`, `api.AnalyticsRuleTypePopularQueries` and `api.AnalyticsRuleTypeNohitsQueries` need `Params` as well. A counter rule needs `CounterField` and a `Weight` above 0. The two query rules need a `DestinationCollection` that exists and a `Limit` above 0. See [analytics and query suggestions](https://typesense.org/docs/30.2/api/analytics-query-suggestions.html) for what each type records.

### Create several analytics rules

```go
	responses, err := client.Analytics().Rules().CreateMany(context.Background(), []*api.AnalyticsRuleCreate{
		{Name: "company-visits", Type: api.AnalyticsRuleTypeLog, EventType: "visit", Collection: "companies"},
		{Name: "company-conversions", Type: api.AnalyticsRuleTypeLog, EventType: "conversion", Collection: "companies"},
	})
	// error handling ...
	for i, response := range responses {
		if response.Error != "" {
			fmt.Printf("rule %d was rejected: %s\n", i, response.Error)
		}
	}
```

The server answers 200 even when it rejects some of the rules. Responses come back in request order, and a rejected rule has `Error` set. The server creates the other rules anyway.

### Create or update an analytics rule

`Upsert` creates the rule, or merges the request into the stored rule with that name. An update can't change `Type`, `Collection` or `EventType`.

```go
	rule := &api.AnalyticsRuleCreate{
		Name:       "company-clicks",
		Type:       api.AnalyticsRuleTypeLog,
		EventType:  "click",
		Collection: "companies",
		RuleTag:    pointer.String("homepage"),
	}
	client.Analytics().Rules().Upsert(context.Background(), "company-clicks", rule)
```

### List analytics rules

Pass `nil` to list every rule, or a `RuleTag` to list only the rules with that tag:

```go
client.Analytics().Rules().Retrieve(context.Background(), nil)

client.Analytics().Rules().Retrieve(context.Background(), &api.RetrieveAnalyticsRulesParams{RuleTag: pointer.String("homepage")})
```

### Retrieve an analytics rule

```go
client.Analytics().Rule("company-clicks").Retrieve(context.Background())
```

When no rule has that name, the server answers 400 with `Rule not found`, and `Retrieve` returns `*typesense.HTTPError`.

### Update an analytics rule

`Update` merges the fields you set into the stored rule. When no rule has that name, the server answers 400 and `Update` returns `*typesense.HTTPError`. Use `Rules().Upsert` to create a rule.

```go
	update := &api.AnalyticsRuleUpdate{RuleTag: pointer.String("search-page")}
	client.Analytics().Rule("company-clicks").Update(context.Background(), update)
```

### Delete an analytics rule

```go
client.Analytics().Rule("company-clicks").Delete(context.Background())
```

### Drop a collection

```go
client.Collection("companies").Delete(context.Background())
```

### Create an API Key

```go
	keySchema := &api.ApiKeySchema{
		Description: "Search-only key.",
		Actions:     []string{"documents:search"},
		Collections: []string{"companies"},
		ExpiresAt:   pointer.Int64(time.Now().AddDate(0, 6, 0).Unix()),
	}

	client.Keys().Create(context.Background(), keySchema)
```

### Retrieve an API Key

```go
client.Key(1).Retrieve(context.Background())
```

### List all keys

```go
client.Keys().Retrieve(context.Background())
```

### Delete API Key

```go
client.Key(1).Delete(context.Background())
```

### Create or update a curation set

A curation set holds rules that pin or hide documents for matching queries. The server applies a curation set to each collection that lists it in `curation_sets`. The generated `api.CollectionSchema` has no field for `curation_sets` yet. Step 5 of the [migration guide](MIGRATION.md#5-move-overrides-to-a-curation-set) sets it with a raw request. See [curation](https://typesense.org/docs/30.2/api/curation.html) for the rule options.

```go
	curationSet := &api.CurationSetCreateSchema{
		Items: []api.CurationItemCreateSchema{
			{
				Id: pointer.String("customize-apple"),
				Rule: api.CurationRule{
					Query: pointer.String("apple"),
					Match: pointer.Any(api.CurationRuleMatchExact),
				},
				Includes: &[]api.CurationInclude{
					{
						Id:       "422",
						Position: 1,
					},
					{
						Id:       "54",
						Position: 2,
					},
				},
				Excludes: &[]api.CurationExclude{
					{
						Id: "287",
					},
				},
			},
		},
	}

	client.CurationSets().Upsert(context.Background(), "company-curations", curationSet)
```

### Create or update a curation set item

```go
	item := &api.CurationItemCreateSchema{
		Rule: api.CurationRule{
			Query: pointer.String("phone"),
			Match: pointer.Any(api.CurationRuleMatchContains),
		},
		Excludes: &[]api.CurationExclude{{Id: "287"}},
	}
	client.CurationSet("company-curations").Item("hide-287").Upsert(context.Background(), item)
```

### Retrieve a curation set

```go
client.CurationSet("company-curations").Retrieve(context.Background())
```

### List all curation sets

```go
client.CurationSets().Retrieve(context.Background())
```

### List the items of a curation set

```go
client.CurationSet("company-curations").Items().Retrieve(context.Background())
```

### Delete a curation set item

```go
client.CurationSet("company-curations").Item("hide-287").Delete(context.Background())
```

### Delete a curation set

```go
client.CurationSet("company-curations").Delete(context.Background())
```

### Create or Update an alias

```go
	body := &api.CollectionAliasSchema{CollectionName: "companies_june11"}
	client.Aliases().Upsert(context.Background(), "companies", body)
```

### Retrieve an alias

```go
client.Alias("companies").Retrieve(context.Background())
```

### List all aliases

```go
client.Aliases().Retrieve(context.Background())
```

### Delete an alias

```go
client.Alias("companies").Delete(context.Background())
```

### Create or update a synonym set

A synonym set holds synonym rules. A search uses the synonym sets in its collection's `SynonymSets` field, plus any it names in the `SynonymSets` search parameter. See [synonyms](https://typesense.org/docs/30.2/api/synonyms.html) for the rule options.

```go
	synonymSet := &api.SynonymSetCreateSchema{
		Items: []api.SynonymItemSchema{
			{
				Id:       "coat-synonyms",
				Synonyms: []string{"blazer", "coat", "jacket"},
			},
		},
	}
	client.SynonymSets().Upsert(context.Background(), "clothing-synonyms", synonymSet)
```

### Create or update a one-way synonym in a synonym set

```go
	synonym := &api.SynonymItemUpsertSchema{
		Root:     pointer.String("blazer"),
		Synonyms: []string{"blazer", "coat", "jacket"},
	}
	client.SynonymSet("clothing-synonyms").Item("coat-synonyms").Upsert(context.Background(), synonym)
```

### Retrieve a synonym

```go
client.SynonymSet("clothing-synonyms").Item("coat-synonyms").Retrieve(context.Background())
```

### List all synonyms in a synonym set

```go
client.SynonymSet("clothing-synonyms").Items().Retrieve(context.Background())
```

### Delete a synonym

```go
client.SynonymSet("clothing-synonyms").Item("coat-synonyms").Delete(context.Background())
```

### Delete a synonym set

```go
client.SynonymSet("clothing-synonyms").Delete(context.Background())
```

### Create or update a stopwords set

```go
	stopwords := &api.StopwordsSetUpsertSchema{
		Locale:    pointer.String("en"),
		Stopwords: []string{"Germany", "France", "Italy", "United States"},
	}
	client.Stopwords().Upsert(context.Background(), "stopword_set1", stopwords)
```

### Retrieve a stopwords set

```go
client.Stopword("stopword_set1").Retrieve(context.Background())
```

### List all stopwords sets

```go
client.Stopwords().Retrieve(context.Background())
```

### Delete a stopwords set

```go
client.Stopword("stopword_set1").Delete(context.Background())
```

### Create or update a preset

```go
preset := &api.PresetUpsertSchema{}
preset.Value.FromMultiSearchSearchesParameter(api.MultiSearchSearchesParameter{
		Searches: []api.MultiSearchCollectionParameters{
			{
				Collection: pointer.String("books"),
			},
		},
	})
// or: preset.Value.FromSearchParameters(api.SearchParameters{Q: "Books"})

client.Presets().Upsert(context.Background(), "listing-view-preset", preset)
```

### Retrieve a preset

```go
client.Preset("listing-view-preset").Retrieve(context.Background())
```

### List all presets

```go
client.Presets().Retrieve(context.Background())
```

### Delete a preset

```go
client.Preset("listing-view-preset").Delete(context.Background())
```

### Create snapshot (for backups)

```go
client.Operations().Snapshot(context.Background(), "/tmp/typesense-data-snapshot")
```

### Re-elect Leader

```go
client.Operations().Vote(context.Background())
```

### Cluster Metrics

```go
client.Metrics().Retrieve(context.Background())
```

### API Stats

```go
client.Stats().Retrieve(context.Background())
```

## Using Typesense with AI coding agents

Coding agents write better Typesense code when they read the current docs instead of relying on training data.

- Add this to your project's `AGENTS.md` (or `CLAUDE.md`, `.cursor/rules`, or your agent's equivalent):

  ```markdown
  This project uses Typesense through the github.com/typesense/typesense-go/v4 Go client (https://github.com/typesense/typesense-go).
  - Docs index for agents: https://typesense.org/docs/llms.txt
  - Go examples: on Typesense docs pages that have code samples, replace .html with .go.md, e.g. https://typesense.org/docs/latest/api/search.go.md
  - Use a search-only API key in any client-side code; keep the admin key on the server.
  ```

- If you use Typesense Cloud, connect your agent to the [Typesense Cloud MCP server](https://typesense.org/docs/guide/typesense-cloud/mcp-server.html) so it can create clusters and collections, import and search data, and manage API keys, within the permissions you grant when you connect it. In Claude Code, add the server:

  ```shell
  claude mcp add --transport http typesense-cloud https://cloud.typesense.org/mcp/v1
  ```

  Then open a new Claude Code session, run `/mcp`, select `typesense-cloud`, and choose Authenticate. The guide covers Codex, Cursor, VS Code, ChatGPT, and other MCP clients.

## Contributing

Bug reports and pull requests are welcome on GitHub at https://github.com/typesense/typesense-go.

#### Development Workflow Setup

Install dependencies,

```bash
go mod download
```

Update the generated files,

```bash
go generate ./...
```

Run all tests

```bash
# In Windows Powershell
# $env:TYPESENSE_API_KEY="xyz"
# $env:TYPESENSE_URL="http://localhost:8108"

export TYPESENSE_URL="http://localhost:8108"
export TYPESENSE_API_KEY="xyz"

go test ./... -tags=integration -v
```

## License

`typesense-go` is distributed under the Apache 2 license.
