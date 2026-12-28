package typesense

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"
	"github.com/typesense/typesense-go/v4/typesense/mocks"
	"go.uber.org/mock/gomock"
)

func createNewDocument(docIDs ...string) interface{} {
	docID := "123"
	if len(docIDs) > 0 {
		docID = docIDs[0]
	}
	document := struct {
		ID           string `json:"id"`
		CompanyName  string `json:"companyName"`
		NumEmployees int    `json:"numEmployees"`
		Country      string `json:"country"`
	}{
		ID:           docID,
		CompanyName:  "Stark Industries",
		NumEmployees: 5215,
		Country:      "USA",
	}
	return &document
}

func createNewDocumentResponse() map[string]interface{} {
	document := map[string]interface{}{}
	document["id"] = "123"
	document["companyName"] = "Stark Industries"
	document["numEmployees"] = float64(5215)
	document["country"] = "USA"
	return document
}

func TestDocumentCreate(t *testing.T) {
	expectedDocument := createNewDocument()
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, expectedDocument).
		Return(&api.IndexDocumentResponse{
			JSON201: &mockedResult,
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	document := createNewDocument()
	result, err := client.Collection("companies").Documents().Create(context.Background(), document, &api.DocumentIndexParameters{DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)})

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentCreateOnApiClientErrorReturnsError(t *testing.T) {
	newDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, newDocument).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Create(context.Background(), newDocument, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentCreateOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	newDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, newDocument).
		Return(&api.IndexDocumentResponse{
			HTTPResponse: &http.Response{
				StatusCode: 500,
			},
			Body: []byte("Internal server error"),
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Create(context.Background(), newDocument, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentUpsert(t *testing.T) {
	newDocument := createNewDocument()
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{Action: pointer.Any(api.IndexActionUpsert), DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, newDocument).
		Return(&api.IndexDocumentResponse{
			JSON201: &mockedResult,
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Collection("companies").Documents().Upsert(context.Background(), newDocument, &api.DocumentIndexParameters{DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)})

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentUpsertOnApiClientErrorReturnsError(t *testing.T) {
	newDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{Action: pointer.Any(api.IndexActionUpsert)}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, newDocument).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Upsert(context.Background(), newDocument, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentUpsertOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	newDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	indexParams := &api.IndexDocumentParams{Action: pointer.Any(api.IndexActionUpsert)}
	mockAPIClient.EXPECT().
		IndexDocumentWithResponse(notNill, "companies", indexParams, newDocument).
		Return(&api.IndexDocumentResponse{
			HTTPResponse: &http.Response{
				StatusCode: 500,
			},
			Body: []byte("Internal server error"),
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Upsert(context.Background(), newDocument, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentsUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	expectedParams := &api.UpdateDocumentsParams{FilterBy: pointer.String("num_employees:>100")}

	mockedResult := struct {
		NumUpdated int `json:"num_updated"`
	}{27}

	expectedBody := strings.NewReader(`{"country":"USA"}`)

	mockAPIClient.EXPECT().
		UpdateDocumentsWithResponse(gomock.Not(gomock.Nil()), "companies", expectedParams, eqReader(expectedBody)).
		Return(&api.UpdateDocumentsResponse{
			JSON200: &mockedResult,
		}, nil).
		Times(1)

	updateFields := strings.NewReader(`{"country":"USA"}`)

	client := NewClient(WithAPIClient(mockAPIClient))

	params := &api.UpdateDocumentsParams{FilterBy: pointer.String("num_employees:>100")}
	result, err := client.Collection("companies").Documents().Update(context.Background(), updateFields, params)

	assert.Nil(t, err)
	assert.Equal(t, 27, result)
}

func TestDocumentsDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	expectedFilter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}

	mockedResult := struct {
		NumDeleted int `json:"num_deleted"`
	}{27}

	mockAPIClient.EXPECT().
		DeleteDocumentsWithResponse(gomock.Not(gomock.Nil()), "companies", expectedFilter).
		Return(&api.DeleteDocumentsResponse{
			JSON200: &mockedResult,
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	filter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}
	result, err := client.Collection("companies").Documents().Delete(context.Background(), filter)

	assert.Nil(t, err)
	assert.Equal(t, 27, result)
}

func TestDocumentsDeleteOnApiClientErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	expectedFilter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}

	mockAPIClient.EXPECT().
		DeleteDocumentsWithResponse(gomock.Not(gomock.Nil()), "companies", expectedFilter).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	filter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}
	_, err := client.Collection("companies").Documents().Delete(context.Background(), filter)
	assert.NotNil(t, err)
}

func TestDocumentsDeleteOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	expectedFilter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}

	mockAPIClient.EXPECT().
		DeleteDocumentsWithResponse(gomock.Not(gomock.Nil()), "companies", expectedFilter).
		Return(&api.DeleteDocumentsResponse{
			HTTPResponse: &http.Response{
				StatusCode: 500,
			},
			Body: []byte("Internal server error"),
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	filter := &api.DeleteDocumentsParams{FilterBy: pointer.String("num_employees:>100"), BatchSize: pointer.Int(100)}
	_, err := client.Collection("companies").Documents().Delete(context.Background(), filter)
	assert.NotNil(t, err)
}

func createDocumentStream() io.ReadCloser {
	return io.NopCloser(strings.NewReader(`{"id": "125","company_name":"Future Technology","num_employees":1232,"country":"UK"}`))
}

func TestDocumentsExport(t *testing.T) {
	expectedBytes, err := io.ReadAll(createDocumentStream())
	assert.Nil(t, err)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createDocumentStream()

	mockAPIClient.EXPECT().
		ExportDocuments(gomock.Not(gomock.Nil()), "companies", &api.ExportDocumentsParams{}).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       mockedResult,
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Collection("companies").Documents().Export(context.Background(), &api.ExportDocumentsParams{})
	assert.Nil(t, err)

	resultBytes, err := io.ReadAll(result)
	assert.Nil(t, err)
	assert.Equal(t, string(expectedBytes), string(resultBytes))
}

func TestDocumentsExportOnApiClientErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		ExportDocuments(gomock.Not(gomock.Nil()), "companies", &api.ExportDocumentsParams{}).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Export(context.Background(), &api.ExportDocumentsParams{})
	assert.NotNil(t, err)
}

func TestDocumentsExportOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		ExportDocuments(gomock.Not(gomock.Nil()), "companies", &api.ExportDocumentsParams{}).
		Return(&http.Response{
			StatusCode: http.StatusInternalServerError,
			Body:       io.NopCloser(strings.NewReader("Internal server error")),
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Documents().Export(context.Background(), &api.ExportDocumentsParams{})
	assert.NotNil(t, err)
}

func TestDocumentsExportSendsBatchSize(t *testing.T) {
	server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
		validateRequestMetadata(t, r, "/collections/companies/documents/export?batch_size=2000", http.MethodGet)
		_, _ = w.Write([]byte(`{"id":"123"}`))
	})
	defer server.Close()

	body, err := client.Collection("companies").Documents().Export(context.Background(), &api.ExportDocumentsParams{BatchSize: pointer.Int(2000)})
	assert.NoError(t, err)
	defer body.Close()
	got, err := io.ReadAll(body)
	assert.NoError(t, err)
	assert.Equal(t, `{"id":"123"}`, string(got))
}

func TestSingleCollectionSearchRAG(t *testing.T) {
	server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
		validateRequestMetadata(t, r, "/collections/test/documents/search?conversation=true&conversation_id=123&conversation_model_id=conv-1&q=can+you+suggest", http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`
		{
			"conversation": {
				"answer": "Based on the context provided,...",
				"conversation_history": [
				{
					"user": "can you suggest an action series"
				},
				{
					"assistant": "Based on the context provided,..."
				}
				],
				"conversation_id": "abc",
				"query": "can you suggest"
			}
		}`))
	})
	defer server.Close()

	res, err := client.Collection("test").Documents().Search(context.Background(), &api.SearchCollectionParams{
		Q:                   pointer.String("can you suggest"),
		Conversation:        pointer.True(),
		ConversationModelId: pointer.String("conv-1"),
		ConversationId:      pointer.String("123"),
	})

	assert.NoError(t, err)
	assert.Equal(t, &api.SearchResult{
		Conversation: &api.SearchResultConversation{
			Answer: "Based on the context provided,...",
			ConversationHistory: []map[string]interface{}{
				{
					"user": "can you suggest an action series",
				},
				{
					"assistant": "Based on the context provided,...",
				},
			},
			ConversationId: "abc",
			Query:          "can you suggest",
		},
	}, res)
}

