const res = await fetch('https://api.palmtext.com/api/v1/messages', {
  method: 'POST',
  headers: { 'X-API-Key': 'YOUR_NUMBER_KEY', 'Content-Type': 'application/json' },
  body: JSON.stringify({
    from: '+15550001234',
    to: '+15550005678',
    content: 'Hello from PalmText!'
  })
});
const data = await res.json();
