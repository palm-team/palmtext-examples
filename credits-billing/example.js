// Check balance
const balRes = await fetch('https://api.palmtext.com/api/v1/credits/balance', {
  headers: { 'X-API-Key': 'YOUR_ACCOUNT_KEY' }
});
const balData = await balRes.json();

// Transfer credits
const transferRes = await fetch('https://api.palmtext.com/api/v1/credits/transfer', {
  method: 'POST',
  headers: { 'X-API-Key': 'YOUR_ACCOUNT_KEY', 'Content-Type': 'application/json' },
  body: JSON.stringify({ to_group: 2, amount: 100 })
});
const transferData = await transferRes.json();
