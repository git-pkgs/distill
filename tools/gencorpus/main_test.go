package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// The same listing page as the full and the compact response
// (ecosyste-ms/packages#2097): compact drops fields such as repo_metadata
// tags and maintainers but keeps purl and repository_url.
const (
	fullPage = `[
 {"name":"a","purl":"pkg:nuget/a","repository_url":"https://github.com/o/a","dependent_repos_count":30,"repo_metadata":{"id":1,"tags":[{"name":"v1"}]},"maintainers":[{"login":"x"}]},
 {"name":"b","purl":"pkg:nuget/b","repository_url":"","dependent_repos_count":20,"repo_metadata":{},"maintainers":[]},
 {"name":"c","purl":"pkg:nuget/c","repository_url":"https://github.com/o/c","dependent_repos_count":10,"repo_metadata":{"id":3,"tags":[]},"maintainers":[]},
 {"name":"d","purl":"pkg:nuget/d","repository_url":"https://github.com/o/d","dependent_repos_count":5,"repo_metadata":{"id":4,"tags":[]},"maintainers":[]}
]`
	compactPage = `[
 {"id":1,"name":"a","purl":"pkg:nuget/a","repository_url":"https://github.com/o/a","dependent_repos_count":30,"repo_metadata":{"id":1,"fork":false}},
 {"id":2,"name":"b","purl":"pkg:nuget/b","repository_url":null,"dependent_repos_count":20,"repo_metadata":{}},
 {"id":3,"name":"c","purl":"pkg:nuget/c","repository_url":"https://github.com/o/c","dependent_repos_count":10,"repo_metadata":{"id":3,"fork":false}},
 {"id":4,"name":"d","purl":"pkg:nuget/d","repository_url":"https://github.com/o/d","dependent_repos_count":5,"repo_metadata":{"id":4,"fork":false}}
]`
)

func TestFetchTopRequestsCompactListing(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		got = append(got, r.URL.Path, q.Get("sort"), q.Get("order"), q.Get("per_page"), q.Get("compact"))
		if q.Get("compact") == "true" {
			_, _ = w.Write([]byte(compactPage))
			return
		}
		_, _ = w.Write([]byte(fullPage))
	}))
	defer srv.Close()

	pkgs, err := fetchTop(srv.Client(), srv.URL, "nuget.org", 2*overFetch)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/nuget.org/packages", "dependent_repos_count", "desc", "4", "true"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("request = %q, want %q", got, want)
	}
	if len(pkgs) != 4 {
		t.Fatalf("decoded %d packages, want 4", len(pkgs))
	}
}

func TestKeepWithRepoSamePairsFullAndCompact(t *testing.T) {
	decode := func(page string) []pkg {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(page))
		}))
		defer srv.Close()
		pkgs, err := fetchTop(srv.Client(), srv.URL, "nuget.org", 4)
		if err != nil {
			t.Fatal(err)
		}
		return pkgs
	}
	full := keepWithRepo(decode(fullPage), 2)
	compact := keepWithRepo(decode(compactPage), 2)

	// b has no repository URL ("" in the full page, null in the compact one),
	// so the first two with a repo are a and c, in dependent_repos_count order.
	want := []pkg{
		{Purl: "pkg:nuget/a", RepositoryURL: "https://github.com/o/a"},
		{Purl: "pkg:nuget/c", RepositoryURL: "https://github.com/o/c"},
	}
	if !reflect.DeepEqual(full, want) {
		t.Errorf("full = %+v, want %+v", full, want)
	}
	if !reflect.DeepEqual(compact, full) {
		t.Errorf("compact = %+v, full = %+v", compact, full)
	}
}

func TestKeepWithRepoSkipsMissingPurl(t *testing.T) {
	pkgs := []pkg{
		{Purl: "", RepositoryURL: "https://github.com/o/x"},
		{Purl: "pkg:npm/y", RepositoryURL: "https://github.com/o/y"},
	}
	got := keepWithRepo(pkgs, 5)
	if len(got) != 1 || got[0].Purl != "pkg:npm/y" {
		t.Errorf("got %+v, want only pkg:npm/y", got)
	}
}
