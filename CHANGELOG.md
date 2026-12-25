## [2.1.9](https://github.com/ContainerHive/ContainerHive/compare/v2.1.8...v2.1.9) (2026-12-25)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.58.0 ([3b2c3bb](https://github.com/ContainerHive/ContainerHive/commit/3b2c3bb4d2373802095efc8d6ea447cdfb333b0f))

## [2.1.8](https://github.com/ContainerHive/ContainerHive/compare/v2.1.7...v2.1.8) (2026-12-22)

### Bug Fixes

* **deps:** update module github.com/klauspost/compress to v1.21.0 ([05f61ba](https://github.com/ContainerHive/ContainerHive/commit/05f61ba288c2627a3cf605fccd0f3ae5e765f977))

## [2.1.7](https://github.com/ContainerHive/ContainerHive/compare/v2.1.6...v2.1.7) (2026-12-19)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.15.0 ([78ecc62](https://github.com/ContainerHive/ContainerHive/commit/78ecc62a438d658d6168e5b250702f439b195f07))

## [2.1.6](https://github.com/ContainerHive/ContainerHive/compare/v2.1.5...v2.1.6) (2026-12-18)

### Bug Fixes

* **deps:** update module golang.org/x/term to v0.49.0 ([65ad1b4](https://github.com/ContainerHive/ContainerHive/commit/65ad1b47a9d4568f7a95887fe27f20719094a096))

## [2.1.5](https://github.com/ContainerHive/ContainerHive/compare/v2.1.4...v2.1.5) (2026-12-15)

### Bug Fixes

* **gitlab:** Limit the reserved report stage image names to the GitLab provider ([90d009a](https://github.com/ContainerHive/ContainerHive/commit/90d009a7fc0dfc27d7b60a251eab42f464ff3c90))
* **gitlab:** Reject image names that share a stage with the report job ([5d5293b](https://github.com/ContainerHive/ContainerHive/commit/5d5293bacadd9119f5ced6359c8823a986b59712))
* **gitlab:** Run the report job in the last stage without needs ([af87dbc](https://github.com/ContainerHive/ContainerHive/commit/af87dbc3e46f3dcb5ea46918fdec662c183f2b3a))

## [2.1.4](https://github.com/ContainerHive/ContainerHive/compare/v2.1.3...v2.1.4) (2026-12-15)

### Bug Fixes

* **deps:** update module zotregistry.dev/zot/v2 to v2.1.24 ([5f151cb](https://github.com/ContainerHive/ContainerHive/commit/5f151cb419992d092c6204468b95aef9b4db3234))

## [2.1.3](https://github.com/ContainerHive/ContainerHive/compare/v2.1.2...v2.1.3) (2026-12-10)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.64.0 ([072a3db](https://github.com/ContainerHive/ContainerHive/commit/072a3dbba6d0a6fa7e1cb44b4d0f00c1c17cd4eb))

## [2.1.2](https://github.com/ContainerHive/ContainerHive/compare/v2.1.1...v2.1.2) (2026-12-08)

### Bug Fixes

* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.0 ([495ef22](https://github.com/ContainerHive/ContainerHive/commit/495ef22dcb27b30317c461f0481fb56e93188f8b))

## [2.1.1](https://github.com/ContainerHive/ContainerHive/compare/v2.1.0...v2.1.1) (2026-12-05)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.10.1+incompatible ([21cbdf0](https://github.com/ContainerHive/ContainerHive/commit/21cbdf0f168bf77b8ac819ab8ddaacc82f81b43a))
* **deps:** update module github.com/klauspost/compress to v1.20.5 ([ca5a4ff](https://github.com/ContainerHive/ContainerHive/commit/ca5a4ff1bc06cf25bcb980fec8121c9aeaecc44f))

## [2.1.0](https://github.com/ContainerHive/ContainerHive/compare/v2.0.2...v2.1.0) (2026-11-30)

### Features

* apply registry.compression to local builds without a registry ([cd9a3ab](https://github.com/ContainerHive/ContainerHive/commit/cd9a3ab42d38a7f9d2e006ed1ea1acb27926535b))
* fail ch test early when the daemon cannot store zstd layers ([40c5b62](https://github.com/ContainerHive/ContainerHive/commit/40c5b62b0b06bf21708d5d2a977f6581fc16d805))
* opt-in zstd layer compression for pushed images ([b5fb636](https://github.com/ContainerHive/ContainerHive/commit/b5fb6361583dd29dbe6e5bc3cc7b5314b9e2effe))
* warn when Docker Hub auto-detect downgrades zstd to gzip ([1fd87cd](https://github.com/ContainerHive/ContainerHive/commit/1fd87cd5d495e5cdbbaeaed83b56b2711b3b8549))

### Bug Fixes

* **cli:** gate ch test on the resolved layer compression ([4217dfb](https://github.com/ContainerHive/ContainerHive/commit/4217dfbd0d6b2d95aa0e2f285f985e7199179ec0))
* **docs:** quote ADR 011 id so YAML does not read it as octal ([6854227](https://github.com/ContainerHive/ContainerHive/commit/68542270cc7fd2e5c92f4aaeea86e8dbc4f8b487))

## [2.0.2](https://github.com/ContainerHive/ContainerHive/compare/v2.0.1...v2.0.2) (2026-11-30)

### Bug Fixes

* **deps:** update module github.com/bmatcuk/doublestar/v4 to v4.10.7 ([f18fded](https://github.com/ContainerHive/ContainerHive/commit/f18fded7e79b63368135caf2870c18b5f232e4ab))

## [2.0.1](https://github.com/ContainerHive/ContainerHive/compare/v2.0.0...v2.0.1) (2026-11-24)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.57.2 ([3d4fbc7](https://github.com/ContainerHive/ContainerHive/commit/3d4fbc7ac891530fb8108fd162a62f2f51039416))
* **deps:** update module github.com/docker/cli to v29.10.0+incompatible ([67dbaa6](https://github.com/ContainerHive/ContainerHive/commit/67dbaa691206c93b4282a55a9df038258201625d))

## [2.0.0](https://github.com/ContainerHive/ContainerHive/compare/v1.27.7...v2.0.0) (2026-11-24)

### ⚠ BREAKING CHANGES

* the containerhive package stops receiving updates on
PyPI. Install ch through 0install, Homebrew, the Docker image or the
GitHub release binaries instead.

Co-Authored-By: glm-5.3-flash <noreply@opencode.ai>

### Features

* stop publishing the Python wheel ([ba10d44](https://github.com/ContainerHive/ContainerHive/commit/ba10d449c3a76077bcba63cea3ff581f3a6c683d))

## [1.27.7](https://github.com/ContainerHive/ContainerHive/compare/v1.27.6...v1.27.7) (2026-11-24)

### Bug Fixes

* **deps:** update module github.com/moby/moby/api to v1.57.0 ([#380](https://github.com/ContainerHive/ContainerHive/issues/380)) ([2ee5d1b](https://github.com/ContainerHive/ContainerHive/commit/2ee5d1bb1015a47447fc7b8998b06a9bc8ab3b06))

## [1.27.6](https://github.com/ContainerHive/ContainerHive/compare/v1.27.5...v1.27.6) (2026-11-18)

### Bug Fixes

* **deps:** update module golang.org/x/term to v0.48.0 ([#376](https://github.com/ContainerHive/ContainerHive/issues/376)) ([472d34a](https://github.com/ContainerHive/ContainerHive/commit/472d34aba9cd7c76b16b52e12420100cdd2403d2))
* **deps:** update module modernc.org/sqlite to v1.62.0 ([#372](https://github.com/ContainerHive/ContainerHive/issues/372)) ([29324d2](https://github.com/ContainerHive/ContainerHive/commit/29324d2e0989db28b600aba9ea9dd1cb48d2391d))

## [1.27.5](https://github.com/ContainerHive/ContainerHive/compare/v1.27.4...v1.27.5) (2026-11-13)

### Bug Fixes

* **deps:** update github.com/tonistiigi/fsutil digest to e075fd9 ([7133685](https://github.com/ContainerHive/ContainerHive/commit/71336856d91781e34d740e76b97fab773e23c488))
* **deps:** update module github.com/docker/cli to v29.9.3+incompatible ([9d4cc57](https://github.com/ContainerHive/ContainerHive/commit/9d4cc57e481ecc5558ba1e84fdd92a2bfa6ed933))
* **deps:** update module github.com/testcontainers/testcontainers-go to v0.45.0 ([312991c](https://github.com/ContainerHive/ContainerHive/commit/312991c03ede054dfcd55b4320bb32026547e892))

## [1.27.4](https://github.com/ContainerHive/ContainerHive/compare/v1.27.3...v1.27.4) (2026-11-10)

### Bug Fixes

* **deps:** update module golang.org/x/sync to v0.25.0 ([ddbbfea](https://github.com/ContainerHive/ContainerHive/commit/ddbbfea96a8090cece549c6504cd5fc87dfac49a))
* **deps:** update module zotregistry.dev/zot/v2 to v2.1.23 ([0c9dad5](https://github.com/ContainerHive/ContainerHive/commit/0c9dad5ce6ac4808b68a67fdca7dd294598caff4))

## [1.27.3](https://github.com/ContainerHive/ContainerHive/compare/v1.27.2...v1.27.3) (2026-11-04)

### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.85.0 ([2843e40](https://github.com/ContainerHive/ContainerHive/commit/2843e40ee409bafd901090ffb924aedef4670ee1))

## [1.27.2](https://github.com/ContainerHive/ContainerHive/compare/v1.27.1...v1.27.2) (2026-11-02)

### Bug Fixes

* **deps:** update module github.com/bmatcuk/doublestar/v4 to v4.10.4 ([89b4a5d](https://github.com/ContainerHive/ContainerHive/commit/89b4a5d805962bd653cc09be8ef50d7bcf8d3487))

## [1.27.1](https://github.com/ContainerHive/ContainerHive/compare/v1.27.0...v1.27.1) (2026-10-30)

### Bug Fixes

* **ci:** wait up to 2 minutes for buildkitd and dind in GitLab jobs ([129c103](https://github.com/ContainerHive/ContainerHive/commit/129c103cf8bc0abccd7c5eab58600c7244533ffd))

## [1.27.0](https://github.com/ContainerHive/ContainerHive/compare/v1.26.0...v1.27.0) (2026-10-30)

### Features

* **build:** resolve skipped dependencies without build ID ([57b96b8](https://github.com/ContainerHive/ContainerHive/commit/57b96b8d1c5a92931e50ace4eb657420753cb458))
* **changes:** add strict mode that fails on unknown changes ([7b97f1b](https://github.com/ContainerHive/ContainerHive/commit/7b97f1b3174679905b8d0e1b9a93ea36d1c1fb5c))
* **changes:** detect images affected by changed files ([bf742f2](https://github.com/ContainerHive/ContainerHive/commit/bf742f2983074590ba48ea28748cb1f5be0b2ec3))
* **ci:** default GitLab test jobs to the privileged dind image ([5506cf7](https://github.com/ContainerHive/ContainerHive/commit/5506cf7d7308dae844b10a5568738b1a1f5f983c))
* **ci:** group GitLab jobs in one stage per image ([61edaf6](https://github.com/ContainerHive/ContainerHive/commit/61edaf67dbc5b48a9a48b1a01e5d87f2fe826289))
* **ci:** skip unaffected image builds in GitHub pull requests ([2ff2b9e](https://github.com/ContainerHive/ContainerHive/commit/2ff2b9eae40e8821e68812464c3290cd934629f1))
* **ci:** skip unaffected image jobs in GitLab branch pipelines ([6d08713](https://github.com/ContainerHive/ContainerHive/commit/6d08713ca4e61c7c1d59a9feb352a9305ae25921))
* **cli:** add changes command for affected images ([457c9f6](https://github.com/ContainerHive/ContainerHive/commit/457c9f6d8c71fd7ee9426376dfd181d727dffbee))
* **cli:** limit build, test, finalize and sbom to affected images ([96e1ec1](https://github.com/ContainerHive/ContainerHive/commit/96e1ec1a94d06a7417acb81651d422a08628742f))
* **model:** add change_detection config to hive.yml ([cbc6baa](https://github.com/ContainerHive/ContainerHive/commit/cbc6baad51129ecee6b7c2d94e935e08282201fb))

### Bug Fixes

* **changes:** follow symlinked image directories ([f0fc2ea](https://github.com/ContainerHive/ContainerHive/commit/f0fc2ea8cd321a7df56b645a36120280902d932c))
* **changes:** rebuild everything when the images symlink is retargeted ([6365e62](https://github.com/ContainerHive/ContainerHive/commit/6365e62728314abfc0436e2f9d131cdbb31b16df))
* **ci:** keep an image stage named like a disabled fixed stage ([7f8ee0f](https://github.com/ContainerHive/ContainerHive/commit/7f8ee0f3df5ff892421311f79a9ef773fd6deb3b))
* **ci:** keep GitLab image jobs out of merge request pipelines ([8c3b7cc](https://github.com/ContainerHive/ContainerHive/commit/8c3b7cc4663ce3297d5d1e0820e65af2f4ed5068))
* **ci:** run affected image jobs in GitLab merge request pipelines ([ca093b0](https://github.com/ContainerHive/ContainerHive/commit/ca093b0ba28d3f72cd565dabf87b85c198bea19d))
* **ci:** run GitHub tests and manifests after a skipped dependency ([e131561](https://github.com/ContainerHive/ContainerHive/commit/e1315610d7dbc89045a84d7e6c86828995f71529))
* **ci:** stay within GitLab's rules:changes path limit ([7dd8976](https://github.com/ContainerHive/ContainerHive/commit/7dd89763826c050ce2a4ec6d8f38db66da7b2459))

## [1.26.0](https://github.com/ContainerHive/ContainerHive/compare/v1.25.1...v1.26.0) (2026-10-29)

### Features

* **example:** use tag_ranges for dotnet images ([#350](https://github.com/ContainerHive/ContainerHive/issues/350)) ([ae7c4e8](https://github.com/ContainerHive/ContainerHive/commit/ae7c4e8036ea53ff98f84bd6daccfb640a74e3dc))

## [1.25.1](https://github.com/ContainerHive/ContainerHive/compare/v1.25.0...v1.25.1) (2026-10-28)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.61.0 ([e3b8e13](https://github.com/ContainerHive/ContainerHive/commit/e3b8e139e1c0707f04b568861b6d0e0c02afa2ac))

## [1.25.0](https://github.com/ContainerHive/ContainerHive/compare/v1.24.3...v1.25.0) (2026-10-28)

### Features

* **cli:** add graph command for image and variant dependencies ([8b74e8a](https://github.com/ContainerHive/ContainerHive/commit/8b74e8a2fa18cbfa85e50580123b93a9078737c0))
* **dependency:** scan image and variant dependency graph ([d5a72de](https://github.com/ContainerHive/ContainerHive/commit/d5a72de7f3f9bab9c50964adf83f5b31e3c4c1f5))
* **deps:** expose project graph with mermaid and dot renderers ([9b4fce6](https://github.com/ContainerHive/ContainerHive/commit/9b4fce6c1400d5a52c6377be5bbe408b30b33fa4))

### Bug Fixes

* **cli:** skip tag range resolution in graph command ([9e77e24](https://github.com/ContainerHive/ContainerHive/commit/9e77e242e2a980ef7a5b59ad4371027f3852afc0))
* **dependency:** detect __hive_parent__ behind FROM flags ([40e4c5b](https://github.com/ContainerHive/ContainerHive/commit/40e4c5b74b95cbea60446eaf924e0f1f450a03e1))
* **dependency:** link variants to their base image via __hive_parent__ ([360adbe](https://github.com/ContainerHive/ContainerHive/commit/360adbe40731ac1d86f41c45305492fde06b1bb0))
* **deps:** copy graph accessors and group nested image names ([7b0b76a](https://github.com/ContainerHive/ContainerHive/commit/7b0b76ac040bcf7af0e6fb0068297ca71355fb60))

## [1.24.3](https://github.com/ContainerHive/ContainerHive/compare/v1.24.2...v1.24.3) (2026-10-28)

### Bug Fixes

* **cache:** drop content hash from build cache scope ([41339f8](https://github.com/ContainerHive/ContainerHive/commit/41339f8e7194f0e797a7f2d11772da87fb5d6b53))

## [1.24.2](https://github.com/ContainerHive/ContainerHive/compare/v1.24.1...v1.24.2) (2026-10-28)

### Bug Fixes

* **ci:** default to the ContainerHive helper images for dind and BuildKit ([e164669](https://github.com/ContainerHive/ContainerHive/commit/e164669f2f636e903552f10f7c7fe4a7ef349d65))

## [1.24.1](https://github.com/ContainerHive/ContainerHive/compare/v1.24.0...v1.24.1) (2026-10-28)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.34.1 ([e6ea898](https://github.com/ContainerHive/ContainerHive/commit/e6ea898f11802ac1a1a36f8338d1328fab6acd62))

## [1.24.0](https://github.com/ContainerHive/ContainerHive/compare/v1.23.2...v1.24.0) (2026-10-27)

### Features

* **ci:** default GitLab dind service to the rootless helper image ([cb15687](https://github.com/ContainerHive/ContainerHive/commit/cb15687bc5835d4486b0965dbd5b95fd62cb3102))
* **ci:** run GitHub Actions dind service from the rootless helper image ([ca4e07a](https://github.com/ContainerHive/ContainerHive/commit/ca4e07a5fc761be39527f81487cf00ce2997a69d))
* **ci:** use the ghcr.io ContainerHive image for GitHub Actions ([3508129](https://github.com/ContainerHive/ContainerHive/commit/35081295ce7d80c013617bfee973f529766fb0c5))
* **ci:** use the GitLab registry ContainerHive image for GitLab CI ([8785e53](https://github.com/ContainerHive/ContainerHive/commit/8785e531b37a6d48e1e98555d3fb4b4319e12fae))

### Bug Fixes

* **ci:** clear DOCKER_TLS_CERTDIR for the GitHub dind container ([a5f2279](https://github.com/ContainerHive/ContainerHive/commit/a5f2279bafed47cec49690349413667d2194d1f8))

## [1.23.2](https://github.com/ContainerHive/ContainerHive/compare/v1.23.1...v1.23.2) (2026-10-27)

### Bug Fixes

* **mcp:** search docs on container-hive.eu ([207a168](https://github.com/ContainerHive/ContainerHive/commit/207a1686000cae54e4624f129557296717ecb9f9))
* sync feed homepage and icon from the template on merge ([3868c8b](https://github.com/ContainerHive/ContainerHive/commit/3868c8b50e454c076ca8181b4131a284aa0bbd37))

## [1.23.1](https://github.com/ContainerHive/ContainerHive/compare/v1.23.0...v1.23.1) (2026-10-27)

### Bug Fixes

* **build:** fail clearly when a dependency lacks the target platform ([f0e964f](https://github.com/ContainerHive/ContainerHive/commit/f0e964faa09361537970de6a5cf04bd26bfc4943))
* **build:** warn when --platform leaves nothing to build ([1fde9b4](https://github.com/ContainerHive/ContainerHive/commit/1fde9b4d4d80c2d88c1f470419586508224ca408))
* **ci:** include variant platforms in generated pipeline jobs ([5c0e2aa](https://github.com/ContainerHive/ContainerHive/commit/5c0e2aad41eff5e79e007b2998e0994b7577e17a)), closes [#339](https://github.com/ContainerHive/ContainerHive/issues/339)
* **ci:** keep multi-component platforms intact in CI values ([2e73608](https://github.com/ContainerHive/ContainerHive/commit/2e736085b28f4630d2b615362ac7d8f671b588d6))
* **ci:** use identifier-safe platform names in generated pipelines ([8676c4b](https://github.com/ContainerHive/ContainerHive/commit/8676c4b96dacfb24af2bd34807784932ee12cb32))
* **cli:** describe --platform as selecting within configured platforms ([4d9e521](https://github.com/ContainerHive/ContainerHive/commit/4d9e52157e5593f76bd49354f11110cb4079cb8d))
* **cli:** reject --platform values no level configures ([7c3c34f](https://github.com/ContainerHive/ContainerHive/commit/7c3c34f07a3520db49cab98bac346a46171dd456))
* **platform:** drop duplicate platforms when resolving ([9085cc0](https://github.com/ContainerHive/ContainerHive/commit/9085cc0b911fa65a3d3c3b4fcc3a154294fad03f))
* **platform:** log tags skipped by --platform and warn on empty test runs ([2f4e362](https://github.com/ContainerHive/ContainerHive/commit/2f4e362221403d9f8d600783b2feb2af6bd59fa0))
* **platform:** make --platform select within configured platforms ([7979e07](https://github.com/ContainerHive/ContainerHive/commit/7979e0781f2a61731ed3030fdc0253fd4c65d939)), closes [#339](https://github.com/ContainerHive/ContainerHive/issues/339)
* **sbom:** skip instead of failing when no tag supports --platform ([e09a6f9](https://github.com/ContainerHive/ContainerHive/commit/e09a6f9ee5dfa0c1cda431528dc247a2eee03400))
* **test:** warn about an empty run only when --platform caused it ([648c71a](https://github.com/ContainerHive/ContainerHive/commit/648c71a11ba0f875af3d82713dc33dcdf0a51deb))

## [1.23.0](https://github.com/ContainerHive/ContainerHive/compare/v1.22.0...v1.23.0) (2026-10-26)

### Features

* mirror release images to GHCR ([#338](https://github.com/ContainerHive/ContainerHive/issues/338)) ([aa17402](https://github.com/ContainerHive/ContainerHive/commit/aa174023a16c7e17889a6abc5902a749089d6156))

## [1.22.0](https://github.com/ContainerHive/ContainerHive/compare/v1.21.0...v1.22.0) (2026-10-26)

### Features

* snapshot release helper — consume fixes straight from PRs or release internally ([#336](https://github.com/ContainerHive/ContainerHive/issues/336)) ([73ce29e](https://github.com/ContainerHive/ContainerHive/commit/73ce29e95a9c7109a3eef377da2fe4cf72ce8e92))

## [1.21.0](https://github.com/ContainerHive/ContainerHive/compare/v1.20.1...v1.21.0) (2026-10-25)

### Features

* **chisel:** install git, ca-certificates and chisel only when the builder image lacks them ([200af96](https://github.com/ContainerHive/ContainerHive/commit/200af962be4bd6c362c6d4f01f99b74e62c9c082))
* **nix:** default to the helper-images nix builder image ([7bf2744](https://github.com/ContainerHive/ContainerHive/commit/7bf2744a64fe087045e71b074c454d363ea65e8b))

## [1.20.1](https://github.com/ContainerHive/ContainerHive/compare/v1.20.0...v1.20.1) (2026-10-25)

### Bug Fixes

* **security:** confine tar extraction with os.Root ([f56a435](https://github.com/ContainerHive/ContainerHive/commit/f56a435cbb69efe52cc517b6cb1a466f36979cdd))
* **web:** use a native button for the copy-to-clipboard block ([ea01911](https://github.com/ContainerHive/ContainerHive/commit/ea01911732c4d05baab0e85b526f9ac12504cd69))

## [1.20.0](https://github.com/ContainerHive/ContainerHive/compare/v1.19.0...v1.20.0) (2026-10-25)

### Features

* add experimental chisel build backend ([490cdc0](https://github.com/ContainerHive/ContainerHive/commit/490cdc039957fb69eb2acbd16dc94081389fcf86))
* **buildkit:** retry builds on transient connection failures ([b085db5](https://github.com/ContainerHive/ContainerHive/commit/b085db583d561ae826972b3583ec794886001eef))

### Bug Fixes

* **chisel:** create the cut root directory before chisel cut ([731e537](https://github.com/ContainerHive/ContainerHive/commit/731e53728c315b6be602e5a5bfc47c0b96b4f3a3))

## [1.19.0](https://github.com/ContainerHive/ContainerHive/compare/v1.18.0...v1.19.0) (2026-10-25)

### Features

* add pull request template with AI assistance section ([#325](https://github.com/ContainerHive/ContainerHive/issues/325)) ([d6f865d](https://github.com/ContainerHive/ContainerHive/commit/d6f865d03de772b46e302640f68a8828f34fff44))

## [1.18.0](https://github.com/ContainerHive/ContainerHive/compare/v1.17.0...v1.18.0) (2026-10-25)

### Features

* set issue types and default low priority label ([#328](https://github.com/ContainerHive/ContainerHive/issues/328)) ([40fb596](https://github.com/ContainerHive/ContainerHive/commit/40fb5966007a8a385ccd535ceb71264478346911))

### Bug Fixes

* collect BuildKit runtime separately from OS in bug report ([#329](https://github.com/ContainerHive/ContainerHive/issues/329)) ([5496e5d](https://github.com/ContainerHive/ContainerHive/commit/5496e5df779fd62a5c295793628acc4be3049b9a))

## [1.17.0](https://github.com/ContainerHive/ContainerHive/compare/v1.16.0...v1.17.0) (2026-10-24)

### Features

* add vulnerability report issue template ([#327](https://github.com/ContainerHive/ContainerHive/issues/327)) ([4dbfb07](https://github.com/ContainerHive/ContainerHive/commit/4dbfb0751264feb370575d93071bb552dcc5dcfb))

## [1.16.0](https://github.com/ContainerHive/ContainerHive/compare/v1.15.1...v1.16.0) (2026-10-24)

### Features

* add GitHub issue templates for bugs and feature requests ([#323](https://github.com/ContainerHive/ContainerHive/issues/323)) ([5e6b3bd](https://github.com/ContainerHive/ContainerHive/commit/5e6b3bd6960e8483fe3b7b433c32075f4db9ac8d))

## [1.15.1](https://github.com/ContainerHive/ContainerHive/compare/v1.15.0...v1.15.1) (2026-10-24)

### Bug Fixes

* **ci:** authenticate the Homebrew tap push explicitly ([#321](https://github.com/ContainerHive/ContainerHive/issues/321)) ([490ff20](https://github.com/ContainerHive/ContainerHive/commit/490ff2017d707e713de768f6228f9bde7bf27c2e))

## [1.15.0](https://github.com/ContainerHive/ContainerHive/compare/v1.14.0...v1.15.0) (2026-10-24)

### Features

* Publish a signed 0install feed for the ch CLI ([#320](https://github.com/ContainerHive/ContainerHive/issues/320)) ([f3b05fb](https://github.com/ContainerHive/ContainerHive/commit/f3b05fbf5a5bce86d0ebde6f9d1c507f048fd358))

## [1.14.0](https://github.com/ContainerHive/ContainerHive/compare/v1.13.3...v1.14.0) (2026-10-24)

### Features

* add Nix flake build backend ([008aae6](https://github.com/ContainerHive/ContainerHive/commit/008aae61b562869f77635559d7d408c4ca0bfab1))
* add nix parent images and nix store caching ([1a91ab2](https://github.com/ContainerHive/ContainerHive/commit/1a91ab272afd5099a06fab99296464fc9d456246))
* auto build order, parent config inheritance and flake templating ([81d6c70](https://github.com/ContainerHive/ContainerHive/commit/81d6c70b6a419283877308b7cf1cc84f5d9fa018))

### Bug Fixes

* add gnupg for the aws cli installer signature check ([94093f5](https://github.com/ContainerHive/ContainerHive/commit/94093f5002913f5f2ce998898e2806c6f794850b))
* address review findings on the nix flake backend ([64326eb](https://github.com/ContainerHive/ContainerHive/commit/64326eb7acf85eb5c531d6faaff62ca1be8b1aeb))
* **dependency:** only derive nix.parent edges for Nix-backend builds ([91961fc](https://github.com/ContainerHive/ContainerHive/commit/91961fceb04d14814dddd7154ea0955630ad2f00))
* harden nix parent resolution and the store cache eval step ([99e83b6](https://github.com/ContainerHive/ContainerHive/commit/99e83b63216e692bb062261c2e51398421a1fcec))
* keep nix metadata out of the parent merge ([921b359](https://github.com/ContainerHive/ContainerHive/commit/921b3593eaed42c2b2911c874883b114f92b3285))
* keep parent symlinks and surface copy failures in the nix build script ([191bd2a](https://github.com/ContainerHive/ContainerHive/commit/191bd2a689322c0aeaf00b2214259a737fe97ec7))
* normalize the OCI parent reference for the daemon-side parser ([01f1453](https://github.com/ContainerHive/ContainerHive/commit/01f1453bd874b8b24d3025517eeb97468dfda27f))

## [1.13.3](https://github.com/ContainerHive/ContainerHive/compare/v1.13.2...v1.13.3) (2026-10-21)

### Bug Fixes

* **report:** deduplicate packages parsed from SBOM files ([#311](https://github.com/ContainerHive/ContainerHive/issues/311)) ([3773657](https://github.com/ContainerHive/ContainerHive/commit/37736570a21f654e12d616b3921b7f8eeb7dff8e))

## [1.13.2](https://github.com/ContainerHive/ContainerHive/compare/v1.13.1...v1.13.2) (2026-10-19)

### Bug Fixes

* **deps:** update github.com/tonistiigi/fsutil digest to c1c5bff ([#308](https://github.com/ContainerHive/ContainerHive/issues/308)) ([75bd387](https://github.com/ContainerHive/ContainerHive/commit/75bd387e4aacc063df2bf73e4c4a5c4eed1b6bd9))

## [1.13.1](https://github.com/ContainerHive/ContainerHive/compare/v1.13.0...v1.13.1) (2026-10-19)

### Bug Fixes

* **deps:** update module golang.org/x/term to v0.47.0 ([#309](https://github.com/ContainerHive/ContainerHive/issues/309)) ([608baa2](https://github.com/ContainerHive/ContainerHive/commit/608baa2c484537af9af9d14443d7654e9e697840))

## [1.13.0](https://github.com/ContainerHive/ContainerHive/compare/v1.12.8...v1.13.0) (2026-10-16)

### Features

* split generated tests by architecture ([#307](https://github.com/ContainerHive/ContainerHive/issues/307)) ([d8a9897](https://github.com/ContainerHive/ContainerHive/commit/d8a98975b4e60f4d484232deb67999b085e41173))

## [1.12.8](https://github.com/ContainerHive/ContainerHive/compare/v1.12.7...v1.12.8) (2026-10-16)

### Bug Fixes

* **deps:** update module github.com/docker/go-connections to v0.8.2 ([#304](https://github.com/ContainerHive/ContainerHive/issues/304)) ([3125aa9](https://github.com/ContainerHive/ContainerHive/commit/3125aa98996fe420d4694c1055cd1a143c4ead9a))

## [1.12.7](https://github.com/ContainerHive/ContainerHive/compare/v1.12.6...v1.12.7) (2026-10-16)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.9.0+incompatible ([#305](https://github.com/ContainerHive/ContainerHive/issues/305)) ([04fb489](https://github.com/ContainerHive/ContainerHive/commit/04fb489fe928814ef901b0b8490a9bd162e5a2d7))

## [1.12.6](https://github.com/ContainerHive/ContainerHive/compare/v1.12.5...v1.12.6) (2026-10-16)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.34.0 ([#306](https://github.com/ContainerHive/ContainerHive/issues/306)) ([3e896e0](https://github.com/ContainerHive/ContainerHive/commit/3e896e0bab3b180e51a456b7f6bd633b2172288c))

## [1.12.5](https://github.com/ContainerHive/ContainerHive/compare/v1.12.4...v1.12.5) (2026-10-15)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.54.1 ([#299](https://github.com/ContainerHive/ContainerHive/issues/299)) ([065c6c5](https://github.com/ContainerHive/ContainerHive/commit/065c6c596f83beda237f1ba69277cbdca794af0e))

## [1.12.4](https://github.com/ContainerHive/ContainerHive/compare/v1.12.3...v1.12.4) (2026-10-12)

### Bug Fixes

* **deps:** update frontend major updates (major) ([#285](https://github.com/ContainerHive/ContainerHive/issues/285)) ([6ce4b95](https://github.com/ContainerHive/ContainerHive/commit/6ce4b95c95c6893f3585c71b58caeb5ca443b1c7))

## [1.12.3](https://github.com/ContainerHive/ContainerHive/compare/v1.12.2...v1.12.3) (2026-10-12)

### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.3 ([#292](https://github.com/ContainerHive/ContainerHive/issues/292)) ([427fa21](https://github.com/ContainerHive/ContainerHive/commit/427fa21bd822703dd38f49fffaf01a9ab40cfefe))

## [1.12.2](https://github.com/ContainerHive/ContainerHive/compare/v1.12.1...v1.12.2) (2026-10-12)

### Bug Fixes

* **deps:** update module github.com/lmittmann/tint to v1.2.1 ([#294](https://github.com/ContainerHive/ContainerHive/issues/294)) ([337c941](https://github.com/ContainerHive/ContainerHive/commit/337c94156ade93cd9845b1bec1f50c13fcc55849))
* **deps:** update module github.com/urfave/cli/v3 to v3.14.0 ([#295](https://github.com/ContainerHive/ContainerHive/issues/295)) ([fd0fd16](https://github.com/ContainerHive/ContainerHive/commit/fd0fd16fb51f3a23fc2ab782ceac32284d9a70c3))

## [1.12.1](https://github.com/ContainerHive/ContainerHive/compare/v1.12.0...v1.12.1) (2026-10-09)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.54.0 ([#291](https://github.com/ContainerHive/ContainerHive/issues/291)) ([1e549b3](https://github.com/ContainerHive/ContainerHive/commit/1e549b33d8774e7909976cde7a426bca10f66aa4))
* **deps:** update module github.com/moby/moby/api to v1.56.1 ([#290](https://github.com/ContainerHive/ContainerHive/issues/290)) ([73618f3](https://github.com/ContainerHive/ContainerHive/commit/73618f3ce1ecbb7db349b5f13c27e97f6cc61640))

## [1.12.0](https://github.com/ContainerHive/ContainerHive/compare/v1.11.1...v1.12.0) (2026-10-08)

### Features

* expose image README path and add read_file template function ([#289](https://github.com/ContainerHive/ContainerHive/issues/289)) ([2b15a7c](https://github.com/ContainerHive/ContainerHive/commit/2b15a7c4d81d8e2856198cfbcd1bde85033d3b50))

## [1.11.1](https://github.com/ContainerHive/ContainerHive/compare/v1.11.0...v1.11.1) (2026-10-08)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.33.1 ([#284](https://github.com/ContainerHive/ContainerHive/issues/284)) ([28a8cf5](https://github.com/ContainerHive/ContainerHive/commit/28a8cf5418ddb963c2f634454b92faa394480274))

## [1.11.0](https://github.com/ContainerHive/ContainerHive/compare/v1.10.3...v1.11.0) (2026-10-08)

### Features

* render template custom --output as a Go template ([9bf84e9](https://github.com/ContainerHive/ContainerHive/commit/9bf84e981016eb346c3523bb244baef570ce683b))

## [1.10.3](https://github.com/ContainerHive/ContainerHive/compare/v1.10.2...v1.10.3) (2026-10-07)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.60.1 ([#283](https://github.com/ContainerHive/ContainerHive/issues/283)) ([29c943d](https://github.com/ContainerHive/ContainerHive/commit/29c943de10de1fc6e13cc45e4677a08b14de1447))

## [1.10.2](https://github.com/ContainerHive/ContainerHive/compare/v1.10.1...v1.10.2) (2026-10-06)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.60.0 ([#282](https://github.com/ContainerHive/ContainerHive/issues/282)) ([f2abb6a](https://github.com/ContainerHive/ContainerHive/commit/f2abb6a8b1b00b926c6dc79606b778fce5426598))

## [1.10.1](https://github.com/ContainerHive/ContainerHive/compare/v1.10.0...v1.10.1) (2026-10-02)

### Bug Fixes

* **deps:** update module github.com/containerd/containerd/v2 to v2.4.1 ([#280](https://github.com/ContainerHive/ContainerHive/issues/280)) ([3a4ce30](https://github.com/ContainerHive/ContainerHive/commit/3a4ce30af2c6ed5927d4cea11de2048787b02452))

## [1.10.0](https://github.com/ContainerHive/ContainerHive/compare/v1.9.1...v1.10.0) (2026-10-01)

### Features

* **ci:** expose resolved aliases in CIImage.Aliases ([b2e284c](https://github.com/ContainerHive/ContainerHive/commit/b2e284cad2fe74ebe7ac66c025c4fe10c1dbee80))
* **report:** Add aliases to report view ([89031bf](https://github.com/ContainerHive/ContainerHive/commit/89031bfa2e9aa8b142294d91f62e8bd42840ca02))

## [1.9.1](https://github.com/ContainerHive/ContainerHive/compare/v1.9.0...v1.9.1) (2026-09-30)

### Bug Fixes

* **deps:** update module github.com/containerd/containerd/v2 to v2.4.0 ([#274](https://github.com/ContainerHive/ContainerHive/issues/274)) ([6a88545](https://github.com/ContainerHive/ContainerHive/commit/6a88545532eef7e1ad86bd8a4f6de9d8ffbf7a04))

## [1.9.0](https://github.com/ContainerHive/ContainerHive/compare/v1.8.4...v1.9.0) (2026-09-29)

### Features

* Add dynamic tag generation from external version sources (tag_ranges) ([#251](https://github.com/ContainerHive/ContainerHive/issues/251)) ([eb30202](https://github.com/ContainerHive/ContainerHive/commit/eb30202d7a7646e60e9668f8e8b7ca6eaf2f2074)), closes [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241) [#241](https://github.com/ContainerHive/ContainerHive/issues/241)

## [1.8.4](https://github.com/ContainerHive/ContainerHive/compare/v1.8.3...v1.8.4) (2026-09-29)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.13.0 ([#272](https://github.com/ContainerHive/ContainerHive/issues/272)) ([12ba21d](https://github.com/ContainerHive/ContainerHive/commit/12ba21d3f074e5af49a91be526c8ef88124d0a06))

## [1.8.3](https://github.com/ContainerHive/ContainerHive/compare/v1.8.2...v1.8.3) (2026-09-25)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.12.0 ([#265](https://github.com/ContainerHive/ContainerHive/issues/265)) ([6052639](https://github.com/ContainerHive/ContainerHive/commit/6052639a32e7760d171baca89627b90165d7ee19))

## [1.8.2](https://github.com/ContainerHive/ContainerHive/compare/v1.8.1...v1.8.2) (2026-09-25)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.59.0 ([#267](https://github.com/ContainerHive/ContainerHive/issues/267)) ([715c886](https://github.com/ContainerHive/ContainerHive/commit/715c886274140a5589c5b8de66a9115757705ce5))

## [1.8.1](https://github.com/ContainerHive/ContainerHive/compare/v1.8.0...v1.8.1) (2026-09-25)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.52.0 ([#271](https://github.com/ContainerHive/ContainerHive/issues/271)) ([16dd9aa](https://github.com/ContainerHive/ContainerHive/commit/16dd9aa76771df79fe2bbaccac5cc25878347891))

## [1.8.0](https://github.com/ContainerHive/ContainerHive/compare/v1.7.3...v1.8.0) (2026-09-11)

### Features

* **report:** render latest alias as inline tab with info panel ([#256](https://github.com/ContainerHive/ContainerHive/issues/256)) ([c42f489](https://github.com/ContainerHive/ContainerHive/commit/c42f4894d63f0b2caa4a56889245b88b469773bc))

## [1.7.3](https://github.com/ContainerHive/ContainerHive/compare/v1.7.2...v1.7.3) (2026-09-10)

### Bug Fixes

* **build:** make --platform CLI override take precedence over hive.yml ([#253](https://github.com/ContainerHive/ContainerHive/issues/253)) ([53c2a9e](https://github.com/ContainerHive/ContainerHive/commit/53c2a9e3957d8fed00477a0f6a730fa72a077127))

## [1.7.2](https://github.com/ContainerHive/ContainerHive/compare/v1.7.1...v1.7.2) (2026-09-10)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.33.0 ([#252](https://github.com/ContainerHive/ContainerHive/issues/252)) ([bf891f3](https://github.com/ContainerHive/ContainerHive/commit/bf891f3fb8cbe3dd576ddfdf1e1a63d723a7b549))

## [1.7.1](https://github.com/ContainerHive/ContainerHive/compare/v1.7.0...v1.7.1) (2026-09-09)

### Bug Fixes

* **ci:** use workflow:auto_cancel:on_new_commit instead of on_new_pipeline ([#250](https://github.com/ContainerHive/ContainerHive/issues/250)) ([c618f44](https://github.com/ContainerHive/ContainerHive/commit/c618f441f68f2e3b4321af95d2171845a7ad1556))

## [1.7.0](https://github.com/ContainerHive/ContainerHive/compare/v1.6.0...v1.7.0) (2026-09-09)

### Features

* **ci:** include variant-suffixed tags in CIImage.Tags ([15aa1a4](https://github.com/ContainerHive/ContainerHive/commit/15aa1a458ed327f776acb3a227d028354fabc79b))

### Bug Fixes

* **deps:** update module golang.org/x/sync to v0.23.0 ([b0810b0](https://github.com/ContainerHive/ContainerHive/commit/b0810b03a96ed2b67cc68fcccf5c3283fb354c0d))
* **deps:** update module modernc.org/sqlite to v1.58.0 ([9957e2c](https://github.com/ContainerHive/ContainerHive/commit/9957e2c1be755ebe0e5b57bca6fd8308cb76e2de))

## [1.6.0](https://github.com/ContainerHive/ContainerHive/compare/v1.5.1...v1.6.0) (2026-09-07)

### Features

* **ci:** add ci_cancel_outdated option to cancel superseded pipelines ([8eb30ad](https://github.com/ContainerHive/ContainerHive/commit/8eb30adfbc47184c3b0d28fb6bba0fc80191dd2a))

## [1.5.1](https://github.com/ContainerHive/ContainerHive/compare/v1.5.0...v1.5.1) (2026-09-07)

### Bug Fixes

* **report:** inject custom stylesheet after built-in theme block ([aaf52a4](https://github.com/ContainerHive/ContainerHive/commit/aaf52a430883fc144b9a9573b1d5a8c2721cbfc8))

## [1.5.0](https://github.com/ContainerHive/ContainerHive/compare/v1.4.0...v1.5.0) (2026-09-04)

### Features

* **ci:** cap parallel count per image to shard unit count ([ad59653](https://github.com/ContainerHive/ContainerHive/commit/ad596535abe664351516919679dbf0327c593b95))

## [1.4.0](https://github.com/ContainerHive/ContainerHive/compare/v1.3.2...v1.4.0) (2026-09-04)

### Features

* **ci:** add ci_sbom_generate_cpes template option for GitLab pipelines ([f08fe9e](https://github.com/ContainerHive/ContainerHive/commit/f08fe9e351ecef2ef31ff8f54fa9d6da479d7732))

### Bug Fixes

* **sbom:** drop file cataloging, add opt-out CPE generation ([507bf1d](https://github.com/ContainerHive/ContainerHive/commit/507bf1d6d59481e41c911ffaced24102d4fbc86d))
* **sbom:** strip syft's per-component properties from CycloneDX output ([2cc517a](https://github.com/ContainerHive/ContainerHive/commit/2cc517adf9fd3544c8ce641d13ca26965ce06ee7))

## [1.3.2](https://github.com/ContainerHive/ContainerHive/compare/v1.3.1...v1.3.2) (2026-09-04)

### Bug Fixes

* **cache:** scope registry build cache by content hash, not just tag ([8ed18fa](https://github.com/ContainerHive/ContainerHive/commit/8ed18fa51b9c5f5815f7b698dcd143e7bbcac984))

## [1.3.1](https://github.com/ContainerHive/ContainerHive/compare/v1.3.0...v1.3.1) (2026-09-04)

### Bug Fixes

* **mcp:** merge all version subdirectories in get_image tool ([b47a403](https://github.com/ContainerHive/ContainerHive/commit/b47a4037d3d43246dff01316c418b4a58a5d7973))
* **report:** include all version subdirectories for a given image name ([464ca41](https://github.com/ContainerHive/ContainerHive/commit/464ca41a67b43ed44a0f4213f217b4e5332b8ca0))

## [1.3.0](https://github.com/ContainerHive/ContainerHive/compare/v1.2.1...v1.3.0) (2026-09-04)

### Features

* apply shard filters to build, sbom, and test ([ed18913](https://github.com/ContainerHive/ContainerHive/commit/ed18913b04b6b3ada35abded45168a7184c00aee))
* **ci:** parallel shard support in the GitLab template ([3252320](https://github.com/ContainerHive/ContainerHive/commit/32523201b5d3e90d0e40215a1c4a0ba430bf8d45))
* **cli:** shard flags sourced from CI_NODE_* env ([c97ad1a](https://github.com/ContainerHive/ContainerHive/commit/c97ad1a3077c733a74ed167ffe11db1206c06269))
* **shard:** canonical tag enumeration and modulo shard assignment ([476fac8](https://github.com/ContainerHive/ContainerHive/commit/476fac821eeee72e051aa5ea3c2c1d2c495d6c61))

### Bug Fixes

* **sbom:** allow empty per-image shard jobs ([d05ed7c](https://github.com/ContainerHive/ContainerHive/commit/d05ed7c4f1516797d0f6b3930e528e87023b905e))

## [1.2.1](https://github.com/ContainerHive/ContainerHive/compare/v1.2.0...v1.2.1) (2026-09-04)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.51.1 ([664405f](https://github.com/ContainerHive/ContainerHive/commit/664405fb9f252017afd6a05e968bd89a973a2101))

## [1.2.0](https://github.com/ContainerHive/ContainerHive/compare/v1.1.12...v1.2.0) (2026-09-03)

### Features

* **report:** add custom stylesheet injection for HTML report ([8285325](https://github.com/ContainerHive/ContainerHive/commit/82853259071a121873a212ec50de490478326733))
* **web-report:** hide header via query param ([ffbb116](https://github.com/ContainerHive/ContainerHive/commit/ffbb11666479e70d8112152bbc69bb3c47003c08))

## [1.1.12](https://github.com/ContainerHive/ContainerHive/compare/v1.1.11...v1.1.12) (2026-09-03)

### Bug Fixes

* **wheel:** Fix development status ([5f040f1](https://github.com/ContainerHive/ContainerHive/commit/5f040f1b530feeeecae5a5fae26484b11e22a50a))

## [1.1.11](https://github.com/ContainerHive/ContainerHive/compare/v1.1.10...v1.1.11) (2026-09-03)

### Bug Fixes

* **wheel:** Set to production ([d1dc57f](https://github.com/ContainerHive/ContainerHive/commit/d1dc57fd90381cbcc171b4f78bd122d46432820b))

## [1.1.10](https://github.com/ContainerHive/ContainerHive/compare/v1.1.9...v1.1.10) (2026-09-03)

### Bug Fixes

* **build:** buildWithDeps must look up images by name, not by identifier ([#231](https://github.com/ContainerHive/ContainerHive/issues/231)) ([fcf8b59](https://github.com/ContainerHive/ContainerHive/commit/fcf8b595b32b92732d4c3083bfcaedd4e72b4d7c))

## [1.1.9](https://github.com/ContainerHive/ContainerHive/compare/v1.1.8...v1.1.9) (2026-09-03)

### Bug Fixes

* **ci:** add --verbose to twine upload to surface real PyPI rejection reason ([197d465](https://github.com/ContainerHive/ContainerHive/commit/197d4659b7e51d5db064d6b206269fee94297ff2))

## [1.1.8](https://github.com/ContainerHive/ContainerHive/compare/v1.1.7...v1.1.8) (2026-09-03)

### Bug Fixes

* **wheel:** shorten Project-URL label to avoid RFC 2822 header folding ([50b1658](https://github.com/ContainerHive/ContainerHive/commit/50b1658f503b6bc82e2eed6447f74495169cf37f))

## [1.1.7](https://github.com/ContainerHive/ContainerHive/compare/v1.1.6...v1.1.7) (2026-09-03)

### Bug Fixes

* **dependency:** dedup edges in AddDependency ([#230](https://github.com/ContainerHive/ContainerHive/issues/230)) ([a0f6aea](https://github.com/ContainerHive/ContainerHive/commit/a0f6aeaf4eadb424a5284e0721e28a258d54e2cb))

## [1.1.6](https://github.com/ContainerHive/ContainerHive/compare/v1.1.5...v1.1.6) (2026-09-03)

### Bug Fixes

* **ci:** skip already-uploaded wheels on PyPI publish retry ([c4c5327](https://github.com/ContainerHive/ContainerHive/commit/c4c532731ef563208a2e07e555cca26e3aba4f14))

## [1.1.5](https://github.com/ContainerHive/ContainerHive/compare/v1.1.4...v1.1.5) (2026-09-02)

### Bug Fixes

* **docker:** pass registry credentials to the daemon on pull ([d36c246](https://github.com/ContainerHive/ContainerHive/commit/d36c246ee8324c088c328497afc7b9c6318a1517))

## [1.1.4](https://github.com/ContainerHive/ContainerHive/compare/v1.1.3...v1.1.4) (2026-09-02)

### Bug Fixes

* **container:** Only install aws cli on supported architectures ([fd6d570](https://github.com/ContainerHive/ContainerHive/commit/fd6d5708353467d7c0f23c06c8c62797b3233cae))

## [1.1.3](https://github.com/ContainerHive/ContainerHive/compare/v1.1.2...v1.1.3) (2026-09-02)

### Bug Fixes

* **container:** Add unzip needed for aws cli install ([90c2d33](https://github.com/ContainerHive/ContainerHive/commit/90c2d33e09e8dbb0d2b57bc42784076abf1bf8e7))

## [1.1.2](https://github.com/ContainerHive/ContainerHive/compare/v1.1.1...v1.1.2) (2026-09-02)

### Bug Fixes

* **ci:** Stop output timeout ([4c28503](https://github.com/ContainerHive/ContainerHive/commit/4c285036f48e6a33c40c4256dcdf64f09d152513))

## [1.1.1](https://github.com/ContainerHive/ContainerHive/compare/v1.1.0...v1.1.1) (2026-09-02)

### Bug Fixes

* **deps:** pin go-archive replace back to v0.1.0 ([#229](https://github.com/ContainerHive/ContainerHive/issues/229)) ([8142107](https://github.com/ContainerHive/ContainerHive/commit/814210765894cebffbcea96b1bc4a5ea4b268fe7)), closes [#211](https://github.com/ContainerHive/ContainerHive/issues/211)

## [1.1.0](https://github.com/ContainerHive/ContainerHive/compare/v1.0.6...v1.1.0) (2026-09-02)

### Features

* **container:** Add aws cli and curl ([32aea0a](https://github.com/ContainerHive/ContainerHive/commit/32aea0a8ce67736e8e50e186167b8d61232f924c))

### Bug Fixes

* **container:** Use system install for AWS cli ([aff77d2](https://github.com/ContainerHive/ContainerHive/commit/aff77d25a0e4fa4742daed19a882846efd82be24))

## [1.0.6](https://github.com/ContainerHive/ContainerHive/compare/v1.0.5...v1.0.6) (2026-08-27)

### Bug Fixes

* **deps:** update github.com/tonistiigi/fsutil digest to 83cac42 ([#223](https://github.com/ContainerHive/ContainerHive/issues/223)) ([6ed75aa](https://github.com/ContainerHive/ContainerHive/commit/6ed75aaaf5ed362a534321b5e3c4401639f7edd6))
* **deps:** update module github.com/sirupsen/logrus to v1.10.1 ([#224](https://github.com/ContainerHive/ContainerHive/issues/224)) ([dca5716](https://github.com/ContainerHive/ContainerHive/commit/dca5716a960a92d127d07eae9ae1040e274890f8))
* **deps:** update module modernc.org/sqlite to v1.57.0 ([#225](https://github.com/ContainerHive/ContainerHive/issues/225)) ([e94b405](https://github.com/ContainerHive/ContainerHive/commit/e94b405b2f323a2b450e4d3dcb33d4545bc1a639))

## [1.0.5](https://github.com/ContainerHive/ContainerHive/compare/v1.0.4...v1.0.5) (2026-08-25)

### Bug Fixes

* **report:** Fix about link ([ee5b776](https://github.com/ContainerHive/ContainerHive/commit/ee5b7768dc8d05962f7b5836323e8776bdaa21be))

## [1.0.4](https://github.com/ContainerHive/ContainerHive/compare/v1.0.3...v1.0.4) (2026-08-15)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.56.0 ([#207](https://github.com/ContainerHive/ContainerHive/issues/207)) ([b203ac5](https://github.com/ContainerHive/ContainerHive/commit/b203ac5258a6a67e7728b97bb0c245c20656b90e))

## [1.0.3](https://github.com/ContainerHive/ContainerHive/compare/v1.0.2...v1.0.3) (2026-08-04)

### Bug Fixes

* **deps:** update module github.com/moby/moby/api to v1.55.0 ([#196](https://github.com/ContainerHive/ContainerHive/issues/196)) ([b9219a8](https://github.com/ContainerHive/ContainerHive/commit/b9219a831508e5d0b329f6db76b61fcc2912d194))

## [1.0.2](https://github.com/ContainerHive/ContainerHive/compare/v1.0.1...v1.0.2) (2026-08-03)

### Bug Fixes

* **deps:** update module github.com/docker/go-connections to v0.8.0 ([#192](https://github.com/ContainerHive/ContainerHive/issues/192)) ([f784d86](https://github.com/ContainerHive/ContainerHive/commit/f784d862253a7943c58ef73d3c20e2606a863e07))

## [1.0.1](https://github.com/ContainerHive/ContainerHive/compare/v1.0.0...v1.0.1) (2026-07-28)

### Bug Fixes

* **ci:** Set CACHE_DIR so gh-pages publish stops crashing ([#189](https://github.com/ContainerHive/ContainerHive/issues/189)) ([d6d79c9](https://github.com/ContainerHive/ContainerHive/commit/d6d79c9a170c0e3e45cf5a6bb71521cba9107175)), closes [#177](https://github.com/ContainerHive/ContainerHive/issues/177)

## [1.0.0](https://github.com/ContainerHive/ContainerHive/compare/v0.21.16...v1.0.0) (2026-07-17)

### ⚠ BREAKING CHANGES

* Snapshot tags pushed with --build-id change format
from <tag>.<id> to <tag>-build.<id>. External consumers pinned to
old-format tags (e.g. preview environments pulling 1.0.0.mr-42) must
switch to the new format. Mixed-version pipeline runs (old ch build +
new ch finalize) will not find each other's tags; use one version per
pipeline run.

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-authored-by: Claude <noreply@anthropic.com>

### Features

* Append build IDs to tags as -build.<id> instead of .<id> ([#172](https://github.com/ContainerHive/ContainerHive/issues/172)) ([ab3762b](https://github.com/ContainerHive/ContainerHive/commit/ab3762b2f7f337aa2bd1ad5aff0954e8dac1fabd))

## [0.21.16](https://github.com/ContainerHive/ContainerHive/compare/v0.21.15...v0.21.16) (2026-07-16)

### Bug Fixes

* Use moby HostConfig type in testcontainers integration tests ([#173](https://github.com/ContainerHive/ContainerHive/issues/173)) ([723ad3e](https://github.com/ContainerHive/ContainerHive/commit/723ad3ed16aeed14f93376100b06cf541f42b280))

## [0.21.15](https://github.com/ContainerHive/ContainerHive/compare/v0.21.14...v0.21.15) (2026-07-11)

### Bug Fixes

* Shorten wheel summary to single line for PyPI ([9f96bbd](https://github.com/ContainerHive/ContainerHive/commit/9f96bbd693fdbafd37fcba1d9fcca39d2fe56ab5))

## [0.21.14](https://github.com/ContainerHive/ContainerHive/compare/v0.21.13...v0.21.14) (2026-07-11)

### Bug Fixes

* Fix testcontainer usage of host container config ([cddafe2](https://github.com/ContainerHive/ContainerHive/commit/cddafe26ac0df8f124203b324ffa13e89e8d0b87))

## [0.21.13](https://github.com/ContainerHive/ContainerHive/compare/v0.21.12...v0.21.13) (2026-07-06)

### Bug Fixes

* **deps:** update module zotregistry.dev/zot/v2 to v2.1.18 ([#163](https://github.com/ContainerHive/ContainerHive/issues/163)) ([83ab229](https://github.com/ContainerHive/ContainerHive/commit/83ab229fdc8ab9ffc51deb423fba64fe97d4e19c))

## [0.21.12](https://github.com/ContainerHive/ContainerHive/compare/v0.21.11...v0.21.12) (2026-07-06)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.46.0 ([#165](https://github.com/ContainerHive/ContainerHive/issues/165)) ([06b10a5](https://github.com/ContainerHive/ContainerHive/commit/06b10a54fdd6f77c20ae14e3c2fb86197ca70288))

## [0.21.11](https://github.com/ContainerHive/ContainerHive/compare/v0.21.10...v0.21.11) (2026-06-29)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.53.0 ([#160](https://github.com/ContainerHive/ContainerHive/issues/160)) ([ddb9513](https://github.com/ContainerHive/ContainerHive/commit/ddb9513fd27b7cdc7c8d247ee990858508282ecb))

## [0.21.10](https://github.com/ContainerHive/ContainerHive/compare/v0.21.9...v0.21.10) (2026-06-26)

### Bug Fixes

* **deps:** update module github.com/google/go-containerregistry to v0.21.7 ([#152](https://github.com/ContainerHive/ContainerHive/issues/152)) ([a9b14a9](https://github.com/ContainerHive/ContainerHive/commit/a9b14a95876eb7fe540d8c5c12495d62b1af56b4))

## [0.21.9](https://github.com/ContainerHive/ContainerHive/compare/v0.21.8...v0.21.9) (2026-06-26)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.6.0+incompatible ([#155](https://github.com/ContainerHive/ContainerHive/issues/155)) ([edf0b84](https://github.com/ContainerHive/ContainerHive/commit/edf0b84730af421d4f8153732edc33bde9fcdbec))

## [0.21.8](https://github.com/ContainerHive/ContainerHive/compare/v0.21.7...v0.21.8) (2026-06-24)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.31.0 ([#149](https://github.com/ContainerHive/ContainerHive/issues/149)) ([f9deb4a](https://github.com/ContainerHive/ContainerHive/commit/f9deb4ad08c4ea04f4eb739facaaf898dae9eaab))

## [0.21.7](https://github.com/ContainerHive/ContainerHive/compare/v0.21.6...v0.21.7) (2026-06-22)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.10.0 ([#147](https://github.com/ContainerHive/ContainerHive/issues/147)) ([ca3f473](https://github.com/ContainerHive/ContainerHive/commit/ca3f4739ad51d3d9b2e89383bae92fbd28e89176))

## [0.21.6](https://github.com/ContainerHive/ContainerHive/compare/v0.21.5...v0.21.6) (2026-06-18)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.9.1 ([#144](https://github.com/ContainerHive/ContainerHive/issues/144)) ([17a7d84](https://github.com/ContainerHive/ContainerHive/commit/17a7d842bb4517703861dad53a9a95bfa68290a5))

## [0.21.5](https://github.com/ContainerHive/ContainerHive/compare/v0.21.4...v0.21.5) (2026-06-16)

### Bug Fixes

* **deps:** update module golang.org/x/term to v0.44.0 ([#141](https://github.com/ContainerHive/ContainerHive/issues/141)) ([e052a38](https://github.com/ContainerHive/ContainerHive/commit/e052a383f0c637799ae97c77194514d04ad13fcc))

## [0.21.4](https://github.com/ContainerHive/ContainerHive/compare/v0.21.3...v0.21.4) (2026-06-12)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.5.3+incompatible ([#137](https://github.com/ContainerHive/ContainerHive/issues/137)) ([b791102](https://github.com/ContainerHive/ContainerHive/commit/b791102a1a4e6d41cdcf285d404b5f5746f66531))

## [0.21.3](https://github.com/ContainerHive/ContainerHive/compare/v0.21.2...v0.21.3) (2026-06-12)

### Bug Fixes

* **deps:** update module golang.org/x/sync to v0.21.0 ([#138](https://github.com/ContainerHive/ContainerHive/issues/138)) ([09f215d](https://github.com/ContainerHive/ContainerHive/commit/09f215df26239479f3f7abb7be79c3a1c2a982f6))

## [0.21.2](https://github.com/ContainerHive/ContainerHive/compare/v0.21.1...v0.21.2) (2026-06-06)

### Bug Fixes

* **docker:** use daemon ImagePull for PullImage to fix silent hang ([#133](https://github.com/ContainerHive/ContainerHive/issues/133)) ([9a728f2](https://github.com/ContainerHive/ContainerHive/commit/9a728f2df0776b784335c46c1f38b90bcba8877f))

## [0.21.1](https://github.com/ContainerHive/ContainerHive/compare/v0.21.0...v0.21.1) (2026-06-05)

### Bug Fixes

* **docker:** propagate context to image pull and load operations ([#132](https://github.com/ContainerHive/ContainerHive/issues/132)) ([7754dea](https://github.com/ContainerHive/ContainerHive/commit/7754deab83e959fc5076481aaf7b94c786264f9f))

## [0.21.0](https://github.com/ContainerHive/ContainerHive/compare/v0.20.1...v0.21.0) (2026-06-04)

### Features

* **lint:** add --format flag with GitHub Actions annotation support ([#131](https://github.com/ContainerHive/ContainerHive/issues/131)) ([d977fd7](https://github.com/ContainerHive/ContainerHive/commit/d977fd7509cdab7eb765a956359f7a2a3ff56920))

## [0.20.1](https://github.com/ContainerHive/ContainerHive/compare/v0.20.0...v0.20.1) (2026-06-04)

### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.51.0 ([#127](https://github.com/ContainerHive/ContainerHive/issues/127)) ([33f79f2](https://github.com/ContainerHive/ContainerHive/commit/33f79f201614a3df9835d7b49ba555a0a7f3ad63))

## [0.20.0](https://github.com/ContainerHive/ContainerHive/compare/v0.19.6...v0.20.0) (2026-06-04)

### Features

* centralize GitHub Actions versions in Go constants ([e277b6a](https://github.com/ContainerHive/ContainerHive/commit/e277b6a9501fb2a7d62ae4ff6c8e3bd2ba7d77f9))

## [0.19.6](https://github.com/ContainerHive/ContainerHive/compare/v0.19.5...v0.19.6) (2026-06-02)

### Bug Fixes

* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.6.1 ([#120](https://github.com/ContainerHive/ContainerHive/issues/120)) ([601ab2e](https://github.com/ContainerHive/ContainerHive/commit/601ab2e15e9c9ba7de0adc5401e088d38c740892))

## [0.19.5](https://github.com/ContainerHive/ContainerHive/compare/v0.19.4...v0.19.5) (2026-05-29)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.5.2+incompatible ([#119](https://github.com/ContainerHive/ContainerHive/issues/119)) ([a196ffb](https://github.com/ContainerHive/ContainerHive/commit/a196ffb2d3e328e2d184159f2fa844e220ca4d19))

## [0.19.4](https://github.com/ContainerHive/ContainerHive/compare/v0.19.3...v0.19.4) (2026-05-28)

### Bug Fixes

* **deps:** update module github.com/moby/buildkit to v0.30.0 ([#112](https://github.com/ContainerHive/ContainerHive/issues/112)) ([0cd9dde](https://github.com/ContainerHive/ContainerHive/commit/0cd9dde2341f6abb434f75593a194bf91e10b917))

## [0.19.3](https://github.com/ContainerHive/ContainerHive/compare/v0.19.2...v0.19.3) (2026-05-28)

### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.1 ([#114](https://github.com/ContainerHive/ContainerHive/issues/114)) ([a768a67](https://github.com/ContainerHive/ContainerHive/commit/a768a67080ab96c9a3eb1c8efd64d0be5017f5ac))
* **deps:** update module github.com/google/go-containerregistry to v0.21.6 ([#115](https://github.com/ContainerHive/ContainerHive/issues/115)) ([a2da1e1](https://github.com/ContainerHive/ContainerHive/commit/a2da1e1b3daa051b4b2ec333804808a890a41a45))

## [0.19.2](https://github.com/ContainerHive/ContainerHive/compare/v0.19.1...v0.19.2) (2026-05-28)

### Bug Fixes

* **deps:** update module github.com/containerd/containerd/v2 to v2.3.1 ([#118](https://github.com/ContainerHive/ContainerHive/issues/118)) ([1fda2e5](https://github.com/ContainerHive/ContainerHive/commit/1fda2e53bcbe93d2770cf37a230bf3dcf8a36955))

## [0.19.1](https://github.com/ContainerHive/ContainerHive/compare/v0.19.0...v0.19.1) (2026-05-20)

### Bug Fixes

* **deps:** update module golang.org/x/term to v0.43.0 ([#111](https://github.com/ContainerHive/ContainerHive/issues/111)) ([8589ebd](https://github.com/ContainerHive/ContainerHive/commit/8589ebd4c9640c1cab3f1de0788f72d1a2cb63ce))

## [0.19.0](https://github.com/ContainerHive/ContainerHive/compare/v0.18.3...v0.19.0) (2026-05-19)

### Features

* **lint:** add ch lint command with hadolint, GitLab Code Quality, and text output ([#104](https://github.com/ContainerHive/ContainerHive/issues/104)) ([23995c9](https://github.com/ContainerHive/ContainerHive/commit/23995c94ca8b202cce33e5f899175a6f513c09d2))

## [0.18.3](https://github.com/ContainerHive/ContainerHive/compare/v0.18.2...v0.18.3) (2026-05-19)

### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.9.0 ([#110](https://github.com/ContainerHive/ContainerHive/issues/110)) ([0ec59d2](https://github.com/ContainerHive/ContainerHive/commit/0ec59d266b99b880f17ef70d32d3f615185c5c71))
* **deps:** update module modernc.org/sqlite to v1.50.1 ([#109](https://github.com/ContainerHive/ContainerHive/issues/109)) ([fc72da0](https://github.com/ContainerHive/ContainerHive/commit/fc72da07f68aedb5b3c580a8f3ea83e7a2ae4139))

## [0.18.2](https://github.com/ContainerHive/ContainerHive/compare/v0.18.1...v0.18.2) (2026-05-14)

### Bug Fixes

* Fix schema upload ([5b3538d](https://github.com/ContainerHive/ContainerHive/commit/5b3538d1849461572001738a065830b5fb2a5d57))

## [0.18.1](https://github.com/ContainerHive/ContainerHive/compare/v0.18.0...v0.18.1) (2026-05-14)

### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.0 ([#108](https://github.com/ContainerHive/ContainerHive/issues/108)) ([fa56c30](https://github.com/ContainerHive/ContainerHive/commit/fa56c30607c9368af31c47a4bb8ae2e93f9f2c5e))

## [0.18.0](https://github.com/ContainerHive/ContainerHive/compare/v0.17.2...v0.18.0) (2026-05-11)

### Features

* scope registry cache ref per image/tag/platform ([#100](https://github.com/ContainerHive/ContainerHive/issues/100)) ([8587bef](https://github.com/ContainerHive/ContainerHive/commit/8587beff0303fe22bec55bdb7959f82aee87d3cd))

## [0.17.2](https://github.com/ContainerHive/ContainerHive/compare/v0.17.1...v0.17.2) (2026-05-11)

### Bug Fixes

* **deps:** update module github.com/containerd/containerd/v2 to v2.3.0 ([#102](https://github.com/ContainerHive/ContainerHive/issues/102)) ([3533aef](https://github.com/ContainerHive/ContainerHive/commit/3533aef5ee676dac899d665b67770c2d5fdbf01a))

## [0.17.1](https://github.com/ContainerHive/ContainerHive/compare/v0.17.0...v0.17.1) (2026-05-07)

### Bug Fixes

* **deps:** update module github.com/anchore/syft to v1.44.0 ([#99](https://github.com/ContainerHive/ContainerHive/issues/99)) ([e9e2085](https://github.com/ContainerHive/ContainerHive/commit/e9e2085cc648534d2000ba992663e6b5e7d18f02))

## [0.17.0](https://github.com/ContainerHive/ContainerHive/compare/v0.16.1...v0.17.0) (2026-05-04)

### Features

* add docker pull command to report ([264d98c](https://github.com/ContainerHive/ContainerHive/commit/264d98cecfd1439a8294a9cf11d4a510f538cf93))

## [0.16.1](https://github.com/ContainerHive/ContainerHive/compare/v0.16.0...v0.16.1) (2026-05-04)

### Bug Fixes

* **deps:** update module github.com/docker/cli to v29.4.2+incompatible ([#95](https://github.com/ContainerHive/ContainerHive/issues/95)) ([10cd8be](https://github.com/ContainerHive/ContainerHive/commit/10cd8be951bc5dc255458dd65db3ade08ea125de))
* **deps:** update module modernc.org/sqlite to v1.50.0 ([#97](https://github.com/ContainerHive/ContainerHive/issues/97)) ([56a0396](https://github.com/ContainerHive/ContainerHive/commit/56a0396d119043c337df6733d966fb3027037928))

## [0.16.0](https://github.com/ContainerHive/ContainerHive/compare/v0.15.0...v0.16.0) (2026-05-02)

### Features

* Add container structure test schema ([5f2c1c3](https://github.com/ContainerHive/ContainerHive/commit/5f2c1c33dc04321f6dddecfaa032aa3d78896f90))

## [0.15.0](https://github.com/ContainerHive/ContainerHive/compare/v0.14.0...v0.15.0) (2026-05-02)

### Features

* add --build flag to test command ([#93](https://github.com/ContainerHive/ContainerHive/issues/93)) ([d601483](https://github.com/ContainerHive/ContainerHive/commit/d601483a6841dae6af74da29f67b0999c7f8389d))

## [0.14.0](https://github.com/ContainerHive/ContainerHive/compare/v0.13.2...v0.14.0) (2026-05-02)

### Features

* add global --generate flag to opt in to generating before commands ([#92](https://github.com/ContainerHive/ContainerHive/issues/92)) ([559ab24](https://github.com/ContainerHive/ContainerHive/commit/559ab24997e758cbd076cd3b14b4bda8476383b0))
