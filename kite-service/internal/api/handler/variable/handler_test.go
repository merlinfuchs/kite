package variable

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memoryValueStore struct {
	// Methods the tests don't use panic.
	store.VariableValueStore

	values []model.VariableValue
	limit  int
	offset int
}

func (s *memoryValueStore) SearchVariableValues(ctx context.Context, appID string, variableID string, search string, limit int, offset int) ([]*model.VariableValue, int, error) {
	s.limit = limit
	s.offset = offset
	return nil, 0, nil
}

func (s *memoryValueStore) UpdateVariableValue(ctx context.Context, appID string, operation model.VariableValueOperation, value model.VariableValue) (*model.VariableValue, error) {
	s.values = append(s.values, value)
	return &value, nil
}

func request(t *testing.T, variable *model.Variable, method string, target string, body string, h handler.HandlerFunc) (int, map[string]any) {
	t.Helper()

	srv := handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app"}
		c.Variable = variable
		return h(c)
	})

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var res map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	return rec.Code, res
}

func errorCode(res map[string]any) string {
	return res["error"].(map[string]any)["code"].(string)
}

func TestVariableValueListPaging(t *testing.T) {
	s := &memoryValueStore{}
	h := NewVariableHandler(nil, s)
	list := handler.Typed(h.HandleVariableValueList)
	variable := &model.Variable{ID: "var", Scoped: true}

	code, res := request(t, variable, http.MethodGet, "/values", "", list)
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, 25, s.limit)
	assert.Equal(t, 0, s.offset)

	code, res = request(t, variable, http.MethodGet, "/values?limit=100&offset=50", "", list)
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, 100, s.limit)
	assert.Equal(t, 50, s.offset)

	for _, limit := range []string{"0", "101", "-1", "abc", "1.5"} {
		code, res = request(t, variable, http.MethodGet, "/values?limit="+limit, "", list)
		assert.Equal(t, http.StatusBadRequest, code, limit)
		assert.Equal(t, "invalid_limit", errorCode(res), limit)
	}

	for _, offset := range []string{"-1", "abc"} {
		code, res = request(t, variable, http.MethodGet, "/values?offset="+offset, "", list)
		assert.Equal(t, http.StatusBadRequest, code, offset)
		assert.Equal(t, "invalid_offset", errorCode(res), offset)
	}
}

func TestVariableValueSetScope(t *testing.T) {
	s := &memoryValueStore{}
	h := NewVariableHandler(nil, s)
	set := handler.TypedWithBody(h.HandleVariableValueSet)
	scoped := &model.Variable{ID: "var", Scoped: true}
	unscoped := &model.Variable{ID: "var"}

	// A scoped variable needs a scope, whitespace doesn't count.
	for _, scope := range []string{"", "   "} {
		code, res := request(t, scoped, http.MethodPut, "/values", `{"scope":"`+scope+`","type":"string","value":"a"}`, set)
		assert.Equal(t, http.StatusBadRequest, code, scope)
		assert.Equal(t, "validation_failed", errorCode(res), scope)
	}

	code, res := request(t, unscoped, http.MethodPut, "/values", `{"scope":"123","type":"string","value":"a"}`, set)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "validation_failed", errorCode(res))
	assert.Empty(t, s.values)

	code, res = request(t, scoped, http.MethodPut, "/values", `{"scope":" 123 ","type":"string","value":"a"}`, set)
	require.Equal(t, http.StatusOK, code, res)
	require.Len(t, s.values, 1)
	assert.Equal(t, "123", s.values[0].Scope.String)

	// Whitespace on an unscoped variable is no scope.
	code, res = request(t, unscoped, http.MethodPut, "/values", `{"scope":" ","type":"string","value":"a"}`, set)
	require.Equal(t, http.StatusOK, code, res)
	require.Len(t, s.values, 2)
	assert.False(t, s.values[1].Scope.Valid)
}

// takenNameStore has a variable with every name.
type takenNameStore struct {
	// Methods the tests don't use panic.
	store.VariableStore
}

func (takenNameStore) CreateVariable(ctx context.Context, variable *model.Variable) (*model.Variable, error) {
	return nil, store.ErrAlreadyExists
}

func (takenNameStore) UpdateVariable(ctx context.Context, variable *model.Variable) (*model.Variable, error) {
	return nil, store.ErrAlreadyExists
}

func TestVariableNameTaken(t *testing.T) {
	h := NewVariableHandler(takenNameStore{}, &memoryValueStore{})
	variable := &model.Variable{ID: "var"}

	code, res := request(t, nil, http.MethodPost, "/variables", `{"name":"xp","scoped":false}`, handler.TypedWithBody(h.HandleVariableCreate))
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "duplicate_name", errorCode(res))

	code, res = request(t, variable, http.MethodPatch, "/variables/var", `{"name":"xp","scoped":false}`, handler.TypedWithBody(h.HandleVariableUpdate))
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "duplicate_name", errorCode(res))
}

type captureVariableStore struct {
	store.VariableStore
	saved *model.Variable
}

func (s *captureVariableStore) CreateVariable(ctx context.Context, variable *model.Variable) (*model.Variable, error) {
	s.saved = variable
	return variable, nil
}

func (s *captureVariableStore) UpdateVariable(ctx context.Context, variable *model.Variable) (*model.Variable, error) {
	s.saved = variable
	return variable, nil
}

func TestVariableMaxAgeSeconds(t *testing.T) {
	s := &captureVariableStore{}
	h := NewVariableHandler(s, &memoryValueStore{})
	variable := &model.Variable{ID: "var"}

	code, res := request(t, nil, http.MethodPost, "/variables", `{"name":"xp","scoped":true,"max_age_seconds":86400}`, handler.TypedWithBody(h.HandleVariableCreate))
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, 86400, s.saved.MaxAgeSeconds)

	code, res = request(t, variable, http.MethodPatch, "/variables/var", `{"name":"xp","scoped":false,"max_age_seconds":300}`, handler.TypedWithBody(h.HandleVariableUpdate))
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, 300, s.saved.MaxAgeSeconds)

	for _, invalid := range []string{"-1", "1", "59", "31536001"} {
		code, res = request(t, nil, http.MethodPost, "/variables", `{"name":"xp","scoped":false,"max_age_seconds":`+invalid+`}`, handler.TypedWithBody(h.HandleVariableCreate))
		assert.Equal(t, http.StatusBadRequest, code, invalid)
		assert.Equal(t, "validation_failed", errorCode(res), invalid)

		code, res = request(t, variable, http.MethodPatch, "/variables/var", `{"name":"xp","scoped":false,"max_age_seconds":`+invalid+`}`, handler.TypedWithBody(h.HandleVariableUpdate))
		assert.Equal(t, http.StatusBadRequest, code, invalid)
		assert.Equal(t, "validation_failed", errorCode(res), invalid)
	}
}
