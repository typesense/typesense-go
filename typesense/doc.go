// Package typesense is the Go client for the Typesense search server.
//
// Create a client with [NewClient] and reach each API through its methods, such
// as Collection(name).Documents() for documents or Analytics().Rules() for
// analytics rules. The request and response types live in the api package.
//
// # Interface policy
//
// The exported interfaces of this package, the types whose names end in
// Interface, may gain methods in a minor release. Code that calls them keeps
// compiling. Code that implements one of them, such as a fake in a test, can
// stop compiling after a minor upgrade. To keep a fake compiling, embed the
// interface in the fake's struct and define only the methods the test calls.
//
// The same holds for api.ClientInterface and api.ClientWithResponsesInterface,
// which gain a method for each endpoint that a newer Typesense server adds.
//
// # Upgrading from v3
//
// See https://github.com/typesense/typesense-go/blob/master/MIGRATION.md for
// the steps from v3 to v4.
package typesense
