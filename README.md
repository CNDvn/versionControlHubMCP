# Version Control Hub MCP

A Go-based [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that connects AI assistants to version control platforms. Provides real-time access to repositories, pull requests, branches, diffs, and code — enabling AI to produce better PR reviews, commit messages, and code analysis.

Currently supports **Bitbucket Cloud**, with architecture designed for easy extension to GitHub, GitLab, and others.

## Features

- **Dual Transport**: Supports both **stdio** (for Claude Desktop, CLI tools) and **HTTP/SSE** (for web clients, custom integrations)
- **16 Bitbucket Tools**: Full coverage of workspaces, repositories, PRs, branches, commits, diffs, code search
- **Rich Markdown Output**: All responses formatted in readable Markdown for AI consumption
- **PR-Focused Workflow**: Get PR details with full diffs, diff stats, comments, reviewers — everything AI needs for quality reviews
- **Minimal Dependencies**: Built with Go standard library + only `google/uuid` for SSE session management
- **Provider Pattern**: Extensible architecture to add more version control providers

## Prerequisites

- **Go 1.22+**: [Download](https://go.dev/dl/)
- **Atlassian Account** with an [API Token](https://id.atlassian.com/manage-profile/security/api-tokens)

## Build

### Build for current platform

```bash
git clone https://github.com/hieubm/version-control-hub-mcp.git
cd version-control-hub-mcp
go build -o bin/vcs-hub-mcp ./cmd/server/
```

### Cross-compile for all platforms

**Linux (amd64):**

```bash
GOOS=linux GOARCH=amd64 go build -o bin/vcs-hub-mcp-linux-amd64 ./cmd/server/
```

**Linux (arm64):**

```bash
GOOS=linux GOARCH=arm64 go build -o bin/vcs-hub-mcp-linux-arm64 ./cmd/server/
```

**macOS (Intel):**

```bash
GOOS=darwin GOARCH=amd64 go build -o bin/vcs-hub-mcp-darwin-amd64 ./cmd/server/
```

**macOS (Apple Silicon):**

```bash
GOOS=darwin GOARCH=arm64 go build -o bin/vcs-hub-mcp-darwin-arm64 ./cmd/server/
```

**Windows:**

```bash
GOOS=windows GOARCH=amd64 go build -o bin/vcs-hub-mcp-windows-amd64.exe ./cmd/server/
```

### Build all at once

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/vcs-hub-mcp-linux-amd64 ./cmd/server/
GOOS=linux GOARCH=arm64 go build -o bin/vcs-hub-mcp-linux-arm64 ./cmd/server/

# macOS
GOOS=darwin GOARCH=amd64 go build -o bin/vcs-hub-mcp-darwin-amd64 ./cmd/server/
GOOS=darwin GOARCH=arm64 go build -o bin/vcs-hub-mcp-darwin-arm64 ./cmd/server/

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/vcs-hub-mcp-windows-amd64.exe ./cmd/server/
```

> On Windows CMD/PowerShell, set env vars separately:
> ```powershell
> $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o bin/vcs-hub-mcp-linux-amd64 ./cmd/server/
> ```

### Install with `go install`

```bash
go install github.com/hieubm/version-control-hub-mcp/cmd/server@latest
```

## Setup

### Step 1: Create Atlassian API Token

1. Go to [Atlassian API Tokens](https://id.atlassian.com/manage-profile/security/api-tokens)
2. Click **Create API token**
3. Give it a label (e.g. "MCP Server")
4. Click **Create** and copy the generated token

### Step 2: Configure Environment Variables

Create a `.env` file in the project root:

```bash
cp .env.example .env
```

Edit `.env` with your credentials:

```env
# Atlassian account email
BITBUCKET_USERNAME=your-email@example.com

# API Token from https://id.atlassian.com/manage-profile/security/api-tokens
BITBUCKET_API_TOKEN=your-api-token

# Default workspace when not specified in tool calls
BITBUCKET_DEFAULT_WORKSPACE=your-workspace-slug
```

Optional settings:

```env
# Transport mode: "stdio" (default) or "http"
MCP_TRANSPORT=stdio

# HTTP port (only used when MCP_TRANSPORT=http)
MCP_HTTP_PORT=8080
```

### Step 3: Connect to an AI Client

#### Claude Desktop

Add to your Claude Desktop config file:

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

**macOS / Linux:**

```json
{
  "mcpServers": {
    "version-control-hub": {
      "command": "/absolute/path/to/bin/vcs-hub-mcp",
      "env": {
        "BITBUCKET_USERNAME": "your-email@example.com",
        "BITBUCKET_API_TOKEN": "your-api-token",
        "BITBUCKET_DEFAULT_WORKSPACE": "your-workspace"
      }
    }
  }
}
```

**Windows:**

```json
{
  "mcpServers": {
    "version-control-hub": {
      "command": "C:\\path\\to\\bin\\vcs-hub-mcp.exe",
      "env": {
        "BITBUCKET_USERNAME": "your-email@example.com",
        "BITBUCKET_API_TOKEN": "your-api-token",
        "BITBUCKET_DEFAULT_WORKSPACE": "your-workspace"
      }
    }
  }
}
```

#### Claude Code (CLI)

Add to your Claude Code MCP settings (`.claude/settings.json` or project-level `.mcp.json`):

```json
{
  "mcpServers": {
    "version-control-hub": {
      "command": "/absolute/path/to/bin/vcs-hub-mcp",
      "env": {
        "BITBUCKET_USERNAME": "your-email@example.com",
        "BITBUCKET_API_TOKEN": "your-api-token",
        "BITBUCKET_DEFAULT_WORKSPACE": "your-workspace"
      }
    }
  }
}
```

#### Cursor AI

Go to **Settings > MCP Servers > Add Server** and configure with the same command and environment variables.

#### HTTP Mode (Custom Integrations)

Start the server in HTTP mode for web-based or custom clients:

```bash
MCP_TRANSPORT=http MCP_HTTP_PORT=8080 ./bin/vcs-hub-mcp
```

Endpoints:
- `GET /sse` — SSE connection (returns `endpoint` event with session URL)
- `POST /message?sessionId=<id>` — Send JSON-RPC requests, responses arrive via SSE
- `GET /health` — Health check

## Usage

Once connected, the AI assistant can use these tools automatically. You can also prompt it directly.

### Quick Start Prompts

```
"List all my Bitbucket workspaces"
"Show me open PRs in workspace acme-corp, repo backend-api"
"Review PR #42 in acme-corp/frontend-app"
"What changed between branches develop and main in acme-corp/backend-api?"
"Show me the commit history for src/services/auth.go"
```

## MCP Tools Reference

All tools use `snake_case` names and return Markdown-formatted responses.

### Workspace Tools

#### `bb_ls_workspaces`

Lists accessible Bitbucket workspaces.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `query` | string | No | Filter workspaces by name |

```json
{}
```

```json
{ "query": "acme" }
```

#### `bb_get_workspace`

Gets detailed information about a workspace.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug identifier |

```json
{ "workspaceSlug": "acme-corp" }
```

### Repository Tools

#### `bb_ls_repos`

Lists repositories in a workspace with optional filtering.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | No | Workspace slug (uses default if omitted) |
| `projectKey` | string | No | Filter by project key |
| `query` | string | No | Search by repository name |
| `role` | string | No | Filter by role: `admin`, `contributor`, `member`, `owner` |

```json
{ "workspaceSlug": "acme-corp", "projectKey": "BACKEND" }
```

#### `bb_get_repo`

Gets full details of a repository.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |

```json
{ "workspaceSlug": "acme-corp", "repoSlug": "backend-api" }
```

### Pull Request Tools

#### `bb_ls_prs`

Lists pull requests with state filtering.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `state` | string | No | `OPEN`, `MERGED`, `DECLINED`, or `SUPERSEDED` |

```json
{ "workspaceSlug": "acme-corp", "repoSlug": "frontend-app", "state": "OPEN" }
```

#### `bb_get_pr`

Gets full PR details including description, reviewers, participants, diff stats, and diff content.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `prId` | string | Yes | Pull request ID |

```json
{ "workspaceSlug": "acme-corp", "repoSlug": "frontend-app", "prId": "42" }
```

#### `bb_ls_pr_comments`

Lists all comments on a PR, including inline code comments.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `prId` | string | Yes | Pull request ID |

```json
{ "workspaceSlug": "acme-corp", "repoSlug": "frontend-app", "prId": "42" }
```

#### `bb_add_pr_comment`

Adds a comment to a PR. Supports general and inline code comments.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `prId` | string | Yes | Pull request ID |
| `content` | string | Yes | Comment content (Markdown) |
| `filePath` | string | No | File path for inline comment |
| `line` | string | No | Line number for inline comment |

General comment:
```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "frontend-app",
  "prId": "42",
  "content": "LGTM! Clean implementation."
}
```

Inline comment:
```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "frontend-app",
  "prId": "42",
  "content": "Consider using a constant here instead of a magic number.",
  "filePath": "src/utils/calc.ts",
  "line": "15"
}
```

#### `bb_create_pr`

Creates a new pull request.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `title` | string | Yes | PR title |
| `sourceBranch` | string | Yes | Source branch name |
| `targetBranch` | string | No | Target branch (defaults to repo main branch) |
| `description` | string | No | PR description in Markdown |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "frontend-app",
  "title": "feat: add dark mode toggle",
  "sourceBranch": "feature/dark-mode",
  "targetBranch": "develop",
  "description": "## Changes\n- Added dark mode toggle in settings\n- Persists preference to localStorage"
}
```

### Branch Tools

#### `bb_list_branches`

Lists branches in a repository.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `query` | string | No | Filter branches by name |
| `sort` | string | No | Sort field (e.g. `-target.date` for newest first) |

```json
{ "workspaceSlug": "acme-corp", "repoSlug": "backend-api", "sort": "-target.date" }
```

#### `bb_create_branch`

Creates a new branch from a source branch or commit.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `newBranchName` | string | Yes | Name for the new branch |
| `sourceBranchOrCommit` | string | No | Source branch or commit hash (defaults to `main`) |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "backend-api",
  "newBranchName": "feature/user-auth",
  "sourceBranchOrCommit": "develop"
}
```

### Code & History Tools

#### `bb_get_commit_history`

Gets commit history, optionally filtered by branch and file path.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `revision` | string | No | Branch or commit to start from |
| `path` | string | No | Filter commits affecting this file path |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "backend-api",
  "revision": "develop",
  "path": "src/services/auth.go"
}
```

