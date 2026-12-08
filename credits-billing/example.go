package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
)

func main() {
  // Check balance
  req, _ := http.NewRequest("GET",
    "https://api.palmtext.com/api/v1/credits/balance", nil)
  req.Header.Set("X-API-Key", "YOUR_ACCOUNT_KEY")
  resp, _ := http.DefaultClient.Do(req)
  fmt.Println(resp.Status)
  resp.Body.Close()

  // Transfer credits
  body, _ := json.Marshal(map[string]int{"to_group": 2, "amount": 100})
  req, _ = http.NewRequest("POST",
    "https://api.palmtext.com/api/v1/credits/transfer", bytes.NewBuffer(body))
  req.Header.Set("X-API-Key", "YOUR_ACCOUNT_KEY")
  req.Header.Set("Content-Type", "application/json")
  resp, _ = http.DefaultClient.Do(req)
  defer resp.Body.Close()
  fmt.Println(resp.Status)
}
