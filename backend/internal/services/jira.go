package services

import (
    "encoding/json"
    "net/http"
    "net/url"
    "time"
    "standupflow/internal/util"
)

type JiraClient struct{ BaseURL, Email, Token string }

func (j JiraClient) do(req *http.Request) (*http.Response, error) {
    req.SetBasicAuth(j.Email, j.Token)
    cl := &http.Client{Timeout: 15 * time.Second}
    return util.DoWithBackoff(cl, req)
}

func (j JiraClient) UpdatedSince(since time.Time) ([]ActivityItem, error) {
    jql := "updated >= '" + since.Format("2006/01/02") + "'"
    u := j.BaseURL + "/rest/api/3/search?jql=" + url.QueryEscape(jql)
    r, _ := http.NewRequest("GET", u, nil)
    resp, err := j.do(r)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out struct{ Issues []struct{ Key string; Fields struct{ Summary string; Status struct{ Name string } } } `json:"issues"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    items := make([]ActivityItem, 0, len(out.Issues))
    for _, is := range out.Issues {
        items = append(items, ActivityItem{Provider: "jira", Type: "issue_update", Repo: is.Key, Title: is.Fields.Summary+" → "+is.Fields.Status.Name, URL: j.BaseURL+"/browse/"+is.Key})
    }
    return items, nil
}