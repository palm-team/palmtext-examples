package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
)

// Password sign-in is retired: those endpoints answer 410 AUTH_METHOD_RETIRED.
// Activate a device first, then create an API key with its credential.
func main() {
  body, _ := json.Marshal(map[string]string{
    "phone_number": "+15550001234", "country_code": "US",
  })
  resp, _ := http.Post(
    "https://api.palmtext.com/api/v1/phones/register-device",
    "application/json", bytes.NewBuffer(body),
  )
  defer resp.Body.Close()
  fmt.Println(resp.Status)
}
