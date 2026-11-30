package workgraphstore

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlyRepoStoresOwn404IsAMissingRepo(t *testing.T) {
	repoStore := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/repos/999999" || request.URL.Path == "/repos/by-name/nope" {
			// repo-store's own miss, probed live 2026-11-30.
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(http.StatusNotFound)
			writer.Write([]byte(`{"error":"repo not found"}`))
			return
		}
		http.NotFound(writer, request)
	}))
	defer repoStore.Close()
	client := &RepoStoreClient{BaseURL: repoStore.URL, HTTP: repoStore.Client()}
	if _, err := client.Repo(context.Background(), 999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("repo-store's own miss on an id: got %v, want ErrNotFound", err)
	}
	if _, err := client.RepoByName(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("repo-store's own miss on a name: got %v, want ErrNotFound", err)
	}

	// Every route of a server that is not repo-store answers Go's router
	// 404, as a wrong WORK_GRAPH_STORE_REPO_STORE_URL would.
	wrong := httptest.NewServer(http.NotFoundHandler())
	defer wrong.Close()
	client = &RepoStoreClient{BaseURL: wrong.URL, HTTP: wrong.Client()}
	if _, err := client.Repo(context.Background(), 7); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("a router 404 on a repo id: got %v, want an error that is not ErrNotFound", err)
	}
	if _, err := client.RepoByName(context.Background(), "dash"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("a router 404 on a repo name: got %v, want an error that is not ErrNotFound", err)
	}
	if _, err := client.Repos(context.Background()); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("a router 404 on the repo list: got %v, want an error that is not ErrNotFound", err)
	}
}
