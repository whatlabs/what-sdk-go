# HTTP Handler Testing

Use `net/http/httptest` to test HTTP handlers directly without binding OS ports. For client/server round-trips with timeouts, Go 1.27+ `httptest.NewTestServer(t, handler)` runs over an in-memory network, registers `t.Cleanup(ts.Close)`, and composes directly with `testing/synctest`.

## Table of Contents

- [Basic Handler Test](#basic-handler-test)
- [Query Parameters and Headers](#query-parameters-and-headers)
- [In-Memory Client/Server Tests with `synctest` (Go 1.27+)](#in-memory-clientserver-tests-with-synctest-go-127)

## Basic Handler Test

```go
func TestCreateUserHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid request",
			body:       `{"name": "Alice", "email": "alice@example.com"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid json",
			body:       `invalid json`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/users",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			http.HandlerFunc(CreateUserHandler).ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}
```

## Query Parameters and Headers

```go
func TestListUsersHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		query      string
		authHeader string
		wantStatus int
	}{
		{
			name:       "paginated results",
			query:      "?page=1&limit=10",
			authHeader: "Bearer token123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing auth",
			query:      "?page=1",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/users"+tt.query, nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			AuthMiddleware(ListUsersHandler).ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}
```

## In-Memory Client/Server Tests with `synctest` (Go 1.27+)

`httptest.NewTestServer(t, handler)` uses an in-memory transport (no OS sockets), auto-closes via `t.Cleanup`, and lets `testing/synctest` advance timeouts instantaneously:

```go
func TestClientTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ts := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(10 * time.Second):
				w.WriteHeader(http.StatusOK)
			case <-r.Context().Done():
			}
		}))

		client := ts.Client()
		client.Timeout = 2 * time.Second

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/slow", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			t.Fatal("expected timeout error, got nil")
		}
	})
}
```
