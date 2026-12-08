const res = await fetch('https://api.palmtext.com/api/v1/number/webhook', {
  method: 'PUT',
  headers: { 'X-API-Key': 'YOUR_NUMBER_KEY', 'Content-Type': 'application/json' },
  body: JSON.stringify({ url: 'https://yourapp.com/webhook/sms', events: ['message.received'] })
});
const data = await res.json();
