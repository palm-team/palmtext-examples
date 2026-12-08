<?php
$ch = curl_init();

// Check balance
curl_setopt_array($ch, [
  CURLOPT_URL => 'https://api.palmtext.com/api/v1/credits/balance',
  CURLOPT_HTTPHEADER => ['X-API-Key: YOUR_ACCOUNT_KEY'],
  CURLOPT_RETURNTRANSFER => true,
]);
$resp = curl_exec($ch);
echo $resp;

// Transfer credits
curl_setopt_array($ch, [
  CURLOPT_POST => true,
  CURLOPT_URL => 'https://api.palmtext.com/api/v1/credits/transfer',
  CURLOPT_HTTPHEADER => ['X-API-Key: YOUR_ACCOUNT_KEY', 'Content-Type: application/json'],
  CURLOPT_POSTFIELDS => json_encode(['to_group' => 2, 'amount' => 100]),
]);
$resp = curl_exec($ch);
echo $resp;
curl_close($ch);
