package bitbucket

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hieubm/version-control-hub-mcp/internal/mcp"
)

type Provider struct {
	client *Client
}

func NewProvider(client *Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) RegisterTools(server *mcp.Server) {
	server.RegisterTool(mcp.Tool{
		Name:        "bb_ls_workspaces",
		Description: "Lists available Bitbucket workspaces. Use to discover which workspaces are accessible.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"query": {Type: "string", Description: "Optional search query to filter workspaces by name"},
			},
		},
	}, p.listWorkspaces)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_get_workspace",
		Description: "Gets detailed information about a specific Bitbucket workspace.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "The workspace slug identifier"},
			},
			Required: []string{"workspaceSlug"},
		},
	}, p.getWorkspace)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_ls_repos",
		Description: "Lists repositories in a Bitbucket workspace. Can filter by project key, name query, or role.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug (uses default if not provided)"},
				"projectKey":    {Type: "string", Description: "Filter by project key"},
				"query":         {Type: "string", Description: "Search query to filter by name"},
				"role":          {Type: "string", Description: "Filter by role (admin, contributor, member, owner)"},
			},
		},
	}, p.listRepos)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_get_repo",
		Description: "Gets detailed information about a specific repository including main branch, language, and size.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
			},
			Required: []string{"workspaceSlug", "repoSlug"},
		},
	}, p.getRepo)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_ls_prs",
		Description: "Lists pull requests in a repository. Can filter by state (OPEN, MERGED, DECLINED, SUPERSEDED).",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"state":         {Type: "string", Description: "PR state filter", Enum: []string{"OPEN", "MERGED", "DECLINED", "SUPERSEDED"}},
			},
			Required: []string{"workspaceSlug", "repoSlug"},
		},
	}, p.listPRs)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_get_pr",
		Description: "Gets full details of a pull request including description, reviewers, diff stats, and diff content.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"prId":          {Type: "string", Description: "Pull request ID"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "prId"},
		},
	}, p.getPR)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_ls_pr_comments",
		Description: "Lists all comments on a pull request, including inline code comments.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"prId":          {Type: "string", Description: "Pull request ID"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "prId"},
		},
	}, p.listPRComments)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_add_pr_comment",
		Description: "Adds a comment to a pull request. Supports both general and inline code comments.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"prId":          {Type: "string", Description: "Pull request ID"},
				"content":       {Type: "string", Description: "Comment content in markdown"},
				"filePath":      {Type: "string", Description: "File path for inline comment (optional)"},
				"line":          {Type: "string", Description: "Line number for inline comment (optional)"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "prId", "content"},
		},
	}, p.addPRComment)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_create_pr",
		Description: "Creates a new pull request from source branch to target branch.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"title":         {Type: "string", Description: "PR title"},
				"sourceBranch":  {Type: "string", Description: "Source branch name"},
				"targetBranch":  {Type: "string", Description: "Target branch name (defaults to main)"},
				"description":   {Type: "string", Description: "PR description in markdown"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "title", "sourceBranch"},
		},
	}, p.createPR)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_list_branches",
		Description: "Lists branches in a repository. Can filter and sort.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"query":         {Type: "string", Description: "Filter branches by name"},
				"sort":          {Type: "string", Description: "Sort field (e.g. -target.date for newest first)"},
			},
			Required: []string{"workspaceSlug", "repoSlug"},
		},
	}, p.listBranches)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_create_branch",
		Description: "Creates a new branch from a source branch or commit hash.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug":        {Type: "string", Description: "Workspace slug"},
				"repoSlug":             {Type: "string", Description: "Repository slug"},
				"newBranchName":        {Type: "string", Description: "Name for the new branch"},
				"sourceBranchOrCommit": {Type: "string", Description: "Source branch name or commit hash (defaults to main)"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "newBranchName"},
		},
	}, p.createBranch)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_get_commit_history",
		Description: "Gets commit history for a repository, optionally filtered by revision/branch and file path.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"revision":      {Type: "string", Description: "Branch or commit to get history from"},
				"path":          {Type: "string", Description: "Filter commits by file path"},
			},
			Required: []string{"workspaceSlug", "repoSlug"},
		},
	}, p.getCommitHistory)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_get_file",
		Description: "Gets the content of a specific file from the repository at a given revision.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"filePath":      {Type: "string", Description: "Path to the file"},
				"revision":      {Type: "string", Description: "Branch, tag, or commit hash (defaults to main)"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "filePath"},
		},
	}, p.getFile)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_diff_branches",
		Description: "Shows the diff between two branches, useful for comparing feature branches against main.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"sourceBranch":  {Type: "string", Description: "Source branch"},
				"targetBranch":  {Type: "string", Description: "Target branch"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "sourceBranch", "targetBranch"},
		},
	}, p.diffBranches)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_diff_commits",
		Description: "Shows the diff between two commits.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"repoSlug":      {Type: "string", Description: "Repository slug"},
				"sourceCommit":  {Type: "string", Description: "Source commit hash"},
				"targetCommit":  {Type: "string", Description: "Target commit hash"},
			},
			Required: []string{"workspaceSlug", "repoSlug", "sourceCommit", "targetCommit"},
		},
	}, p.diffCommits)

	server.RegisterTool(mcp.Tool{
		Name:        "bb_search",
		Description: "Searches for code in a Bitbucket workspace. Returns matching files and code snippets.",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"workspaceSlug": {Type: "string", Description: "Workspace slug"},
				"query":         {Type: "string", Description: "Search query string"},
			},
			Required: []string{"workspaceSlug", "query"},
		},
	}, p.search)
}

