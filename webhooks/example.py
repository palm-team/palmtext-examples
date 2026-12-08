import requests

resp = requests.put(
    'https://api.palmtext.com/api/v1/number/webhook',
    headers={'X-API-Key': 'YOUR_NUMBER_KEY'},
    json={'url': 'https://yourapp.com/webhook/sms', 'events': ['message.received']}
)
print(resp.json())
