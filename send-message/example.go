package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
)

func main() {
  body, _ := json.Marshal(map[string]string{
    "from": "+15550001234",
    "to": "+15550005678",
    "content": "Hello from PalmText!",
  })
  req, _ := http.NewRequest("POST",
    "https://api.palmtext.com/api/v1/messages", bytes.NewBuffer(body))
  req.Header.Set("X-API-Key", "YOUR_NUMBER_KEY")
  req.Header.Set("Content-Type", "application/json")
  resp, _ := http.DefaultClient.Do(req)
  defer resp.Body.Close()
  fmt.Println(resp.Status)
}
