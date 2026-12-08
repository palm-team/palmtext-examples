import requests

# Check balance
resp = requests.get(
    'https://api.palmtext.com/api/v1/credits/balance',
    headers={'X-API-Key': 'YOUR_ACCOUNT_KEY'}
)
print(resp.json())

# Transfer credits
resp = requests.post(
    'https://api.palmtext.com/api/v1/credits/transfer',
    headers={'X-API-Key': 'YOUR_ACCOUNT_KEY'},
    json={'to_group': 2, 'amount': 100}
)
print(resp.json())
