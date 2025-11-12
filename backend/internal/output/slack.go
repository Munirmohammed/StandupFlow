package output

import (
    "bytes"
    "net/http"
    "standupflow/internal/config"
)

func PostSlack(cfg config.Config, webhook string, content string) error {
    url := webhook
    if url == "" { url = cfg.SlackWebhookURL }
    if url == "" { return nil }
    body := []byte(`{"text":`+quote(content)+`}`)
    r, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
    r.Header.Set("Content-Type", "application/json")
    cl := &http.Client{}
    resp, err := cl.Do(r)
    if err != nil { return err }
    defer resp.Body.Close()
    return nil
}

func quote(s string) string {
    b := &bytes.Buffer{}
    b.WriteByte('"')
    for i := 0; i < len(s); i++ {
        c := s[i]
        if c == '\\' || c == '"' { b.WriteByte('\\'); b.WriteByte(c) } else if c == '\n' { b.WriteString("\\n") } else { b.WriteByte(c) }
    }
    b.WriteByte('"')
    return b.String()
}