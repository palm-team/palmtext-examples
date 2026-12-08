<?php
$ch = curl_init();

// Password sign-in is retired; these answer 410 AUTH_METHOD_RETIRED.
// Activate a device instead: register its number, verify the SIM, bind an email.
curl_setopt_array($ch, [
  CURLOPT_URL => 'https://api.palmtext.com/api/v1/phones/register-device',
  CURLOPT_POST => true,
  CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
  CURLOPT_POSTFIELDS => json_encode(['phone_number' => '+15550001234', 'country_code' => 'US']),
  CURLOPT_RETURNTRANSFER => true,
]);
$resp = curl_exec($ch);
echo $resp;
curl_close($ch);

// Once activated, each number has its own API key: copy it from
// Settings > API access, on the number's card.
