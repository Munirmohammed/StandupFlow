package draft

import (
    "strconv"
    "strings"

    "standupflow/internal/services"
)

func FormatYesterday(items []services.ActivityItem) string {
    if len(items) == 0 { return "" }
    lines := make([]string, 0, len(items))
    for _, it := range items {
        if it.Provider == "github" && it.Type == "merged_pr" {
            lines = append(lines, "Merged PR #"+strconv.Itoa(it.Number)+" in "+it.Repo+" ("+it.Title+")")
        } else if it.Provider == "github" && it.Type == "reviewed_pr" {
            lines = append(lines, "Reviewed PR #"+strconv.Itoa(it.Number)+" in "+it.Repo+" ("+it.Title+")")
        } else if it.Provider == "github" && it.Type == "commit" {
            lines = append(lines, "Committed to "+it.Repo+": "+it.Title)
        } else if it.Provider == "jira" || it.Provider == "linear" {
            lines = append(lines, "Updated "+it.Provider+" ticket "+it.Repo+": "+it.Title)
        }
    }
    return strings.Join(lines, "\n")
}

func Template(yesterday string) string {
    b := &strings.Builder{}
    b.WriteString("Yesterday:\n")
    if yesterday != "" { b.WriteString("- "+strings.ReplaceAll(yesterday, "\n", "\n- ")+"\n") }
    b.WriteString("\nToday:\n- \n\nBlocked:\n- ")
    return b.String()
}

func Generate(items []services.ActivityItem) string {
    y := FormatYesterday(items)
    return Template(y)
}