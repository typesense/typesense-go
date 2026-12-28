package typesense

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"
	"github.com/typesense/typesense-go/v4/typesense/mocks"
	"go.uber.org/mock/gomock"
)

func TestDocumentRetrieve(t *testing.T) {
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	mockAPIClient.EXPECT().
		GetDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(createResponse(200, "", mockedResult), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Collection("companies").Document("123").Retrieve(context.Background())

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentRetrieveOnApiClientErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		GetDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Document("123").Retrieve(context.Background())
	assert.NotNil(t, err)
}

func TestDocumentRetrieveOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		GetDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(createResponse(500, "Internal server error", nil), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Document("123").Retrieve(context.Background())
	assert.NotNil(t, err)
}

func TestDocumentUpdate(t *testing.T) {
	expectedDocument := createNewDocument()
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	notNill := gomock.Not(gomock.Nil())
	mockAPIClient.EXPECT().
		UpdateDocument(notNill, "companies", "123", &api.UpdateDocumentParams{DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)}, expectedDocument).
		Return(createResponse(200, "", mockedResult), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	document := createNewDocument()
	result, err := client.Collection("companies").Document("123").Update(context.Background(), document, &api.DocumentIndexParameters{DirtyValues: pointer.Any(api.DirtyValuesCoerceOrDrop)})

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentUpdateWithNilParams(t *testing.T) {
	expectedDocument := createNewDocument()
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	notNil := gomock.Not(gomock.Nil())
	mockAPIClient.EXPECT().
		UpdateDocument(notNil, "companies", "123", &api.UpdateDocumentParams{}, expectedDocument).
		Return(createResponse(200, "", mockedResult), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	document := createNewDocument()
	result, err := client.Collection("companies").Document("123").Update(context.Background(), document, nil)

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentUpdateOnApiClientErrorReturnsError(t *testing.T) {
	expectedDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	mockAPIClient.EXPECT().
		UpdateDocument(notNill, "companies", "123", &api.UpdateDocumentParams{}, expectedDocument).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	document := createNewDocument()
	_, err := client.Collection("companies").Document("123").Update(context.Background(), document, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentUpdateOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	expectedDocument := createNewDocument()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	notNill := gomock.Not(gomock.Nil())
	mockAPIClient.EXPECT().
		UpdateDocument(notNill, "companies", "123", &api.UpdateDocumentParams{}, expectedDocument).
		Return(createResponse(500, "Internal server error", nil), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	document := createNewDocument()
	_, err := client.Collection("companies").Document("123").Update(context.Background(), document, &api.DocumentIndexParameters{})
	assert.NotNil(t, err)
}

func TestDocumentDelete(t *testing.T) {
	expectedResult := createNewDocumentResponse()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
	mockedResult := createNewDocumentResponse()

	mockAPIClient.EXPECT().
		DeleteDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(createResponse(200, "", mockedResult), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Collection("companies").Document("123").Delete(context.Background())

	assert.Nil(t, err)
	assert.Equal(t, expectedResult, result)
}

func TestDocumentDeleteOnApiClientErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		DeleteDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Document("123").Delete(context.Background())
	assert.NotNil(t, err)
}

func TestDocumentDeleteOnHttpStatusErrorCodeReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		DeleteDocument(gomock.Not(gomock.Nil()), "companies", "123").
		Return(createResponse(500, "Internal server error", nil), nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Collection("companies").Document("123").Delete(context.Background())
	assert.NotNil(t, err)
}

func TestDocumentRetrieveUpdateAndDeleteCloseTheResponseBody(t *testing.T) {
	valid := string(jsonEncode(t, createNewDocumentResponse()))
	document := createNewDocument()

	methods := []struct {
		name   string
		expect func(m *mocks.MockAPIClientInterface, response *http.Response)
		call   func(doc DocumentInterface[map[string]any]) error
	}{
		{
			name: "retrieve",
			expect: func(m *mocks.MockAPIClientInterface, response *http.Response) {
				m.EXPECT().
					GetDocument(gomock.Not(gomock.Nil()), "companies", "123").
					Return(response, nil)
			},
			call: func(doc DocumentInterface[map[string]any]) error {
				_, err := doc.Retrieve(context.Background())
				return err
			},
		},
		{
			name: "update",
			expect: func(m *mocks.MockAPIClientInterface, response *http.Response) {
				m.EXPECT().
					UpdateDocument(gomock.Not(gomock.Nil()), "companies", "123", &api.UpdateDocumentParams{}, document).
					Return(response, nil)
			},
			call: func(doc DocumentInterface[map[string]any]) error {
				_, err := doc.Update(context.Background(), document, &api.DocumentIndexParameters{})
				return err
			},
		},
		{
			name: "delete",
			expect: func(m *mocks.MockAPIClientInterface, response *http.Response) {
				m.EXPECT().
					DeleteDocument(gomock.Not(gomock.Nil()), "companies", "123").
					Return(response, nil)
			},
			call: func(doc DocumentInterface[map[string]any]) error {
				_, err := doc.Delete(context.Background())
				return err
			},
		},
	}
	responses := []struct {
		name        string
		status      int
		contentType string
		raw         string
		wantErr     bool
	}{
		{name: "json success", status: 200, contentType: "application/json", raw: valid, wantErr: false},
		{name: "json decode error", status: 200, contentType: "application/json", raw: "{", wantErr: true},
		{name: "http error", status: 500, contentType: "text/plain", raw: "unavailable", wantErr: true},
	}

	for _, method := range methods {
		for _, responseCase := range responses {
			t.Run(method.name+" "+responseCase.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)
				body := &closeTrackingBody{Reader: strings.NewReader(responseCase.raw)}
				header := make(http.Header)
				header.Set("Content-Type", responseCase.contentType)
				response := &http.Response{StatusCode: responseCase.status, Header: header, Body: body}
				method.expect(mockAPIClient, response)

				client := NewClient(WithAPIClient(mockAPIClient))
				err := method.call(client.Collection("companies").Document("123"))
				if responseCase.wantErr {
					assert.Error(t, err)
				} else {
					assert.NoError(t, err)
				}
				assert.True(t, body.closed, "response body was not closed")
			})
		}
	}
}
