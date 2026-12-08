// Password sign-in is retired; these answer 410 AUTH_METHOD_RETIRED.
// Activate a device instead: register its number, verify the SIM, bind an email.
const res = await fetch('https://api.palmtext.com/api/v1/phones/register-device', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ phone_number: '+15550001234', country_code: 'US' })
});
const data = await res.json();

// Bind an email to activate the device
await fetch('https://api.palmtext.com/api/v1/auth/bind/request-code', {
  method: 'POST',
  headers: { 'X-API-Key': 'YOUR_DEVICE_KEY', 'Content-Type': 'application/json' },
  body: JSON.stringify({ email: 'you@example.com' })
});

// Once activated, each number has its own API key: copy it from
// Settings > API access, on the number's card.
