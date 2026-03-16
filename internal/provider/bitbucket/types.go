package bitbucket

import "time"

// Paginated response wrapper
type PaginatedResponse[T any] struct {
	Size     int    `json:"size"`
	Page     int    `json:"page"`
	PageLen  int    `json:"pagelen"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Values   []T    `json:"values"`
}

// Workspace
type Workspace struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type"`
	CreatedOn time.Time `json:"created_on"`
	Links     Links     `json:"links"`
}

// Repository
type Repository struct {
	UUID        string    `json:"uuid"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	Language    string    `json:"language"`
	IsPrivate   bool      `json:"is_private"`
	CreatedOn   time.Time `json:"created_on"`
	UpdatedOn   time.Time `json:"updated_on"`
	Size        int64     `json:"size"`
	MainBranch  *Branch   `json:"mainbranch"`
	Project     *Project  `json:"project"`
	Links       Links     `json:"links"`
}

type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

// Pull Request
type PullRequest struct {
	ID                int          `json:"id"`
	Title             string       `json:"title"`
	Description       string       `json:"description"`
	State             string       `json:"state"`
	Author            User         `json:"author"`
	Source            PREndpoint   `json:"source"`
	Destination       PREndpoint   `json:"destination"`
	CloseSourceBranch bool         `json:"close_source_branch"`
	CreatedOn         time.Time    `json:"created_on"`
	UpdatedOn         time.Time    `json:"updated_on"`
	CommentCount      int          `json:"comment_count"`
	TaskCount         int          `json:"task_count"`
	Reviewers         []User       `json:"reviewers"`
	Participants      []Participant `json:"participants"`
	Links             Links        `json:"links"`
}

type PREndpoint struct {
	Branch     Branch     `json:"branch"`
	Repository Repository `json:"repository"`
	Commit     Commit     `json:"commit"`
}

type Participant struct {
	User     User   `json:"user"`
	Role     string `json:"role"`
	Approved bool   `json:"approved"`
	State    string `json:"state"`
}

// Branch
type Branch struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Target *Commit `json:"target,omitempty"`
}

// Commit
type Commit struct {
	Hash    string    `json:"hash"`
	Message string    `json:"message"`
	Date    time.Time `json:"date"`
	Author  *Author   `json:"author,omitempty"`
	Parents []Commit  `json:"parents,omitempty"`
	Links   Links     `json:"links"`
}

type Author struct {
	Raw  string `json:"raw"`
	User *User  `json:"user,omitempty"`
}

// User
type User struct {
	UUID        string `json:"uuid"`
	DisplayName string `json:"display_name"`
	Nickname    string `json:"nickname"`
	AccountID   string `json:"account_id"`
}

// Comment
type PRComment struct {
	ID        int       `json:"id"`
	Content   Content   `json:"content"`
	User      User      `json:"user"`
	CreatedOn time.Time `json:"created_on"`
	UpdatedOn time.Time `json:"updated_on"`
	Inline    *Inline   `json:"inline,omitempty"`
	Parent    *struct {
		ID int `json:"id"`
	} `json:"parent,omitempty"`
}

type Content struct {
	Raw    string `json:"raw"`
	Markup string `json:"markup"`
	HTML   string `json:"html"`
}

type Inline struct {
	Path string `json:"path"`
	From *int   `json:"from,omitempty"`
	To   *int   `json:"to,omitempty"`
}

// Diff
type DiffStat struct {
	Values []DiffStatEntry `json:"values"`
	Next   string          `json:"next"`
}

type DiffStatEntry struct {
	Type         string     `json:"type"`
	Status       string     `json:"status"`
	LinesAdded   int        `json:"lines_added"`
	LinesRemoved int        `json:"lines_removed"`
	Old          *DiffFile  `json:"old"`
	New          *DiffFile  `json:"new"`
}

type DiffFile struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

// Search
type SearchResult struct {
	Size          int                `json:"size"`
	Page          int                `json:"page"`
	Next          string             `json:"next"`
	SearchMatches []SearchMatchEntry `json:"values"`
}

type SearchMatchEntry struct {
	Type          string         `json:"type"`
	ContentMatch  []ContentMatch `json:"content_matches"`
	PathMatches   []PathMatch    `json:"path_matches"`
	File          *SearchFile    `json:"file"`
}

type ContentMatch struct {
	Lines []MatchLine `json:"lines"`
}

type MatchLine struct {
	Line     int      `json:"line"`
	Segments []Segment `json:"segments"`
}

type Segment struct {
	Text  string `json:"text"`
	Match bool   `json:"match"`
}

type PathMatch struct {
	Text  string `json:"text"`
	Match bool   `json:"match"`
}

type SearchFile struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

// Links
type Links struct {
	Self   *Link `json:"self,omitempty"`
	HTML   *Link `json:"html,omitempty"`
	Clone  []CloneLink `json:"clone,omitempty"`
	Avatar *Link `json:"avatar,omitempty"`
}

type Link struct {
	Href string `json:"href"`
}

type CloneLink struct {
	Href string `json:"href"`
	Name string `json:"name"`
}
