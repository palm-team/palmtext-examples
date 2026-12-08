<?php
$accountSid = 'AC...';
$apiKey = 'sk_live_...';
$ch = curl_init();
curl_setopt_array($ch, [
  CURLOPT_URL => "https://palmtext.com/twilio-api/2010-04-01/Accounts/$accountSid/Messages.json",
  CURLOPT_USERPWD => "$accountSid:$apiKey",
  CURLOPT_POST => true,
  CURLOPT_POSTFIELDS => http_build_query([
    'From' => '+15550001234', 'To' => '+15550009999', 'Body' => 'Hello from PalmText',
  ]),
  CURLOPT_RETURNTRANSFER => true,
]);
$message = json_decode(curl_exec($ch), true);
curl_close($ch);
echo $message['sid'];
