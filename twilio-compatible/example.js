const ACCOUNT_SID = 'AC...';
const API_KEY = 'sk_live_...';
const base = `https://palmtext.com/twilio-api/2010-04-01/Accounts/${ACCOUNT_SID}`;

const res = await fetch(`${base}/Messages.json`, {
  method: 'POST',
  headers: {
    Authorization: 'Basic ' + btoa(`${ACCOUNT_SID}:${API_KEY}`),
    'Content-Type': 'application/x-www-form-urlencoded',
  },
  body: new URLSearchParams({ From: '+15550001234', To: '+15550009999', Body: 'Hello from PalmText' }),
});
const message = await res.json(); // { sid: 'SM...', status: 'queued', ... }
