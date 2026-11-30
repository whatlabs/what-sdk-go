# Mocking and Test Fixtures

## Table of Contents

- [Choosing a Test Double](#choosing-a-test-double)
- [Hand-Written Fakes (Stdlib Default)](#hand-written-fakes-stdlib-default)
- [Generated Mocks (`go.uber.org/mock`)](#generated-mocks-gouberorgmock)
- [Test Fixtures](#test-fixtures)
- [Deterministic Time Testing](#deterministic-time-testing)

## Choosing a Test Double

Mock **interfaces**, never concrete structs. Define narrow interfaces where consumed and pick the lightest double that proves the contract:

| Scenario | Preferred Approach |
| :--- | :--- |
| 1–2 method interface (`io.Writer`, `io.Reader`, small store) | Inline fake or stub struct in `<pkg>_test.go` |
| Multi-method interface needing strict call/order assertions | Generated `go.uber.org/mock` mock via `//go:generate` |
| Time-dependent concurrency (timers, tickers, deadlines) | Go 1.25+ `testing/synctest` or injected `func() time.Time` |

> Never hand-edit generated mock files (`// Code generated ... DO NOT EDIT.`). Regenerate via `go generate ./...` or `make generate`.

## Hand-Written Fakes (Stdlib Default)

For small interfaces, an inline fake avoids external dependencies and keeps tests fast and readable:

```go
// Production interface defined where consumed
type UserStore interface {
	GetUser(ctx context.Context, id string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
}

// In user_service_test.go (package user_test)
type fakeUserStore struct {
	users map[string]*User
	err   error
}

func (f *fakeUserStore) GetUser(_ context.Context, id string) (*User, error) {
	if f.err != nil {
		return nil, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (f *fakeUserStore) CreateUser(_ context.Context, u *User) error {
	if f.err != nil {
		return f.err
	}
	f.users[u.ID] = u
	return nil
}

func TestService_GetUser(t *testing.T) {
	t.Parallel()

	want := &User{ID: "1", Name: "Alice"}
	store := &fakeUserStore{users: map[string]*User{"1": want}}
	svc := NewService(store)

	got, err := svc.GetUser(t.Context(), "1")
	if err != nil {
		t.Fatalf("GetUser() unexpected error = %v", err)
	}
	if got.ID != want.ID || got.Name != want.Name {
		t.Errorf("GetUser() = %+v, want %+v", got, want)
	}
}

func TestService_GetUser_NotFound(t *testing.T) {
	t.Parallel()

	svc := NewService(&fakeUserStore{users: map[string]*User{}})
	got, err := svc.GetUser(t.Context(), "999")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetUser() error = %v, want %v", err, ErrNotFound)
	}
	if got != nil {
		t.Errorf("GetUser() = %+v, want nil", got)
	}
}
```

## Generated Mocks (`go.uber.org/mock`)

When an interface has many methods or requires strict call-count verification (such as [`logger/mocks/`](../../../../logger/mocks)), generate mocks with `mockgen` (`go.uber.org/mock`, already in `go.mod`):

```go
//go:generate mockgen -destination=mocks/mock_store.go -package=mocks github.com/whatlabs/what-sdk-go/mypkg UserStore
```

```go
func TestService_CreateUser(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockStore := mocks.NewMockUserStore(ctrl)
	svc := NewService(mockStore)

	user := &User{ID: "1", Name: "Alice"}
	mockStore.EXPECT().CreateUser(gomock.Any(), user).Return(nil).Times(1)

	if err := svc.CreateUser(t.Context(), user); err != nil {
		t.Fatalf("CreateUser() unexpected error = %v", err)
	}
}
```

## Test Fixtures

Keep small fixtures as local constants or helper constructors in `<pkg>_test.go` (using fixed UTC timestamps so tests stay deterministic):

```go
var (
	fixedTime   = time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	defaultUser = User{
		ID:        "user-123",
		Name:      "Jane Doe",
		Email:     "jane@example.com",
		CreatedAt: fixedTime,
	}
)

func newTestUser(t *testing.T, id, email string) User {
	t.Helper()
	return User{
		ID:        id,
		Name:      "Test User",
		Email:     email,
		CreatedAt: fixedTime,
	}
}
```

## Deterministic Time Testing

Avoid `time.Sleep()` and third-party clock packages in unit tests:

- **Timers, tickers, and deadlines**: Wrap the test in `synctest.Test(t, func(t *testing.T) { ... })` (Go 1.25+) so `time.Sleep` / `time.After` / `synctest.Sleep` advance synthetic time instantaneously and deterministically.
- **Wall-clock timestamps**: Inject a `now func() time.Time` field defaulting to `time.Now`:

```go
func TestScheduler_Now(t *testing.T) {
	t.Parallel()

	current := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	sched := NewScheduler(WithClock(func() time.Time { return current }))

	sched.AddJob(Job{ID: "1", RunAt: current.Add(time.Hour)})
	if got := sched.PendingCount(); got != 1 {
		t.Fatalf("PendingCount() = %d, want 1", got)
	}

	current = current.Add(2 * time.Hour)
	sched.FlushDue()
	if got := sched.PendingCount(); got != 0 {
		t.Errorf("PendingCount() after flush = %d, want 0", got)
	}
}
```
