package kitsu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestUserService_Show(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/29745", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", defaultMediaType)
		testFormValues(t, r, values{
			"filter[name]": "chitanda",
		})
		fmt.Fprintf(w, `{"data":{"id":"29745","type":"users","attributes":{"name":"chitanda","pastNames":["foo","bar"]}}}`)
	})

	got, _, err := client.User.Show("29745", Filter("name", "chitanda"))
	if err != nil {
		t.Errorf("User.Show returned error: %v", err)
	}

	want := &User{ID: "29745", Name: "chitanda", PastNames: []string{"foo", "bar"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("User.Show user mismatch\nhave: %#+v\nwant: %#+v", got, want)
	}
}

func TestUserService_Show_notFound(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/0", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", defaultMediaType)
		http.Error(w, `{"errors":[{"title":"Record not found","detail":"The record identified by 0 could not be found.","code":"404","status":"404"}]}`, http.StatusNotFound)
	})

	_, resp, err := client.User.Show("0", nil)
	if err == nil {
		t.Error("Expected HTTP 404 error.")
	}

	if resp == nil {
		t.Error("Expected to return HTTP response despite the API error.")
	}
}

func TestUserService_List(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", defaultMediaType)
		testFormValues(t, r, values{
			"page[limit]":  "2",
			"page[offset]": "0",
			"filter[name]": "vikhyat",
			"sort":         "-followersCount",
			"include":      "libraryEntries",
		})

		const s = `
		{
			"data": [{
				"id": "1",
				"type": "users",
				"attributes": {
					"name": "vikhyat"
				}
			}],
			"links": {
				"first": "https://kitsu.io/api/edge/users?filter%5Bname%5D=gokapaya&page%5Blimit%5D=2&page%5Boffset%5D=0&sort=-followersCount",
				"last": "https://kitsu.io/api/edge/users?filter%5Bname%5D=gokapaya&page%5Blimit%5D=2&page%5Boffset%5D=0&sort=-followersCount"
			}
		}
		`
		fmt.Fprint(w, s)
	})

	got, resp, err := client.User.List(
		Pagination(2, 0),
		Filter("name", "vikhyat"),
		Sort("-followersCount"),
		Include("libraryEntries"),
	)
	if err != nil {
		t.Errorf("User.List returned error: %v", err)
	}

	want := []*User{
		{ID: "1", Name: "vikhyat"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("User.List mismatch\nhave: %#+v\nwant: %#+v", got, want)
		data, _ := json.Marshal(got)
		fmt.Println(string(data))
		data, _ = json.Marshal(want)
		fmt.Println(string(data))
	}

	offset := PageOffset{}
	if got, want := resp.Offset, offset; got != want {
		t.Errorf("User.List response Offset = %+v, want %+v", got, want)
	}
}

