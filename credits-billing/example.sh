# Check balance
curl https://api.palmtext.com/api/v1/credits/balance \
  -H 'X-API-Key: YOUR_ACCOUNT_KEY'

# Transfer credits
curl -X POST https://api.palmtext.com/api/v1/credits/transfer \
  -H 'X-API-Key: YOUR_ACCOUNT_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"to_group": 2, "amount": 100}'
