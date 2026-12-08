package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
)

func main() {
  body, _ := json.Marshal(map[string]interface{}{
    "url": "https://yourapp.com/webhook/sms",
    "events": []string{"message.received"},
  })
  req, _ := http.NewRequest("PUT",
    "https://api.palmtext.com/api/v1/number/webhook", bytes.NewBuffer(body))
  req.Header.Set("X-API-Key", "YOUR_NUMBER_KEY")
  req.Header.Set("Content-Type", "application/json")
  resp, _ := http.DefaultClient.Do(req)
  defer resp.Body.Close()
  fmt.Println(resp.Status)
}