func TestDocumentsImportKeepsResultsReadBeforeError(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		results int
	}{
		{"complete last line", `{"success":true,"id":"1"}` + "\n" + `{"success":true,"id":"2"}`, 2},
		{"truncated last line", `{"success":true,"id":"1"}` + "\n" + `{"success":tr`, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(tt.body))
				w.(http.Flusher).Flush()
				// Drop the connection before the chunked response is terminated.
				panic(http.ErrAbortHandler)
			})
			defer server.Close()

			docs := []interface{}{createNewDocument("1"), createNewDocument("2")}
			res, err := client.Collection("companies").Documents().Import(context.Background(), docs, &api.ImportDocumentsParams{})

			assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
			assert.Len(t, res, tt.results)
		})
	}
}

func TestDocumentsImportLargeResponseLine(t *testing.T) {
	largeDoc := strings.Repeat("a", 70*1024)
	server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/collections/companies/documents/import", r.URL.Path)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(`{"success":false,"error":"Field is invalid","document":"` + largeDoc + `"}` + "\n" + `{"success":true,"id":"2"}` + "\n"))
	})
	defer server.Close()

	docs := []interface{}{
		map[string]interface{}{"id": "1", "body": largeDoc},
		map[string]interface{}{"id": "2", "body": "ok"},
	}
	res, err := client.Collection("companies").Documents().Import(context.Background(), docs, &api.ImportDocumentsParams{
		ReturnDoc: pointer.True(),
	})

	assert.NoError(t, err)
	if assert.Len(t, res, 2) {
		assert.False(t, res[0].Success)
		assert.Equal(t, "Field is invalid", res[0].Error)
		assert.Equal(t, largeDoc, res[0].Document)
		assert.True(t, res[1].Success)
		assert.Equal(t, "2", res[1].Id)
	}
}

