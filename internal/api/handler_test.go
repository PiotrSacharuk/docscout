package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PiotrSacharuk/docscout/internal/store"
)

type fakeSearcher struct {
	err error
}

func (fake fakeSearcher) Search(context.Context, string) ([]store.SearchResult, error) {
	return []store.SearchResult{}, fake.err
}

func TestHandler(test *testing.T) {
	testCases := []struct {
		name       string
		target     string
		searchErr  error
		wantStatus int
	}{
		{"health", "/healthz", nil, http.StatusOK},
		{"valid query", "/search?q=helm", nil, http.StatusOK},
		{"missing query", "/search", nil, http.StatusBadRequest},
		{"storage failure", "/search?q=helm", errors.New("storage failure"), http.StatusInternalServerError},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, testCase.target, nil)

			NewHandler(fakeSearcher{err: testCase.searchErr}).ServeHTTP(recorder, request)

			if recorder.Code != testCase.wantStatus {
				subtest.Errorf("status = %d, want %d", recorder.Code, testCase.wantStatus)
			}
		})
	}
}
