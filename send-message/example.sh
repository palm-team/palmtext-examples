curl -X POST https://api.palmtext.com/api/v1/messages \
  -H 'X-API-Key: YOUR_NUMBER_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"from": "+15550001234", "to": "+15550005678", "content": "Hello from PalmText!"}'
