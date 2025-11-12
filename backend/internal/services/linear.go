package services

import (
    "bytes"
    "encoding/json"
    "net/http"
    "time"
    "standupflow/internal/util"
)

type LinearClient struct{ Token string }

func (l LinearClient) do(req *http.Request) (*http.Response, error) {
    req.Header.Set("Authorization", "Bearer "+l.Token)
    req.Header.Set("Content-Type", "application/json")
    cl := &http.Client{Timeout: 15 * time.Second}
    return util.DoWithBackoff(cl, req)
}

func (l LinearClient) UpdatedSince(since time.Time) ([]ActivityItem, error) {
    q := `{ "query": "query($since: DateTime!) { issues(filter: { updatedAt: { gte: $since } }) { nodes { id title url } } }", "variables": {"since": "`+since.Format(time.RFC3339)+`"} }`
    r, _ := http.NewRequest("POST", "https://api.linear.app/graphql", bytes.NewBufferString(q))
    resp, err := l.do(r)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out struct{ Data struct{ Issues struct{ Nodes []struct{ Id, Title, Url string } } } }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    items := make([]ActivityItem, 0, len(out.Data.Issues.Nodes))
    for _, n := range out.Data.Issues.Nodes {
        items = append(items, ActivityItem{Provider: "linear", Type: "issue_update", Repo: n.Id, Title: n.Title, URL: n.Url})
    }
    return items, nil
}