func TestDocumentsNilParams(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		expectedDocument := createNewDocument()
		expectedResult := createNewDocumentResponse()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
		mockedResult := createNewDocumentResponse()

		mockAPIClient.EXPECT().
			IndexDocumentWithResponse(gomock.Not(gomock.Nil()), "companies", &api.IndexDocumentParams{}, expectedDocument).
			Return(&api.IndexDocumentResponse{
				JSON201: &mockedResult,
			}, nil).
			Times(1)

		client := NewClient(WithAPIClient(mockAPIClient))
		result, err := client.Collection("companies").Documents().Create(context.Background(), createNewDocument(), nil)

		assert.NoError(t, err)
		assert.Equal(t, expectedResult, result)
	})

	t.Run("Upsert", func(t *testing.T) {
		expectedDocument := createNewDocument()
		expectedResult := createNewDocumentResponse()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
		mockedResult := createNewDocumentResponse()

		mockAPIClient.EXPECT().
			IndexDocumentWithResponse(gomock.Not(gomock.Nil()), "companies", &api.IndexDocumentParams{Action: pointer.Any(api.IndexActionUpsert)}, expectedDocument).
			Return(&api.IndexDocumentResponse{
				JSON201: &mockedResult,
			}, nil).
			Times(1)

		client := NewClient(WithAPIClient(mockAPIClient))
		result, err := client.Collection("companies").Documents().Upsert(context.Background(), createNewDocument(), nil)

		assert.NoError(t, err)
		assert.Equal(t, expectedResult, result)
	})

	t.Run("Import", func(t *testing.T) {
		server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
			validateRequestMetadata(t, r, "/collections/companies/documents/import?action=create&batch_size=40", http.MethodPost)
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(`{"success":true,"id":"1"}` + "\n"))
		})
		defer server.Close()

		res, err := client.Collection("companies").Documents().Import(context.Background(), []interface{}{createNewDocument("1")}, nil)

		assert.NoError(t, err)
		if assert.Len(t, res, 1) {
			assert.True(t, res[0].Success)
			assert.Equal(t, "1", res[0].Id)
		}
	})

	t.Run("ImportJsonl", func(t *testing.T) {
		server, client := newTestServerAndClient(func(w http.ResponseWriter, r *http.Request) {
			validateRequestMetadata(t, r, "/collections/companies/documents/import?action=create&batch_size=40", http.MethodPost)
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(`{"success":true,"id":"1"}` + "\n"))
		})
		defer server.Close()

		body, err := client.Collection("companies").Documents().ImportJsonl(context.Background(), strings.NewReader(`{"id":"1"}`+"\n"), nil)

		assert.NoError(t, err)
		defer body.Close()
		got, err := io.ReadAll(body)
		assert.NoError(t, err)
		assert.Equal(t, `{"success":true,"id":"1"}`+"\n", string(got))
	})
}