#### `bb_get_file`

Gets file content at a specific revision.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `filePath` | string | Yes | Path to the file |
| `revision` | string | No | Branch, tag, or commit hash (defaults to `main`) |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "backend-api",
  "filePath": "src/main.go",
  "revision": "develop"
}
```

### Diff Tools

#### `bb_diff_branches`

Shows diff between two branches.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `sourceBranch` | string | Yes | Source branch |
| `targetBranch` | string | Yes | Target branch |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "backend-api",
  "sourceBranch": "feature/auth",
  "targetBranch": "main"
}
```

#### `bb_diff_commits`

Shows diff between two commits.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `repoSlug` | string | Yes | Repository slug |
| `sourceCommit` | string | Yes | Source commit hash |
| `targetCommit` | string | Yes | Target commit hash |

```json
{
  "workspaceSlug": "acme-corp",
  "repoSlug": "backend-api",
  "sourceCommit": "abc1234",
  "targetCommit": "def5678"
}
```

### Search Tools

#### `bb_search`

Searches for code across repositories in a workspace.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `workspaceSlug` | string | Yes | Workspace slug |
| `query` | string | Yes | Search query |

```json
{ "workspaceSlug": "acme-corp", "query": "func HandleAuth" }
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `BITBUCKET_USERNAME` | Yes | — | Atlassian account email |
| `BITBUCKET_API_TOKEN` | Yes | — | Atlassian API token |
| `BITBUCKET_DEFAULT_WORKSPACE` | No | — | Default workspace when not specified in tool calls |
| `MCP_TRANSPORT` | No | `stdio` | Transport mode: `stdio` or `http` |
| `MCP_HTTP_PORT` | No | `8080` | HTTP server port (only for `http` mode) |

## Project Structure

```
versionControlHubMCP/
├── cmd/
│   └── server/
│       └── main.go                    # Entry point, transport selection
├── internal/
│   ├── config/
│   │   └── config.go                  # Environment variable loading
│   ├── mcp/
│   │   ├── protocol.go                # MCP JSON-RPC 2.0 types
│   │   ├── server.go                  # Core server (tool registry + dispatcher)
│   │   ├── stdio.go                   # Stdio transport
│   │   └── http.go                    # HTTP/SSE transport
│   └── provider/
│       └── bitbucket/
│           ├── types.go               # Bitbucket API response types
│           ├── client.go              # HTTP client (Basic Auth with API Token)
│           └── tools.go               # 16 MCP tool definitions + handlers
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

