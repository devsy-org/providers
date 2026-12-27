# Changelog

## [2.0.0](https://github.com/devsy-org/providers/compare/civo-v1.2.1...civo-v2.0.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* AWS_, AZURE_ and CIVO_ prefixes are dropped from option names, for example AWS_DISK_SIZE is now DISK_SIZE. AWS_REGION, AWS_PROFILE, the AWS access keys, AZURE_SUBSCRIPTION_ID and CIVO_API_KEY are unchanged. Set options again after updating.

### Features

* use plain option names on the AWS, Azure and Civo providers ([#65](https://github.com/devsy-org/providers/issues/65)) ([c956094](https://github.com/devsy-org/providers/commit/c9560949a58460d24ae8549d4f593b465c890674))

## [1.2.1](https://github.com/devsy-org/providers/compare/civo-v1.2.0...civo-v1.2.1) (2026-12-27)


### Bug Fixes

* clean up after failed Civo and DigitalOcean machine operations (not tried on a real cloud account) ([#54](https://github.com/devsy-org/providers/issues/54)) ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))
* tested against local fakes only, not on a real Civo or DigitalOcean account ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))
* to go back to the previous version run `devsy provider set-source <name> devsy-org/devsy-provider-<civo or digitalocean>[@v1](https://github.com/v1).2.0` ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))

## [1.2.0](https://github.com/devsy-org/providers/compare/civo-v1.1.22...civo-v1.2.0) (2026-12-24)


### Features

