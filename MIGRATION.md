# Migrate from typesense-go v3 to v4

typesense-go v4 works with Typesense Server 30 and is tested against 30.2. This guide takes a program written for v3.2.0 to v4. Follow the steps in order. After step 1, the compiler points at most of what is left. Steps 9 and 10 cover changes that compile but behave differently.

If you use `v4.0.0-alpha2`, read [Upgrade from v4.0.0-alpha2](#upgrade-from-v400-alpha2) instead.

To see every incompatible change, run `scripts/apidiff.sh v3.2.0 HEAD -incompatible` in a clone of this repository.

## What changed on the server

Typesense 30 moved synonyms and overrides out of collections and into sets. Server 30.2 has no `/collections/{name}/synonyms` or `/collections/{name}/overrides` endpoints. The v3 `Synonyms()` and `Overrides()` calls get a 404 from it.

A 30.x server that starts on data from an older version converts that data:

- It moves a collection's synonyms into a synonym set named `<collection>_synonyms_index` and links the set to the collection.
- It moves a collection's overrides into a curation set named `<collection>_curations_index` and links that set too.
- It rewrites each stored analytics rule in the new format. Step 6 says how it names the new rules.

## 1. Change the module path

Rewrite each import of `github.com/typesense/typesense-go/v3` to `/v4`, then update `go.mod`. Run these commands from your module root:

```sh
grep -rl --include='*.go' 'typesense-go/v3' . | xargs perl -pi -e 's#github\.com/typesense/typesense-go/v3/#github.com/typesense/typesense-go/v4/#g'
go get github.com/typesense/typesense-go/v4/typesense@latest
go mod tidy
```

Do this step first. After it, `go build -gcflags=-e ./...` reports each old name that the later steps rename. Without `-gcflags=-e`, the compiler stops after 10 errors.

The apidiff lines where a type changed only because its package path did, such as `AliasInterface.Retrieve` and `ClientConfig.CircuitBreakerReadyToTrip`, need nothing beyond this step.

## 2. Rename the enum constants

v4 prefixes each generated enum constant with its type name. `api.Upsert` is now `api.IndexActionUpsert`, and the value sent to the server is still `upsert`. `go build` reports each old name as undefined. Rename it to the name in this table.

| v3 | v4 |
|---|---|
| `api.Create` | `api.IndexActionCreate` |
| `api.Update` | `api.IndexActionUpdate` |
| `api.Upsert` | `api.IndexActionUpsert` |
| `api.Emplace` | `api.IndexActionEmplace` |
| `api.CoerceOrDrop` | `api.DirtyValuesCoerceOrDrop` |
| `api.CoerceOrReject` | `api.DirtyValuesCoerceOrReject` |
| `api.Drop` | `api.DirtyValuesDrop` |
| `api.Reject` | `api.DirtyValuesReject` |
| `api.BothSides3` | `api.DropTokensModeBothSides3` |
| `api.LeftToRight` | `api.DropTokensModeLeftToRight` |
| `api.RightToLeft` | `api.DropTokensModeRightToLeft` |
| `api.Exact` | `api.CurationRuleMatchExact` |
| `api.Contains` | `api.CurationRuleMatchContains` |

`api.Exact` and `api.Contains` were values of `api.SearchOverrideRuleMatch`. Their new names are values of `api.CurationRuleMatch`, the type that step 5 uses.

Step 6 covers the v3 analytics rule type constants.

## 3. Rename the curation search parameters

Rename these fields on `api.SearchCollectionParams`, `api.SearchParameters`, `api.MultiSearchParams`, `api.MultiSearchParameters` and `api.MultiSearchCollectionParameters`.

| v3 | v4 |
|---|---|
| `EnableOverrides` | `EnableCurations` |
| `OverrideTags` | `CurationTags` |

Server 30.2 reads only `enable_curations` and `curation_tags`, and it ignores the old names without an error. A v3 program that sends the old names to 30.2 gets the defaults. Curations stay on, and tagged curations never apply.

## 4. Move synonyms to a synonym set

A collection uses the synonyms in the synonym sets named in its `synonym_sets` field.

If your server converted old data, each collection that had synonyms already has a linked set named `<collection>_synonyms_index` that holds them. Use that set name in the calls below, and skip to the call table.

Otherwise, create a set and link it:

1. Create the set with `SynonymSets().Upsert`. Item calls on a set that doesn't exist return 404.

   ```go
   _, err := client.SynonymSets().Upsert(ctx, "products-synonyms", &api.SynonymSetCreateSchema{
   	Items: []api.SynonymItemSchema{},
   })
   ```

2. Link the set to the collection. Set `SynonymSets` on `api.CollectionSchema` when you create the collection, or update the collection.

   ```go
   _, err = client.Collection("products").Update(ctx, &api.CollectionUpdateSchema{
   	SynonymSets: &[]string{"products-synonyms"},
   })
   ```

Then replace the calls. In this table, `c` is the collection name and `s` is the set name.

| v3 | v4 |
|---|---|
| `client.Collection(c).Synonyms().Upsert(ctx, id, schema)` | `client.SynonymSet(s).Items().Upsert(ctx, id, item)` |
| `client.Collection(c).Synonyms().Retrieve(ctx)` | `client.SynonymSet(s).Items().Retrieve(ctx)` |
| `client.Collection(c).Synonym(id).Retrieve(ctx)` | `client.SynonymSet(s).Item(id).Retrieve(ctx)` |
| `client.Collection(c).Synonym(id).Delete(ctx)` | `client.SynonymSet(s).Item(id).Delete(ctx)` |

Replace the types.

| v3 | v4 |
|---|---|
| `api.SearchSynonymSchema` | `api.SynonymItemUpsertSchema`, with the same fields |
| `api.SearchSynonym` | `api.SynonymItemSchema`. Its `Id` is a `string`, not a `*string`. |
| `[]*api.SearchSynonym`, from `Synonyms().Retrieve` | `[]api.SynonymItemSchema` |
| `api.SearchSynonymDeleteResponse` | `api.SynonymItemDeleteSchema` |

`typesense.SynonymsInterface`, `typesense.SynonymInterface`, and the `Synonym` and `Synonyms` methods of `CollectionInterface` are gone.

## 5. Move overrides to a curation set

Overrides are now called curations. A collection applies only the curation sets named in its `curation_sets` field.

If your server converted old data, each collection that had overrides already has a linked set named `<collection>_curations_index` that holds them. Use that set name in the calls below, and skip to the call table.

Otherwise, create a set and link it:

1. Create the set with `CurationSets().Upsert`. Item calls on a set that doesn't exist return 404.

   ```go
   _, err := client.CurationSets().Upsert(ctx, "products-curations", &api.CurationSetCreateSchema{
   	Items: []api.CurationItemCreateSchema{},
   })
   ```

2. Link the set to the collection. `api.CollectionSchema` and `api.CollectionUpdateSchema` have no field for `curation_sets` yet, though server 30.2 accepts one. Send the update as a raw body through the generated client. The server answers 404 when a named set doesn't exist.

   ```go
   raw, err := api.NewClientWithResponses(serverURL, api.WithAPIKey(apiKey))
   if err != nil {
   	return err
   }
   resp, err := raw.UpdateCollectionWithBodyWithResponse(ctx, "products", "application/json",
   	strings.NewReader(`{"curation_sets": ["products-curations"]}`))
   if err != nil {
   	return err
   }
   if resp.StatusCode() != http.StatusOK {
   	return &typesense.HTTPError{Status: resp.StatusCode(), Body: resp.Body}
   }
   ```

Then replace the calls. In this table, `c` is the collection name and `s` is the set name.

| v3 | v4 |
|---|---|
| `client.Collection(c).Overrides().Upsert(ctx, id, schema)` | `client.CurationSet(s).Items().Upsert(ctx, id, item)` |
| `client.Collection(c).Overrides().Retrieve(ctx)` | `client.CurationSet(s).Items().Retrieve(ctx)` |
| `client.Collection(c).Override(id).Retrieve(ctx)` | `client.CurationSet(s).Item(id).Retrieve(ctx)` |
| `client.Collection(c).Override(id).Delete(ctx)` | `client.CurationSet(s).Item(id).Delete(ctx)` |

Replace the types.

| v3 | v4 |
|---|---|
| `api.SearchOverrideSchema` | `api.CurationItemCreateSchema`, with the same fields and an optional `Id` |
| `api.SearchOverride` | `api.CurationItemSchema`. Its `Id` is a `string`, not a `*string`. |
| `[]*api.SearchOverride`, from `Overrides().Retrieve` | `[]api.CurationItemSchema` |
| `api.SearchOverrideDeleteResponse` | `api.CurationItemDeleteSchema` |
| `api.SearchOverrideRule` | `api.CurationRule` |
| `api.SearchOverrideRuleMatch` | `api.CurationRuleMatch` |
| `api.SearchOverrideInclude` | `api.CurationInclude` |
| `api.SearchOverrideExclude` | `api.CurationExclude` |

`typesense.OverridesInterface`, `typesense.OverrideInterface`, and the `Override` and `Overrides` methods of `CollectionInterface` are gone.

## 6. Move analytics rules to the Typesense 30 format

A Typesense 30 rule reads one event type from one collection, and both sit at the top level of the rule. Server 30.2 rejects a rule in the v3 format with status 400 and `Event type is required when creating a new analytics rule`.

Replace `api.AnalyticsRuleUpsertSchema` with `api.AnalyticsRuleCreate`. Map the fields the way server 30.2 converts a stored v3 rule.

| v3 `AnalyticsRuleUpsertSchema` | v4 `AnalyticsRuleCreate` |
|---|---|
| the rule name, passed to `Upsert` | `Name`. `Upsert` still takes the name as an argument, and the server uses that one. |
| `Type` | `Type`, with the constants in the next table |
| each entry of `Params.Source.Collections` | `Collection`. Create one rule per source collection. |
| `Params.Source.Events[i].Type`, on a counter rule | `EventType`. Create one counter rule per event. |
| nothing, on a `popular_queries` or `nohits_queries` rule | `EventType: "search"` |
| `Params.Destination.Collection` | `Params.DestinationCollection` |
| `Params.Destination.CounterField` | `Params.CounterField` |
| `Params.Source.Events[i].Weight`, a `float32` | `Params.Weight`, an `*int` |
| `Params.Limit` | `Params.Limit` |
| `Params.ExpandQuery` | `Params.ExpandQuery` |

`Params` is a pointer now, an `*api.AnalyticsRuleCreateParams`.

Rename the rule type constants.

| v3 | v4 |
|---|---|
| `api.AnalyticsRuleSchemaType`, `api.AnalyticsRuleUpsertSchemaType` | `api.AnalyticsRuleType` |
| `api.AnalyticsRuleSchemaTypeCounter`, `api.AnalyticsRuleUpsertSchemaTypeCounter` | `api.AnalyticsRuleTypeCounter` |
| `api.AnalyticsRuleSchemaTypePopularQueries`, `api.AnalyticsRuleUpsertSchemaTypePopularQueries` | `api.AnalyticsRuleTypePopularQueries` |
| `api.AnalyticsRuleSchemaTypeNohitsQueries`, `api.AnalyticsRuleUpsertSchemaTypeNohitsQueries` | `api.AnalyticsRuleTypeNohitsQueries` |

v4 also adds `api.AnalyticsRuleTypeLog`.

Replace the other rule types.

| v3 | v4 |
|---|---|
| `api.AnalyticsRuleSchema` | `api.AnalyticsRule` |
| `api.AnalyticsRuleParameters`, `api.AnalyticsRuleParametersSource`, `api.AnalyticsRuleParametersDestination` | `api.AnalyticsRuleCreateParams` |
| `api.AnalyticsRuleDeleteResponse` | `api.AnalyticsRule`, which also has `Name` |
| `api.AnalyticsRulesRetrieveSchema` | `[]*api.AnalyticsRule` |

Update the calls.

| v3 | v4 |
|---|---|
| `Analytics().Rules().Upsert(ctx, name, schema)` | `Analytics().Rules().Upsert(ctx, name, rule)` with an `*api.AnalyticsRuleCreate` |
| `Analytics().Rules().Retrieve(ctx)` | `Analytics().Rules().Retrieve(ctx, nil)`. To list the rules with one tag, pass `&api.RetrieveAnalyticsRulesParams{RuleTag: pointer.String(tag)}`. |
| `Analytics().Rule(name).Retrieve(ctx)` | unchanged. It returns an `*api.AnalyticsRule`. |
| `Analytics().Rule(name).Delete(ctx)` | unchanged. It returns the deleted `*api.AnalyticsRule`. |

v4 adds three calls:

- `Rules().Create(ctx, rule)` creates one rule. When the server rejects the rule, `Create` returns `*typesense.HTTPError`. A duplicate name gets status 400 and `Rule already exists`.
- `Rules().CreateMany(ctx, rules)` creates several rules in one request. The server answers 200 even when some rules fail, and each rejected entry has `Error` set.
- `Rule(name).Update(ctx, update)` merges an `*api.AnalyticsRuleUpdate` into the stored rule.

Server 30.2 answers a request for a missing rule with status 400 and `Rule not found`, not 404. If your code checks for 404, check for that body instead.

A server that converted old rules gave some of them new names. A counter rule takes the name of its event, and so does a query rule with an event. A rule with more than one source collection becomes one rule per collection, with `_<collection>` added to the name. Each converted rule keeps the old rule name in `RuleTag`. To find the rules that came from one old rule, list them by tag:

```go
rules, err := client.Analytics().Rules().Retrieve(ctx, &api.RetrieveAnalyticsRulesParams{
	RuleTag: pointer.String("old-rule-name"),
})
```

## 7. Update analytics events

`Analytics().Events().Create` takes an `*api.AnalyticsEvent` in place of an `*api.AnalyticsEventCreateSchema`.

| v3 `AnalyticsEventCreateSchema` | v4 `AnalyticsEvent` |
|---|---|
| `Type` | `EventType` |
| `Name`, an event name from the rule's `Params.Source.Events` | `Name`, the name of the rule |
| `Data`, a `map[string]interface{}` | `Data`, an `api.AnalyticsEventData` with `DocId`, `DocIds`, `UserId`, `Q` and `AnalyticsTag` |

Server 30.2 looks up the rule by the event's `Name`. It answers with status 400 and `Rule not found` when no rule has that name. If you name each new counter rule after its old event, as the server's conversion does, your events keep the `Name` they have today.

v4 also adds `Analytics().Events().Retrieve(ctx, params)`.

## 8. Fix the other changed signatures

- `Collections().Retrieve(ctx)` is now `Collections().Retrieve(ctx, nil)`. To page through collections or leave fields out of the response, pass an `*api.GetCollectionsParams` with `Limit`, `Offset` or `ExcludeFields`.
- `api.ImportDocumentResponse.Document` is `any`, not `string`. With `ReturnDoc` set, server 30.2 sends an indexed document as a JSON object and a rejected line as the original string. Use a type switch on `map[string]interface{}` and `string`.
- Five fields that had anonymous struct types now have named types. Code that reads their fields compiles as before. A struct literal for one of them needs the named type.

| Field | v4 type |
|---|---|
| `api.FacetCounts.Stats` | `*api.FacetCountsStats` |
| `api.Field.Embed` | `*api.FieldEmbed` |
| `api.SearchResult.RequestParams` | `*api.SearchRequestParams` |
| `api.MultiSearchResultItem.RequestParams` | `*api.SearchRequestParams` |
| `api.SearchResultHit.TextMatchInfo` | `*api.SearchResultHitTextMatchInfo` |

## 9. Check client configs that rely on zero values

In v3, `WithClientConfig` copied every field of the `ClientConfig` over the `NewClient` defaults, zeros included. A config with only `ServerURL` and `APIKey` left the client with no connection timeout.

In v4, a field left at zero keeps its default:

- `ConnectionTimeout`, 5 seconds
- `RetryInterval`, 100 milliseconds
- `HealthcheckInterval`, 1 minute
- the circuit breaker settings, from the `circuit` package defaults

With a partial config, v3 had no timeout for a call whose context has no deadline, such as `Collections().Retrieve`. Against a server that accepted the connection and never answered, the call never returned. Against an address that couldn't be reached, it failed after 30 seconds, when the dial timeout of Go's default HTTP transport fired. In v4 the same call fails after 5 seconds in both cases.

To set a field to zero on purpose, pass its `With*` option after `WithClientConfig`:

```go
client := typesense.NewClient(
	typesense.WithClientConfig(cfg),
	typesense.WithConnectionTimeout(0),
)
```

## 10. Check error handling

These changes compile without edits. Check the code that handles their errors.

- `MultiSearch.Perform` returns an error before it sends anything when `Union` is true. Call `MultiSearch.PerformUnion` instead. It returns one `*api.SearchResult` that holds the merged hits. In v3, `Perform` sent the union search and returned an `*api.MultiSearchResult` with no results, because a union response has no `results` field.
- `MultiSearch.PerformWithContentType` returns `*typesense.HTTPError` when the response body is an error object, even with HTTP status 200. Server 30.2 answers a union search over a missing collection with status 200 and `` {"code":404,"error":"`missing` collection not found."} ``.
- `Documents().Import` wraps the error it returns when it can't decode a result line. The message reads `failed to decode result:` and then the cause, and `errors.Unwrap` returns the cause.
- With `WithNodes`, a request whose body can't be replayed, such as `ImportJsonl` reading from a file, no longer moves to the next node after part of the body was sent. It returns that node's error. A request to a node that couldn't be dialed still moves on. In v3, the retry reused the body that the first attempt had already read.

## 11. Update your own implementations of the client interfaces

This step applies only if your code implements a `typesense` interface, for example with a fake in a test. Code that only calls the interfaces can skip it.

v4 added these methods:

- `AnalyticsEventsInterface.Retrieve`
- `AnalyticsRuleInterface.Update`
- `AnalyticsRulesInterface.Create` and `AnalyticsRulesInterface.CreateMany`
- `MultiSearchInterface.PerformUnion`

Steps 4 to 8 also changed methods of `CollectionInterface`, `CollectionsInterface`, `AnalyticsRulesInterface`, `AnalyticsRuleInterface` and `AnalyticsEventsInterface`.

From v4 on, an exported `*Interface` type may gain methods in a minor release, as the `typesense` package doc says. A fake that embeds the interface keeps compiling when that happens. Define only the methods your test calls. A call to any other method panics.

```go
type fakeDocuments struct {
	typesense.DocumentsInterface
}

func (fakeDocuments) Search(ctx context.Context, params *api.SearchCollectionParams) (*api.SearchResult, error) {
	return &api.SearchResult{}, nil
}
```

## 12. Update code that uses the generated client or its mocks

This step applies if you call the generated `api.Client` or `api.ClientWithResponses` directly, implement `api.ClientInterface` or `api.ClientWithResponsesInterface`, or use `mocks.MockAPIClientInterface`. If you generate your own mocks from these interfaces, regenerate them.

- The per-collection synonym and override operations are gone, along with their request builders, response parsers and response types. They are `GetSearchSynonym`, `GetSearchSynonyms`, `UpsertSearchSynonym`, `DeleteSearchSynonym`, `GetSearchOverride`, `GetSearchOverrides`, `UpsertSearchOverride` and `DeleteSearchOverride`. Use the set operations from steps 4 and 5.
- `GetCollections` and `RetrieveAnalyticsRules` take a params argument, and so do their `WithResponse` forms and request builders. With gomock, `EXPECT().GetCollections(ctx)` becomes `EXPECT().GetCollections(ctx, gomock.Any())`.
- The interfaces gained operations for synonym sets, curation sets, natural language search models, analytics events, analytics status and flush, cache clearing, database compaction and the slow request log.
- `api.CreateAnalyticsEventJSONRequestBody` is an `api.AnalyticsEvent`, and `api.CreateAnalyticsEventResponse` has `JSON200` in place of `JSON201`.
- `api.CreateAnalyticsRuleJSONRequestBody` holds one `api.AnalyticsRuleCreate` or a slice of them, and `api.CreateAnalyticsRuleResponse` has `JSON200` in place of `JSON201`.
- `api.UpsertAnalyticsRuleJSONRequestBody` is an `api.AnalyticsRuleUpdate`.
- `JSON200` is an `*api.AnalyticsRule` on `api.RetrieveAnalyticsRuleResponse`, `api.UpsertAnalyticsRuleResponse` and `api.DeleteAnalyticsRuleResponse`. It is an `*[]api.AnalyticsRule` on `api.RetrieveAnalyticsRulesResponse`.
- `api.CreateConversationModelResponse` has `JSON201` in place of `JSON200`.

The request builders and client methods that take the analytics bodies above change with them.

## Upgrade from v4.0.0-alpha2

alpha2 already has the v4 module path and the set APIs. Steps 2, 3 and 9 apply to it as written, and so do the first, second and fourth items of step 10. Then make these changes.

- Rename `api.AnalyticsRuleCreateType` to `api.AnalyticsRuleType`, along with its constants `api.AnalyticsRuleCreateTypeCounter`, `api.AnalyticsRuleCreateTypeLog`, `api.AnalyticsRuleCreateTypeNohitsQueries` and `api.AnalyticsRuleCreateTypePopularQueries`. Each one becomes `api.AnalyticsRuleType` followed by the same suffix, such as `api.AnalyticsRuleTypeCounter`.
- `Analytics().Rules().Create` takes one `*api.AnalyticsRuleCreate` and returns one `*api.AnalyticsRule`. It returns `*typesense.HTTPError` when the server rejects the rule. For a slice of rules, call `Rules().CreateMany`, which returns `[]*api.AnalyticsRuleCreateResponse` with `Error` set on each rejected entry.
- `Analytics().Rules().Retrieve(ctx)` is now `Analytics().Rules().Retrieve(ctx, nil)`.
- `SynonymSet(name).Retrieve` returns an `*api.SynonymSetSchema`, and `CurationSet(name).Retrieve` returns an `*api.CurationSetSchema`. Both types add `Name`. `api.SynonymSetRetrieveSchema` and `api.CurationSetRetrieveSchema` are gone.
- `SynonymSets().Retrieve` and `CurationSets().Retrieve` return `*typesense.HTTPError` when the server answers with an error. alpha2 returned a JSON decode error instead, for example on a 401.
- v4 added `Item` and `Items` to `SynonymSetInterface` and `CurationSetInterface`, `CreateMany` and `Upsert` to `AnalyticsRulesInterface`, and `PerformUnion` to `MultiSearchInterface`. If you implement these interfaces, see step 11.
- In the generated client, `api.UpsertSynonymSetItemJSONRequestBody` is an `api.SynonymItemUpsertSchema`, which has no `Id`. The item ID goes in the path. `api.NewUpsertSynonymSetItemRequest` and the `UpsertSynonymSetItem` client methods take the new body. `JSON200` is an `*api.SynonymSetSchema` on `api.RetrieveSynonymSetResponse` and an `*api.CurationSetSchema` on `api.RetrieveCurationSetResponse`.

To see every incompatible change since alpha2, run `scripts/apidiff.sh v4.0.0-alpha2 HEAD -incompatible`.
