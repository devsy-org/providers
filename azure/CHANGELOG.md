# Changelog

## [2.0.0](https://github.com/devsy-org/providers/compare/azure-v1.1.2...azure-v2.0.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* AWS_, AZURE_ and CIVO_ prefixes are dropped from option names, for example AWS_DISK_SIZE is now DISK_SIZE. AWS_REGION, AWS_PROFILE, the AWS access keys, AZURE_SUBSCRIPTION_ID and CIVO_API_KEY are unchanged. Set options again after updating.

### Features

* use plain option names on the AWS, Azure and Civo providers ([#65](https://github.com/devsy-org/providers/issues/65)) ([c956094](https://github.com/devsy-org/providers/commit/c9560949a58460d24ae8549d4f593b465c890674))

## [1.1.2](https://github.com/devsy-org/providers/compare/azure-v1.1.1...azure-v1.1.2) (2026-12-25)


### Bug Fixes

* **azure:** clean up only what this machine's own create made (not tried on a real cloud account) ([#51](https://github.com/devsy-org/providers/issues/51)) ([88eb5dd](https://github.com/devsy-org/providers/commit/88eb5dd4bf633624aff9e96e97ee9148ed23ddb8))
* managed identity was not covered by testing ([88eb5dd](https://github.com/devsy-org/providers/commit/88eb5dd4bf633624aff9e96e97ee9148ed23ddb8))
* to go back to the previous version run `devsy provider set-source azure devsy-org/devsy-provider-azure@v1.1.1` (use your provider's name) ([88eb5dd](https://github.com/devsy-org/providers/commit/88eb5dd4bf633624aff9e96e97ee9148ed23ddb8))

## [1.1.1](https://github.com/devsy-org/providers/compare/azure-v1.1.0...azure-v1.1.1) (2026-12-25)


### Bug Fixes

* **azure:** clean up after failed Azure machine operations (not tried on a real cloud account) ([#45](https://github.com/devsy-org/providers/issues/45)) ([80da3f7](https://github.com/devsy-org/providers/commit/80da3f7ffddee75d5ea9bd74611c75f758faaa7e))
* to go back to the previous version run `devsy provider set-source azure devsy-org/devsy-provider-azure@v1.1.0` (use your provider's name) ([80da3f7](https://github.com/devsy-org/providers/commit/80da3f7ffddee75d5ea9bd74611c75f758faaa7e))

## [1.1.0](https://github.com/devsy-org/providers/compare/azure-v1.0.8...azure-v1.1.0) (2026-12-24)


### Features

* add small, medium and large machine profiles to more cloud providers ([#29](https://github.com/devsy-org/providers/issues/29)) ([7bdcfbd](https://github.com/devsy-org/providers/commit/7bdcfbd9044c1301e14d9afedf70e2181537d03e))

## [1.0.8](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.7...v1.0.8) (2026-12-22)


### Bug Fixes

* correct broken provider icon URLs ([#10](https://github.com/devsy-org/devsy-provider-azure/issues/10)) ([0e55624](https://github.com/devsy-org/devsy-provider-azure/commit/0e55624a73d8f60f7b83dcfc5ec66898885de411))

## [1.0.7](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.6...v1.0.7) (2026-12-09)


### Bug Fixes

* **log:** restore DEVSY_DEBUG fallback for log level resolution ([#129](https://github.com/devsy-org/devsy-provider-azure/issues/129)) ([3a97059](https://github.com/devsy-org/devsy-provider-azure/commit/3a97059798ce1dad2c57d3347c75803cae30d7dd))

## [1.0.6](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.5...v1.0.6) (2026-11-10)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo (major) ([#124](https://github.com/devsy-org/devsy-provider-azure/issues/124)) ([d6e264e](https://github.com/devsy-org/devsy-provider-azure/commit/d6e264eb2686c94ab6cb37757f25a55a6ce538e0))

## [1.0.5](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.4...v1.0.5) (2026-10-21)


### Bug Fixes

* reclaim runner disk and verify release publication ([#118](https://github.com/devsy-org/devsy-provider-azure/issues/118)) ([180fa03](https://github.com/devsy-org/devsy-provider-azure/commit/180fa03ee6ad7e399ce24dc99340eb1685531fa8))

## [1.0.4](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.3...v1.0.4) (2026-10-21)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.24.0 ([#114](https://github.com/devsy-org/devsy-provider-azure/issues/114)) ([a5c5bcb](https://github.com/devsy-org/devsy-provider-azure/commit/a5c5bcb960f9f02d73fb0abad8cb9255831b25dc))

## [1.0.3](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.2...v1.0.3) (2026-10-17)


### Bug Fixes

* **deps:** update module github.com/azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v10 to v12 ([#105](https://github.com/devsy-org/devsy-provider-azure/issues/105)) ([440d216](https://github.com/devsy-org/devsy-provider-azure/commit/440d216df707a17a1ec95921c216b6f879de4987))

## [1.0.2](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.1...v1.0.2) (2026-10-17)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.23.2 ([#101](https://github.com/devsy-org/devsy-provider-azure/issues/101)) ([8f42e3c](https://github.com/devsy-org/devsy-provider-azure/commit/8f42e3c51a1541fac1c4880f201c9f69665ba484))

## [1.0.1](https://github.com/devsy-org/devsy-provider-azure/compare/v1.0.0...v1.0.1) (2026-10-17)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#99](https://github.com/devsy-org/devsy-provider-azure/issues/99)) ([f45d924](https://github.com/devsy-org/devsy-provider-azure/commit/f45d92462e917f70702d9bc8c6fd3cccebff3c7e))

## [1.0.0](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.24...v1.0.0) (2026-10-17)


### Miscellaneous Chores

* release 1.0.0 ([#88](https://github.com/devsy-org/devsy-provider-azure/issues/88)) ([d490cbc](https://github.com/devsy-org/devsy-provider-azure/commit/d490cbc6b6d2ccdbb665c5d00f1561071b4f2776))

## [0.2.24](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.23...v0.2.24) (2026-10-16)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo to v12 ([#80](https://github.com/devsy-org/devsy-provider-azure/issues/80)) ([ec6d844](https://github.com/devsy-org/devsy-provider-azure/commit/ec6d844c6606f5faa95d4de66974cfd141a6b6ed))

## [0.2.23](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.22...v0.2.23) (2026-10-16)


### Bug Fixes

* correct Azure provider release artifact names ([#82](https://github.com/devsy-org/devsy-provider-azure/issues/82)) ([4e5a0fb](https://github.com/devsy-org/devsy-provider-azure/commit/4e5a0fba41bfacf2b4a0ce91ed8c2141f7b5162b))

## [0.2.22](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.21...v0.2.22) (2026-08-17)


### Bug Fixes

* **deps:** update module github.com/azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v10 to v11 ([#78](https://github.com/devsy-org/devsy-provider-azure/issues/78)) ([295e34f](https://github.com/devsy-org/devsy-provider-azure/commit/295e34f002fe00aad262b3f8d60867f4c039f492))

## [0.2.21](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.20...v0.2.21) (2026-08-12)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.55.0 ([#75](https://github.com/devsy-org/devsy-provider-azure/issues/75)) ([23e4a82](https://github.com/devsy-org/devsy-provider-azure/commit/23e4a821ddc103e0547c93f541a5fa79d971b813))

## [0.2.20](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.19...v0.2.20) (2026-08-12)


### Bug Fixes

* **deps:** update module github.com/azure/azure-sdk-for-go/sdk/azcore to v1.23.0 ([#73](https://github.com/devsy-org/devsy-provider-azure/issues/73)) ([ac3d088](https://github.com/devsy-org/devsy-provider-azure/commit/ac3d08878717e47362c1c76e8337899ffc3778d6))

## [0.2.19](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.18...v0.2.19) (2026-08-09)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.15.0 ([#71](https://github.com/devsy-org/devsy-provider-azure/issues/71)) ([9544a01](https://github.com/devsy-org/devsy-provider-azure/commit/9544a01d6fd60bd8ca52bddd2dbe10670a15742a))

## [0.2.18](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.17...v0.2.18) (2026-08-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.14.1 ([#68](https://github.com/devsy-org/devsy-provider-azure/issues/68)) ([3800cce](https://github.com/devsy-org/devsy-provider-azure/commit/3800cce47413df0870fb3432ff141e3ec1b6ace7))

## [0.2.17](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.16...v0.2.17) (2026-08-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.14.0 ([#66](https://github.com/devsy-org/devsy-provider-azure/issues/66)) ([e87012f](https://github.com/devsy-org/devsy-provider-azure/commit/e87012f8327b8b4da857663778d032315527b6d7))

## [0.2.16](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.15...v0.2.16) (2026-08-03)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.13.0 ([#64](https://github.com/devsy-org/devsy-provider-azure/issues/64)) ([cb49a05](https://github.com/devsy-org/devsy-provider-azure/commit/cb49a05f8748119c96214acfafc912a8cebfa93b))

## [0.2.15](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.14...v0.2.15) (2026-07-31)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.1 ([#62](https://github.com/devsy-org/devsy-provider-azure/issues/62)) ([fcda242](https://github.com/devsy-org/devsy-provider-azure/commit/fcda24286c0574ad4d39af9502ec3718c028435d))

## [0.2.14](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.13...v0.2.14) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.12.0 ([#59](https://github.com/devsy-org/devsy-provider-azure/issues/59)) ([e4dc124](https://github.com/devsy-org/devsy-provider-azure/commit/e4dc1245dd891390bb160ea1241350b3817cde92))

## [0.2.13](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.12...v0.2.13) (2026-07-29)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.2 ([#56](https://github.com/devsy-org/devsy-provider-azure/issues/56)) ([1253e2a](https://github.com/devsy-org/devsy-provider-azure/commit/1253e2a9cf47640e86b5e598628c14aefeb06ed8))

## [0.2.12](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.11...v0.2.12) (2026-07-28)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.11.0 ([#54](https://github.com/devsy-org/devsy-provider-azure/issues/54)) ([24b9bbd](https://github.com/devsy-org/devsy-provider-azure/commit/24b9bbd73f6c952eff39db2c2f1fabb24446ce15))

## [0.2.11](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.10...v0.2.11) (2026-07-26)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.10.0 ([#52](https://github.com/devsy-org/devsy-provider-azure/issues/52)) ([a9fc0fc](https://github.com/devsy-org/devsy-provider-azure/commit/a9fc0fcdd14cca0599a8cdc3a7aa68a2ce1ce1c2))

## [0.2.10](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.9...v0.2.10) (2026-07-22)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.6.1 ([#50](https://github.com/devsy-org/devsy-provider-azure/issues/50)) ([3ed088f](https://github.com/devsy-org/devsy-provider-azure/commit/3ed088fae182a0096ffbd1ef1867f308c4c64d94))

## [0.2.9](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.8...v0.2.9) (2026-07-20)


### Bug Fixes

* **deps:** update module github.com/azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute/v8 to v8.2.0 ([#47](https://github.com/devsy-org/devsy-provider-azure/issues/47)) ([a4e1919](https://github.com/devsy-org/devsy-provider-azure/commit/a4e1919ce0fa38cd779f06deea168d8e910db188))

## [0.2.8](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.7...v0.2.8) (2026-07-19)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.5.2 ([#44](https://github.com/devsy-org/devsy-provider-azure/issues/44)) ([c545183](https://github.com/devsy-org/devsy-provider-azure/commit/c545183347f31a417ae4301e3d1f3e5f8f349242))

## [0.2.7](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.6...v0.2.7) (2026-07-18)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#39](https://github.com/devsy-org/devsy-provider-azure/issues/39)) ([80aa32a](https://github.com/devsy-org/devsy-provider-azure/commit/80aa32ac7d1f521865541af93e0f0d13324845d6))

## [0.2.6](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.5...v0.2.6) (2026-07-04)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#37](https://github.com/devsy-org/devsy-provider-azure/issues/37)) ([f02c0b2](https://github.com/devsy-org/devsy-provider-azure/commit/f02c0b243086d36e74ee605009e5e13fec05c77b))

## [0.2.5](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.4...v0.2.5) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/devsy-org/devsy to v1.3.1 ([#35](https://github.com/devsy-org/devsy-provider-azure/issues/35)) ([b7df365](https://github.com/devsy-org/devsy-provider-azure/commit/b7df365f29456341293717b3bb04cbf56799537d))

## [0.2.4](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.3...v0.2.4) (2026-07-03)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#26](https://github.com/devsy-org/devsy-provider-azure/issues/26)) ([1225502](https://github.com/devsy-org/devsy-provider-azure/commit/12255023f9478ef0fc0e0fe3d16f530813773ac3))

## [0.2.3](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.2...v0.2.3) (2026-06-27)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#24](https://github.com/devsy-org/devsy-provider-azure/issues/24)) ([642e7dc](https://github.com/devsy-org/devsy-provider-azure/commit/642e7dc9bcfc95fd577377191738756aa6edd1ca))

## [0.2.2](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.1...v0.2.2) (2026-06-27)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.53.0 ([#22](https://github.com/devsy-org/devsy-provider-azure/issues/22)) ([0b8b5da](https://github.com/devsy-org/devsy-provider-azure/commit/0b8b5da7262b883492860e45811ee2b54520a8c1))

## [0.2.1](https://github.com/devsy-org/devsy-provider-azure/compare/v0.2.0...v0.2.1) (2026-06-27)


### Bug Fixes

* **deps:** update azure-sdk-for-go monorepo ([#20](https://github.com/devsy-org/devsy-provider-azure/issues/20)) ([d4b6f0f](https://github.com/devsy-org/devsy-provider-azure/commit/d4b6f0f6d3906a3824f5cfbec5f924640dbf26c3))

## [0.2.0](https://github.com/devsy-org/devsy-provider-azure/compare/v0.1.0...v0.2.0) (2026-06-26)


### Miscellaneous Chores

* release 0.2.0 ([#14](https://github.com/devsy-org/devsy-provider-azure/issues/14)) ([c1fe2c8](https://github.com/devsy-org/devsy-provider-azure/commit/c1fe2c89e20ea216895092fb0f82a27f2a64bebe))

## [0.1.0](https://github.com/devsy-org/devsy-provider-azure/compare/v0.0.1...v0.1.0) (2026-06-26)


### ⚠ BREAKING CHANGES

* AZURE_PROVIDER_TOKEN option, stop-remote and token subcommands have been removed.

### Features

* add AZURE_TAGS option to specify additional tags ([e33e1f7](https://github.com/devsy-org/devsy-provider-azure/commit/e33e1f7371de150dde30f9e1c65354c5f72c33ce))
* add AZURE_TAGS option to specify additional tags ([29306e5](https://github.com/devsy-org/devsy-provider-azure/commit/29306e51ea4f0ce34e1f4cae771bac9ababbedb5))
* add configurable disk type ([26f3c89](https://github.com/devsy-org/devsy-provider-azure/commit/26f3c89b8720b5814fbd1d42059e1b136dda337c))
* add configurable disk type ([edfda55](https://github.com/devsy-org/devsy-provider-azure/commit/edfda556a6655e4a0fcdf2e628e9ae8241efee08))
* migrate provider to devsy format ([c7013b4](https://github.com/devsy-org/devsy-provider-azure/commit/c7013b4013956552f2db5e121aa0ef5470490d64))
* migrate provider to devsy format ([7e64579](https://github.com/devsy-org/devsy-provider-azure/commit/7e64579c894103d5cedd93aa4270c0e5b6517587))
* support gen2 hypervisor, switch default image, improve region list, improve instance type list ([672110a](https://github.com/devsy-org/devsy-provider-azure/commit/672110aea59fe0c1d1c2226c40b4d756b7a1ee5e))
* support gen2 hypervisor, switch default image, improve region list, improve instance type list ([681a2b7](https://github.com/devsy-org/devsy-provider-azure/commit/681a2b7886e67629081e390f96ebcbbc3e09f8ad))


### Bug Fixes

* add missing brace to provider ([864d578](https://github.com/devsy-org/devsy-provider-azure/commit/864d578c89a76b861bdf4143b3c57683a40d4f6d))
* add missing region in manifest ([cc39e16](https://github.com/devsy-org/devsy-provider-azure/commit/cc39e16b18c30780961c349f2b82f1faa2dc06d9))
* **cd:** updat ego version in pipeline ([500656c](https://github.com/devsy-org/devsy-provider-azure/commit/500656c7ed9b6d5bf04a1a5a63dfccd675fdec6d))
* check vm response length before trying to find out current status ([757dfd4](https://github.com/devsy-org/devsy-provider-azure/commit/757dfd4cd216dbf21d32e9d7c7e1f7d0fc8cd882))
* **cmd:** add missing commands ([e4620ff](https://github.com/devsy-org/devsy-provider-azure/commit/e4620ff23c60a1b9f47d862b16d67398d53db0bf))
* escape provider commands ([3d4c27a](https://github.com/devsy-org/devsy-provider-azure/commit/3d4c27ad5215957f554939e29f480c4d673e6580))
* put corrent Azure icon in the provider ([656a8ba](https://github.com/devsy-org/devsy-provider-azure/commit/656a8ba5c5820cc5d508455935adfe8bdebadb74))
* put corrent Azure icon in the provider ([bac0755](https://github.com/devsy-org/devsy-provider-azure/commit/bac0755578ef337e95cc12e485e337a86d0f38e7))
* resolve golangci-lint findings ([1a80c38](https://github.com/devsy-org/devsy-provider-azure/commit/1a80c380d5f95304e1238f9dd5c2439c7287142f))
* retrieve credentials from SDK ([6233a5d](https://github.com/devsy-org/devsy-provider-azure/commit/6233a5d7ecd108c76175f797aa5cdeba43da3f72))
* retrieve credentials from SDK ([42e13bd](https://github.com/devsy-org/devsy-provider-azure/commit/42e13bdfe38e265e0f42432a97517b5e696bef7b))
* **stop:** use deallocation when stopping a machine ([f4883cb](https://github.com/devsy-org/devsy-provider-azure/commit/f4883cb4479a866d313db4b15ef65894dca41efd))
* **stop:** use deallocation when stopping a machine ([446f67b](https://github.com/devsy-org/devsy-provider-azure/commit/446f67b57317d8269cdfcf36c318ecabf805b955))
