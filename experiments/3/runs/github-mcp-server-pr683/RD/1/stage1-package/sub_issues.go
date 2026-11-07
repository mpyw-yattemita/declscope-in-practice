package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	ghErrors "github.com/github/github-mcp-server/pkg/errors"
	"github.com/github/github-mcp-server/pkg/translations"
	"github.com/google/go-github/v73/github"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// AddSubIssue creates a tool to add a sub-issue to a parent issue.
// https://docs.github.com/en/rest/issues/sub-issues#add-sub-issue
func AddSubIssue(getClient GetClientFn, t translations.TranslationHelperFunc) (tool mcp.Tool, handler server.ToolHandlerFunc) {
	return mcp.NewTool("add_sub_issue",
			mcp.WithDescription(t("TOOL_ADD_SUB_ISSUE_DESCRIPTION", "Add a sub-issue to a parent issue in a GitHub repository.")),
			mcp.WithToolAnnotation(mcp.ToolAnnotation{
				Title:        t("TOOL_ADD_SUB_ISSUE_USER_TITLE", "Add sub-issue"),
				ReadOnlyHint: ToBoolPtr(false),
			}),
			mcp.WithString("owner",
				mcp.Required(),
				mcp.Description("Repository owner"),
			),
			mcp.WithString("repo",
				mcp.Required(),
				mcp.Description("Repository name"),
			),
			mcp.WithNumber("issue_number",
				mcp.Required(),
				mcp.Description("The number of the parent issue"),
			),
			mcp.WithNumber("sub_issue_id",
				mcp.Required(),
				mcp.Description("The ID of the sub-issue to add. ID is not the same as issue number"),
			),
			mcp.WithBoolean("replace_parent",
				mcp.Description("When true, replaces the sub-issue's current parent issue"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			parent, err := requiredSubIssueParent(request)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			subIssueID, err := RequiredInt(request, "sub_issue_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			replaceParent, replaceParentSet, err := OptionalParamOK[bool](request, "replace_parent")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			subIssueRequest := github.SubIssueRequest{SubIssueID: int64(subIssueID)}
			if replaceParentSet {
				subIssueRequest.ReplaceParent = github.Ptr(replaceParent)
			}

			client, err := getClient(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get GitHub client: %w", err)
			}
			subIssue, resp, err := client.SubIssue.Add(ctx, parent.owner, parent.repo, parent.issueNumber, subIssueRequest)
			return subIssueResult(ctx, "failed to add sub-issue", http.StatusCreated, subIssue, resp, err), nil
		}
}

// ListSubIssues creates a tool to list the sub-issues of an issue.
// https://docs.github.com/en/rest/issues/sub-issues#list-sub-issues
func ListSubIssues(getClient GetClientFn, t translations.TranslationHelperFunc) (tool mcp.Tool, handler server.ToolHandlerFunc) {
	return mcp.NewTool("list_sub_issues",
			mcp.WithDescription(t("TOOL_LIST_SUB_ISSUES_DESCRIPTION", "List sub-issues for a specific issue in a GitHub repository.")),
			mcp.WithToolAnnotation(mcp.ToolAnnotation{
				Title:        t("TOOL_LIST_SUB_ISSUES_USER_TITLE", "List sub-issues"),
				ReadOnlyHint: ToBoolPtr(true),
			}),
			mcp.WithString("owner",
				mcp.Required(),
				mcp.Description("Repository owner"),
			),
			mcp.WithString("repo",
				mcp.Required(),
				mcp.Description("Repository name"),
			),
			mcp.WithNumber("issue_number",
				mcp.Required(),
				mcp.Description("Issue number"),
			),
			mcp.WithNumber("page",
				mcp.Description("Page number for pagination (default: 1)"),
			),
			mcp.WithNumber("per_page",
				mcp.Description("Number of results per page (max 100, default: 30)"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			parent, err := requiredSubIssueParent(request)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			page, err := OptionalIntParamWithDefault(request, "page", 1)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			perPage, err := OptionalIntParamWithDefault(request, "per_page", 30)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			opts := &github.IssueListOptions{
				ListOptions: github.ListOptions{
					Page:    page,
					PerPage: perPage,
				},
			}

			client, err := getClient(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get GitHub client: %w", err)
			}
			subIssues, resp, err := client.SubIssue.ListByIssue(ctx, parent.owner, parent.repo, parent.issueNumber, opts)
			return subIssueResult(ctx, "failed to list sub-issues", http.StatusOK, subIssues, resp, err), nil
		}
}

// RemoveSubIssue creates a tool to remove a sub-issue from a parent issue.
// https://docs.github.com/en/rest/issues/sub-issues#remove-sub-issue
func RemoveSubIssue(getClient GetClientFn, t translations.TranslationHelperFunc) (tool mcp.Tool, handler server.ToolHandlerFunc) {
	return mcp.NewTool("remove_sub_issue",
			mcp.WithDescription(t("TOOL_REMOVE_SUB_ISSUE_DESCRIPTION", "Remove a sub-issue from a parent issue in a GitHub repository.")),
			mcp.WithToolAnnotation(mcp.ToolAnnotation{
				Title:        t("TOOL_REMOVE_SUB_ISSUE_USER_TITLE", "Remove sub-issue"),
				ReadOnlyHint: ToBoolPtr(false),
			}),
			mcp.WithString("owner",
				mcp.Required(),
				mcp.Description("Repository owner"),
			),
			mcp.WithString("repo",
				mcp.Required(),
				mcp.Description("Repository name"),
			),
			mcp.WithNumber("issue_number",
				mcp.Required(),
				mcp.Description("The number of the parent issue"),
			),
			mcp.WithNumber("sub_issue_id",
				mcp.Required(),
				mcp.Description("The ID of the sub-issue to remove. ID is not the same as issue number"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			parent, err := requiredSubIssueParent(request)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			subIssueID, err := RequiredInt(request, "sub_issue_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			client, err := getClient(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get GitHub client: %w", err)
			}

			// client.SubIssue.Remove sends the request to ".../sub_issues" instead of
			// ".../sub_issue" (google/go-github#3613), so build the request here.
			path := fmt.Sprintf("repos/%s/%s/issues/%d/sub_issue",
				url.PathEscape(parent.owner), url.PathEscape(parent.repo), parent.issueNumber)
			req, err := client.NewRequest(http.MethodDelete, path, github.SubIssueRequest{SubIssueID: int64(subIssueID)})
			if err != nil {
				return mcp.NewToolResultErrorFromErr("failed to remove sub-issue", err), nil
			}
			parentIssue := new(github.Issue)
			resp, err := client.Do(ctx, req, parentIssue)
			return subIssueResult(ctx, "failed to remove sub-issue", http.StatusOK, parentIssue, resp, err), nil
		}
}

// ReprioritizeSubIssue creates a tool to move a sub-issue to another position
// in its parent issue's sub-issue list.
// https://docs.github.com/en/rest/issues/sub-issues#reprioritize-sub-issue
func ReprioritizeSubIssue(getClient GetClientFn, t translations.TranslationHelperFunc) (tool mcp.Tool, handler server.ToolHandlerFunc) {
	return mcp.NewTool("reprioritize_sub_issue",
			mcp.WithDescription(t("TOOL_REPRIORITIZE_SUB_ISSUE_DESCRIPTION", "Reprioritize a sub-issue to a different position in the parent issue's sub-issue list.")),
			mcp.WithToolAnnotation(mcp.ToolAnnotation{
				Title:        t("TOOL_REPRIORITIZE_SUB_ISSUE_USER_TITLE", "Reprioritize sub-issue"),
				ReadOnlyHint: ToBoolPtr(false),
			}),
			mcp.WithString("owner",
				mcp.Required(),
				mcp.Description("Repository owner"),
			),
			mcp.WithString("repo",
				mcp.Required(),
				mcp.Description("Repository name"),
			),
			mcp.WithNumber("issue_number",
				mcp.Required(),
				mcp.Description("The number of the parent issue"),
			),
			mcp.WithNumber("sub_issue_id",
				mcp.Required(),
				mcp.Description("The ID of the sub-issue to reprioritize. ID is not the same as issue number"),
			),
			mcp.WithNumber("after_id",
				mcp.Description("The ID of the sub-issue to be prioritized after (either after_id OR before_id should be specified)"),
			),
			mcp.WithNumber("before_id",
				mcp.Description("The ID of the sub-issue to be prioritized before (either after_id OR before_id should be specified)"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			parent, err := requiredSubIssueParent(request)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			subIssueID, err := RequiredInt(request, "sub_issue_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			afterID, err := OptionalIntParam(request, "after_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			beforeID, err := OptionalIntParam(request, "before_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			// An ID is never 0, so 0 means the parameter was not given.
			subIssueRequest := github.SubIssueRequest{SubIssueID: int64(subIssueID)}
			switch {
			case afterID == 0 && beforeID == 0:
				return mcp.NewToolResultError("either after_id or before_id must be specified"), nil
			case afterID != 0 && beforeID != 0:
				return mcp.NewToolResultError("only one of after_id or before_id should be specified, not both"), nil
			case afterID != 0:
				subIssueRequest.AfterID = github.Ptr(int64(afterID))
			default:
				subIssueRequest.BeforeID = github.Ptr(int64(beforeID))
			}

			client, err := getClient(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get GitHub client: %w", err)
			}
			subIssue, resp, err := client.SubIssue.Reprioritize(ctx, parent.owner, parent.repo, parent.issueNumber, subIssueRequest)
			return subIssueResult(ctx, "failed to reprioritize sub-issue", http.StatusOK, subIssue, resp, err), nil
		}
}

// subIssueParent identifies the parent issue that every sub-issue endpoint acts on.
type subIssueParent struct {
	owner       string
	repo        string
	issueNumber int64
}

// requiredSubIssueParent reads the "owner", "repo" and "issue_number" parameters.
func requiredSubIssueParent(request mcp.CallToolRequest) (subIssueParent, error) {
	owner, err := RequiredParam[string](request, "owner")
	if err != nil {
		return subIssueParent{}, err
	}
	repo, err := RequiredParam[string](request, "repo")
	if err != nil {
		return subIssueParent{}, err
	}
	issueNumber, err := RequiredInt(request, "issue_number")
	if err != nil {
		return subIssueParent{}, err
	}
	return subIssueParent{owner: owner, repo: repo, issueNumber: int64(issueNumber)}, nil
}

// subIssueResult turns the outcome of a sub-issue API call into a tool result:
// value as JSON on wantStatus, and an error result starting with failure otherwise.
func subIssueResult(ctx context.Context, failure string, wantStatus int, value any, resp *github.Response, err error) *mcp.CallToolResult {
	if err != nil {
		return ghErrors.NewGitHubAPIErrorResponse(ctx, failure, resp, err)
	}
	if resp.StatusCode != wantStatus {
		return mcp.NewToolResultError(fmt.Sprintf("%s: unexpected status %d", failure, resp.StatusCode))
	}
	return MarshalledTextResult(value)
}
