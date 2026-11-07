package github

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/github/github-mcp-server/internal/githubv4mock"
	"github.com/github/github-mcp-server/pkg/translations"
	"github.com/google/go-github/v73/github"
	"github.com/shurcooL/githubv4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	discussionsGeneral = []map[string]any{
		{"number": 1, "title": "Discussion 1 title", "createdAt": "2023-01-01T00:00:00Z", "updatedAt": "2023-01-11T00:00:00Z", "author": map[string]any{"login": "user1"}, "url": "https://github.com/owner/repo/discussions/1", "category": map[string]any{"name": "General"}},
		{"number": 3, "title": "Discussion 3 title", "createdAt": "2023-03-01T00:00:00Z", "updatedAt": "2023-03-11T00:00:00Z", "author": nil, "url": "https://github.com/owner/repo/discussions/3", "category": map[string]any{"name": "General"}},
	}
	discussionsAll = []map[string]any{
		{"number": 1, "title": "Discussion 1 title", "createdAt": "2023-01-01T00:00:00Z", "updatedAt": "2023-01-11T00:00:00Z", "author": map[string]any{"login": "user1"}, "url": "https://github.com/owner/repo/discussions/1", "category": map[string]any{"name": "General"}},
		{"number": 2, "title": "Discussion 2 title", "createdAt": "2023-02-01T00:00:00Z", "updatedAt": "2023-02-11T00:00:00Z", "author": map[string]any{"login": "user2"}, "url": "https://github.com/owner/repo/discussions/2", "category": map[string]any{"name": "Questions"}},
		{"number": 3, "title": "Discussion 3 title", "createdAt": "2023-03-01T00:00:00Z", "updatedAt": "2023-03-11T00:00:00Z", "author": nil, "url": "https://github.com/owner/repo/discussions/3", "category": map[string]any{"name": "General"}},
	}
	mockResponseListAll = githubv4mock.DataResponse(map[string]any{
		"repository": map[string]any{
			"discussions": map[string]any{
				"nodes": discussionsAll,
				"pageInfo": map[string]any{
					"hasNextPage":     false,
					"hasPreviousPage": false,
					"startCursor":     "",
					"endCursor":       "",
				},
				"totalCount": 3,
			},
		},
	})
	mockResponseListGeneral = githubv4mock.DataResponse(map[string]any{
		"repository": map[string]any{
			"discussions": map[string]any{
				"nodes": discussionsGeneral,
				"pageInfo": map[string]any{
					"hasNextPage":     true,
					"hasPreviousPage": false,
					"startCursor":     "Y3Vyc29yOjE=",
					"endCursor":       "Y3Vyc29yOjM=",
				},
				"totalCount": 2,
			},
		},
	})
	mockErrorRepoNotFound = githubv4mock.ErrorResponse("repository not found")
)

// discussionsPageResult is the object the paginated discussion tools return.
type discussionsPageResult struct {
	Discussions []*github.Discussion   `json:"discussions"`
	Comments    []*github.IssueComment `json:"comments"`
	Categories  []map[string]string    `json:"categories"`
	PageInfo    struct {
		HasNextPage     bool   `json:"hasNextPage"`
		HasPreviousPage bool   `json:"hasPreviousPage"`
		StartCursor     string `json:"startCursor"`
		EndCursor       string `json:"endCursor"`
	} `json:"pageInfo"`
	TotalCount int `json:"totalCount"`
}

