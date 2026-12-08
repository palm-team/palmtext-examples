import requests

# Password sign-in is retired; these answer 410 AUTH_METHOD_RETIRED.
# Activate a device instead: register its number, verify the SIM, bind an email.
resp = requests.post(
    'https://api.palmtext.com/api/v1/phones/register-device',
    json={'phone_number': '+15550001234', 'country_code': 'US'}
)
print(resp.json())

# Bind an email to activate the device
resp = requests.post(
    'https://api.palmtext.com/api/v1/auth/bind/request-code',
    headers={'X-API-Key': 'YOUR_DEVICE_KEY'},
    json={'email': 'you@example.com'}
)
print(resp.json())

# Once activated, each number has its own API key: copy it from
# Settings > API access, on the number's card.
