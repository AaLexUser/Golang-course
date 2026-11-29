package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"hw5/internal/domain"
	"hw5/internal/handler"
	"hw5/internal/service"
)

type mockUserService struct {
	getFn     func(ctx context.Context) ([]domain.User, error)
	getByIdFn func(ctx context.Context, id string) (domain.User, error)
	createFn  func(ctx context.Context, id string, input domain.CreateUser) (domain.User, error)
	updateFn  func(ctx context.Context, id string, user domain.User) error
	deleteFn  func(ctx context.Context, id string) error
}

func (m *mockUserService) Get(ctx context.Context) ([]domain.User, error) {
	return m.getFn(ctx)
}

func (m *mockUserService) GetById(ctx context.Context, id string) (domain.User, error) {
	return m.getByIdFn(ctx, id)
}

func (m *mockUserService) Create(ctx context.Context, id string, input domain.CreateUser) (domain.User, error) {
	return m.createFn(ctx, id, input)
}

func (m *mockUserService) Update(ctx context.Context, id string, user domain.User) error {
	return m.updateFn(ctx, id, user)
}

func (m *mockUserService) Delete(ctx context.Context, id string) error {
	return m.deleteFn(ctx, id)
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	router := handler.NewRouter(&mockUserService{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "ok", rec.Body.String())
}

func TestCreateUser(t *testing.T) {
	t.Parallel()

	t.Run("valid payload creates user with uuid v7 and returns 200", func(t *testing.T) {
		t.Parallel()

		var capturedID string
		var capturedInput domain.CreateUser

		mockSvc := &mockUserService{
			createFn: func(_ context.Context, id string, input domain.CreateUser) (domain.User, error) {
				capturedID = id
				capturedInput = input
				return domain.User{ID: id, Name: input.Name, Age: input.Age}, nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"name":"Alice","age":30}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, capturedID, resp["id"])

		parsed, err := uuid.Parse(resp["id"])
		require.NoError(t, err)
		require.Equal(t, byte(7), parsed[6]>>4)
		require.Equal(t, domain.CreateUser{Name: "Alice", Age: 30}, capturedInput)
	})

	invalidCases := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{not-json`},
		{name: "empty body", body: ``},
		{name: "trailing data", body: `{"name":"Alice","age":30}{}`},
		{name: "missing name", body: `{"age":30}`},
		{name: "empty name", body: `{"name":"","age":30}`},
		{name: "whitespace name", body: `{"name":"   ","age":30}`},
		{name: "missing age", body: `{"name":"Alice"}`},
		{name: "zero age", body: `{"name":"Alice","age":0}`},
		{name: "negative age", body: `{"name":"Alice","age":-5}`},
		{name: "empty object", body: `{}`},
	}

	for _, tc := range invalidCases {
		t.Run("validation error: "+tc.name, func(t *testing.T) {
			t.Parallel()

			router := handler.NewRouter(&mockUserService{})
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			require.Equal(t, http.StatusBadRequest, rec.Code)

			var resp map[string]string
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			require.NotEmpty(t, resp["error"])
		})
	}

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			createFn: func(_ context.Context, _ string, _ domain.CreateUser) (domain.User, error) {
				return domain.User{}, errors.New("storage failure")
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"name":"Alice","age":30}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestListUsers(t *testing.T) {
	t.Parallel()

	t.Run("returns list of users", func(t *testing.T) {
		t.Parallel()

		expected := []domain.User{
			{ID: "u1", Name: "Alice", Age: 30},
			{ID: "u2", Name: "Bob", Age: 25},
		}
		mockSvc := &mockUserService{
			getFn: func(_ context.Context) ([]domain.User, error) {
				return expected, nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		var got []domain.User
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		require.Equal(t, expected, got)
	})

	t.Run("returns empty json array when nil slice", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			getFn: func(_ context.Context) ([]domain.User, error) {
				return nil, nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.JSONEq(t, `[]`, rec.Body.String())
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			getFn: func(_ context.Context) ([]domain.User, error) {
				return nil, errors.New("boom")
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestGetUserByID(t *testing.T) {
	t.Parallel()

	t.Run("returns user when found", func(t *testing.T) {
		t.Parallel()

		expected := domain.User{ID: "u1", Name: "Alice", Age: 30}
		mockSvc := &mockUserService{
			getByIdFn: func(_ context.Context, id string) (domain.User, error) {
				require.Equal(t, "u1", id)
				return expected, nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/users/u1", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		var got domain.User
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		require.Equal(t, expected, got)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			getByIdFn: func(_ context.Context, _ string) (domain.User, error) {
				return domain.User{}, domain.ErrUserNotFound
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/users/missing", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNotFound, rec.Code)
		require.JSONEq(t, `{"error":"user not found"}`, rec.Body.String())
	})
}

func TestUpdateUser(t *testing.T) {
	t.Parallel()

	t.Run("updates user and returns 200", func(t *testing.T) {
		t.Parallel()

		var captured domain.User
		mockSvc := &mockUserService{
			updateFn: func(_ context.Context, id string, user domain.User) error {
				require.Equal(t, "u1", id)
				captured = user
				return nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodPut, "/users/u1", bytes.NewBufferString(`{"name":"Alice New","age":31}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		expected := domain.User{ID: "u1", Name: "Alice New", Age: 31}
		require.Equal(t, expected, captured)

		var got domain.User
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		require.Equal(t, expected, got)
	})

	t.Run("returns 400 on invalid payload", func(t *testing.T) {
		t.Parallel()

		router := handler.NewRouter(&mockUserService{})
		req := httptest.NewRequest(http.MethodPut, "/users/u1", bytes.NewBufferString(`{"name":"","age":-1}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			updateFn: func(_ context.Context, _ string, _ domain.User) error {
				return domain.ErrUserNotFound
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodPut, "/users/missing", bytes.NewBufferString(`{"name":"Alice","age":30}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	t.Run("deletes user and returns 204", func(t *testing.T) {
		t.Parallel()

		var deletedID string
		mockSvc := &mockUserService{
			deleteFn: func(_ context.Context, id string) error {
				deletedID = id
				return nil
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodDelete, "/users/u1", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, "u1", deletedID)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		t.Parallel()

		mockSvc := &mockUserService{
			deleteFn: func(_ context.Context, _ string) error {
				return domain.ErrUserNotFound
			},
		}

		router := handler.NewRouter(mockSvc)
		req := httptest.NewRequest(http.MethodDelete, "/users/missing", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestRouter_EndToEndCRUD(t *testing.T) {
	t.Parallel()

	router := handler.NewRouter(service.NewInMemoryUserService())

	// 1. Healthz
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "ok", rec.Body.String())

	// 2. Create user
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"name":"Alice","age":30}`)))
	require.Equal(t, http.StatusOK, rec.Code)

	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.NotEmpty(t, created.ID)

	// 3. List users
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var list []domain.User
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Equal(t, []domain.User{{ID: created.ID, Name: "Alice", Age: 30}}, list)

	// 4. Get by ID
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/"+created.ID, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var fetched domain.User
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fetched))
	require.Equal(t, domain.User{ID: created.ID, Name: "Alice", Age: 30}, fetched)

	// 5. Update user
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/users/"+created.ID, bytes.NewBufferString(`{"name":"Alice Cooper","age":35}`)))
	require.Equal(t, http.StatusOK, rec.Code)

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/"+created.ID, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fetched))
	require.Equal(t, domain.User{ID: created.ID, Name: "Alice Cooper", Age: 35}, fetched)

	// 6. Delete user
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/users/"+created.ID, nil))
	require.Equal(t, http.StatusNoContent, rec.Code)

	// 7. Get deleted user -> 404
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/"+created.ID, nil))
	require.Equal(t, http.StatusNotFound, rec.Code)
}
