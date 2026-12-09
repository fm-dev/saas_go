package graphqlapi

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	gql "github.com/graph-gophers/graphql-go"
)

//go:embed schema.graphql
var schemaSource string

type roleAdminContextKey struct{}

func New(root *Resolver) (http.Handler, error) {
	schema, err := gql.ParseSchema(schemaSource, root, gql.UseFieldResolvers(),
		gql.MaxDepth(15), gql.MaxQueryLength(16<<10), gql.MaxParallelism(8))
	if err != nil {
		return nil, fmt.Errorf("initialize GraphQL schema: %w", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var input struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&input); err != nil {
			writeRequestError(w, err)
			return
		}
		if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
			writeRequestError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		ctx := r.Context()
		scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if root.UserRoleAdminToken != "" && ok && strings.EqualFold(scheme, "Bearer") &&
			subtle.ConstantTimeCompare([]byte(token), []byte(root.UserRoleAdminToken)) == 1 {
			ctx = context.WithValue(ctx, roleAdminContextKey{}, true)
		}
		result := schema.Exec(ctx, input.Query, input.OperationName, input.Variables)
		if err := json.NewEncoder(w).Encode(result); err != nil {
			root.Log.ErrorContext(r.Context(), "write GraphQL response", "error", err)
		}
	}), nil
}

func writeRequestError(w http.ResponseWriter, err error) {
	status, code, message := http.StatusBadRequest, "BAD_REQUEST", "send one JSON GraphQL request object"
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		status, code, message = http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "request body exceeds 1 MiB"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"errors": []map[string]any{{"message": message, "extensions": map[string]string{"code": code}}},
	})
}
