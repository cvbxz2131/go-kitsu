package kitsu

import (
	"fmt"
	"net/http"
	"testing"
)

func TestCategoryServiceShow(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"categories/7", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{"include": "parent"})

		fmt.Fprint(w, `{
			"data": {
				"id": "7",
				"type": "categories",
				"attributes": {
					"title": "Space",
					"slug": "space",
					"description": "Stories set in space",
					"childCount": 1,
					"totalMediaCount": 12,
					"nsfw": false
				},
				"relationships": {
					"parent": {
						"data": {"type": "categories", "id": "3"}
					}
				}
			},
			"included": [{
				"type": "categories",
				"id": "3",
				"attributes": {"title": "Setting"}
			}]
		}`)
	})

	got, _, err := client.Category.Show("7", Include("parent"))
	if err != nil {
		t.Fatalf("Category.Show returned error: %v", err)
	}

	want := &Category{
		ID:              "7",
		Title:           "Space",
		Slug:            "space",
		Description:     "Stories set in space",
		ChildCount:      1,
		TotalMediaCount: 12,
		Parent: &Category{
			ID:    "3",
			Title: "Setting",
		},
	}
	deepEqual(t, got, want, "Category.Show mismatch")
}

func TestCategoryServiceList(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"categories", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{
			"filter[slug]": "space",
			"page[limit]":  "1",
			"page[offset]": "0",
		})

		fmt.Fprint(w, `{
			"data": [{
				"id": "7",
				"type": "categories",
				"attributes": {"slug": "space"}
			}],
			"links": {
				"next": "https://example.org/api/edge/categories?page%5Boffset%5D=1"
			}
		}`)
	})

	got, resp, err := client.Category.List(Filter("slug", "space"), Pagination(1, 0))
	if err != nil {
		t.Fatalf("Category.List returned error: %v", err)
	}

	want := []*Category{
		{ID: "7", Slug: "space"},
	}
	deepEqual(t, got, want, "Category.List mismatch")

	if resp == nil {
		t.Fatal("Category.List returned a nil response")
	}
	if got, want := resp.Offset.Next, 1; got != want {
		t.Errorf("Category.List next offset = %d, want %d", got, want)
	}
}

func TestCategoryServiceFavorites(t *testing.T) {
	const favorite = `{
		"id": "12",
		"type": "categoryFavorites",
		"attributes": {
			"createdAt": "2026-01-01T12:00:00.000Z",
			"updatedAt": "2026-01-01T12:00:00.000Z"
		},
		"relationships": {
			"category": {
				"data": {"type": "categories", "id": "7"}
			},
			"user": {
				"data": {"type": "users", "id": "2"}
			}
		}
	}`
	const included = `[
		{
			"type": "categories",
			"id": "7",
			"attributes": {
				"title": "Space",
				"slug": "space"
			}
		},
		{
			"type": "users",
			"id": "2",
			"attributes": {"name": "chitanda"}
		}
	]`

	want := &CategoryFavorite{
		ID:        "12",
		CreatedAt: "2026-01-01T12:00:00.000Z",
		UpdatedAt: "2026-01-01T12:00:00.000Z",
		Category: &Category{
			ID:    "7",
			Title: "Space",
			Slug:  "space",
		},
		User: &User{
			ID:   "2",
			Name: "chitanda",
		},
	}

	t.Run("List", func(t *testing.T) {
		setup()
		defer teardown()

		mux.HandleFunc("/"+defaultAPIVersion+"category-favorites", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testFormValues(t, r, values{
				"filter[userId]": "2",
				"include":        "category,user",
			})
			fmt.Fprintf(w, `{"data": [%s], "included": %s}`, favorite, included)
		})

		got, _, err := client.Category.ListFavorites(Filter("userId", "2"), Include("category", "user"))
		if err != nil {
			t.Fatalf("Category.ListFavorites returned error: %v", err)
		}
		deepEqual(t, got, []*CategoryFavorite{want}, "Category.ListFavorites mismatch")
	})

	t.Run("Show", func(t *testing.T) {
		setup()
		defer teardown()

		mux.HandleFunc("/"+defaultAPIVersion+"category-favorites/12", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testFormValues(t, r, values{"include": "category,user"})
			fmt.Fprintf(w, `{"data": %s, "included": %s}`, favorite, included)
		})

		got, _, err := client.Category.ShowFavorite("12", Include("category", "user"))
		if err != nil {
			t.Fatalf("Category.ShowFavorite returned error: %v", err)
		}
		deepEqual(t, got, want, "Category.ShowFavorite mismatch")
	})
}

func TestCategoryServiceShowNotFound(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"categories/404", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", defaultMediaType)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{
			"errors": [{
				"title": "Record not found",
				"detail": "The record identified by 404 could not be found.",
				"code": "404",
				"status": "404"
			}]
		}`)
	})

	_, resp, err := client.Category.Show("404")
	errResp, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("Category.Show error = %T (%v), want *ErrorResponse", err, err)
	}
	want := []Error{
		{
			Title:  "Record not found",
			Detail: "The record identified by 404 could not be found.",
			Code:   "404",
			Status: "404",
		},
	}
	deepEqual(t, errResp.Errors, want, "Category.Show error response mismatch")

	if resp == nil {
		t.Fatal("Category.Show returned a nil response")
	}
	if got, want := resp.StatusCode, http.StatusNotFound; got != want {
		t.Errorf("Category.Show status = %d, want %d", got, want)
	}
}
