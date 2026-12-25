# PHP SDK

## System request

PHP version Support  >= 5.5

1. the merchant information in demo_pay.php and demo_notify.php
2. the callback address in demo_pay.php
3. the log directory in demo_notify.php (optional)
4. the Ksher public key file `ksher_pubkey.pem` in this folder (please contact Ksher to get the Ksher public key)

## Ksher public key

The SDK does not include the Ksher public key. Please contact Ksher to get the Ksher public key. Pass it (the key text) when you create `KsherPay`:

```php
$class = new KsherPay($appid, $privatekey, '3.0.0', $pubkey);
```

## how to Test

- Install https://www.mamp.info/en/mamp/mac/
- select your path folder > ksher-sdk > php to run
- open page demo_html.php to run demo