func Test_ListDiscussions(t *testing.T) {
	mockClient := githubv4.NewClient(nil)
	// Verify tool definition and schema
	toolDef, _ := ListDiscussions(stubGetGQLClientFn(mockClient), translations.NullTranslationHelper)
	assert.Equal(t, "list_discussions", toolDef.Name)
	assert.NotEmpty(t, toolDef.Description)
	assert.Contains(t, toolDef.InputSchema.Properties, "owner")
	assert.Contains(t, toolDef.InputSchema.Properties, "repo")
	assert.Contains(t, toolDef.InputSchema.Properties, "perPage")
	assert.Contains(t, toolDef.InputSchema.Properties, "after")
	assert.Contains(t, toolDef.InputSchema.Properties, "orderBy")
	assert.Contains(t, toolDef.InputSchema.Properties, "direction")
	assert.ElementsMatch(t, toolDef.InputSchema.Required, []string{"owner", "repo"})

	qDiscussions := "query($after:String$first:Int!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussions(first: $first, after: $after){nodes{number,title,createdAt,updatedAt,author{login},category{name},url},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}"
	qDiscussionsFiltered := "query($after:String$categoryId:ID!$first:Int!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussions(first: $first, after: $after, categoryId: $categoryId){nodes{number,title,createdAt,updatedAt,author{login},category{name},url},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}"
	qDiscussionsOrdered := "query($after:String$first:Int!$orderByDirection:OrderDirection!$orderByField:DiscussionOrderField!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussions(first: $first, after: $after, orderBy: { field: $orderByField, direction: $orderByDirection }){nodes{number,title,createdAt,updatedAt,author{login},category{name},url},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}"
	qDiscussionsFilteredOrdered := "query($after:String$categoryId:ID!$first:Int!$orderByDirection:OrderDirection!$orderByField:DiscussionOrderField!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussions(first: $first, after: $after, categoryId: $categoryId, orderBy: { field: $orderByField, direction: $orderByDirection }){nodes{number,title,createdAt,updatedAt,author{login},category{name},url},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}"

	varsListAll := map[string]interface{}{
		"owner": "owner",
		"repo":  "repo",
		"first": float64(30),
		"after": (*string)(nil),
	}

	varsListPage := map[string]interface{}{
		"owner": "owner",
		"repo":  "repo",
		"first": float64(2),
		"after": "Y3Vyc29yOjE=",
	}

	varsRepoNotFound := map[string]interface{}{
		"owner": "owner",
		"repo":  "nonexistent-repo",
		"first": float64(30),
		"after": (*string)(nil),
	}

	varsDiscussionsFiltered := map[string]interface{}{
		"owner":      "owner",
		"repo":       "repo",
		"categoryId": "DIC_kwDOABC123",
		"first":      float64(30),
		"after":      (*string)(nil),
	}

	varsOrderedByCreated := map[string]interface{}{
		"owner":            "owner",
		"repo":             "repo",
		"orderByField":     "CREATED_AT",
		"orderByDirection": "ASC",
		"first":            float64(30),
		"after":            (*string)(nil),
	}

	varsOrderedByUpdatedPage := map[string]interface{}{
		"owner":            "owner",
		"repo":             "repo",
		"orderByField":     "UPDATED_AT",
		"orderByDirection": "DESC",
		"first":            float64(2),
		"after":            "Y3Vyc29yOjE=",
	}

	varsFilteredOrdered := map[string]interface{}{
		"owner":            "owner",
		"repo":             "repo",
		"categoryId":       "DIC_kwDOABC123",
		"orderByField":     "UPDATED_AT",
		"orderByDirection": "ASC",
		"first":            float64(30),
		"after":            (*string)(nil),
	}

	tests := []struct {
		name              string
		reqParams         map[string]interface{}
		matcher           githubv4mock.Matcher
		expectError       bool
		errContains       string
		expectedCount     int
		expectedTotal     int
		expectedHasNext   bool
		expectedEndCursor string
	}{
		{
			name: "list all discussions without category filter",
			reqParams: map[string]interface{}{
				"owner": "owner",
				"repo":  "repo",
			},
			matcher:       githubv4mock.NewQueryMatcher(qDiscussions, varsListAll, mockResponseListAll),
			expectedCount: 3, // All discussions
			expectedTotal: 3,
		},
		{
			name: "filter by category ID",
			reqParams: map[string]interface{}{
				"owner":    "owner",
				"repo":     "repo",
				"category": "DIC_kwDOABC123",
			},
			matcher:           githubv4mock.NewQueryMatcher(qDiscussionsFiltered, varsDiscussionsFiltered, mockResponseListGeneral),
			expectedCount:     2, // Only General discussions (matching the category ID)
			expectedTotal:     2,
			expectedHasNext:   true,
			expectedEndCursor: "Y3Vyc29yOjM=",
		},
		{
			name: "perPage and after are sent as first and after",
			reqParams: map[string]interface{}{
				"owner":   "owner",
				"repo":    "repo",
				"perPage": float64(2),
				"after":   "Y3Vyc29yOjE=",
			},
			matcher:           githubv4mock.NewQueryMatcher(qDiscussions, varsListPage, mockResponseListGeneral),
			expectedCount:     2,
			expectedTotal:     2,
			expectedHasNext:   true,
			expectedEndCursor: "Y3Vyc29yOjM=",
		},
		{
			name: "order by created at ascending",
			reqParams: map[string]interface{}{
				"owner":     "owner",
				"repo":      "repo",
				"orderBy":   "CREATED_AT",
				"direction": "ASC",
			},
			matcher:       githubv4mock.NewQueryMatcher(qDiscussionsOrdered, varsOrderedByCreated, mockResponseListAll),
			expectedCount: 3,
			expectedTotal: 3,
		},
		{
			name: "order by updated at descending, with pagination",
			reqParams: map[string]interface{}{
				"owner":     "owner",
				"repo":      "repo",
				"orderBy":   "UPDATED_AT",
				"direction": "DESC",
				"perPage":   float64(2),
				"after":     "Y3Vyc29yOjE=",
			},
			matcher:           githubv4mock.NewQueryMatcher(qDiscussionsOrdered, varsOrderedByUpdatedPage, mockResponseListGeneral),
			expectedCount:     2,
			expectedTotal:     2,
			expectedHasNext:   true,
			expectedEndCursor: "Y3Vyc29yOjM=",
		},
		{
			name: "filter by category ID and order",
			reqParams: map[string]interface{}{
				"owner":     "owner",
				"repo":      "repo",
				"category":  "DIC_kwDOABC123",
				"orderBy":   "UPDATED_AT",
				"direction": "ASC",
			},
			matcher:           githubv4mock.NewQueryMatcher(qDiscussionsFilteredOrdered, varsFilteredOrdered, mockResponseListGeneral),
			expectedCount:     2,
			expectedTotal:     2,
			expectedHasNext:   true,
			expectedEndCursor: "Y3Vyc29yOjM=",
		},
		{
			name: "orderBy without direction is ignored",
			reqParams: map[string]interface{}{
				"owner":   "owner",
				"repo":    "repo",
				"orderBy": "CREATED_AT",
			},
			matcher:       githubv4mock.NewQueryMatcher(qDiscussions, varsListAll, mockResponseListAll),
			expectedCount: 3,
			expectedTotal: 3,
		},
		{
			name: "direction without orderBy is ignored",
			reqParams: map[string]interface{}{
				"owner":     "owner",
				"repo":      "repo",
				"direction": "DESC",
			},
			matcher:       githubv4mock.NewQueryMatcher(qDiscussions, varsListAll, mockResponseListAll),
			expectedCount: 3,
			expectedTotal: 3,
		},
		{
			name: "orderBy without direction is ignored with a category",
			reqParams: map[string]interface{}{
				"owner":    "owner",
				"repo":     "repo",
				"category": "DIC_kwDOABC123",
				"orderBy":  "UPDATED_AT",
			},
			matcher:           githubv4mock.NewQueryMatcher(qDiscussionsFiltered, varsDiscussionsFiltered, mockResponseListGeneral),
			expectedCount:     2,
			expectedTotal:     2,
			expectedHasNext:   true,
			expectedEndCursor: "Y3Vyc29yOjM=",
		},
		{
			name: "perPage above maximum",
			reqParams: map[string]interface{}{
				"owner":   "owner",
				"repo":    "repo",
				"perPage": float64(101),
			},
			matcher:     githubv4mock.NewQueryMatcher(qDiscussions, varsListAll, mockResponseListAll),
			expectError: true,
			errContains: "perPage value 101 exceeds maximum of 100",
		},
		{
			name: "repository not found error",
			reqParams: map[string]interface{}{
				"owner": "owner",
				"repo":  "nonexistent-repo",
			},
			matcher:     githubv4mock.NewQueryMatcher(qDiscussions, varsRepoNotFound, mockErrorRepoNotFound),
			expectError: true,
			errContains: "repository not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := githubv4mock.NewMockedHTTPClient(tc.matcher)
			gqlClient := githubv4.NewClient(httpClient)
			_, handler := ListDiscussions(stubGetGQLClientFn(gqlClient), translations.NullTranslationHelper)

			req := createMCPRequest(tc.reqParams)
			res, err := handler(context.Background(), req)
			text := getTextResult(t, res).Text

			if tc.expectError {
				require.True(t, res.IsError)
				assert.Contains(t, text, tc.errContains)
				return
			}
			require.NoError(t, err)
			require.False(t, res.IsError, text)

			var result discussionsPageResult
			err = json.Unmarshal([]byte(text), &result)
			require.NoError(t, err)

			assert.Len(t, result.Discussions, tc.expectedCount, "Expected %d discussions, got %d", tc.expectedCount, len(result.Discussions))
			assert.Equal(t, tc.expectedTotal, result.TotalCount)
			assert.Equal(t, tc.expectedHasNext, result.PageInfo.HasNextPage)
			assert.Equal(t, tc.expectedEndCursor, result.PageInfo.EndCursor)

			// Verify that updatedAt and the author's login are returned.
			// The mocked discussion 3 has no author, as a deleted account has none.
			for _, discussion := range result.Discussions {
				require.NotNil(t, discussion.UpdatedAt, "Discussion should have updatedAt")
				assert.False(t, discussion.UpdatedAt.IsZero(), "Discussion should have updatedAt")
				if discussion.GetNumber() == 3 {
					assert.Nil(t, discussion.User, "Discussion without author should have no user")
					continue
				}
				require.NotNil(t, discussion.User, "Discussion should have user")
				assert.Equal(t, fmt.Sprintf("user%d", discussion.GetNumber()), discussion.GetUser().GetLogin())
			}

			// Verify that all returned discussions have a category if filtered
			if _, hasCategory := tc.reqParams["category"]; hasCategory {
				for _, discussion := range result.Discussions {
					require.NotNil(t, discussion.DiscussionCategory, "Discussion should have category")
					assert.NotEmpty(t, *discussion.DiscussionCategory.Name, "Discussion should have category name")
				}
			}
		})
	}
}

