# Changelog

## [1.2.1](https://github.com/devsy-org/providers/compare/digitalocean-v1.2.0...digitalocean-v1.2.1) (2026-12-27)


### Bug Fixes

* clean up after failed Civo and DigitalOcean machine operations (not tried on a real cloud account) ([#54](https://github.com/devsy-org/providers/issues/54)) ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))
* tested against local fakes only, not on a real Civo or DigitalOcean account ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))
* to go back to the previous version run `devsy provider set-source <name> devsy-org/devsy-provider-<civo or digitalocean>[@v1](https://github.com/v1).2.0` ([e17f566](https://github.com/devsy-org/providers/commit/e17f5661140b0d79b11e69c8843dbf52e0f61803))

## [1.2.0](https://github.com/devsy-org/providers/compare/digitalocean-v1.1.31...digitalocean-v1.2.0) (2026-12-24)


### Features

* add small, medium and large machine profiles to more cloud providers ([#29](https://github.com/devsy-org/providers/issues/29)) ([7bdcfbd](https://github.com/devsy-org/providers/commit/7bdcfbd9044c1301e14d9afedf70e2181537d03e))

## [1.1.31](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.30...v1.1.31) (2026-12-22)


### Bug Fixes

* correct broken provider icon URLs ([#11](https://github.com/devsy-org/devsy-provider-digitalocean/issues/11)) ([9d59b85](https://github.com/devsy-org/devsy-provider-digitalocean/commit/9d59b8597f18f93c2f6b24feee3e58d5ac283920))

## [1.1.30](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.29...v1.1.30) (2026-12-09)


### Bug Fixes

* **log:** restore DEVSY_DEBUG fallback for log level resolution ([#121](https://github.com/devsy-org/devsy-provider-digitalocean/issues/121)) ([9d551ce](https://github.com/devsy-org/devsy-provider-digitalocean/commit/9d551ce9c7d3f84354f177f991d2b1a02ff6a0f6))

## [1.1.29](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.28...v1.1.29) (2026-10-23)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.58.0 ([#114](https://github.com/devsy-org/devsy-provider-digitalocean/issues/114)) ([c30d594](https://github.com/devsy-org/devsy-provider-digitalocean/commit/c30d594054b1c72d1c99fb4e871c312abbc624cb))

## [1.1.28](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.27...v1.1.28) (2026-10-23)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.232.0 ([#112](https://github.com/devsy-org/devsy-provider-digitalocean/issues/112)) ([5f648ad](https://github.com/devsy-org/devsy-provider-digitalocean/commit/5f648ad2c549206e9af578bf237a9b1e5e3cd42a))

## [1.1.27](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.26...v1.1.27) (2026-10-23)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.24.0 ([#110](https://github.com/devsy-org/devsy-provider-digitalocean/issues/110)) ([bb58186](https://github.com/devsy-org/devsy-provider-digitalocean/commit/bb58186e166512ea6a3b3636091502a3339af7b6))

## [1.1.26](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.25...v1.1.26) (2026-08-12)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.55.0 ([#88](https://github.com/devsy-org/devsy-provider-digitalocean/issues/88)) ([b627487](https://github.com/devsy-org/devsy-provider-digitalocean/commit/b627487254ee1fe6d4d5cce546092da574359558))

## [1.1.25](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.24...v1.1.25) (2026-08-10)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.15.0 ([#85](https://github.com/devsy-org/devsy-provider-digitalocean/issues/85)) ([b397866](https://github.com/devsy-org/devsy-provider-digitalocean/commit/b3978667cdac09ff44b11ea96f3744aa7d26237b))
* **deps:** update module github.com/digitalocean/godo to v1.204.0 ([#87](https://github.com/devsy-org/devsy-provider-digitalocean/issues/87)) ([7fa33d1](https://github.com/devsy-org/devsy-provider-digitalocean/commit/7fa33d1f6a7f7b49486420bc98c2fd6d17742109))

## [1.1.24](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.23...v1.1.24) (2026-08-05)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.203.0 ([#82](https://github.com/devsy-org/devsy-provider-digitalocean/issues/82)) ([ac85d9d](https://github.com/devsy-org/devsy-provider-digitalocean/commit/ac85d9d1cb50bd95f1a6f6a45cec6e191d9265ba))

## [1.1.23](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.22...v1.1.23) (2026-08-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.14.1 ([#80](https://github.com/devsy-org/devsy-provider-digitalocean/issues/80)) ([71183eb](https://github.com/devsy-org/devsy-provider-digitalocean/commit/71183eb25eab4463fdf74248c5e9af54cdf76923))

## [1.1.22](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.21...v1.1.22) (2026-08-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.14.0 ([#78](https://github.com/devsy-org/devsy-provider-digitalocean/issues/78)) ([e80366d](https://github.com/devsy-org/devsy-provider-digitalocean/commit/e80366d43df8e2bf14d1ad2f34fef35f01ea4a7d))

## [1.1.21](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.20...v1.1.21) (2026-08-03)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.13.0 ([#76](https://github.com/devsy-org/devsy-provider-digitalocean/issues/76)) ([41add98](https://github.com/devsy-org/devsy-provider-digitalocean/commit/41add9896eeea4d1ca3e3d5294f2c5a13a719bba))

## [1.1.20](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.19...v1.1.20) (2026-08-01)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.1 ([#74](https://github.com/devsy-org/devsy-provider-digitalocean/issues/74)) ([fd965cb](https://github.com/devsy-org/devsy-provider-digitalocean/commit/fd965cb5af22a731e1c1b6ccdec7ae285b457d99))

## [1.1.19](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.18...v1.1.19) (2026-07-30)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.202.0 ([#72](https://github.com/devsy-org/devsy-provider-digitalocean/issues/72)) ([ebd656a](https://github.com/devsy-org/devsy-provider-digitalocean/commit/ebd656a2fbcb05ac0582f77448dbf3f97d0b7833))

## [1.1.18](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.17...v1.1.18) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.0 ([#69](https://github.com/devsy-org/devsy-provider-digitalocean/issues/69)) ([04cf11c](https://github.com/devsy-org/devsy-provider-digitalocean/commit/04cf11c86c09b7263389f4681875535807decb33))

## [1.1.17](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.16...v1.1.17) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.2 ([#67](https://github.com/devsy-org/devsy-provider-digitalocean/issues/67)) ([921d2ee](https://github.com/devsy-org/devsy-provider-digitalocean/commit/921d2ee83d0ebf0614c7aa56fd524410b331d6c2))

## [1.1.16](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.15...v1.1.16) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.1 ([#64](https://github.com/devsy-org/devsy-provider-digitalocean/issues/64)) ([e24a7b9](https://github.com/devsy-org/devsy-provider-digitalocean/commit/e24a7b9033086ec8e159b81d84e768109bd48807))

## [1.1.15](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.14...v1.1.15) (2026-07-28)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.0 ([#62](https://github.com/devsy-org/devsy-provider-digitalocean/issues/62)) ([cdc9ad4](https://github.com/devsy-org/devsy-provider-digitalocean/commit/cdc9ad42662f61cb55bfcd5c5980eb47c1385f9f))

## [1.1.14](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.13...v1.1.14) (2026-07-26)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.10.0 ([#60](https://github.com/devsy-org/devsy-provider-digitalocean/issues/60)) ([3774f9d](https://github.com/devsy-org/devsy-provider-digitalocean/commit/3774f9d33a288524975ae1e4fb97ae52217be5bb))

## [1.1.13](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.12...v1.1.13) (2026-07-24)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.201.0 ([#58](https://github.com/devsy-org/devsy-provider-digitalocean/issues/58)) ([88a7ca1](https://github.com/devsy-org/devsy-provider-digitalocean/commit/88a7ca1c99b1164f64b695d0d86105f7e230668f))

## [1.1.12](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.11...v1.1.12) (2026-07-22)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.200.0 ([#56](https://github.com/devsy-org/devsy-provider-digitalocean/issues/56)) ([76d58d1](https://github.com/devsy-org/devsy-provider-digitalocean/commit/76d58d1d8c61db9d15a40e7b8e008bf0ae07aff3))

## [1.1.11](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.10...v1.1.11) (2026-07-22)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.6.1 ([#54](https://github.com/devsy-org/devsy-provider-digitalocean/issues/54)) ([2e835d2](https://github.com/devsy-org/devsy-provider-digitalocean/commit/2e835d20fdd09ca516ef7b6124243463d7a5b991))

## [1.1.10](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.9...v1.1.10) (2026-07-17)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.2 ([#50](https://github.com/devsy-org/devsy-provider-digitalocean/issues/50)) ([075dcb1](https://github.com/devsy-org/devsy-provider-digitalocean/commit/075dcb10061418e8fe7db533a53202fee5666fb1))

## [1.1.9](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.8...v1.1.9) (2026-07-15)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.199.0 ([#46](https://github.com/devsy-org/devsy-provider-digitalocean/issues/46)) ([3f6e2ec](https://github.com/devsy-org/devsy-provider-digitalocean/commit/3f6e2ecfc9014f6ff3c31f119f9b1c7ea6a34335))

## [1.1.8](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.7...v1.1.8) (2026-07-11)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.1 ([#43](https://github.com/devsy-org/devsy-provider-digitalocean/issues/43)) ([cbe74b4](https://github.com/devsy-org/devsy-provider-digitalocean/commit/cbe74b44b7d65ffb904fa6c71815f145546b2773))

## [1.1.7](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.6...v1.1.7) (2026-07-08)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.54.0 ([#41](https://github.com/devsy-org/devsy-provider-digitalocean/issues/41)) ([ee71139](https://github.com/devsy-org/devsy-provider-digitalocean/commit/ee711399ee677f735ed08e037422134d3deb0a13))

## [1.1.6](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.5...v1.1.6) (2026-07-07)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.4.2 ([#39](https://github.com/devsy-org/devsy-provider-digitalocean/issues/39)) ([abce92c](https://github.com/devsy-org/devsy-provider-digitalocean/commit/abce92c7cfa5beba7f7c6130fefd566eabf988de))

## [1.1.5](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.4...v1.1.5) (2026-07-07)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.198.0 ([#37](https://github.com/devsy-org/devsy-provider-digitalocean/issues/37)) ([bc228f7](https://github.com/devsy-org/devsy-provider-digitalocean/commit/bc228f7ffaf04a3295074885e13b2ea0e1db7529))

## [1.1.4](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.3...v1.1.4) (2026-07-07)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.4.1 ([#35](https://github.com/devsy-org/devsy-provider-digitalocean/issues/35)) ([775cdc5](https://github.com/devsy-org/devsy-provider-digitalocean/commit/775cdc5bb0e107453cd5a411465a1a85bc1ec683))

## [1.1.3](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.2...v1.1.3) (2026-07-03)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.3.1 ([#33](https://github.com/devsy-org/devsy-provider-digitalocean/issues/33)) ([a74b779](https://github.com/devsy-org/devsy-provider-digitalocean/commit/a74b77974a6cc32b7049d6a311270fa0669788b8))

## [1.1.2](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.1...v1.1.2) (2026-06-27)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.53.0 ([#24](https://github.com/devsy-org/devsy-provider-digitalocean/issues/24)) ([344b54d](https://github.com/devsy-org/devsy-provider-digitalocean/commit/344b54d58d36bcefd8df80b3c67f27397009528c))

## [1.1.1](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.1.0...v1.1.1) (2026-06-27)


### Bug Fixes

* **deps:** update module github.com/digitalocean/godo to v1.197.0 ([#22](https://github.com/devsy-org/devsy-provider-digitalocean/issues/22)) ([2582af7](https://github.com/devsy-org/devsy-provider-digitalocean/commit/2582af74ccb27384131a43013e8c928bc0cfa2fb))

## [1.1.0](https://github.com/devsy-org/devsy-provider-digitalocean/compare/v1.0.0...v1.1.0) (2026-06-26)


### Miscellaneous Chores

* release 1.1.0 ([#15](https://github.com/devsy-org/devsy-provider-digitalocean/issues/15)) ([757cafc](https://github.com/devsy-org/devsy-provider-digitalocean/commit/757cafcb951661e1aacff16ebcfe190e56b436c2))

## 1.0.0 (2026-05-31)


### Features

* add digitalocean init ([a067b00](https://github.com/devsy-org/devsy-provider-digitalocean/commit/a067b00b7b0ae170605e369c13b059c5b0a16b0d))
* add goreleaser + release-please for automated releases ([#6](https://github.com/devsy-org/devsy-provider-digitalocean/issues/6)) ([b0518de](https://github.com/devsy-org/devsy-provider-digitalocean/commit/b0518dee76a076a09c42fce117ab766bbfdc3cef))
* reload ssh service ([ab484a5](https://github.com/devsy-org/devsy-provider-digitalocean/commit/ab484a50c7c7630fc59e814008a72732a7a1b04e))
* update to devsy provider format ([#1](https://github.com/devsy-org/devsy-provider-digitalocean/issues/1)) ([aa2d323](https://github.com/devsy-org/devsy-provider-digitalocean/commit/aa2d3234281ce2976229b70f354e8c67cd214a8b))


### Bug Fixes

* add suggestion list for images ([f3fba01](https://github.com/devsy-org/devsy-provider-digitalocean/commit/f3fba0147d97e43258769010a7523119b2b0b888))
* add suggestion list for images ([c7021c3](https://github.com/devsy-org/devsy-provider-digitalocean/commit/c7021c3b5289293c8e14928ab80a7b14dee4c326))
* allow port 22 ([b43f5a5](https://github.com/devsy-org/devsy-provider-digitalocean/commit/b43f5a5b03d37a6f6a1d4c4b1f7da19a22ba6938))
* use GitHub App token for workflow approval ([4e09961](https://github.com/devsy-org/devsy-provider-digitalocean/commit/4e099616b5346206c9b8e4a068486ae06e9c02e7))

## Changelog
