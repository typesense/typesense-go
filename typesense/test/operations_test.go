//go:build integration
// +build integration

package test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/typesense/typesense-go/v4/typesense"
)

func TestSnapshot(t *testing.T) {
	collectionName := createNewCollection(t, "companies")
	createDocument(t, collectionName, newDocument("123"))

	success, err := typesenseClient.Operations().Snapshot(context.Background(), newUUIDName("/tmp/typesense-data-snapshot"))
	require.NoError(t, err)
	require.True(t, success)

	// The node keeps taking writes once the snapshot is done.
	createDocument(t, collectionName, newDocument("124"))
	docs := retrieveDocuments(t, collectionName, "123", "124")
	require.Len(t, docs, 2)
}

func TestSnapshotToUnwritablePathReturnsHTTPError(t *testing.T) {
	// /dev/null is a device file, so the server cannot create a directory under it.
	success, err := typesenseClient.Operations().Snapshot(context.Background(), "/dev/null/snapshot")

	var httpErr *typesense.HTTPError
	require.ErrorAs(t, err, &httpErr)
	require.Equal(t, http.StatusInternalServerError, httpErr.Status)
	require.False(t, success)
}

func TestVote(t *testing.T) {
	// The test server is a single node that already leads, so the vote does not succeed.
	success, err := typesenseClient.Operations().Vote(context.Background())
	require.NoError(t, err)
	require.False(t, success)
}

func TestVoteWithInvalidAPIKeyReturnsHTTPError(t *testing.T) {
	client := typesense.NewClient(
		typesense.WithServer(os.Getenv("TYPESENSE_URL")),
		typesense.WithAPIKey("invalid-api-key"))

	success, err := client.Operations().Vote(context.Background())

	var httpErr *typesense.HTTPError
	require.ErrorAs(t, err, &httpErr)
	require.Equal(t, http.StatusUnauthorized, httpErr.Status)
	require.False(t, success)
}