* add small, medium and large machine profiles to more cloud providers ([#29](https://github.com/devsy-org/providers/issues/29)) ([7bdcfbd](https://github.com/devsy-org/providers/commit/7bdcfbd9044c1301e14d9afedf70e2181537d03e))

## [1.1.22](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.21...v1.1.22) (2026-12-22)


### Bug Fixes

* correct broken provider icon URLs ([#11](https://github.com/devsy-org/devsy-provider-civo/issues/11)) ([8a4b385](https://github.com/devsy-org/devsy-provider-civo/commit/8a4b385707d46b1baae816ab65f082838430ec31))

## [1.1.21](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.20...v1.1.21) (2026-10-23)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.24.0 ([#97](https://github.com/devsy-org/devsy-provider-civo/issues/97)) ([0fbde5f](https://github.com/devsy-org/devsy-provider-civo/commit/0fbde5fb5eee50219ca1580db15780e3f5c3eaa1))

## [1.1.20](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.19...v1.1.20) (2026-10-23)


### Bug Fixes

* **deps:** update module github.com/civo/civogo to v0.7.5 ([#95](https://github.com/devsy-org/devsy-provider-civo/issues/95)) ([9bef256](https://github.com/devsy-org/devsy-provider-civo/commit/9bef256eb4785d637e9d123979b10eb8539f7a20))

## [1.1.19](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.18...v1.1.19) (2026-08-11)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.55.0 ([#73](https://github.com/devsy-org/devsy-provider-civo/issues/73)) ([88b9ab7](https://github.com/devsy-org/devsy-provider-civo/commit/88b9ab78ea58d0b77ab7ceb0bba2cd1c8e47074b))

## [1.1.18](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.17...v1.1.18) (2026-08-09)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.15.0 ([#71](https://github.com/devsy-org/devsy-provider-civo/issues/71)) ([51f8a20](https://github.com/devsy-org/devsy-provider-civo/commit/51f8a20552dba4de2de6fab347c6d50d6d393c74))

## [1.1.17](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.16...v1.1.17) (2026-08-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.14.1 ([#68](https://github.com/devsy-org/devsy-provider-civo/issues/68)) ([18d8401](https://github.com/devsy-org/devsy-provider-civo/commit/18d84013f7938d2c20a88e292f1ce18d908b4814))

## [1.1.16](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.15...v1.1.16) (2026-08-03)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.13.0 ([#66](https://github.com/devsy-org/devsy-provider-civo/issues/66)) ([40369ec](https://github.com/devsy-org/devsy-provider-civo/commit/40369ecef42647318a80ba3a7f56a9d5d15fdd1e))

## [1.1.15](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.14...v1.1.15) (2026-08-01)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.1 ([#64](https://github.com/devsy-org/devsy-provider-civo/issues/64)) ([7f25b14](https://github.com/devsy-org/devsy-provider-civo/commit/7f25b14f13ec9f2185fdad83ecfa0ff7f10be963))

## [1.1.14](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.13...v1.1.14) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.0 ([#61](https://github.com/devsy-org/devsy-provider-civo/issues/61)) ([77013df](https://github.com/devsy-org/devsy-provider-civo/commit/77013df24becc18d0e8b5d66a3ae685a39352750))

## [1.1.13](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.12...v1.1.13) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.2 ([#58](https://github.com/devsy-org/devsy-provider-civo/issues/58)) ([6c3d88b](https://github.com/devsy-org/devsy-provider-civo/commit/6c3d88b33310d3095f1429430dc117d05eb65013))

## [1.1.12](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.11...v1.1.12) (2026-07-28)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.0 ([#56](https://github.com/devsy-org/devsy-provider-civo/issues/56)) ([0b07911](https://github.com/devsy-org/devsy-provider-civo/commit/0b0791138cbf1a069eb92fb4f31112a1e7c3956c))

## [1.1.11](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.10...v1.1.11) (2026-07-26)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.10.0 ([#54](https://github.com/devsy-org/devsy-provider-civo/issues/54)) ([eb410cd](https://github.com/devsy-org/devsy-provider-civo/commit/eb410cd8f0d5d7555c888188f90cad857150807d))

## [1.1.10](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.9...v1.1.10) (2026-07-22)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.6.1 ([#52](https://github.com/devsy-org/devsy-provider-civo/issues/52)) ([50d5563](https://github.com/devsy-org/devsy-provider-civo/commit/50d5563323a9ae948a5ddc271ffe1c91da4bed6f))

## [1.1.9](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.8...v1.1.9) (2026-07-17)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.2 ([#48](https://github.com/devsy-org/devsy-provider-civo/issues/48)) ([f059f0b](https://github.com/devsy-org/devsy-provider-civo/commit/f059f0be22eb06b05e3f719fe8167cfe02fc26c5))

## [1.1.8](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.7...v1.1.8) (2026-07-11)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.1 ([#43](https://github.com/devsy-org/devsy-provider-civo/issues/43)) ([984bbf8](https://github.com/devsy-org/devsy-provider-civo/commit/984bbf8ce338ac76e1748e6e0f08acee5b545875))

## [1.1.7](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.6...v1.1.7) (2026-07-11)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.0 ([#41](https://github.com/devsy-org/devsy-provider-civo/issues/41)) ([90cbac2](https://github.com/devsy-org/devsy-provider-civo/commit/90cbac2dbfaf4be97ddf862cb149c68a84c74415))

## [1.1.6](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.5...v1.1.6) (2026-07-08)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.54.0 ([#39](https://github.com/devsy-org/devsy-provider-civo/issues/39)) ([7427256](https://github.com/devsy-org/devsy-provider-civo/commit/742725661a41263879b6b3e23ca8e531bb163a21))

## [1.1.5](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.4...v1.1.5) (2026-07-07)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.4.2 ([#37](https://github.com/devsy-org/devsy-provider-civo/issues/37)) ([ed6a5b5](https://github.com/devsy-org/devsy-provider-civo/commit/ed6a5b50182ae1793f40e439afc712604016735b))

## [1.1.4](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.3...v1.1.4) (2026-07-07)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.4.1 ([#35](https://github.com/devsy-org/devsy-provider-civo/issues/35)) ([3c6d5d0](https://github.com/devsy-org/devsy-provider-civo/commit/3c6d5d06e82bceab9b7bbfc52de4934f43cfeacc))

## [1.1.3](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.2...v1.1.3) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.3.1 ([#33](https://github.com/devsy-org/devsy-provider-civo/issues/33)) ([cda94b5](https://github.com/devsy-org/devsy-provider-civo/commit/cda94b585289cac3006b246628c0e418183d5f10))

## [1.1.2](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.1...v1.1.2) (2026-06-27)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.53.0 ([#24](https://github.com/devsy-org/devsy-provider-civo/issues/24)) ([ae155b1](https://github.com/devsy-org/devsy-provider-civo/commit/ae155b1f5759dcc805284ff42f2817ac4785ba78))

## [1.1.1](https://github.com/devsy-org/devsy-provider-civo/compare/v1.1.0...v1.1.1) (2026-06-27)


### Bug Fixes

* **deps:** update module github.com/civo/civogo to v0.7.2 ([#22](https://github.com/devsy-org/devsy-provider-civo/issues/22)) ([295dd3e](https://github.com/devsy-org/devsy-provider-civo/commit/295dd3e1536fff0f95c4a7221070008cdce42839))

## [1.1.0](https://github.com/devsy-org/devsy-provider-civo/compare/v1.0.0...v1.1.0) (2026-06-26)


### Miscellaneous Chores

* release 1.1.0 ([#14](https://github.com/devsy-org/devsy-provider-civo/issues/14)) ([165659b](https://github.com/devsy-org/devsy-provider-civo/commit/165659b00859f5679ed531a4be7399d3b8011f13))

## 1.0.0 (2026-06-15)


### Bug Fixes

* default to a more sensible instance size ([f119736](https://github.com/devsy-org/devsy-provider-civo/commit/f1197360635e496a25a3f8a697bb7c596efdf765))
* revert to normal start/stop, better performances ([3eb16ae](https://github.com/devsy-org/devsy-provider-civo/commit/3eb16aede0c95d23898d8a188ce578e938922cf8))
* use external volume and destroy/create vm on stop/start in order to consume less ([c323237](https://github.com/devsy-org/devsy-provider-civo/commit/c323237a33d054f9ce7f3b0d0631bf4bcfeff8d9))
* use passwords for ssh commands ([bdbe4a2](https://github.com/devsy-org/devsy-provider-civo/commit/bdbe4a29fba8f5f676ab7713d909c8e386973b82))

## Changelog
