package github

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOptionalPaginationParams(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]any
		expected    PaginationParams
		expectError bool
	}{
		{
			name:   "no pagination parameters, default values",
			params: map[string]any{},
			expected: PaginationParams{
				Page:    1,
				PerPage: 30,
			},
			expectError: false,
		},
		{
			name: "page parameter, default perPage",
			params: map[string]any{
				"page": float64(2),
			},
			expected: PaginationParams{
				Page:    2,
				PerPage: 30,
			},
			expectError: false,
		},
		{
			name: "perPage parameter, default page",
			params: map[string]any{
				"perPage": float64(50),
			},
			expected: PaginationParams{
				Page:    1,
				PerPage: 50,
			},
			expectError: false,
		},
		{
			name: "page and perPage parameters",
			params: map[string]any{
				"page":    float64(2),
				"perPage": float64(50),
			},
			expected: PaginationParams{
				Page:    2,
				PerPage: 50,
			},
			expectError: false,
		},
		{
			name: "after parameter",
			params: map[string]any{
				"after": "cursor123",
			},
			expected: PaginationParams{
				Page:    1,
				PerPage: 30,
				After:   "cursor123",
			},
			expectError: false,
		},
		{
			name: "invalid page parameter",
			params: map[string]any{
				"page": "not-a-number",
			},
			expected:    PaginationParams{},
			expectError: true,
		},
		{
			name: "invalid perPage parameter",
			params: map[string]any{
				"perPage": "not-a-number",
			},
			expected:    PaginationParams{},
			expectError: true,
		},
		{
			name: "invalid after parameter",
			params: map[string]any{
				"after": float64(1),
			},
			expected:    PaginationParams{},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request := createMCPRequest(tc.params)
			result, err := OptionalPaginationParams(request)

			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}

func TestOptionalCursorPaginationParams(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]any
		expected    CursorPaginationParams
		expectError bool
	}{
		{
			name:     "no pagination parameters, default values",
			params:   map[string]any{},
			expected: CursorPaginationParams{PerPage: DefaultGraphQLPageSize},
		},
		{
			name:     "perPage and after parameters",
			params:   map[string]any{"perPage": float64(10), "after": "cursor123"},
			expected: CursorPaginationParams{PerPage: 10, After: "cursor123"},
		},
		{
			name:     "page parameter is ignored",
			params:   map[string]any{"page": float64(3)},
			expected: CursorPaginationParams{PerPage: DefaultGraphQLPageSize},
		},
		{
			name:        "invalid perPage parameter",
			params:      map[string]any{"perPage": "not-a-number"},
			expectError: true,
		},
		{
			name:        "invalid after parameter",
			params:      map[string]any{"after": float64(1)},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := OptionalCursorPaginationParams(createMCPRequest(tc.params))
			if tc.expectError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestCursorPaginationParams_ToGraphQLParams(t *testing.T) {
	int32Ptr := func(v int32) *int32 { return &v }
	stringPtr := func(v string) *string { return &v }

	tests := []struct {
		name        string
		params      CursorPaginationParams
		expected    *GraphQLPaginationParams
		errContains string
	}{
		{
			name:     "no cursor",
			params:   CursorPaginationParams{PerPage: 30},
			expected: &GraphQLPaginationParams{First: int32Ptr(30)},
		},
		{
			name:     "with cursor",
			params:   CursorPaginationParams{PerPage: 100, After: "cursor123"},
			expected: &GraphQLPaginationParams{First: int32Ptr(100), After: stringPtr("cursor123")},
		},
		{
			name:        "perPage above maximum",
			params:      CursorPaginationParams{PerPage: 101},
			errContains: "perPage value 101 exceeds maximum of 100",
		},
		{
			name:        "negative perPage",
			params:      CursorPaginationParams{PerPage: -1},
			errContains: "perPage value -1 cannot be negative",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.params.ToGraphQLParams()
			if tc.errContains != "" {
				require.Error(t, err)
				assert.EqualError(t, err, tc.errContains)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestPaginationParams_ToGraphQLParams(t *testing.T) {
	result, err := PaginationParams{Page: 3, PerPage: 50, After: "cursor123"}.ToGraphQLParams()
	require.NoError(t, err)
	require.NotNil(t, result.First)
	assert.Equal(t, int32(50), *result.First)
	require.NotNil(t, result.After)
	assert.Equal(t, "cursor123", *result.After)

	result, err = PaginationParams{Page: 2, PerPage: 20}.ToGraphQLParams()
	require.NoError(t, err)
	assert.Equal(t, int32(20), *result.First)
	assert.Nil(t, result.After)

	_, err = PaginationParams{Page: 1, PerPage: 150}.ToGraphQLParams()
	assert.EqualError(t, err, "perPage value 150 exceeds maximum of 100")
}

func TestPaginationToolOptions(t *testing.T) {
	tests := []struct {
		name     string
		option   mcp.ToolOption
		expected []string
	}{
		{name: "WithPagination", option: WithPagination(), expected: []string{"page", "perPage"}},
		{name: "WithCursorPagination", option: WithCursorPagination(), expected: []string{"perPage", "after"}},
		{name: "WithUnifiedPagination", option: WithUnifiedPagination(), expected: []string{"page", "perPage", "after"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tool := mcp.NewTool("test", tc.option)
			props := tool.InputSchema.Properties
			assert.Len(t, props, len(tc.expected))
			for _, name := range tc.expected {
				assert.Contains(t, props, name)
			}
			assert.Empty(t, tool.InputSchema.Required)

			if perPage, ok := props["perPage"].(map[string]any); assert.True(t, ok) {
				assert.Equal(t, "Results per page for pagination (min 1, max 100)", perPage["description"])
				assert.Equal(t, float64(1), perPage["minimum"])
				assert.Equal(t, float64(100), perPage["maximum"])
			}
			if after, ok := props["after"].(map[string]any); ok {
				assert.Equal(t, "string", after["type"])
				assert.Equal(t, "Cursor for pagination. Use the endCursor from the previous page's PageInfo for GraphQL APIs.", after["description"])
			}
			if page, ok := props["page"].(map[string]any); ok {
				assert.Equal(t, "Page number for pagination (min 1)", page["description"])
				assert.Equal(t, float64(1), page["minimum"])
			}
		})
	}
}
