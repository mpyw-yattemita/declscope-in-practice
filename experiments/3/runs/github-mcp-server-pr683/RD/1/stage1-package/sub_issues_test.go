package github

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/github/github-mcp-server/internal/toolsnaps"
	"github.com/github/github-mcp-server/pkg/translations"
	"github.com/google/go-github/v73/github"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/migueleliasweb/go-github-mock/src/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	mockSubIssue = &github.SubIssue{
		ID:      github.Ptr(int64(123)),
		Number:  github.Ptr(43),
		Title:   github.Ptr("Sub-issue"),
		State:   github.Ptr("open"),
		HTMLURL: github.Ptr("https://github.com/owner/repo/issues/43"),
	}
	mockSubIssueParent = &github.Issue{
		ID:      github.Ptr(int64(100)),
		Number:  github.Ptr(42),
		Title:   github.Ptr("Parent issue"),
		State:   github.Ptr("open"),
		HTMLURL: github.Ptr("https://github.com/owner/repo/issues/42"),
	}
)

// subIssueToolCase is one call of a sub-issue tool. Either wantErr is set, and
// the call must return an error result containing it, or want is set, and the
// call must return it as JSON.
type subIssueToolCase struct {
	name         string
	mockedClient *http.Client
	args         map[string]any
	want         any
	wantErr      string
}

// testSubIssueToolCases runs each case against the tool that newTool builds.
func testSubIssueToolCases(t *testing.T, newTool func(GetClientFn, translations.TranslationHelperFunc) (mcp.Tool, server.ToolHandlerFunc), cases []subIssueToolCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, handler := newTool(stubGetClientFn(github.NewClient(tc.mockedClient)), translations.NullTranslationHelper)

			result, err := handler(context.Background(), createMCPRequest(tc.args))
			require.NoError(t, err)

			if tc.wantErr != "" {
				assert.Contains(t, getErrorResult(t, result).Text, tc.wantErr)
				return
			}

			require.False(t, result.IsError, "unexpected error result: %v", result.Content)
			wantJSON, err := json.Marshal(tc.want)
			require.NoError(t, err)
			assert.JSONEq(t, string(wantJSON), getTextResult(t, result).Text)
		})
	}
}

func Test_AddSubIssue(t *testing.T) {
	tool, _ := AddSubIssue(stubGetClientFn(github.NewClient(nil)), translations.NullTranslationHelper)
	require.NoError(t, toolsnaps.Test(tool.Name, tool))

	assert.Equal(t, "add_sub_issue", tool.Name)
	assert.False(t, *tool.Annotations.ReadOnlyHint)
	assert.ElementsMatch(t, tool.InputSchema.Required, []string{"owner", "repo", "issue_number", "sub_issue_id"})

	args := map[string]any{
		"owner":        "owner",
		"repo":         "repo",
		"issue_number": float64(42),
		"sub_issue_id": float64(123),
	}

	testSubIssueToolCases(t, AddSubIssue, []subIssueToolCase{
		{
			name: "adds the sub-issue",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PostReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					expect(t, expectations{
						path:        "/repos/owner/repo/issues/42/sub_issues",
						requestBody: map[string]any{"sub_issue_id": float64(123)},
					}).andThen(mockResponse(t, http.StatusCreated, mockSubIssue)),
				),
			),
			args: args,
			want: mockSubIssue,
		},
		{
			name: "sends replace_parent",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PostReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					expectRequestBody(t, map[string]any{
						"sub_issue_id":   float64(123),
						"replace_parent": true,
					}).andThen(mockResponse(t, http.StatusCreated, mockSubIssue)),
				),
			),
			args: map[string]any{
				"owner":          "owner",
				"repo":           "repo",
				"issue_number":   float64(42),
				"sub_issue_id":   float64(123),
				"replace_parent": true,
			},
			want: mockSubIssue,
		},
		{
			name:    "missing sub_issue_id",
			args:    map[string]any{"owner": "owner", "repo": "repo", "issue_number": float64(42)},
			wantErr: "missing required parameter: sub_issue_id",
		},
		{
			name: "API error",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PostReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusUnprocessableEntity, `{"message": "Validation Failed"}`),
				),
			),
			args:    args,
			wantErr: "failed to add sub-issue",
		},
		{
			name: "unexpected status",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PostReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusOK, mockSubIssue),
				),
			),
			args:    args,
			wantErr: "failed to add sub-issue",
		},
	})
}

func Test_ListSubIssues(t *testing.T) {
	tool, _ := ListSubIssues(stubGetClientFn(github.NewClient(nil)), translations.NullTranslationHelper)
	require.NoError(t, toolsnaps.Test(tool.Name, tool))

	assert.Equal(t, "list_sub_issues", tool.Name)
	assert.True(t, *tool.Annotations.ReadOnlyHint)
	assert.ElementsMatch(t, tool.InputSchema.Required, []string{"owner", "repo", "issue_number"})

	args := map[string]any{
		"owner":        "owner",
		"repo":         "repo",
		"issue_number": float64(42),
	}
	subIssues := []*github.SubIssue{mockSubIssue}

	testSubIssueToolCases(t, ListSubIssues, []subIssueToolCase{
		{
			name: "lists with default pagination",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.GetReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					expect(t, expectations{
						path:        "/repos/owner/repo/issues/42/sub_issues",
						queryParams: map[string]string{"page": "1", "per_page": "30"},
					}).andThen(mockResponse(t, http.StatusOK, subIssues)),
				),
			),
			args: args,
			want: subIssues,
		},
		{
			name: "lists with given pagination",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.GetReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					expectQueryParams(t, map[string]string{"page": "2", "per_page": "10"}).
						andThen(mockResponse(t, http.StatusOK, subIssues)),
				),
			),
			args: map[string]any{
				"owner":        "owner",
				"repo":         "repo",
				"issue_number": float64(42),
				"page":         float64(2),
				"per_page":     float64(10),
			},
			want: subIssues,
		},
		{
			name:    "missing issue_number",
			args:    map[string]any{"owner": "owner", "repo": "repo"},
			wantErr: "missing required parameter: issue_number",
		},
		{
			name: "API error",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.GetReposIssuesSubIssuesByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusNotFound, `{"message": "Not Found"}`),
				),
			),
			args:    args,
			wantErr: "failed to list sub-issues",
		},
	})
}

