# Changelog

## [0.4.0](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.3.2...v0.4.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* Protocol, ProtocolSOAP, ProtocolREST, WithProtocol, BulkService.Endpoint, Session.SendRequest, Session.Username/Password, the SOAP envelope types, Fault, EnvelopeNamespace, BingNamespace and GetBulkUploadStatusResponse.Errors are removed.

### Features

* remove SOAP transport ([#33](https://github.com/rudderlabs/bing-ads-go-sdk/issues/33)) ([f2478bc](https://github.com/rudderlabs/bing-ads-go-sdk/commit/f2478bc41fa92812ae8f2f540c95ff02b8b3d370))

## [0.3.2](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.3.1...v0.3.2) (2026-12-16)


### Bug Fixes

* **deps:** move golang.org/x/oauth2 to a fixed version and follow the CI standard ([#36](https://github.com/rudderlabs/bing-ads-go-sdk/issues/36)) ([ae4e35f](https://github.com/rudderlabs/bing-ads-go-sdk/commit/ae4e35f9db8c3260496a72365b2518a6da16506c))

## [0.3.1](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.3.0...v0.3.1) (2026-12-15)


### Miscellaneous

* **ci:** remove pr-description-enforcer workflow ([#34](https://github.com/rudderlabs/bing-ads-go-sdk/issues/34)) ([2a82b96](https://github.com/rudderlabs/bing-ads-go-sdk/commit/2a82b968ee9450a0129afeaa60aa5bcaa4daca82))

## [0.3.0](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.2.3...v0.3.0) (2026-11-13)


### Features

* add REST transport for bulk upload calls ([c0aa685](https://github.com/rudderlabs/bing-ads-go-sdk/commit/c0aa685362aec67f4dfe5f37db15ff63dbb72ea7))
* add REST transport for bulk upload calls ([c0aa685](https://github.com/rudderlabs/bing-ads-go-sdk/commit/c0aa685362aec67f4dfe5f37db15ff63dbb72ea7))


### Bug Fixes

* **vuln:** pin and bump action refs (SEC-171) ([#22](https://github.com/rudderlabs/bing-ads-go-sdk/issues/22)) ([495b75e](https://github.com/rudderlabs/bing-ads-go-sdk/commit/495b75ec15b12d52d9f4442323c71989d248b5ef))


### Miscellaneous

* apply security best practices from step security ([#14](https://github.com/rudderlabs/bing-ads-go-sdk/issues/14)) ([55d33ba](https://github.com/rudderlabs/bing-ads-go-sdk/commit/55d33ba75a598a8f694fae888196f5681bce2a23))
* apply security best practices from step security ([#18](https://github.com/rudderlabs/bing-ads-go-sdk/issues/18)) ([975f0c8](https://github.com/rudderlabs/bing-ads-go-sdk/commit/975f0c8993aac3f564f846488b7bcb53b9e3f11a))
* **ci:** move the PR title check to check-pr-title v2.0.3 ([#29](https://github.com/rudderlabs/bing-ads-go-sdk/issues/29)) ([623b160](https://github.com/rudderlabs/bing-ads-go-sdk/commit/623b160f58be9c03bd4394da7084914362ff8d53))
* update release-please workflow to enhance security and change package name ([#19](https://github.com/rudderlabs/bing-ads-go-sdk/issues/19)) ([e9dfc73](https://github.com/rudderlabs/bing-ads-go-sdk/commit/e9dfc73e60161d3c703bfdf0e4409bb610a966b2))
* upgrade golangci-lint to v2.14.0 and bump golang.org/x/net to v0.55.0 ([#32](https://github.com/rudderlabs/bing-ads-go-sdk/issues/32)) ([ad205f4](https://github.com/rudderlabs/bing-ads-go-sdk/commit/ad205f400dfb5382f6cd9d3cc68d15de1fad8384))
* **vuln:** scope workflow permissions to least privilege (SEC-167) ([#25](https://github.com/rudderlabs/bing-ads-go-sdk/issues/25)) ([b45208e](https://github.com/rudderlabs/bing-ads-go-sdk/commit/b45208e716cbd3c342fbd48dd3b9660d96dc2ed4))
* **vuln:** zizmor --fix=all findings (SEC-199) ([#24](https://github.com/rudderlabs/bing-ads-go-sdk/issues/24)) ([3b1c628](https://github.com/rudderlabs/bing-ads-go-sdk/commit/3b1c62867170dc8a2aab8008e1592d78c3ab0635))

## [0.2.3](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.2.2...v0.2.3) (2024-07-22)


### Miscellaneous

* update mock dependency to uber mock from gomock ([#12](https://github.com/rudderlabs/bing-ads-go-sdk/issues/12)) ([04bc329](https://github.com/rudderlabs/bing-ads-go-sdk/commit/04bc32985389e7b4bc13005ba53cc19a539faff0))

## [0.2.2](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.2.1...v0.2.2) (2024-06-11)


### Miscellaneous

* **deps:** bump golang.org/x/net from 0.9.0 to 0.23.0 ([5311da4](https://github.com/rudderlabs/bing-ads-go-sdk/commit/5311da4a146fc11b30a3ca238d4c7af86fa40282))
* **deps:** bump google.golang.org/protobuf from 1.28.0 to 1.33.0 ([ea3b035](https://github.com/rudderlabs/bing-ads-go-sdk/commit/ea3b035b59f5b714b61f950b20816ab33c864476))

## [0.2.1](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.2.0...v0.2.1) (2024-01-15)


### Miscellaneous

* add a small test to this repo ([#7](https://github.com/rudderlabs/bing-ads-go-sdk/issues/7)) ([02c05a9](https://github.com/rudderlabs/bing-ads-go-sdk/commit/02c05a924c2ac0268beae1b0dd39785b7834326f))

## [0.2.0](https://github.com/rudderlabs/bing-ads-go-sdk/compare/v0.1.0...v0.2.0) (2023-07-25)


### Features

* add error on empty uploadUrl and empty trackingId ([051ee7c](https://github.com/rudderlabs/bing-ads-go-sdk/commit/051ee7c1acbae8537c6a7032fa3fe38eb3d7887a))

## 0.1.0 (2023-06-23)


### Features

* add file upload support ([feae1c9](https://github.com/rudderlabs/bing-ads-go-sdk/commit/feae1c9c0ffe044aac372418cca3ddf1113be015))
* add get bulk upload url api support ([8a23e71](https://github.com/rudderlabs/bing-ads-go-sdk/commit/8a23e71d8fa1308cce5f98682011663a4064e977))
* add tokenSource in sessionConfig ([#1](https://github.com/rudderlabs/bing-ads-go-sdk/issues/1)) ([532ead4](https://github.com/rudderlabs/bing-ads-go-sdk/commit/532ead458eefbdaa8c58cfcd324434a1608ef4ac))
* adding workflows ([#2](https://github.com/rudderlabs/bing-ads-go-sdk/issues/2)) ([d6e88c7](https://github.com/rudderlabs/bing-ads-go-sdk/commit/d6e88c72e33f223bf653cf5900866c2ba8e2ef2e))


### Bug Fixes

* fixing lint issues ([#3](https://github.com/rudderlabs/bing-ads-go-sdk/issues/3)) ([bef551f](https://github.com/rudderlabs/bing-ads-go-sdk/commit/bef551f6d7162bac198c56eadaa9253e57d2d0bc))


### Miscellaneous

* oauth2 generate token function ([3c55407](https://github.com/rudderlabs/bing-ads-go-sdk/commit/3c5540784a3c8c64c4948e8c35b391743170ac4e))
