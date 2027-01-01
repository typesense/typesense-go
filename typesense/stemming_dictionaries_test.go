package typesense

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/mocks"
	"go.uber.org/mock/gomock"
)

func TestStemmingDictionariesUpsertClosesResponseBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	body := &closeTrackingBody{Reader: strings.NewReader(`{"word":"people","root":"person"}` + "\n")}
	mockAPIClient.EXPECT().
		ImportStemmingDictionaryWithBody(gomock.Not(gomock.Nil()), &api.ImportStemmingDictionaryParams{Id: "irregular-plurals"}, "application/octet-stream", gomock.Any()).
		Return(&http.Response{StatusCode: http.StatusOK, Body: body}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	result, err := client.Stemming().Dictionaries().Upsert(context.Background(), "irregular-plurals",
		[]api.StemmingDictionaryWord{{Word: "people", Root: "person"}})

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.True(t, body.closed, "response body must be closed")
}

func TestStemmingDictionariesUpsertClosesResponseBodyOnDecodeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAPIClient := mocks.NewMockAPIClientInterface(ctrl)

	body := &closeTrackingBody{Reader: strings.NewReader("not json\n")}
	mockAPIClient.EXPECT().
		ImportStemmingDictionaryWithBody(gomock.Not(gomock.Nil()), gomock.Any(), "application/octet-stream", gomock.Any()).
		Return(&http.Response{StatusCode: http.StatusOK, Body: body}, nil).
		Times(1)

	client := NewClient(WithAPIClient(mockAPIClient))
	_, err := client.Stemming().Dictionaries().Upsert(context.Background(), "d",
		[]api.StemmingDictionaryWord{{Word: "people", Root: "person"}})

	assert.Error(t, err)
	assert.True(t, body.closed, "response body must be closed")
}
