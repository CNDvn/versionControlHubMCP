package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "https://api.bitbucket.org/2.0"

type Client struct {
	httpClient       *http.Client
	username         string
	apiToken         string
	defaultWorkspace string
}

func NewClient(username, apiToken, defaultWorkspace string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		username:         username,
		apiToken:         apiToken,
		defaultWorkspace: defaultWorkspace,
	}
}

func (c *Client) DefaultWorkspace() string {
	return c.defaultWorkspace
}

func (c *Client) setAuth(req *http.Request) {
	req.SetBasicAuth(c.username, c.apiToken)
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	reqURL := baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	c.setAuth(req)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (c *Client) post(ctx context.Context, path string, payload any) ([]byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshaling payload: %w", err)
		}
		bodyReader = strings.NewReader(string(data))
	}

	reqURL := baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	c.setAuth(req)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (c *Client) getRaw(ctx context.Context, fullURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	c.setAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// API methods

func (c *Client) ListWorkspaces(ctx context.Context, query string) (*PaginatedResponse[Workspace], error) {
	path := "/workspaces?pagelen=25"
	if query != "" {
		path += "&q=name~\"" + url.QueryEscape(query) + "\""
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[Workspace]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetWorkspace(ctx context.Context, slug string) (*Workspace, error) {
	data, err := c.get(ctx, "/workspaces/"+url.PathEscape(slug))
	if err != nil {
		return nil, err
	}
	var result Workspace
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) ListRepositories(ctx context.Context, workspace, projectKey, query, role string) (*PaginatedResponse[Repository], error) {
	path := fmt.Sprintf("/repositories/%s?pagelen=25", url.PathEscape(workspace))
	if projectKey != "" {
		path += "&q=project.key=\"" + url.QueryEscape(projectKey) + "\""
	}
	if query != "" {
		if projectKey != "" {
			path += " AND name~\"" + url.QueryEscape(query) + "\""
		} else {
			path += "&q=name~\"" + url.QueryEscape(query) + "\""
		}
	}
	if role != "" {
		path += "&role=" + url.QueryEscape(role)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[Repository]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetRepository(ctx context.Context, workspace, repo string) (*Repository, error) {
	path := fmt.Sprintf("/repositories/%s/%s", url.PathEscape(workspace), url.PathEscape(repo))
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result Repository
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) ListPullRequests(ctx context.Context, workspace, repo, state string) (*PaginatedResponse[PullRequest], error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests?pagelen=25", url.PathEscape(workspace), url.PathEscape(repo))
	if state != "" {
		path += "&state=" + url.QueryEscape(state)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[PullRequest]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetPullRequest(ctx context.Context, workspace, repo string, prID int) (*PullRequest, error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d", url.PathEscape(workspace), url.PathEscape(repo), prID)
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PullRequest
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetPullRequestDiff(ctx context.Context, workspace, repo string, prID int) (string, error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d/diff", url.PathEscape(workspace), url.PathEscape(repo), prID)
	data, err := c.get(ctx, path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) GetPullRequestDiffStat(ctx context.Context, workspace, repo string, prID int) (*DiffStat, error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d/diffstat", url.PathEscape(workspace), url.PathEscape(repo), prID)
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result DiffStat
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) ListPRComments(ctx context.Context, workspace, repo string, prID int) (*PaginatedResponse[PRComment], error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d/comments?pagelen=50", url.PathEscape(workspace), url.PathEscape(repo), prID)
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[PRComment]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) AddPRComment(ctx context.Context, workspace, repo string, prID int, content string, inline *Inline) (*PRComment, error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d/comments", url.PathEscape(workspace), url.PathEscape(repo), prID)
	payload := map[string]any{
		"content": map[string]string{"raw": content},
	}
	if inline != nil {
		payload["inline"] = inline
	}
	data, err := c.post(ctx, path, payload)
	if err != nil {
		return nil, err
	}
	var result PRComment
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) CreatePullRequest(ctx context.Context, workspace, repo, title, sourceBranch, targetBranch, description string) (*PullRequest, error) {
	path := fmt.Sprintf("/repositories/%s/%s/pullrequests", url.PathEscape(workspace), url.PathEscape(repo))
	payload := map[string]any{
		"title":  title,
		"source": map[string]any{"branch": map[string]string{"name": sourceBranch}},
	}
	if targetBranch != "" {
		payload["destination"] = map[string]any{"branch": map[string]string{"name": targetBranch}}
	}
	if description != "" {
		payload["description"] = description
	}
	data, err := c.post(ctx, path, payload)
	if err != nil {
		return nil, err
	}
	var result PullRequest
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) ListBranches(ctx context.Context, workspace, repo, query, sort string) (*PaginatedResponse[Branch], error) {
	path := fmt.Sprintf("/repositories/%s/%s/refs/branches?pagelen=25", url.PathEscape(workspace), url.PathEscape(repo))
	if query != "" {
		path += "&q=name~\"" + url.QueryEscape(query) + "\""
	}
	if sort != "" {
		path += "&sort=" + url.QueryEscape(sort)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[Branch]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) CreateBranch(ctx context.Context, workspace, repo, branchName, source string) (*Branch, error) {
	path := fmt.Sprintf("/repositories/%s/%s/refs/branches", url.PathEscape(workspace), url.PathEscape(repo))
	payload := map[string]any{
		"name": branchName,
		"target": map[string]string{
			"hash": source,
		},
	}
	data, err := c.post(ctx, path, payload)
	if err != nil {
		return nil, err
	}
	var result Branch
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetCommitHistory(ctx context.Context, workspace, repo, revision, filePath string) (*PaginatedResponse[Commit], error) {
	path := fmt.Sprintf("/repositories/%s/%s/commits", url.PathEscape(workspace), url.PathEscape(repo))
	if revision != "" {
		path += "/" + url.PathEscape(revision)
	}
	path += "?pagelen=25"
	if filePath != "" {
		path += "&path=" + url.QueryEscape(filePath)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse[Commit]
	return &result, json.Unmarshal(data, &result)
}

func (c *Client) GetFileContent(ctx context.Context, workspace, repo, filePath, revision string) (string, error) {
	ref := "main"
	if revision != "" {
		ref = revision
	}
	path := fmt.Sprintf("/repositories/%s/%s/src/%s/%s",
		url.PathEscape(workspace), url.PathEscape(repo), url.PathEscape(ref), filePath)
	data, err := c.get(ctx, path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) DiffBranches(ctx context.Context, workspace, repo, sourceBranch, targetBranch string) (string, error) {
	path := fmt.Sprintf("/repositories/%s/%s/diff/%s..%s",
		url.PathEscape(workspace), url.PathEscape(repo),
		url.PathEscape(sourceBranch), url.PathEscape(targetBranch))
	data, err := c.get(ctx, path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) DiffCommits(ctx context.Context, workspace, repo, sourceCommit, targetCommit string) (string, error) {
	path := fmt.Sprintf("/repositories/%s/%s/diff/%s..%s",
		url.PathEscape(workspace), url.PathEscape(repo),
		url.PathEscape(sourceCommit), url.PathEscape(targetCommit))
	data, err := c.get(ctx, path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) SearchCode(ctx context.Context, workspace, query string) (*SearchResult, error) {
	path := fmt.Sprintf("/workspaces/%s/search/code?search_query=%s&pagelen=25",
		url.PathEscape(workspace), url.QueryEscape(query))
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var result SearchResult
	return &result, json.Unmarshal(data, &result)
}