### Architecture

The server follows a **provider pattern**:

- **`internal/mcp/`** — Transport-agnostic MCP protocol implementation. Handles JSON-RPC routing, tool registration, and serialization.
- **`internal/provider/`** — Version control providers. Each provider registers its own tools with the MCP server. Adding a new provider (e.g. GitHub) means creating a new package under `provider/` and calling `RegisterTools()`.
- **`internal/config/`** — Configuration from environment variables.

```
┌─────────────────────────────────────────────┐
│              AI Client                      │
│     (Claude Desktop / Cursor / CLI)         │
└──────────┬──────────────────────────────────┘
           │  stdio or HTTP/SSE
┌──────────▼──────────────────────────────────┐
│          MCP Server Core                    │
│   (JSON-RPC 2.0 + Tool Registry)           │
├─────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────┐  ┌────────┐ │
│  │  Bitbucket   │  │  GitHub  │  │ GitLab │ │
│  │  Provider    │  │  (soon)  │  │ (soon) │ │
│  └──────┬──────┘  └──────────┘  └────────┘ │
└─────────┼───────────────────────────────────┘
          │  REST API
┌─────────▼───────────────────────────────────┐
│       Bitbucket Cloud API v2.0              │
└─────────────────────────────────────────────┘
```

## License

MIT
