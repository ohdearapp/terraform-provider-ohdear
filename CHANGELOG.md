# Changelog

## [4.0.0](https://github.com/ohdearapp/terraform-provider-ohdear/compare/v3.1.2...v4.0.0) (2026-12-13)


### ⚠ BREAKING CHANGES

* version 4 needs Terraform 1.0 or later.

### Features

* move the provider to terraform-plugin-framework ([c7cb321](https://github.com/ohdearapp/terraform-provider-ohdear/commit/c7cb321e38852d89d07ce69fd98a4eba809d1afb))


### Bug Fixes

* accept a dynamic checks block that is unknown until apply ([53438b8](https://github.com/ohdearapp/terraform-provider-ohdear/commit/53438b87ceec9e4940a69d7c4c291b7796abb8f9))
* explain a failed import of a monitor ID Oh Dear does not know ([916ef8c](https://github.com/ohdearapp/terraform-provider-ohdear/commit/916ef8c4000397506ca6985c849ccd3fa155aff9))
* keep the report recipients when a url change updates the monitor ([a9131e5](https://github.com/ohdearapp/terraform-provider-ohdear/commit/a9131e5d88baa4fcd01b998c975bd74bf2791e62))
* move an ohdear_site with OpenTofu 1.10 to 1.12.3 too ([25b82ca](https://github.com/ohdearapp/terraform-provider-ohdear/commit/25b82cabf231870729f862eb5a39c827bf5895a0))
* refuse a url without a host or with whitespace ([6e0b40d](https://github.com/ohdearapp/terraform-provider-ohdear/commit/6e0b40d1cd6d9449b67111d9769f9f750358b74a))
* refuse team_id = 0 instead of planning to replace the monitor ([803bbbd](https://github.com/ohdearapp/terraform-provider-ohdear/commit/803bbbd38cff78596e00571d582951b24c3f25b6))
* report unexpected provider data instead of panicking ([c153029](https://github.com/ohdearapp/terraform-provider-ohdear/commit/c153029e3b36bd84f95e4b75781e096c818ba655))
* say so when a provider setting is only known after apply ([12309e1](https://github.com/ohdearapp/terraform-provider-ohdear/commit/12309e14c548e7f5ef99a3f6c9437f462aa320ec))


### Refactors

* let forgetIfDeleted write its errors into the read response ([95afac1](https://github.com/ohdearapp/terraform-provider-ohdear/commit/95afac19d21cfd0cf74c3b939f1b09ecc6fde765))
* let the framework turn a missing checks block into an empty list ([3a5eed8](https://github.com/ohdearapp/terraform-provider-ohdear/commit/3a5eed837d05c425e43ed053d34b06111f154641))
* read the two https-only checks by path in ValidateConfig ([34a2ec3](https://github.com/ohdearapp/terraform-provider-ohdear/commit/34a2ec33b9ea2144c0fd77624a69875704f3cddb))
* take the managed check types from the checks block itself ([7c845a4](https://github.com/ohdearapp/terraform-provider-ohdear/commit/7c845a4d4729ca64b873c723da067d9a8f0b72bb))
* use cmp.Or for the environment fallback ([a5ca05d](https://github.com/ohdearapp/terraform-provider-ohdear/commit/a5ca05d67e03d2280765e33b97e84061c27c85b5))

## [3.1.2](https://github.com/ohdearapp/terraform-provider-ohdear/compare/v3.1.1...v3.1.2) (2026-12-13)


### Bug Fixes

* build releases with the latest Go 1.26 patch release ([112c438](https://github.com/ohdearapp/terraform-provider-ohdear/commit/112c43885b14bcdbcf67d8e92640858cc6184ff3))
* drop a monitor deleted outside Terraform from the state ([53af76f](https://github.com/ohdearapp/terraform-provider-ohdear/commit/53af76faf3443c51dd685c2fc941a9e39cffbbea))
* fail a delete that gets a 404 instead of reporting success ([d4ab008](https://github.com/ohdearapp/terraform-provider-ohdear/commit/d4ab008132984eeadb30c16daaa6b971377a5af5))
* keep a monitor in the state when the token cannot access its team ([79a0319](https://github.com/ohdearapp/terraform-provider-ohdear/commit/79a03192aca1a93a121b6f07eed305aacc7426c7))
* keep the API token out of debug logs ([a5d899c](https://github.com/ohdearapp/terraform-provider-ohdear/commit/a5d899c6682ae03b003638224286c254a8f85dd0))
* mark api_token as sensitive ([7fb4495](https://github.com/ohdearapp/terraform-provider-ohdear/commit/7fb44957a74c896f14c1ed3de054eae75287e0e9))
* never enable or disable the performance check directly ([46a514c](https://github.com/ohdearapp/terraform-provider-ohdear/commit/46a514c10d364469c82351aaa51993bae0feff3e))
* only treat the API's own 404 as a deleted monitor ([9a58ace](https://github.com/ohdearapp/terraform-provider-ohdear/commit/9a58acee9dbb58f21e5ffc2882215aca694e5fa9))
* plan a monitor whose url or team_id is only known at apply time ([7f27beb](https://github.com/ohdearapp/terraform-provider-ohdear/commit/7f27beb3af536b4f6d01c47a2ade35a4e92dea70))
* return an error instead of crashing on a non-JSON error response ([0af8175](https://github.com/ohdearapp/terraform-provider-ohdear/commit/0af8175a1355172c1357e87b922cfc2627f1b218))
* set the default team_id before leaving the checks unknown ([44016ad](https://github.com/ohdearapp/terraform-provider-ohdear/commit/44016adfd89609d1619076c0ae9802a506559687))
* show API errors without a repeated status code and in a stable order ([94a0ca8](https://github.com/ohdearapp/terraform-provider-ohdear/commit/94a0ca8a0efd3caa9d24104c0156075d65563e0b))
* stop switching off checks that the checks block cannot set ([29c180a](https://github.com/ohdearapp/terraform-provider-ohdear/commit/29c180ada8fe8f32edda2402a3e2f287e227b635))
* time out API calls after a minute ([91cca12](https://github.com/ohdearapp/terraform-provider-ohdear/commit/91cca12c6b83123eb64d145e2b0ced68f8e97f99))


### Dependency Updates

* bump golang.org/x/net to v0.64.0 ([b80f9a5](https://github.com/ohdearapp/terraform-provider-ohdear/commit/b80f9a5022b9a06a1f5fbb72364dbba476f0d767))


### Refactors

* build ohdear_site from the ohdear_monitor resource ([2a6983a](https://github.com/ohdearapp/terraform-provider-ohdear/commit/2a6983a0edfdd9699bde3aac208882e904dd8096))
* flatten the loop that syncs checks ([8dcc978](https://github.com/ohdearapp/terraform-provider-ohdear/commit/8dcc978cfbf3da7e31083c16097a4418b8b28ab0))
* remove a test that cannot fail and a version field nothing reads ([3f83ea9](https://github.com/ohdearapp/terraform-provider-ohdear/commit/3f83ea97931f7921c6354cdaef09f80d28dd2a8b))

## [3.1.1](https://github.com/ohdearapp/terraform-provider-ohdear/compare/v3.1.0...v3.1.1) (2026-12-11)


### Dependency Updates

* bump terraform-plugin-sdk to 2.41.1, testify to 1.12.1 and httpmock to 1.4.2 ([#7](https://github.com/ohdearapp/terraform-provider-ohdear/issues/7)) ([44edd2b](https://github.com/ohdearapp/terraform-provider-ohdear/commit/44edd2b30077da2e39ce3872290d5c945b2760b6))

## [3.1.0](https://github.com/ohdearapp/terraform-provider-ohdear/compare/v3.0.5...v3.1.0) (2026-12-11)


### Features

* publish the provider as ohdearapp/ohdear ([5c77b13](https://github.com/ohdearapp/terraform-provider-ohdear/commit/5c77b13e969f2eb6c8604f2db75d3c74c3506651))

## [3.0.5](https://github.com/articulate/terraform-provider-ohdear/compare/v3.0.4...v3.0.5) (2026-06-02)


### Dependency Updates

* bump the terraform group with 2 updates ([#186](https://github.com/articulate/terraform-provider-ohdear/issues/186)) ([c92d124](https://github.com/articulate/terraform-provider-ohdear/commit/c92d124f4a3c516ab60bc0ab8621959b3466a3c2))

## [3.0.4](https://github.com/articulate/terraform-provider-ohdear/compare/v3.0.3...v3.0.4) (2026-04-13)


### Dependency Updates

* bump github.com/go-resty/resty/v2 from 2.17.1 to 2.17.2 ([#183](https://github.com/articulate/terraform-provider-ohdear/issues/183)) ([63568b5](https://github.com/articulate/terraform-provider-ohdear/commit/63568b5103f7bf9f55d88b49bd30f7e32da52e47))
* bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.39.0 to 2.40.0 in the terraform group ([#182](https://github.com/articulate/terraform-provider-ohdear/issues/182)) ([0c3fcdf](https://github.com/articulate/terraform-provider-ohdear/commit/0c3fcdf45147d08d7febd15870ac26ed22297623))

## [3.0.3](https://github.com/articulate/terraform-provider-ohdear/compare/v3.0.2...v3.0.3) (2026-03-02)


### Dependency Updates

* bump github.com/go-resty/resty/v2 from 2.16.5 to 2.17.1 ([#176](https://github.com/articulate/terraform-provider-ohdear/issues/176)) ([3643790](https://github.com/articulate/terraform-provider-ohdear/commit/3643790845564173881e79bb0d9d6e533b228904))
* bump the terraform group across 1 directory with 2 updates ([#179](https://github.com/articulate/terraform-provider-ohdear/issues/179)) ([7d87ebe](https://github.com/articulate/terraform-provider-ohdear/commit/7d87ebecefd465922f03258fdbdc40b5c18d9d04))


### Refactors

* add more rules to golangci-lint and address them ([#178](https://github.com/articulate/terraform-provider-ohdear/issues/178)) ([1f6f83c](https://github.com/articulate/terraform-provider-ohdear/commit/1f6f83c40795a3f5887132f07dbcc90ffd9db719))

## [3.0.2](https://github.com/articulate/terraform-provider-ohdear/compare/v3.0.1...v3.0.2) (2025-10-08)


### Dependency Updates

* bump the terraform group with 2 updates ([#171](https://github.com/articulate/terraform-provider-ohdear/issues/171)) ([f9944fd](https://github.com/articulate/terraform-provider-ohdear/commit/f9944fd54530f0266a275b4bada072b755f32ba7))

## [3.0.1](https://github.com/articulate/terraform-provider-ohdear/compare/v3.0.0...v3.0.1) (2025-09-02)


### Dependency Updates

* bump the terraform group across 1 directory with 2 updates ([#162](https://github.com/articulate/terraform-provider-ohdear/issues/162)) ([c6aa173](https://github.com/articulate/terraform-provider-ohdear/commit/c6aa173b6d6432a287a844c39a218088b5db2c2c))
* bump the test group with 2 updates ([#167](https://github.com/articulate/terraform-provider-ohdear/issues/167)) ([601268f](https://github.com/articulate/terraform-provider-ohdear/commit/601268f35d7114037bdc948300f0baa59915fa8a))

## [3.0.0](https://github.com/articulate/terraform-provider-ohdear/compare/v2.3.0...v3.0.0) (2025-08-28)


### ⚠ BREAKING CHANGES

* deprecate ohdear_site in favor of new ohdear_monitor ([#165](https://github.com/articulate/terraform-provider-ohdear/issues/165))

### Features

* deprecate ohdear_site in favor of new ohdear_monitor ([#165](https://github.com/articulate/terraform-provider-ohdear/issues/165)) ([935bdc0](https://github.com/articulate/terraform-provider-ohdear/commit/935bdc0b1f351de92156edc971e3fb5407cb5794))

## [2.3.0](https://github.com/articulate/terraform-provider-ohdear/compare/v2.2.4...v2.3.0) (2025-05-08)


### Features

* upgrade golangci-lint to v2 ([#155](https://github.com/articulate/terraform-provider-ohdear/issues/155)) ([f8c71e7](https://github.com/articulate/terraform-provider-ohdear/commit/f8c71e7465bd6e7c8b33ae80e02af2c38b40d8c2))


### Dependency Updates

* bump github.com/go-resty/resty/v2 from 2.16.2 to 2.16.5 ([#150](https://github.com/articulate/terraform-provider-ohdear/issues/150)) ([b2abd2b](https://github.com/articulate/terraform-provider-ohdear/commit/b2abd2b8a5f752e95ed5a6ad8191f0bebfa2182a))
* bump github.com/jarcoal/httpmock from 1.3.1 to 1.4.0 in the test group ([#157](https://github.com/articulate/terraform-provider-ohdear/issues/157)) ([9486df3](https://github.com/articulate/terraform-provider-ohdear/commit/9486df35bf2eea4e504ed04950c610ae1d90dc1b))
* bump the terraform group with 2 updates ([#152](https://github.com/articulate/terraform-provider-ohdear/issues/152)) ([9555346](https://github.com/articulate/terraform-provider-ohdear/commit/9555346de8d58320f75fd5440255edad880d3a41))

## [2.2.4](https://github.com/articulate/terraform-provider-ohdear/compare/v2.2.3...v2.2.4) (2024-12-04)


### Dependency Updates

* bump github.com/go-resty/resty/v2 from 2.15.3 to 2.16.2 ([#145](https://github.com/articulate/terraform-provider-ohdear/issues/145)) ([73f4759](https://github.com/articulate/terraform-provider-ohdear/commit/73f4759f6972662f1ce9765df2e55dcf4cb15f0e))
* bump github.com/hashicorp/terraform-plugin-docs from 0.19.4 to 0.20.1 in the terraform group ([#143](https://github.com/articulate/terraform-provider-ohdear/issues/143)) ([2afc59e](https://github.com/articulate/terraform-provider-ohdear/commit/2afc59ee8d35d0be52a4e747b4cc0393cb63e324))
* bump github.com/stretchr/testify from 1.9.0 to 1.10.0 in the test group ([#144](https://github.com/articulate/terraform-provider-ohdear/issues/144)) ([e3a37fe](https://github.com/articulate/terraform-provider-ohdear/commit/e3a37fee61efae433d33aaadee54b8e7ec2f86bd))

## [2.2.3](https://github.com/articulate/terraform-provider-ohdear/compare/v2.2.2...v2.2.3) (2024-11-14)


### Dependency Updates

* bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.34.0 to 2.35.0 in the terraform group ([#140](https://github.com/articulate/terraform-provider-ohdear/issues/140)) ([c287ddd](https://github.com/articulate/terraform-provider-ohdear/commit/c287dddfda55c98c0907c819579a6d85ca640634))

## [2.2.2](https://github.com/articulate/terraform-provider-ohdear/compare/v2.2.1...v2.2.2) (2024-10-25)


### Continuous Integration

* **release:** create goreleaser workflow that runs on tags ([#137](https://github.com/articulate/terraform-provider-ohdear/issues/137)) ([38be960](https://github.com/articulate/terraform-provider-ohdear/commit/38be96010719ad3e1a220e6456171ce86d8798ae))

## [2.2.1](https://github.com/articulate/terraform-provider-ohdear/compare/v2.2.0...v2.2.1) (2024-10-25)


### Continuous Integration

* **release:** create tag for goreleaser ([#135](https://github.com/articulate/terraform-provider-ohdear/issues/135)) ([66c4937](https://github.com/articulate/terraform-provider-ohdear/commit/66c493735fa86d71be5e23f7c73d1798adbb5579))

## [2.2.0](https://github.com/articulate/terraform-provider-ohdear/compare/v2.1.13...v2.2.0) (2024-10-25)


### Features

* **golang:** bumps to version 1.23 ([f8b0244](https://github.com/articulate/terraform-provider-ohdear/commit/f8b0244ba83492e74ff2b4bb232cacf0f8bcbfdc))


### Dependency Updates

* bump github.com/go-resty/resty/v2 from 2.13.1 to 2.15.3 ([#131](https://github.com/articulate/terraform-provider-ohdear/issues/131)) ([2d71685](https://github.com/articulate/terraform-provider-ohdear/commit/2d716850f8742e7bf2205f99e54633c96bfb97c0))