// Helper to get string arg with fallback
func strArg(args map[string]any, key string, fallback string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func (p *Provider) resolveWorkspace(args map[string]any) string {
	return strArg(args, "workspaceSlug", p.client.DefaultWorkspace())
}

// Tool handlers

func (p *Provider) listWorkspaces(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	query := strArg(args, "query", "")
	result, err := p.client.ListWorkspaces(ctx, query)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Bitbucket Workspaces (%d found)\n\n", len(result.Values)))
	for _, w := range result.Values {
		sb.WriteString(fmt.Sprintf("## %s\n", w.Name))
		sb.WriteString(fmt.Sprintf("- **Slug**: `%s`\n", w.Slug))
		sb.WriteString(fmt.Sprintf("- **UUID**: `%s`\n", w.UUID))
		if w.Links.HTML != nil {
			sb.WriteString(fmt.Sprintf("- **URL**: %s\n", w.Links.HTML.Href))
		}
		sb.WriteString("\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) getWorkspace(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	slug := strArg(args, "workspaceSlug", "")
	if slug == "" {
		return mcp.ErrorContent("workspaceSlug is required"), nil
	}
	w, err := p.client.GetWorkspace(ctx, slug)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Workspace: %s\n\n", w.Name))
	sb.WriteString(fmt.Sprintf("- **Slug**: `%s`\n", w.Slug))
	sb.WriteString(fmt.Sprintf("- **UUID**: `%s`\n", w.UUID))
	sb.WriteString(fmt.Sprintf("- **Type**: %s\n", w.Type))
	sb.WriteString(fmt.Sprintf("- **Created**: %s\n", w.CreatedOn.Format("2006-01-02")))
	if w.Links.HTML != nil {
		sb.WriteString(fmt.Sprintf("- **URL**: %s\n", w.Links.HTML.Href))
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) listRepos(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := p.resolveWorkspace(args)
	if workspace == "" {
		return mcp.ErrorContent("workspaceSlug is required (or set BITBUCKET_DEFAULT_WORKSPACE)"), nil
	}
	projectKey := strArg(args, "projectKey", "")
	query := strArg(args, "query", "")
	role := strArg(args, "role", "")

	result, err := p.client.ListRepositories(ctx, workspace, projectKey, query, role)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Repositories in %s (%d found)\n\n", workspace, len(result.Values)))
	for _, r := range result.Values {
		sb.WriteString(fmt.Sprintf("## %s\n", r.FullName))
		if r.Description != "" {
			sb.WriteString(fmt.Sprintf("%s\n", r.Description))
		}
		sb.WriteString(fmt.Sprintf("- **Language**: %s\n", r.Language))
		sb.WriteString(fmt.Sprintf("- **Private**: %v\n", r.IsPrivate))
		if r.MainBranch != nil {
			sb.WriteString(fmt.Sprintf("- **Main Branch**: `%s`\n", r.MainBranch.Name))
		}
		sb.WriteString(fmt.Sprintf("- **Updated**: %s\n", r.UpdatedOn.Format("2006-01-02")))
		sb.WriteString("\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) getRepo(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	if workspace == "" || repo == "" {
		return mcp.ErrorContent("workspaceSlug and repoSlug are required"), nil
	}

	r, err := p.client.GetRepository(ctx, workspace, repo)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Repository: %s\n\n", r.FullName))
	if r.Description != "" {
		sb.WriteString(fmt.Sprintf("%s\n\n", r.Description))
	}
	sb.WriteString(fmt.Sprintf("- **Slug**: `%s`\n", r.Slug))
	sb.WriteString(fmt.Sprintf("- **Language**: %s\n", r.Language))
	sb.WriteString(fmt.Sprintf("- **Private**: %v\n", r.IsPrivate))
	sb.WriteString(fmt.Sprintf("- **Size**: %d bytes\n", r.Size))
	if r.MainBranch != nil {
		sb.WriteString(fmt.Sprintf("- **Main Branch**: `%s`\n", r.MainBranch.Name))
	}
	if r.Project != nil {
		sb.WriteString(fmt.Sprintf("- **Project**: %s (`%s`)\n", r.Project.Name, r.Project.Key))
	}
	sb.WriteString(fmt.Sprintf("- **Created**: %s\n", r.CreatedOn.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("- **Updated**: %s\n", r.UpdatedOn.Format("2006-01-02")))
	if r.Links.HTML != nil {
		sb.WriteString(fmt.Sprintf("- **URL**: %s\n", r.Links.HTML.Href))
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) listPRs(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	state := strArg(args, "state", "")

	result, err := p.client.ListPullRequests(ctx, workspace, repo, state)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Pull Requests in %s/%s (%d found)\n\n", workspace, repo, len(result.Values)))
	for _, pr := range result.Values {
		sb.WriteString(fmt.Sprintf("## #%d: %s\n", pr.ID, pr.Title))
		sb.WriteString(fmt.Sprintf("- **State**: %s\n", pr.State))
		sb.WriteString(fmt.Sprintf("- **Author**: %s\n", pr.Author.DisplayName))
		sb.WriteString(fmt.Sprintf("- **Branch**: `%s` -> `%s`\n", pr.Source.Branch.Name, pr.Destination.Branch.Name))
		sb.WriteString(fmt.Sprintf("- **Created**: %s\n", pr.CreatedOn.Format("2006-01-02 15:04")))
		sb.WriteString(fmt.Sprintf("- **Comments**: %d | **Tasks**: %d\n", pr.CommentCount, pr.TaskCount))
		sb.WriteString("\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) getPR(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	prIDStr := strArg(args, "prId", "")
	prID, err := strconv.Atoi(prIDStr)
	if err != nil {
		return mcp.ErrorContent("prId must be a valid number"), nil
	}

	pr, err := p.client.GetPullRequest(ctx, workspace, repo, prID)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# PR #%d: %s\n\n", pr.ID, pr.Title))
	sb.WriteString(fmt.Sprintf("- **State**: %s\n", pr.State))
	sb.WriteString(fmt.Sprintf("- **Author**: %s\n", pr.Author.DisplayName))
	sb.WriteString(fmt.Sprintf("- **Branch**: `%s` -> `%s`\n", pr.Source.Branch.Name, pr.Destination.Branch.Name))
	sb.WriteString(fmt.Sprintf("- **Created**: %s\n", pr.CreatedOn.Format("2006-01-02 15:04")))
	sb.WriteString(fmt.Sprintf("- **Updated**: %s\n", pr.UpdatedOn.Format("2006-01-02 15:04")))
	sb.WriteString(fmt.Sprintf("- **Comments**: %d | **Tasks**: %d\n", pr.CommentCount, pr.TaskCount))

	if len(pr.Reviewers) > 0 {
		sb.WriteString("\n### Reviewers\n")
		for _, r := range pr.Reviewers {
			sb.WriteString(fmt.Sprintf("- %s\n", r.DisplayName))
		}
	}

	if len(pr.Participants) > 0 {
		sb.WriteString("\n### Participants\n")
		for _, p := range pr.Participants {
			approved := ""
			if p.Approved {
				approved = " (approved)"
			}
			sb.WriteString(fmt.Sprintf("- %s [%s]%s\n", p.User.DisplayName, p.Role, approved))
		}
	}

	if pr.Description != "" {
		sb.WriteString("\n### Description\n")
		sb.WriteString(pr.Description + "\n")
	}

	// Get diff stats
	diffStat, err := p.client.GetPullRequestDiffStat(ctx, workspace, repo, prID)
	if err == nil && diffStat != nil {
		sb.WriteString("\n### File Changes\n")
		for _, ds := range diffStat.Values {
			fileName := ""
			if ds.New != nil {
				fileName = ds.New.Path
			} else if ds.Old != nil {
				fileName = ds.Old.Path
			}
			sb.WriteString(fmt.Sprintf("- `%s` (%s) +%d -%d\n", fileName, ds.Status, ds.LinesAdded, ds.LinesRemoved))
		}
	}

	// Get diff content
	diff, err := p.client.GetPullRequestDiff(ctx, workspace, repo, prID)
	if err == nil && diff != "" {
		sb.WriteString("\n### Diff\n")
		sb.WriteString("```diff\n")
		// Truncate very large diffs
		if len(diff) > 50000 {
			sb.WriteString(diff[:50000])
			sb.WriteString("\n... (diff truncated, too large)\n")
		} else {
			sb.WriteString(diff)
		}
		sb.WriteString("```\n")
	}

	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) listPRComments(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	prIDStr := strArg(args, "prId", "")
	prID, err := strconv.Atoi(prIDStr)
	if err != nil {
		return mcp.ErrorContent("prId must be a valid number"), nil
	}

	result, err := p.client.ListPRComments(ctx, workspace, repo, prID)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Comments on PR #%s (%d comments)\n\n", prIDStr, len(result.Values)))
	for _, c := range result.Values {
		sb.WriteString(fmt.Sprintf("### Comment #%d by %s\n", c.ID, c.User.DisplayName))
		sb.WriteString(fmt.Sprintf("*%s*\n\n", c.CreatedOn.Format("2006-01-02 15:04")))
		if c.Inline != nil {
			sb.WriteString(fmt.Sprintf("> Inline on `%s`", c.Inline.Path))
			if c.Inline.To != nil {
				sb.WriteString(fmt.Sprintf(" line %d", *c.Inline.To))
			}
			sb.WriteString("\n\n")
		}
		sb.WriteString(c.Content.Raw + "\n\n---\n\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) addPRComment(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	prIDStr := strArg(args, "prId", "")
	content := strArg(args, "content", "")
	prID, err := strconv.Atoi(prIDStr)
	if err != nil {
		return mcp.ErrorContent("prId must be a valid number"), nil
	}

	var inline *Inline
	filePath := strArg(args, "filePath", "")
	lineStr := strArg(args, "line", "")
	if filePath != "" {
		inline = &Inline{Path: filePath}
		if lineStr != "" {
			line, err := strconv.Atoi(lineStr)
			if err == nil {
				inline.To = &line
			}
		}
	}

	comment, err := p.client.AddPRComment(ctx, workspace, repo, prID, content, inline)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	return mcp.CallToolResult{Content: mcp.TextContent(fmt.Sprintf("Comment #%d added successfully to PR #%d", comment.ID, prID))}, nil
}

func (p *Provider) createPR(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	title := strArg(args, "title", "")
	sourceBranch := strArg(args, "sourceBranch", "")
	targetBranch := strArg(args, "targetBranch", "")
	description := strArg(args, "description", "")

	pr, err := p.client.CreatePullRequest(ctx, workspace, repo, title, sourceBranch, targetBranch, description)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# PR #%d Created Successfully\n\n", pr.ID))
	sb.WriteString(fmt.Sprintf("- **Title**: %s\n", pr.Title))
	sb.WriteString(fmt.Sprintf("- **Branch**: `%s` -> `%s`\n", pr.Source.Branch.Name, pr.Destination.Branch.Name))
	sb.WriteString(fmt.Sprintf("- **State**: %s\n", pr.State))
	if pr.Links.HTML != nil {
		sb.WriteString(fmt.Sprintf("- **URL**: %s\n", pr.Links.HTML.Href))
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) listBranches(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	query := strArg(args, "query", "")
	sort := strArg(args, "sort", "")

	result, err := p.client.ListBranches(ctx, workspace, repo, query, sort)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Branches in %s/%s (%d found)\n\n", workspace, repo, len(result.Values)))
	for _, b := range result.Values {
		sb.WriteString(fmt.Sprintf("- `%s`", b.Name))
		if b.Target != nil {
			sb.WriteString(fmt.Sprintf(" (commit: `%s`", b.Target.Hash[:7]))
			if b.Target.Message != "" {
				firstLine := strings.SplitN(b.Target.Message, "\n", 2)[0]
				sb.WriteString(fmt.Sprintf(" - %s", firstLine))
			}
			sb.WriteString(")")
		}
		sb.WriteString("\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) createBranch(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	branchName := strArg(args, "newBranchName", "")
	source := strArg(args, "sourceBranchOrCommit", "main")

	branch, err := p.client.CreateBranch(ctx, workspace, repo, branchName, source)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	return mcp.CallToolResult{Content: mcp.TextContent(fmt.Sprintf("Branch `%s` created successfully", branch.Name))}, nil
}

func (p *Provider) getCommitHistory(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	revision := strArg(args, "revision", "")
	path := strArg(args, "path", "")

	result, err := p.client.GetCommitHistory(ctx, workspace, repo, revision, path)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Commit History for %s/%s (%d commits)\n\n", workspace, repo, len(result.Values)))
	for _, c := range result.Values {
		hash := c.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		sb.WriteString(fmt.Sprintf("## `%s` %s\n", hash, strings.SplitN(c.Message, "\n", 2)[0]))
		if c.Author != nil {
			sb.WriteString(fmt.Sprintf("- **Author**: %s\n", c.Author.Raw))
		}
		sb.WriteString(fmt.Sprintf("- **Date**: %s\n\n", c.Date.Format("2006-01-02 15:04")))
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) getFile(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	filePath := strArg(args, "filePath", "")
	revision := strArg(args, "revision", "")

	content, err := p.client.GetFileContent(ctx, workspace, repo, filePath, revision)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# File: %s\n\n", filePath))
	sb.WriteString("```\n")
	sb.WriteString(content)
	sb.WriteString("\n```\n")
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) diffBranches(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	source := strArg(args, "sourceBranch", "")
	target := strArg(args, "targetBranch", "")

	diff, err := p.client.DiffBranches(ctx, workspace, repo, source, target)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Branch Diff: `%s` vs `%s`\n\n", source, target))
	sb.WriteString("```diff\n")
	if len(diff) > 50000 {
		sb.WriteString(diff[:50000])
		sb.WriteString("\n... (diff truncated)\n")
	} else {
		sb.WriteString(diff)
	}
	sb.WriteString("```\n")
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) diffCommits(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	repo := strArg(args, "repoSlug", "")
	source := strArg(args, "sourceCommit", "")
	target := strArg(args, "targetCommit", "")

	diff, err := p.client.DiffCommits(ctx, workspace, repo, source, target)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Commit Diff: `%s` vs `%s`\n\n", source, target))
	sb.WriteString("```diff\n")
	if len(diff) > 50000 {
		sb.WriteString(diff[:50000])
		sb.WriteString("\n... (diff truncated)\n")
	} else {
		sb.WriteString(diff)
	}
	sb.WriteString("```\n")
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}

func (p *Provider) search(ctx context.Context, args map[string]any) (mcp.CallToolResult, error) {
	workspace := strArg(args, "workspaceSlug", "")
	query := strArg(args, "query", "")

	result, err := p.client.SearchCode(ctx, workspace, query)
	if err != nil {
		return mcp.ErrorContent(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Search Results for \"%s\" (%d matches)\n\n", query, result.Size))
	for _, match := range result.SearchMatches {
		if match.File != nil {
			sb.WriteString(fmt.Sprintf("## %s\n", match.File.Path))
		}
		for _, cm := range match.ContentMatch {
			for _, line := range cm.Lines {
				var lineText strings.Builder
				for _, seg := range line.Segments {
					if seg.Match {
						lineText.WriteString("**" + seg.Text + "**")
					} else {
						lineText.WriteString(seg.Text)
					}
				}
				sb.WriteString(fmt.Sprintf("  Line %d: %s\n", line.Line, lineText.String()))
			}
		}
		sb.WriteString("\n")
	}
	return mcp.CallToolResult{Content: mcp.TextContent(sb.String())}, nil
}