func Test_RemoveSubIssue(t *testing.T) {
	tool, _ := RemoveSubIssue(stubGetClientFn(github.NewClient(nil)), translations.NullTranslationHelper)
	require.NoError(t, toolsnaps.Test(tool.Name, tool))

	assert.Equal(t, "remove_sub_issue", tool.Name)
	assert.False(t, *tool.Annotations.ReadOnlyHint)
	assert.ElementsMatch(t, tool.InputSchema.Required, []string{"owner", "repo", "issue_number", "sub_issue_id"})

	args := map[string]any{
		"owner":        "owner",
		"repo":         "repo",
		"issue_number": float64(42),
		"sub_issue_id": float64(123),
	}

	testSubIssueToolCases(t, RemoveSubIssue, []subIssueToolCase{
		{
			name: "removes the sub-issue",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.DeleteReposIssuesSubIssueByOwnerByRepoByIssueNumber,
					expect(t, expectations{
						path:        "/repos/owner/repo/issues/42/sub_issue",
						requestBody: map[string]any{"sub_issue_id": float64(123)},
					}).andThen(mockResponse(t, http.StatusOK, mockSubIssueParent)),
				),
			),
			args: args,
			want: mockSubIssueParent,
		},
		{
			name:    "missing sub_issue_id",
			args:    map[string]any{"owner": "owner", "repo": "repo", "issue_number": float64(42)},
			wantErr: "missing required parameter: sub_issue_id",
		},
		{
			name: "API error",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.DeleteReposIssuesSubIssueByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusNotFound, `{"message": "Not Found"}`),
				),
			),
			args:    args,
			wantErr: "failed to remove sub-issue",
		},
		{
			name: "unexpected status",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.DeleteReposIssuesSubIssueByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusCreated, mockSubIssueParent),
				),
			),
			args:    args,
			wantErr: "failed to remove sub-issue",
		},
	})
}

func Test_ReprioritizeSubIssue(t *testing.T) {
	tool, _ := ReprioritizeSubIssue(stubGetClientFn(github.NewClient(nil)), translations.NullTranslationHelper)
	require.NoError(t, toolsnaps.Test(tool.Name, tool))

	assert.Equal(t, "reprioritize_sub_issue", tool.Name)
	assert.False(t, *tool.Annotations.ReadOnlyHint)
	assert.ElementsMatch(t, tool.InputSchema.Required, []string{"owner", "repo", "issue_number", "sub_issue_id"})

	afterArgs := map[string]any{
		"owner":        "owner",
		"repo":         "repo",
		"issue_number": float64(42),
		"sub_issue_id": float64(123),
		"after_id":     float64(456),
	}

	testSubIssueToolCases(t, ReprioritizeSubIssue, []subIssueToolCase{
		{
			name: "places the sub-issue after another",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PatchReposIssuesSubIssuesPriorityByOwnerByRepoByIssueNumber,
					expect(t, expectations{
						path:        "/repos/owner/repo/issues/42/sub_issues/priority",
						requestBody: map[string]any{"sub_issue_id": float64(123), "after_id": float64(456)},
					}).andThen(mockResponse(t, http.StatusOK, mockSubIssue)),
				),
			),
			args: afterArgs,
			want: mockSubIssue,
		},
		{
			name: "places the sub-issue before another",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PatchReposIssuesSubIssuesPriorityByOwnerByRepoByIssueNumber,
					expectRequestBody(t, map[string]any{"sub_issue_id": float64(123), "before_id": float64(789)}).
						andThen(mockResponse(t, http.StatusOK, mockSubIssue)),
				),
			),
			args: map[string]any{
				"owner":        "owner",
				"repo":         "repo",
				"issue_number": float64(42),
				"sub_issue_id": float64(123),
				"before_id":    float64(789),
			},
			want: mockSubIssue,
		},
		{
			name: "neither after_id nor before_id",
			args: map[string]any{
				"owner":        "owner",
				"repo":         "repo",
				"issue_number": float64(42),
				"sub_issue_id": float64(123),
			},
			wantErr: "either after_id or before_id must be specified",
		},
		{
			name: "both after_id and before_id",
			args: map[string]any{
				"owner":        "owner",
				"repo":         "repo",
				"issue_number": float64(42),
				"sub_issue_id": float64(123),
				"after_id":     float64(456),
				"before_id":    float64(789),
			},
			wantErr: "only one of after_id or before_id should be specified, not both",
		},
		{
			name:    "missing sub_issue_id",
			args:    map[string]any{"owner": "owner", "repo": "repo", "issue_number": float64(42), "after_id": float64(456)},
			wantErr: "missing required parameter: sub_issue_id",
		},
		{
			name: "API error",
			mockedClient: mock.NewMockedHTTPClient(
				mock.WithRequestMatchHandler(
					mock.PatchReposIssuesSubIssuesPriorityByOwnerByRepoByIssueNumber,
					mockResponse(t, http.StatusUnprocessableEntity, `{"message": "Validation Failed"}`),
				),
			),
			args:    afterArgs,
			wantErr: "failed to reprioritize sub-issue",
		},
	})
}
