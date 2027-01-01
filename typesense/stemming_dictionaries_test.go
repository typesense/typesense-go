package typesense

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/mocks"
	"go.uber.org/mock/gomock"
)

func TestStemmingDictionariesRetrieve(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	dictionaries := []string{"dict1", "dict2"}
	mockAPIClient.EXPECT().
		ListStemmingDictionariesWithResponse(gomock.Not(gomock.Nil())).
		Return(&api.ListStemmingDictionariesResponse{
			HTTPResponse: &http.Response{StatusCode: http.StatusOK},
			JSON200: &struct {
				Dictionaries *[]string `json:"dictionaries,omitempty"`
			}{Dictionaries: &dictionaries},
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Stemming().Dictionaries().Retrieve(context.Background())

	require.NoError(t, err)
	assert.Equal(t, dictionaries, *result.JSON200.Dictionaries)
}

func TestStemmingDictionariesRetrieveEmpty200ReturnsEmptyList(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		ListStemmingDictionariesWithResponse(gomock.Not(gomock.Nil())).
		Return(&api.ListStemmingDictionariesResponse{
			HTTPResponse: &http.Response{StatusCode: http.StatusOK},
		}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Stemming().Dictionaries().Retrieve(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result.JSON200)
	assert.Empty(t, *result.JSON200.Dictionaries)
}

func TestStemmingDictionariesRetrieveOnHttpStatusErrorReturnsError(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		ctrl := gomock.NewController(t)
		mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

		mockAPIClient.EXPECT().
			ListStemmingDictionariesWithResponse(gomock.Not(gomock.Nil())).
			Return(&api.ListStemmingDictionariesResponse{
				Body:         []byte("error body"),
				HTTPResponse: &http.Response{StatusCode: status},
			}, nil).
			Times(1)

		client := NewClient(WithAPIClient(mockAPIClient))
		result, err := client.Stemming().Dictionaries().Retrieve(context.Background())

		assert.Nil(t, result)
		var httpErr *HTTPError
		require.True(t, errors.As(err, &httpErr), "status %d: got err=%v", status, err)
		assert.Equal(t, status, httpErr.Status)
		assert.Equal(t, []byte("error body"), httpErr.Body)
		ctrl.Finish()
	}
}

func TestStemmingDictionariesRetrieveOnApiClientErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	mockAPIClient.EXPECT().
		ListStemmingDictionariesWithResponse(gomock.Not(gomock.Nil())).
		Return(nil, errors.New("failed request")).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Stemming().Dictionaries().Retrieve(context.Background())
	assert.Error(t, err)
}
