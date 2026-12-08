import requests

ACCOUNT_SID = 'AC...'          # on the number's card, Settings → API access
API_KEY = 'sk_live_...'        # that number's API key
BASE = f'https://palmtext.com/twilio-api/2010-04-01/Accounts/{ACCOUNT_SID}'

resp = requests.post(
    f'{BASE}/Messages.json',
    auth=(ACCOUNT_SID, API_KEY),
    data={'From': '+15550001234', 'To': '+15550009999', 'Body': 'Hello from PalmText',
          'StatusCallback': 'https://yourapp.com/sms/status'},
)
message = resp.json()
print(message['sid'], message['status'])  # SM... queued

# Validate a status callback in your handler (pip install twilio)
from twilio.request_validator import RequestValidator

def is_genuine(request_url, form_params, signature_header):
    return RequestValidator(API_KEY).validate(request_url, form_params, signature_header)