func Test_GetDiscussion(t *testing.T) {
	// Verify tool definition and schema
	toolDef, _ := GetDiscussion(nil, translations.NullTranslationHelper)
	assert.Equal(t, "get_discussion", toolDef.Name)
	assert.NotEmpty(t, toolDef.Description)
	assert.Contains(t, toolDef.InputSchema.Properties, "owner")
	assert.Contains(t, toolDef.InputSchema.Properties, "repo")
	assert.Contains(t, toolDef.InputSchema.Properties, "discussionNumber")
	assert.ElementsMatch(t, toolDef.InputSchema.Required, []string{"owner", "repo", "discussionNumber"})

	var q struct {
		Repository struct {
			Discussion struct {
				Number    githubv4.Int
				Body      githubv4.String
				CreatedAt githubv4.DateTime
				URL       githubv4.String `graphql:"url"`
				Category  struct {
					Name githubv4.String
				} `graphql:"category"`
			} `graphql:"discussion(number: $discussionNumber)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}
	vars := map[string]interface{}{
		"owner":            githubv4.String("owner"),
		"repo":             githubv4.String("repo"),
		"discussionNumber": githubv4.Int(1),
	}
	tests := []struct {
		name        string
		response    githubv4mock.GQLResponse
		expectError bool
		expected    *github.Discussion
		errContains string
	}{
		{
			name: "successful retrieval",
			response: githubv4mock.DataResponse(map[string]any{
				"repository": map[string]any{"discussion": map[string]any{
					"number":    1,
					"body":      "This is a test discussion",
					"url":       "https://github.com/owner/repo/discussions/1",
					"createdAt": "2025-04-25T12:00:00Z",
					"category":  map[string]any{"name": "General"},
				}},
			}),
			expectError: false,
			expected: &github.Discussion{
				HTMLURL:   github.Ptr("https://github.com/owner/repo/discussions/1"),
				Number:    github.Ptr(1),
				Body:      github.Ptr("This is a test discussion"),
				CreatedAt: &github.Timestamp{Time: time.Date(2025, 4, 25, 12, 0, 0, 0, time.UTC)},
				DiscussionCategory: &github.DiscussionCategory{
					Name: github.Ptr("General"),
				},
			},
		},
		{
			name:        "discussion not found",
			response:    githubv4mock.ErrorResponse("discussion not found"),
			expectError: true,
			errContains: "discussion not found",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			matcher := githubv4mock.NewQueryMatcher(q, vars, tc.response)
			httpClient := githubv4mock.NewMockedHTTPClient(matcher)
			gqlClient := githubv4.NewClient(httpClient)
			_, handler := GetDiscussion(stubGetGQLClientFn(gqlClient), translations.NullTranslationHelper)

			req := createMCPRequest(map[string]interface{}{"owner": "owner", "repo": "repo", "discussionNumber": int32(1)})
			res, err := handler(context.Background(), req)
			text := getTextResult(t, res).Text

			if tc.expectError {
				require.True(t, res.IsError)
				assert.Contains(t, text, tc.errContains)
				return
			}

			require.NoError(t, err)
			var out github.Discussion
			require.NoError(t, json.Unmarshal([]byte(text), &out))
			assert.Equal(t, *tc.expected.HTMLURL, *out.HTMLURL)
			assert.Equal(t, *tc.expected.Number, *out.Number)
			assert.Equal(t, *tc.expected.Body, *out.Body)
			// Check category label
			assert.Equal(t, *tc.expected.DiscussionCategory.Name, *out.DiscussionCategory.Name)
		})
	}
}

func Test_GetDiscussionComments(t *testing.T) {
	// Verify tool definition and schema
	toolDef, _ := GetDiscussionComments(nil, translations.NullTranslationHelper)
	assert.Equal(t, "get_discussion_comments", toolDef.Name)
	assert.NotEmpty(t, toolDef.Description)
	assert.Contains(t, toolDef.InputSchema.Properties, "owner")
	assert.Contains(t, toolDef.InputSchema.Properties, "repo")
	assert.Contains(t, toolDef.InputSchema.Properties, "discussionNumber")
	assert.Contains(t, toolDef.InputSchema.Properties, "perPage")
	assert.Contains(t, toolDef.InputSchema.Properties, "after")
	assert.ElementsMatch(t, toolDef.InputSchema.Required, []string{"owner", "repo", "discussionNumber"})

	q := "query($after:String$discussionNumber:Int!$first:Int!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussion(number: $discussionNumber){comments(first: $first, after: $after){nodes{body},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}}"
	mockResponse := githubv4mock.DataResponse(map[string]any{
		"repository": map[string]any{
			"discussion": map[string]any{
				"comments": map[string]any{
					"nodes": []map[string]any{
						{"body": "This is the first comment"},
						{"body": "This is the second comment"},
					},
					"pageInfo": map[string]any{
						"hasNextPage":     true,
						"hasPreviousPage": false,
						"startCursor":     "Y3Vyc29yOjE=",
						"endCursor":       "Y3Vyc29yOjI=",
					},
					"totalCount": 5,
				},
			},
		},
	})

	tests := []struct {
		name      string
		reqParams map[string]interface{}
		vars      map[string]interface{}
	}{
		{
			name: "default page",
			reqParams: map[string]interface{}{
				"owner":            "owner",
				"repo":             "repo",
				"discussionNumber": int32(1),
			},
			vars: map[string]interface{}{
				"owner":            "owner",
				"repo":             "repo",
				"discussionNumber": float64(1),
				"first":            float64(30),
				"after":            (*string)(nil),
			},
		},
		{
			name: "perPage and after",
			reqParams: map[string]interface{}{
				"owner":            "owner",
				"repo":             "repo",
				"discussionNumber": int32(1),
				"perPage":          float64(2),
				"after":            "Y3Vyc29yOjA=",
			},
			vars: map[string]interface{}{
				"owner":            "owner",
				"repo":             "repo",
				"discussionNumber": float64(1),
				"first":            float64(2),
				"after":            "Y3Vyc29yOjA=",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			matcher := githubv4mock.NewQueryMatcher(q, tc.vars, mockResponse)
			httpClient := githubv4mock.NewMockedHTTPClient(matcher)
			gqlClient := githubv4.NewClient(httpClient)
			_, handler := GetDiscussionComments(stubGetGQLClientFn(gqlClient), translations.NullTranslationHelper)

			result, err := handler(context.Background(), createMCPRequest(tc.reqParams))
			require.NoError(t, err)

			textContent := getTextResult(t, result)
			require.False(t, result.IsError, textContent.Text)

			var out discussionsPageResult
			require.NoError(t, json.Unmarshal([]byte(textContent.Text), &out))
			assert.Len(t, out.Comments, 2)
			expectedBodies := []string{"This is the first comment", "This is the second comment"}
			for i, comment := range out.Comments {
				assert.Equal(t, expectedBodies[i], *comment.Body)
			}
			assert.Equal(t, 5, out.TotalCount)
			assert.True(t, out.PageInfo.HasNextPage)
			assert.False(t, out.PageInfo.HasPreviousPage)
			assert.Equal(t, "Y3Vyc29yOjE=", out.PageInfo.StartCursor)
			assert.Equal(t, "Y3Vyc29yOjI=", out.PageInfo.EndCursor)
		})
	}
}

func Test_ListDiscussionCategories(t *testing.T) {
	q := "query($first:Int!$owner:String!$repo:String!){repository(owner: $owner, name: $repo){discussionCategories(first: $first){nodes{id,name},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor},totalCount}}}"
	vars := map[string]interface{}{
		"owner": "owner",
		"repo":  "repo",
		"first": float64(25),
	}
	mockResp := githubv4mock.DataResponse(map[string]any{
		"repository": map[string]any{
			"discussionCategories": map[string]any{
				"nodes": []map[string]any{
					{"id": "123", "name": "CategoryOne"},
					{"id": "456", "name": "CategoryTwo"},
				},
				"pageInfo": map[string]any{
					"hasNextPage":     false,
					"hasPreviousPage": false,
					"startCursor":     "Y3Vyc29yOjE=",
					"endCursor":       "Y3Vyc29yOjI=",
				},
				"totalCount": 2,
			},
		},
	})
	matcher := githubv4mock.NewQueryMatcher(q, vars, mockResp)
	httpClient := githubv4mock.NewMockedHTTPClient(matcher)
	gqlClient := githubv4.NewClient(httpClient)

	tool, handler := ListDiscussionCategories(stubGetGQLClientFn(gqlClient), translations.NullTranslationHelper)
	assert.Equal(t, "list_discussion_categories", tool.Name)
	assert.NotEmpty(t, tool.Description)
	assert.Contains(t, tool.InputSchema.Properties, "owner")
	assert.Contains(t, tool.InputSchema.Properties, "repo")
	for _, removed := range []string{"first", "last", "after", "before"} {
		assert.NotContains(t, tool.InputSchema.Properties, removed)
	}
	assert.ElementsMatch(t, tool.InputSchema.Required, []string{"owner", "repo"})

	request := createMCPRequest(map[string]interface{}{"owner": "owner", "repo": "repo"})
	result, err := handler(context.Background(), request)
	require.NoError(t, err)

	text := getTextResult(t, result).Text
	require.False(t, result.IsError, text)
	var out discussionsPageResult
	require.NoError(t, json.Unmarshal([]byte(text), &out))
	assert.Len(t, out.Categories, 2)
	assert.Equal(t, "123", out.Categories[0]["id"])
	assert.Equal(t, "CategoryOne", out.Categories[0]["name"])
	assert.Equal(t, "456", out.Categories[1]["id"])
	assert.Equal(t, "CategoryTwo", out.Categories[1]["name"])
	assert.Equal(t, 2, out.TotalCount)
	assert.False(t, out.PageInfo.HasNextPage)
	assert.Equal(t, "Y3Vyc29yOjI=", out.PageInfo.EndCursor)
}
