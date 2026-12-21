# Changelog

## [v0.1.15](https://github.com/pepabo/fincode-go/compare/v0.1.14...v0.1.15) - 2026-12-21

### Other Changes
- 外部 Action と CI のコンテナをハッシュ値で固定する by @nacal in https://github.com/pepabo/fincode-go/pull/40

## [v0.1.14](https://github.com/pepabo/fincode-go/compare/v0.1.13...v0.1.14) - 2026-11-30

### Other Changes
- 決済の応答を pay_type で振り分ける by @homirun in https://github.com/pepabo/fincode-go/pull/38

## [v0.1.12](https://github.com/pepabo/fincode-go/compare/v0.1.11...v0.1.12) - 2025-07-29
### Other Changes
- add CANCEL job_code  to paymentCancelPaypayResponse by @nacal in https://github.com/pepabo/fincode-go/pull/34

## [v0.1.11](https://github.com/pepabo/fincode-go/compare/v0.1.10...v0.1.11) - 2025-07-28
### Other Changes
- add paymentCapturePaypay schema by @nacal in https://github.com/pepabo/fincode-go/pull/32

## [v0.1.10](https://github.com/pepabo/fincode-go/compare/v0.1.9...v0.1.10) - 2025-07-04
### Other Changes
- Add PayPay schema Objects by @nacal in https://github.com/pepabo/fincode-go/pull/30

## [v0.1.9](https://github.com/pepabo/fincode-go/compare/v0.1.8...v0.1.9) - 2024-06-27
### New Features 🎉
- Add WithHTTPClient option by @k1LoW in https://github.com/pepabo/fincode-go/pull/25

## [v0.1.8](https://github.com/pepabo/fincode-go/compare/v0.1.7...v0.1.8) - 2024-06-12
### Other Changes
- Add `PUT /payments/{id}/auth` `PUT /payments/{id}/capture` by @harakeishi in https://github.com/pepabo/fincode-go/pull/23

## [v0.1.7](https://github.com/pepabo/fincode-go/compare/v0.1.6...v0.1.7) - 2024-06-12
### New Features 🎉
- Add `PUT /payments/{id}/cancel` by @harakeishi in https://github.com/pepabo/fincode-go/pull/21

## [v0.1.6](https://github.com/pepabo/fincode-go/compare/v0.1.5...v0.1.6) - 2024-05-29
### Other Changes
- Build the package by @naoyafurudono in https://github.com/pepabo/fincode-go/pull/19

## [v0.1.5](https://github.com/pepabo/fincode-go/compare/v0.1.4...v0.1.5) - 2024-05-28
### Other Changes
- Make access ID to be nullable by @naoyafurudono in https://github.com/pepabo/fincode-go/pull/17

## [v0.1.4](https://github.com/pepabo/fincode-go/compare/v0.1.3...v0.1.4) - 2024-05-28
### Other Changes
- Modify payment method response to accept nullable field by @naoyafurudono in https://github.com/pepabo/fincode-go/pull/15

## [v0.1.3](https://github.com/pepabo/fincode-go/compare/v0.1.2...v0.1.3) - 2024-05-27
### Other Changes
- Add `GET /payments/{id}` by @naoyafurudono in https://github.com/pepabo/fincode-go/pull/13

## [v0.1.2](https://github.com/pepabo/fincode-go/compare/v0.1.1...v0.1.2) - 2024-05-20
### Other Changes
- Add GET /customers/{customer_id}/cards/{id} by @n3xem in https://github.com/pepabo/fincode-go/pull/10
- Add DELETE /customers/{customer_id}/cards/{id} paths by @n3xem in https://github.com/pepabo/fincode-go/pull/11

## [v0.1.1](https://github.com/pepabo/fincode-go/compare/v0.1.0...v0.1.1) - 2024-05-13
### Other Changes
- Add `GET /payments` by @naoyafurudono in https://github.com/pepabo/fincode-go/pull/8

## [v0.1.0](https://github.com/pepabo/fincode-go/compare/v0.0.1...v0.1.0) - 2024-04-12
### Other Changes
- Add `GET /customer/{id}` path by @k1LoW in https://github.com/pepabo/fincode-go/pull/4
- Add scenario test for register card with 3D Secure by @k1LoW in https://github.com/pepabo/fincode-go/pull/6
- Add `POST /payments` and `PUT /payments/{id}` paths by @k1LoW in https://github.com/pepabo/fincode-go/pull/7

## [v0.0.1](https://github.com/pepabo/fincode-go/commits/v0.0.1) - 2024-04-06
### Other Changes
- Add test using https://api.test.fincode.jp/v1 by @k1LoW in https://github.com/pepabo/fincode-go/pull/1
- Change package tree by @k1LoW in https://github.com/pepabo/fincode-go/pull/3
