# Password sign-in is retired; these two answer 410 AUTH_METHOD_RETIRED.
# Activate a device instead: register its number, verify the SIM, then bind an email.
curl -X POST https://api.palmtext.com/api/v1/phones/register-device \
  -H 'Content-Type: application/json' \
  -d '{"phone_number": "+15550001234", "country_code": "US"}'

# Bind an email to activate the device (the code arrives by email)
curl -X POST https://api.palmtext.com/api/v1/auth/bind/request-code \
  -H 'X-API-Key: YOUR_DEVICE_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"email": "you@example.com"}'

# Once activated, each number has its own API key: copy it from
# Settings > API access, on the number's card.
