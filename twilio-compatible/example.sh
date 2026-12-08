# The same request your Twilio-compatible integration already makes:
# only the host and the credentials change.
curl -X POST https://palmtext.com/twilio-api/2010-04-01/Accounts/$ACCOUNT_SID/Messages.json \
  -u "$ACCOUNT_SID:$PALMTEXT_API_KEY" \
  --data-urlencode 'From=+15550001234' \
  --data-urlencode 'To=+15550009999' \
  --data-urlencode 'Body=Hello from PalmText' \
  --data-urlencode 'StatusCallback=https://yourapp.com/sms/status'

# Page through messages: follow next_page_uri until it is null
curl -u "$ACCOUNT_SID:$PALMTEXT_API_KEY" \
  'https://palmtext.com/twilio-api/2010-04-01/Accounts/'$ACCOUNT_SID'/Messages.json?PageSize=50'
