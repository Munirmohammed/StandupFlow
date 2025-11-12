package draft

import (
    "testing"
    "standupflow/internal/services"
)

func TestGenerateTemplate(t *testing.T) {
    items := []services.ActivityItem{
        {Provider: "github", Type: "merged_pr", Repo: "org/repo", Title: "Add auth", Number: 123},
        {Provider: "jira", Type: "issue_update", Repo: "PROJ-42", Title: "Implement rate limiting"},
    }
    out := Generate(items)
    if len(out) == 0 { t.Fatalf("empty") }
    if out[:9] != "Yesterday" { t.Fatalf("bad header") }
}