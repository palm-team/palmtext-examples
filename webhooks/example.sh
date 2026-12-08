curl -X PUT https://api.palmtext.com/api/v1/number/webhook \
  -H 'X-API-Key: YOUR_NUMBER_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"url": "https://yourapp.com/webhook/sms", "events": ["message.received"]}'
