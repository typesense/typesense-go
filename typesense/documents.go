package typesense

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"
)

const (
	defaultImportBatchSize = 40
)

// DocumentsInterface is a type for Documents API operations
type DocumentsInterface interface {
	// Create a document.
	//
	// Index a new document, failing if a document with the same id already exists.
	//
	// HTTP: POST /collections/{collectionName}/documents
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Create(ctx context.Context, document interface{}, params *api.DocumentIndexParameters) (map[string]interface{}, error)
	// Update documents with conditional query.
	//
	// The filter_by query parameter is used to filter to specify a condition against which the documents are matched. The request body contains the fields that should be updated for any documents that match the filter condition. This endpoint is only available if the Typesense server is version `0.25.0.rc12` or later.
	//
	// HTTP: PATCH /collections/{collectionName}/documents
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Update(ctx context.Context, updateFields interface{}, params *api.UpdateDocumentsParams) (int, error)
	// Upsert a document.
	//
	// Create a new document, or replace the existing document with the same id.
	//
	// HTTP: POST /collections/{collectionName}/documents?action=upsert
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Upsert(ctx context.Context, document interface{}, params *api.DocumentIndexParameters) (map[string]interface{}, error)
	// Delete a bunch of documents.
	//
	// Delete a bunch of documents that match a specific filter condition. Use the `batch_size` parameter to control the number of documents that should deleted at a time. A larger value will speed up deletions, but will impact performance of other operations running on the server.
	//
	// HTTP: DELETE /collections/{collectionName}/documents
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Delete(ctx context.Context, filter *api.DeleteDocumentsParams) (int, error)
	// Search for documents in a collection.
	//
	// Search for documents in a collection that match the search criteria.
	//
	// HTTP: GET /collections/{collectionName}/documents/search
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Search(ctx context.Context, params *api.SearchCollectionParams) (*api.SearchResult, error)
	// Export all documents in a collection.
	//
	// Export all documents in a collection in JSON lines format.
	//
	// HTTP: GET /collections/{collectionName}/documents/export
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Export(ctx context.Context, params *api.ExportDocumentsParams) (io.ReadCloser, error)
	// Import a slice of documents into a collection.
	//
	// Encode the documents as JSON lines and return one result per document, in request order.
	//
	// HTTP: POST /collections/{collectionName}/documents/import
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	Import(ctx context.Context, documents []interface{}, params *api.ImportDocumentsParams) ([]*api.ImportDocumentResponse, error)
	// Import documents into a collection.
	//
	// The documents to be imported must be formatted in a newline delimited JSON structure. You can feed the output file from a Typesense export operation directly as import.
	//
	// A *bytes.Buffer, *bytes.Reader or *strings.Reader body fails over to another node after any
	// failed attempt. Any other reader, such as an *os.File or a pipe, fails over only when a node
	// can't be reached, and the client closes it, so reopen a file before retrying.
	//
	// HTTP: POST /collections/{collectionName}/documents/import
	//
	// See: https://typesense.org/docs/latest/api/documents.html
	//
	//docgen:keep
	ImportJsonl(ctx context.Context, body io.Reader, params *api.ImportDocumentsParams) (io.ReadCloser, error)
}

// documents is internal implementation of DocumentsInterface
type documents struct {
	apiClient      APIClientInterface
	collectionName string
}

// Index a document.
//
// A document to be indexed in a given collection must conform to the schema of the collection.
//
// HTTP: POST /collections/{collectionName}/documents
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) indexDocument(ctx context.Context, document interface{}, params *api.IndexDocumentParams) (map[string]interface{}, error) {
	response, err := d.apiClient.IndexDocumentWithResponse(ctx,
		d.collectionName, params, document)
	if err != nil {
		return nil, err
	}
	if response.JSON201 == nil {
		return nil, &HTTPError{Status: response.StatusCode(), Body: response.Body}
	}
	return *response.JSON201, nil
}

func (d *documents) Create(ctx context.Context, document interface{}, params *api.DocumentIndexParameters) (map[string]interface{}, error) {
	indexParams := &api.IndexDocumentParams{}
	if params != nil {
		indexParams.DirtyValues = params.DirtyValues
	}
	return d.indexDocument(ctx, document, indexParams)
}

// Update documents with conditional query.
//
// The filter_by query parameter is used to filter to specify a condition against which the documents are matched. The request body contains the fields that should be updated for any documents that match the filter condition. This endpoint is only available if the Typesense server is version `0.25.0.rc12` or later.
//
// HTTP: PATCH /collections/{collectionName}/documents
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) Update(ctx context.Context, updateFields interface{}, params *api.UpdateDocumentsParams) (int, error) {
	response, err := d.apiClient.UpdateDocumentsWithResponse(ctx,
		d.collectionName, params, updateFields)
	if err != nil {
		return 0, err
	}
	if response.JSON200 == nil {
		return 0, &HTTPError{Status: response.StatusCode(), Body: response.Body}
	}
	return response.JSON200.NumUpdated, nil
}

