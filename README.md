# PalmText API examples

[PalmText](https://palmtext.com) sends alerts, reminders and login codes as SMS from your own Android
phone, and syncs your texts between the phone and a web portal. These are small, copy-paste examples
for its HTTP API in cURL, Python, JavaScript, PHP and Go.

PalmText is not a bulk or marketing SMS service: messages go out from your own SIM, recipients who
reply STOP are opted out automatically, and sending follows the
[Acceptable Use Policy](https://palmtext.com/acceptable-use/).

## Getting a key

1. Install the PalmText app on the Android phone that holds the SIM, and activate it.
2. In the web portal, open **Settings → API access** and copy the key on the number's card.
   A number's key sends and reads messages for that number only.
3. Replace `YOUR_NUMBER_KEY` in the examples with it. Account-level calls (opt-outs, message
   balance) use `YOUR_ACCOUNT_KEY`, the account key from **Settings → Account API**, which can't
   send messages.

## Examples

| Topic | Endpoint | Languages |
|---|---|---|
| [Send a message](send-message/) | `POST /api/v1/messages` | [cURL](send-message/example.sh) · [Python](send-message/example.py) · [JavaScript](send-message/example.js) · [PHP](send-message/example.php) · [Go](send-message/example.go) |
| [Receive messages (webhooks)](webhooks/) | `PUT /api/v1/number/webhook` | [cURL](webhooks/example.sh) · [Python](webhooks/example.py) · [JavaScript](webhooks/example.js) · [PHP](webhooks/example.php) · [Go](webhooks/example.go) |
| [Opt-outs](opt-outs/) | `POST /api/v1/opt-outs` | [cURL](opt-outs/example.sh) |
| [Message balance](credits-billing/) | `GET /api/v1/credits/balance` | [cURL](credits-billing/example.sh) · [Python](credits-billing/example.py) · [JavaScript](credits-billing/example.js) · [PHP](credits-billing/example.php) · [Go](credits-billing/example.go) |
| [Twilio-compatible API](twilio-compatible/) | `POST /twilio-api/2010-04-01/Accounts/{AccountSid}/Messages.json` | [cURL](twilio-compatible/example.sh) · [Python](twilio-compatible/example.py) · [JavaScript](twilio-compatible/example.js) · [PHP](twilio-compatible/example.php) |
| [Activating a device](authentication/) | `POST /api/v1/phones/register-device` | [cURL](authentication/example.sh) · [Python](authentication/example.py) · [JavaScript](authentication/example.js) · [PHP](authentication/example.php) · [Go](authentication/example.go) |

The complete API reference, with request and response schemas, is at
https://palmtext.com/help/developer/.

## Support

support@palmtext.com

## License

MIT. See [LICENSE](LICENSE).
