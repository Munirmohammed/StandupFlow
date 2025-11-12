package services

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "time"
    "standupflow/internal/util"
)

type ActivityItem struct {
    Provider string
    Type     string
    Repo     string
    Title    string
    Number   int
    URL      string
}

type GitHubClient struct{
    Token string
}

func (g GitHubClient) do(req *http.Request) (*http.Response, error) {
    req.Header.Set("Authorization", "Bearer "+g.Token)
    req.Header.Set("Accept", "application/vnd.github+json")
    cl := &http.Client{Timeout: 15 * time.Second}
    return util.DoWithBackoff(cl, req)
}

func (g GitHubClient) searchIssues(q string) ([]ActivityItem, error) {
    u := "https://api.github.com/search/issues?q=" + url.QueryEscape(q)
    r, _ := http.NewRequest("GET", u, nil)
    resp, err := g.do(r)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out struct{ Items []struct{ Number int; Title string; HtmlURL string; RepositoryURL string } `json:"items"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    items := make([]ActivityItem, 0, len(out.Items))
    for _, it := range out.Items {
        repo := it.RepositoryURL
        items = append(items, ActivityItem{Provider: "github", Type: "pr", Repo: repo, Title: it.Title, Number: it.Number, URL: it.HtmlURL})
    }
    return items, nil
}

func (g GitHubClient) searchCommits(q string) ([]ActivityItem, error) {
    u := "https://api.github.com/search/commits?q=" + url.QueryEscape(q)
    r, _ := http.NewRequest("GET", u, nil)
    r.Header.Set("Accept", "application/vnd.github.cloak-preview")
    resp, err := g.do(r)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out struct{ Items []struct{ Commit struct{ Message string }; HtmlURL string; Repository struct{ FullName string } } `json:"items"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    items := make([]ActivityItem, 0, len(out.Items))
    for _, it := range out.Items {
        items = append(items, ActivityItem{Provider: "github", Type: "commit", Repo: it.Repository.FullName, Title: it.Commit.Message, URL: it.HtmlURL})
    }
    return items, nil
}

func (g GitHubClient) Aggregate(login string, since time.Time) ([]ActivityItem, error) {
    mergedQ := fmt.Sprintf("author:%s type:pr is:merged updated:>=%s", login, since.Format("2006-01-02"))
    reviewedQ := fmt.Sprintf("reviewed-by:%s type:pr updated:>=%s", login, since.Format("2006-01-02"))
    commitsQ := fmt.Sprintf("author:%s committer-date:>=%s", login, since.Format("2006-01-02"))
    merged, err := g.searchIssues(mergedQ)
    if err != nil { merged = []ActivityItem{} }
    reviewed, err := g.searchIssues(reviewedQ)
    if err != nil { reviewed = []ActivityItem{} }
    commits, err := g.searchCommits(commitsQ)
    if err != nil { commits = []ActivityItem{} }
    items := make([]ActivityItem, 0, len(merged)+len(reviewed)+len(commits))
    for _, m := range merged { m.Type = "merged_pr"; items = append(items, m) }
    for _, r := range reviewed { r.Type = "reviewed_pr"; items = append(items, r) }
    items = append(items, commits...)
    return items, nil
}