func TestUserService_Create(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testHeader(t, r, "Accept", defaultMediaType)
		testHeader(t, r, "Content-Type", defaultMediaType)

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("Could not decode user create request: %v", err)
		}
		wantBody := map[string]interface{}{
			"data": map[string]interface{}{
				"type": "users",
				"attributes": map[string]interface{}{
					"name":     "chitanda",
					"email":    "chitanda@example.com",
					"password": "secret-password",
				},
			},
		}
		deepEqual(t, body, wantBody, "create user request mismatch")

		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"id":"29745","type":"users","attributes":{"name":"chitanda","email":"chitanda@example.com"}}}`)
	})

	got, resp, err := client.User.Create(&UserCreate{
		Name:     "chitanda",
		Email:    "chitanda@example.com",
		Password: "secret-password",
	})
	if err != nil {
		t.Fatalf("User.Create returned error: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("User.Create status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	want := &User{ID: "29745", Name: "chitanda", Email: "chitanda@example.com"}
	deepEqual(t, got, want, "User.Create mismatch")
}

func TestUserService_Create_nil(t *testing.T) {
	setup()
	defer teardown()

	got, resp, err := client.User.Create(nil)
	if err == nil || got != nil || resp != nil {
		t.Errorf("User.Create(nil) returned (%v, %v, %v), want (nil, nil, error)", got, resp, err)
	}
}

func TestUserService_Update(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/29745", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testHeader(t, r, "Accept", defaultMediaType)
		testHeader(t, r, "Content-Type", defaultMediaType)
		testFormValues(t, r, values{"include": "waifu"})

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("Could not decode user update request: %v", err)
		}
		wantBody := map[string]interface{}{
			"data": map[string]interface{}{
				"type": "users",
				"id":   "29745",
				"attributes": map[string]interface{}{
					"about":            "",
					"location":         "Kamiyama",
					"theme":            UserThemeDark,
					"profileCompleted": false,
				},
			},
		}
		deepEqual(t, body, wantBody, "update user request mismatch")

		fmt.Fprint(w, `{"data":{"id":"29745","type":"users","attributes":{"name":"chitanda","location":"Kamiyama","theme":"dark"}}}`)
	})

	about, location, theme, profileCompleted := "", "Kamiyama", UserThemeDark, false
	got, _, err := client.User.Update(&UserUpdate{
		ID:               "29745",
		About:            &about,
		Location:         &location,
		Theme:            &theme,
		ProfileCompleted: &profileCompleted,
	}, Include("waifu"))
	if err != nil {
		t.Fatalf("User.Update returned error: %v", err)
	}

	want := &User{ID: "29745", Name: "chitanda", Location: "Kamiyama", Theme: UserThemeDark}
	deepEqual(t, got, want, "User.Update mismatch")
}

func TestUserService_Update_missingID(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected HTTP request: %s %s", r.Method, r.URL)
	})

	for _, changes := range []*UserUpdate{nil, {}} {
		got, resp, err := client.User.Update(changes)
		if err == nil || got != nil || resp != nil {
			t.Errorf("User.Update(%+v) returned (%v, %v, %v), want (nil, nil, error)", changes, got, resp, err)
		}
	}
}

func TestUserService_Update_invalidID(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected HTTP request: %s %s", r.Method, r.URL)
	})

	location := "Tokyo"
	for _, id := range []string{"abc", "-1", "+1", "123/extra", "../1", "12 3", "123?foo=bar"} {
		got, resp, err := client.User.Update(&UserUpdate{ID: id, Location: &location})
		if err == nil || got != nil || resp != nil {
			t.Errorf("User.Update(ID=%q) returned (%v, %v, %v), want (nil, nil, error)", id, got, resp, err)
		}
	}
}

func TestUserService_Update_forbidden(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/29745", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", defaultMediaType)
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"errors":[{"title":"Forbidden","status":"403"}]}`)
	})

	location := "Tokyo"
	got, resp, err := client.User.Update(&UserUpdate{ID: "29745", Location: &location})
	if got != nil {
		t.Errorf("User.Update user = %+v, want nil", got)
	}
	errResp, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("User.Update error = %T (%v), want *ErrorResponse", err, err)
	}
	deepEqual(t, errResp.Errors, []Error{{Title: "Forbidden", Status: "403"}}, "User.Update error response mismatch")
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("User.Update response = %+v, want status %d", resp, http.StatusForbidden)
	}
}

func TestUserService_Delete(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/29745", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		testHeader(t, r, "Accept", defaultMediaType)
		w.WriteHeader(http.StatusNoContent)
	})

	resp, err := client.User.Delete("29745")
	if err != nil {
		t.Fatalf("User.Delete returned error: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("User.Delete response code = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
}

func TestUserService_Delete_missingID(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected HTTP request: %s %s", r.Method, r.URL)
	})

	resp, err := client.User.Delete("")
	if err == nil || resp != nil {
		t.Errorf("User.Delete(\"\") returned (%v, %v), want (nil, error)", resp, err)
	}
}

func TestUserService_Delete_invalidID(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected HTTP request: %s %s", r.Method, r.URL)
	})

	for _, id := range []string{"abc", "-1", "+1", "123/extra", "../1", "12 3", "123?foo=bar"} {
		resp, err := client.User.Delete(id)
		if err == nil || resp != nil {
			t.Errorf("User.Delete(%q) returned (%v, %v), want (nil, error)", id, resp, err)
		}
	}
}

func TestUserService_Delete_notFound(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"users/0", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		testHeader(t, r, "Accept", defaultMediaType)
		w.Header().Set("Content-Type", defaultMediaType)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"errors":[{"title":"Record not found","code":"404","status":"404"}]}`)
	})

	resp, err := client.User.Delete("0")
	if err == nil {
		t.Fatal("User.Delete for 404 expected to return error")
	}
	if _, ok := err.(*ErrorResponse); !ok {
		t.Errorf("expected error to be *ErrorResponse, got %T", err)
	}
	if resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("User.Delete response = %+v, want status %d", resp, http.StatusNotFound)
	}
}