func (d *documents) Upsert(ctx context.Context, document interface{}, params *api.DocumentIndexParameters) (map[string]interface{}, error) {
	indexParams := &api.IndexDocumentParams{Action: pointer.Any(api.IndexActionUpsert)}
	if params != nil {
		indexParams.DirtyValues = params.DirtyValues
	}
	return d.indexDocument(ctx, document, indexParams)
}

// Delete a bunch of documents.
//
// Delete a bunch of documents that match a specific filter condition. Use the `batch_size` parameter to control the number of documents that should deleted at a time. A larger value will speed up deletions, but will impact performance of other operations running on the server.
//
// HTTP: DELETE /collections/{collectionName}/documents
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) Delete(ctx context.Context, filter *api.DeleteDocumentsParams) (int, error) {
	response, err := d.apiClient.DeleteDocumentsWithResponse(ctx,
		d.collectionName, filter)
	if err != nil {
		return 0, err
	}
	if response.JSON200 == nil {
		return 0, &HTTPError{Status: response.StatusCode(), Body: response.Body}
	}
	return response.JSON200.NumDeleted, nil
}

// Search for documents in a collection.
//
// Search for documents in a collection that match the search criteria.
//
// HTTP: GET /collections/{collectionName}/documents/search
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) Search(ctx context.Context, params *api.SearchCollectionParams) (*api.SearchResult, error) {
	response, err := d.apiClient.SearchCollectionWithResponse(ctx,
		d.collectionName, params)
	if err != nil {
		return nil, err
	}
	if response.JSON200 == nil {
		return nil, &HTTPError{Status: response.StatusCode(), Body: response.Body}
	}
	return response.JSON200, nil
}

// Export all documents in a collection.
//
// Export all documents in a collection in JSON lines format.
//
// HTTP: GET /collections/{collectionName}/documents/export
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) Export(ctx context.Context, params *api.ExportDocumentsParams) (io.ReadCloser, error) {
	response, err := d.apiClient.ExportDocuments(ctx, d.collectionName, params)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return nil, &HTTPError{Status: response.StatusCode, Body: body}
	}
	return response.Body, nil
}

func initImportParams(params *api.ImportDocumentsParams) *api.ImportDocumentsParams {
	if params == nil {
		params = &api.ImportDocumentsParams{}
	}
	if params.BatchSize == nil {
		params.BatchSize = new(int)
		*params.BatchSize = defaultImportBatchSize
	}
	if params.Action == nil {
		params.Action = pointer.Any(api.IndexActionCreate)
	}
	return params
}

func (d *documents) Import(ctx context.Context, documents []interface{}, params *api.ImportDocumentsParams) ([]*api.ImportDocumentResponse, error) {
	if len(documents) == 0 {
		return nil, errors.New("documents list is empty")
	}

	var buf bytes.Buffer
	jsonEncoder := json.NewEncoder(&buf)
	for _, doc := range documents {
		if err := jsonEncoder.Encode(doc); err != nil {
			return nil, err
		}
	}

	response, err := d.ImportJsonl(ctx, &buf, params)
	if err != nil {
		return nil, err
	}
	defer response.Close()

	var result []*api.ImportDocumentResponse
	reader := bufio.NewReader(response)
	for {
		line, readErr := reader.ReadBytes('\n')
		// ReadBytes also returns the bytes read before an error, so decode them first.
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var docResult *api.ImportDocumentResponse
			if err := json.Unmarshal(trimmed, &docResult); err == nil {
				result = append(result, docResult)
			} else if readErr == nil || errors.Is(readErr, io.EOF) {
				return result, fmt.Errorf("failed to decode result: %w", err)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return result, readErr
		}
	}

	return result, nil
}

// Import documents into a collection.
//
// The documents to be imported must be formatted in a newline delimited JSON structure. You can feed the output file from a Typesense export operation directly as import.
//
// HTTP: POST /collections/{collectionName}/documents/import
//
// See: https://typesense.org/docs/latest/api/documents.html
func (d *documents) ImportJsonl(ctx context.Context, body io.Reader, params *api.ImportDocumentsParams) (io.ReadCloser, error) {
	params = initImportParams(params)
	response, err := d.apiClient.ImportDocumentsWithBody(ctx,
		d.collectionName, params, "application/octet-stream", body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return nil, &HTTPError{Status: response.StatusCode, Body: body}
	}
	return response.Body, nil
}
