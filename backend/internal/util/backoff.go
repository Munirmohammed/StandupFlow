package util

import (
    "net/http"
    "time"
)

func DoWithBackoff(cl *http.Client, req *http.Request) (*http.Response, error) {
    var resp *http.Response
    var err error
    delay := 500 * time.Millisecond
    for i := 0; i < 5; i++ {
        resp, err = cl.Do(req)
        if err == nil && (resp.StatusCode < 500 && resp.StatusCode != 429) {
            return resp, nil
        }
        if resp != nil {
            resp.Body.Close()
        }
        time.Sleep(delay)
        delay *= 2
    }
    return resp, err
}