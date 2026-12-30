# Changelog

## [0.2.12](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.11...v0.2.12) (2026-12-30)


### Miscellaneous

* **renovate:** batch non-major updates into one weekly pull request ([9d6bc97](https://github.com/JeffResc/authentik-k8s-operator/commit/9d6bc97f2f034c45dc0e87d5d878ce6c02091d0f))
* **renovate:** batch non-major updates into one weekly pull request ([8fa0b0e](https://github.com/JeffResc/authentik-k8s-operator/commit/8fa0b0e5687d67f301daee2438099ee561626e95))

## [0.2.11](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.10...v0.2.11) (2026-12-29)


### Bug Fixes

* **chart:** set the default image repository to the published image ([96f8568](https://github.com/JeffResc/authentik-k8s-operator/commit/96f8568814a9326c3267a4e785503a9f79589a83))
* **chart:** set the default image repository to the published image ([c6be0ff](https://github.com/JeffResc/authentik-k8s-operator/commit/c6be0ffd7863cc351e66a6c60bbd6a6c69795335))
* **controller:** delete duplicate Authentik objects that concurrent operators create ([eacd6a2](https://github.com/JeffResc/authentik-k8s-operator/commit/eacd6a2b368a3b46747d2a16b3c9b632c53786d3))
* **controller:** delete duplicate Authentik objects that concurrent operators create ([fd2da63](https://github.com/JeffResc/authentik-k8s-operator/commit/fd2da638279727aa05683da3097e3b484bba17ed))
* correct 15 failure-handling defects found by a new chaos test suite ([e121d91](https://github.com/JeffResc/authentik-k8s-operator/commit/e121d917299d3b6372c565ff25a12e664fe05650))
* correct 15 failure-handling defects found by a new chaos test suite ([7b0f809](https://github.com/JeffResc/authentik-k8s-operator/commit/7b0f809da1a9d0c9ddd717680f733fa1b1e050f1))
* **deps:** bump golang.org/x/net to v0.64.0 for GO-2026-7051 ([e68ac8b](https://github.com/JeffResc/authentik-k8s-operator/commit/e68ac8bb2ff59816dcaccd8f7232a4efd8506791))
* **deps:** update module goauthentik.io/api/v3 to v3.2026110.1 ([bb89aa6](https://github.com/JeffResc/authentik-k8s-operator/commit/bb89aa6f2f702cd563ce7fdca347eef21e0402c7))
* **deps:** update module goauthentik.io/api/v3 to v3.2026110.1 ([eb9e03a](https://github.com/JeffResc/authentik-k8s-operator/commit/eb9e03af647a671f43e886e1a00e8172701164ca))
* validate flow slugs, keep groups that are still bound, and limit secret template memory ([070e516](https://github.com/JeffResc/authentik-k8s-operator/commit/070e5165df80d0857397fa158f14d9ae245e5436))
* validate flow slugs, keep groups that are still bound, and limit secret template memory ([72935d4](https://github.com/JeffResc/authentik-k8s-operator/commit/72935d494046fd079bb583557ed8282e002e236b))


### Miscellaneous

* **deps:** update actions/setup-go digest to d8cbb80 ([50de3dc](https://github.com/JeffResc/authentik-k8s-operator/commit/50de3dcac62a4f9ac35aa1932abb31158c62ecc1))
* **deps:** update actions/setup-go digest to d8cbb80 ([8ad14d9](https://github.com/JeffResc/authentik-k8s-operator/commit/8ad14d9f42dbfc68bcaa31880cdfc7ac3bf90e96))
* **deps:** update codecov/codecov-action digest to 84b9289 ([#316](https://github.com/JeffResc/authentik-k8s-operator/issues/316)) ([6d73c8a](https://github.com/JeffResc/authentik-k8s-operator/commit/6d73c8aa9f11698d1c4aaa6fdf3b5936259ba23b))
* **deps:** update dependency helm to v4.3.3 ([fd56549](https://github.com/JeffResc/authentik-k8s-operator/commit/fd56549f9056803a0246704374b3b072886f8262))
* **deps:** update dependency helm to v4.3.3 ([33b759c](https://github.com/JeffResc/authentik-k8s-operator/commit/33b759cf7e36e9f1e288648af651902a6252bcb4))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 8ce6dd8 ([526c3e3](https://github.com/JeffResc/authentik-k8s-operator/commit/526c3e35ab4646fa3cb5d5dbfe7010813d379783))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 8ce6dd8 ([2ec1dfd](https://github.com/JeffResc/authentik-k8s-operator/commit/2ec1dfdd7c48e6c8189b3d8861bc70b3fc7f3833))
* **deps:** update go-toolchain ([fd7e576](https://github.com/JeffResc/authentik-k8s-operator/commit/fd7e576fe4c2b0a3b7faa7a680e50854d573a023))
* **deps:** update go-toolchain ([4d8cb94](https://github.com/JeffResc/authentik-k8s-operator/commit/4d8cb942f82a3832ccdc3ff45bf2832ce882299f))
* **deps:** update golangci/golangci-lint-action action to v10 ([3cccdbc](https://github.com/JeffResc/authentik-k8s-operator/commit/3cccdbccedcfd1cd6c63804aaad54a304377855d))
* **deps:** update golangci/golangci-lint-action action to v10 ([c9429d5](https://github.com/JeffResc/authentik-k8s-operator/commit/c9429d5a43d9e57efcda514ea703096bdc5cfa3b))
* **deps:** update googleapis/release-please-action digest to 27f1e90 ([9494644](https://github.com/JeffResc/authentik-k8s-operator/commit/949464468f5e2de18587b3e28e42c57c652b7877))
* **deps:** update googleapis/release-please-action digest to 27f1e90 ([91ec7b9](https://github.com/JeffResc/authentik-k8s-operator/commit/91ec7b93d2503843f6cddf41f08eaf8be1c1ad19))
* **renovate:** automerge non-major updates once CI passes ([2932f5f](https://github.com/JeffResc/authentik-k8s-operator/commit/2932f5f3450fd53893c097e3a9c7b4519bcc1575))
* **renovate:** automerge non-major updates once CI passes ([9ce8c33](https://github.com/JeffResc/authentik-k8s-operator/commit/9ce8c33780b94824e3c7dcb31b14fa3f06d94d67))
* **renovate:** copy automerge rules into this repo's config ([b812dfb](https://github.com/JeffResc/authentik-k8s-operator/commit/b812dfb87c38730e1bb3d9d02fc4d47c82a86a2a))
* **renovate:** copy automerge rules into this repo's config ([3df72e1](https://github.com/JeffResc/authentik-k8s-operator/commit/3df72e11cefa304b426f37bc7363622474ada5fd))

## [0.2.10](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.9...v0.2.10) (2026-11-14)


### Bug Fixes

* **controller:** refuse to modify or delete Secrets not controlled by the owning resource ([59f57f6](https://github.com/JeffResc/authentik-k8s-operator/commit/59f57f6e2efe7960f99a082624853cbcb8b499d8))


### Miscellaneous

* merge main into fix/secret-ownership-check and keep both README security sections ([2624430](https://github.com/JeffResc/authentik-k8s-operator/commit/2624430147514fff34108feb5c7f80f067a7215d))

## [0.2.9](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.8...v0.2.9) (2026-11-13)


### Bug Fixes

* **api:** make application spec.slug immutable ([f711592](https://github.com/JeffResc/authentik-k8s-operator/commit/f7115922b56e31a8032911ade80cd23525053ac3))
* **api:** make application spec.slug immutable to prevent orphaned Authentik providers on rename ([09b14a1](https://github.com/JeffResc/authentik-k8s-operator/commit/09b14a1933157d84cb067931d5b2c13ad3293c60))
* **controller:** bind OAuth2 application and provider to the owning CR ([a3490db](https://github.com/JeffResc/authentik-k8s-operator/commit/a3490dbdc213350396025d04fa0ab809e742d2c7))
* **controller:** bind OAuth2 application and provider to the owning CR and refuse foreign slug adoption or deletion ([547cbb9](https://github.com/JeffResc/authentik-k8s-operator/commit/547cbb9607f95cbe9d943e878057a6bae1a21a20))
* **controller:** refuse to adopt or delete SAML objects not owned by the CR ([427a674](https://github.com/JeffResc/authentik-k8s-operator/commit/427a674fc6067b69799548245b11075d2c6d25a2))
* **controller:** refuse to adopt or delete SAML providers and applications not owned by the CR ([4ae89f1](https://github.com/JeffResc/authentik-k8s-operator/commit/4ae89f194a8cea264cc9bb62121181a59855fba2))
* **controller:** restrict signing keypairs to an allow-list and reject shared SAML issuer or audience ([1c1cf8f](https://github.com/JeffResc/authentik-k8s-operator/commit/1c1cf8f765ab981d0f5e5804554902cdf1ef73ee))
* **controller:** restrict signing keypairs to an operator allow-list and reject SAML issuer or audience used by another provider ([d546422](https://github.com/JeffResc/authentik-k8s-operator/commit/d546422014f5c1781027f8cab9767a6a495967e0))
* **deps:** update module k8s.io/apiextensions-apiserver to v0.37.2 ([3542e58](https://github.com/JeffResc/authentik-k8s-operator/commit/3542e581515ec4ad9432529837109d7475fccb63))
* **deps:** update module k8s.io/apiextensions-apiserver to v0.37.2 ([1eb0123](https://github.com/JeffResc/authentik-k8s-operator/commit/1eb012380b8007393bae72e96307d95416450fb3))
* **group:** manage only groups that carry the CR owner marker and gate isSuperuser, parents and roles behind --allow-group-privileged-fields ([cfc3c28](https://github.com/JeffResc/authentik-k8s-operator/commit/cfc3c288239b46a18a09cab524d6860939fcceb0))
* **group:** manage only owned groups and gate privileged group fields ([501d7d6](https://github.com/JeffResc/authentik-k8s-operator/commit/501d7d6564de0eef81ca26c8c6de4d59b3fd4101))
* **manager:** scope the Secret cache to operator-managed Secrets ([73978d1](https://github.com/JeffResc/authentik-k8s-operator/commit/73978d1e6aea44a411196842ffb82b9061b6d3bd))
* **manager:** scope the Secret cache to operator-managed Secrets to prevent memory exhaustion ([daebac5](https://github.com/JeffResc/authentik-k8s-operator/commit/daebac5cbb20fcec79e2f294e05be098ad054b7f))
* **template:** bound secret template output size, intermediate values, and execution time ([9eead17](https://github.com/JeffResc/authentik-k8s-operator/commit/9eead17ee25be2300f62ee4d265a2b95f06a7328))
* **template:** bound secret template output size, intermediate values, and execution time ([846698e](https://github.com/JeffResc/authentik-k8s-operator/commit/846698e754f4e9cc25ecc5d27cef5ccbc0fa8d0d))


### Miscellaneous

* **deps:** update azure/setup-helm digest to 2f5e7bc ([2fdb8b7](https://github.com/JeffResc/authentik-k8s-operator/commit/2fdb8b7110ebca75d6f8ea3850d75844b69270a8))
* **deps:** update azure/setup-helm digest to 2f5e7bc ([474b933](https://github.com/JeffResc/authentik-k8s-operator/commit/474b9330182f3df262e3558ca7c8224794b84997))
* **deps:** update dependency helm to v4.3.2 ([08a2cd6](https://github.com/JeffResc/authentik-k8s-operator/commit/08a2cd6aaa301cde3b98e8cc963e03b02eaf8870))
* **deps:** update dependency helm to v4.3.2 ([bdef220](https://github.com/JeffResc/authentik-k8s-operator/commit/bdef220aa5b16192604a973c352c0413c09bbac9))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to aafe993 ([dbe77be](https://github.com/JeffResc/authentik-k8s-operator/commit/dbe77be085a6ff7a7367b0ee85165fe233d5698c))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to aafe993 ([dfb0c69](https://github.com/JeffResc/authentik-k8s-operator/commit/dfb0c695afd602a45f09fca1f106a54474b18722))
* **deps:** update go-toolchain ([b9a5e69](https://github.com/JeffResc/authentik-k8s-operator/commit/b9a5e69dc4ee660806aea5cd519283ee332bc775))
* **deps:** update go-toolchain ([977f571](https://github.com/JeffResc/authentik-k8s-operator/commit/977f571e7ee5b042b1b8cbec6d1422e95c422be7))
* merge main into fix/bounded-template-render ([d756281](https://github.com/JeffResc/authentik-k8s-operator/commit/d75628178a195cebaaaa6305e2e37b4d23cecc31))
* merge main into fix/bounded-template-render after the provider allow-list merge ([58392c3](https://github.com/JeffResc/authentik-k8s-operator/commit/58392c3f12d05838d1b24f9962992623ad8e7757))
* merge main into fix/provider-reference-allowlist and keep both the keypair allow-list and group privileged-field flags ([a88db8b](https://github.com/JeffResc/authentik-k8s-operator/commit/a88db8bddb982ae8361907115d3b6443063411ac))

## [0.2.8](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.7...v0.2.8) (2026-11-09)


### Features

* **application:** add groupBindings to bind authentik groups to applications ([5ac8b68](https://github.com/JeffResc/authentik-k8s-operator/commit/5ac8b6838616ece3c615bb667aef4f939fc0b37c))
* **application:** add groupBindings to bind authentik groups to applications ([881174a](https://github.com/JeffResc/authentik-k8s-operator/commit/881174a42713b55c2b40e4411c6060d9ff60710b))
* **group:** add AuthentikGroup CRD to manage authentik groups ([2b22a10](https://github.com/JeffResc/authentik-k8s-operator/commit/2b22a100a84d56a6923c8578445b6e322c9d80c6))
* **group:** add AuthentikGroup CRD to manage authentik groups and route event webhook events to a separate channel per controller ([d11b018](https://github.com/JeffResc/authentik-k8s-operator/commit/d11b0189997469a0d5fc8fd8e7b4007982da8420))

## [0.2.7](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.6...v0.2.7) (2026-11-09)


### Bug Fixes

* **oauth2:** set provider grant types so authentik 2026.8 accepts logins ([f41d25b](https://github.com/JeffResc/authentik-k8s-operator/commit/f41d25b04f980b4086b544166b713d0784ddd64f))
* **oauth2:** set provider grant types so authentik 2026.8 accepts logins ([cca8b6a](https://github.com/JeffResc/authentik-k8s-operator/commit/cca8b6a5562413b0239f2bc1a2631a592a174a58))

## [0.2.6](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.5...v0.2.6) (2026-11-07)


### Bug Fixes

* **controller:** replace deprecated Result.Requeue with RequeueAfter after adding finalizer to satisfy staticcheck SA1019 ([8ad6ff5](https://github.com/JeffResc/authentik-k8s-operator/commit/8ad6ff5bb791b5de2fbefcf287be2e09f9c9a4ff))
* **deps:** bump Go to 1.26.10, golang.org/x/net to v0.62.0 and govulncheck to v1.9.0 to clear govulncheck findings and track govulncheck in the go-toolchain renovate group ([e95c8a9](https://github.com/JeffResc/authentik-k8s-operator/commit/e95c8a9a3761d44e91ef85e9ae3be193242ac92e))
* **deps:** bump Go toolchain to 1.26.7 and golang.org/x/text to v0.39.0 to clear govulncheck findings ([0c09e86](https://github.com/JeffResc/authentik-k8s-operator/commit/0c09e86e329d0f2702b2e281553f3c1bd9fe1732))
* **deps:** fix govulncheck CI failure and group Go toolchain in Renovate ([78a1265](https://github.com/JeffResc/authentik-k8s-operator/commit/78a1265437a48928707d5d5dddf6746e78af1278))
* **deps:** update kubernetes ([e74e1d1](https://github.com/JeffResc/authentik-k8s-operator/commit/e74e1d1816a1d59739be5cd59e8049861a8160bb))
* **deps:** update kubernetes ([bb4d835](https://github.com/JeffResc/authentik-k8s-operator/commit/bb4d835fe6fd9c81756d09f72877cd1b70bae630))
* **deps:** update kubernetes to v0.37.0 ([a373c77](https://github.com/JeffResc/authentik-k8s-operator/commit/a373c77e16445446270413aaeb1c3e92fba2555f))
* **deps:** update kubernetes to v0.37.0 ([7f76489](https://github.com/JeffResc/authentik-k8s-operator/commit/7f7648900d7c623bc6b55bf74e363691e997d164))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([a23956f](https://github.com/JeffResc/authentik-k8s-operator/commit/a23956fe7b46987012fae3b094a5b159867f93f1))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([c5bd548](https://github.com/JeffResc/authentik-k8s-operator/commit/c5bd5483e0f91a12aa02b2a64885b173d33976dd))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([5ae030a](https://github.com/JeffResc/authentik-k8s-operator/commit/5ae030a118033c4a08926b61631cedbe08c4948e))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([183f445](https://github.com/JeffResc/authentik-k8s-operator/commit/183f44537b9a20e90497d8eaf35f3f42160349f2))
* **deps:** update module github.com/prometheus/client_model to v0.6.3 ([5a1bda9](https://github.com/JeffResc/authentik-k8s-operator/commit/5a1bda97f857d4c6315067ca47c20a717d3350c2))
* **deps:** update module github.com/prometheus/client_model to v0.6.3 ([2439528](https://github.com/JeffResc/authentik-k8s-operator/commit/24395289e8f860692c1118d3aa6b427af9ace348))
* **deps:** update module goauthentik.io/api/v3 to v3.2026080.5 ([9438504](https://github.com/JeffResc/authentik-k8s-operator/commit/94385040e2de1479f95b664c3fae28c8204da87f))
* **deps:** update module goauthentik.io/api/v3 to v3.2026080.5 ([fcfc71b](https://github.com/JeffResc/authentik-k8s-operator/commit/fcfc71b33eb41bd7a27da9b81b065a1f1c3b49fb))
* **deps:** update module golang.org/x/time to v0.16.0 ([0021bfa](https://github.com/JeffResc/authentik-k8s-operator/commit/0021bfa82e4dec8da528b98812fbb91d9e39a24a))
* **deps:** update module golang.org/x/time to v0.16.0 ([1d151f0](https://github.com/JeffResc/authentik-k8s-operator/commit/1d151f05dbb9d23fb52c1d1bd9c6b07d835a83fc))
* **test:** pass dcrRegistration argument to NewOAuth2ProviderSetupURLs for goauthentik api v3.2026080.5 ([8a246d5](https://github.com/JeffResc/authentik-k8s-operator/commit/8a246d547c103db334456a42d5d3bbb3d3dbce56))


### Miscellaneous

* **deps:** update actions/checkout digest to 3d3c42e ([cbc13ea](https://github.com/JeffResc/authentik-k8s-operator/commit/cbc13eadee53be8e416cbb93a3e290466e3b5b19))
* **deps:** update actions/checkout digest to 3d3c42e ([8994dcf](https://github.com/JeffResc/authentik-k8s-operator/commit/8994dcf2c592de2acb65e4dbf67c0beeaa3f26e0))
* **deps:** update actions/setup-go action to v7 ([8eb59c4](https://github.com/JeffResc/authentik-k8s-operator/commit/8eb59c4d099cd6482a9bd5269f41be0957b4f4c5))
* **deps:** update actions/setup-go action to v7 ([fb69d4b](https://github.com/JeffResc/authentik-k8s-operator/commit/fb69d4b901370c977cc4f1c49cf5399f557acf76))
* **deps:** update actions/setup-go digest to 924ae3a ([ab6d8ef](https://github.com/JeffResc/authentik-k8s-operator/commit/ab6d8ef8fcd0ed4459fbbd6e52ac93960b383c3a))
* **deps:** update actions/setup-go digest to 924ae3a ([6b7cda1](https://github.com/JeffResc/authentik-k8s-operator/commit/6b7cda16adf24baed18dac62fa7aeb4fb3ac5bdd))
* **deps:** update azure/setup-helm digest to 9bc31f4 ([aae6a7d](https://github.com/JeffResc/authentik-k8s-operator/commit/aae6a7dfaf5c75f75055e77800d8c597a845e47e))
* **deps:** update azure/setup-helm digest to 9bc31f4 ([9fc030b](https://github.com/JeffResc/authentik-k8s-operator/commit/9fc030b05dbc5fcddc9af925b918f4ea0d492f4e))
* **deps:** update codecov/codecov-action digest to 303a32d ([976eafb](https://github.com/JeffResc/authentik-k8s-operator/commit/976eafb26b4152258203a2f8399173391949ec87))
* **deps:** update codecov/codecov-action digest to 303a32d ([58fb5a5](https://github.com/JeffResc/authentik-k8s-operator/commit/58fb5a5bc486581e1f52c2c2ae237805f82bb765))
* **deps:** update dependency helm to v4.2.4 ([2ad3047](https://github.com/JeffResc/authentik-k8s-operator/commit/2ad304782d1ac2ef216f6dccf508788dc5240715))
* **deps:** update dependency helm to v4.2.4 ([a6fcd0a](https://github.com/JeffResc/authentik-k8s-operator/commit/a6fcd0a0eb1356ada206e34d052d8f0579c454ba))
* **deps:** update dependency helm to v4.3.1 ([147eb0b](https://github.com/JeffResc/authentik-k8s-operator/commit/147eb0be4c62a49376c1c8a13bf5bede661cc0af))
* **deps:** update dependency helm to v4.3.1 ([f8f7f88](https://github.com/JeffResc/authentik-k8s-operator/commit/f8f7f889f979e51e2e9db34e305da06f11292a28))
* **deps:** update docker/build-push-action digest to 53b7df9 ([0cb2320](https://github.com/JeffResc/authentik-k8s-operator/commit/0cb232037b90f0fb678d2b73a52a33b732359780))
* **deps:** update docker/build-push-action digest to 53b7df9 ([6de867f](https://github.com/JeffResc/authentik-k8s-operator/commit/6de867f01178952d02a3b053c74fcf5ca844f556))
* **deps:** update docker/build-push-action digest to c3c9e26 ([5a52fd4](https://github.com/JeffResc/authentik-k8s-operator/commit/5a52fd4ee4815a74ee8ab317b52a10bb165e79ec))
* **deps:** update docker/build-push-action digest to c3c9e26 ([a0890f1](https://github.com/JeffResc/authentik-k8s-operator/commit/a0890f1afabc6eca6d10f80684fa67437d932ebf))
* **deps:** update docker/login-action digest to 8aa5831 ([c806f71](https://github.com/JeffResc/authentik-k8s-operator/commit/c806f71cc2fa0163e623d96066c7ee23587e536c))
* **deps:** update docker/login-action digest to 8aa5831 ([1ff6fdc](https://github.com/JeffResc/authentik-k8s-operator/commit/1ff6fdc0a2db37e67a952fc505b221302c477c2f))
* **deps:** update docker/login-action digest to dbcb813 ([7bdb952](https://github.com/JeffResc/authentik-k8s-operator/commit/7bdb9521ab0b7f27e9284f0d5bfd253034aa8049))
* **deps:** update docker/login-action digest to dbcb813 ([85888f8](https://github.com/JeffResc/authentik-k8s-operator/commit/85888f89d47640db31f84902e34a95a12cde2baa))
* **deps:** update docker/metadata-action digest to dc80280 ([f4827f4](https://github.com/JeffResc/authentik-k8s-operator/commit/f4827f465c466f905d3572beb3426f590ee4c5e2))
* **deps:** update docker/metadata-action digest to dc80280 ([79ccd46](https://github.com/JeffResc/authentik-k8s-operator/commit/79ccd46916c1f8251346152a0bb27ab4a5703f8b))
* **deps:** update docker/setup-buildx-action digest to 37fe631 ([95eb7b2](https://github.com/JeffResc/authentik-k8s-operator/commit/95eb7b26e0fde23892d39d526d3ce301bb8f3f2c))
* **deps:** update docker/setup-buildx-action digest to 37fe631 ([f9375bf](https://github.com/JeffResc/authentik-k8s-operator/commit/f9375bfc52f638480a411e949e2167ec7e62e473))
* **deps:** update docker/setup-buildx-action digest to bb05f3f ([cae1a74](https://github.com/JeffResc/authentik-k8s-operator/commit/cae1a740f7cf0766f00263c574aa7e20f29f07ff))
* **deps:** update docker/setup-buildx-action digest to bb05f3f ([33cd3c5](https://github.com/JeffResc/authentik-k8s-operator/commit/33cd3c5919e575d7dc87e7309a454faa58bc3416))
* **deps:** update docker/setup-buildx-action digest to f87e599 ([0185c58](https://github.com/JeffResc/authentik-k8s-operator/commit/0185c587902a8c9deabdceefc88d71c33e61ffea))
* **deps:** update docker/setup-buildx-action digest to f87e599 ([30cdc18](https://github.com/JeffResc/authentik-k8s-operator/commit/30cdc1894ee2677df06318dc75d0f3652900ef00))
* **deps:** update docker/setup-qemu-action digest to 96fe6ef ([0ddd1b3](https://github.com/JeffResc/authentik-k8s-operator/commit/0ddd1b35e9f1be6db6890c4cfad9865d5e31d473))
* **deps:** update docker/setup-qemu-action digest to 96fe6ef ([bffc51d](https://github.com/JeffResc/authentik-k8s-operator/commit/bffc51d11a376069732e54d84747968e1136f6ec))
* **deps:** update docker/setup-qemu-action digest to 9901266 ([417c732](https://github.com/JeffResc/authentik-k8s-operator/commit/417c73220191f0259c3b6ff95e3c220fa892f74e))
* **deps:** update docker/setup-qemu-action digest to 9901266 ([b42d874](https://github.com/JeffResc/authentik-k8s-operator/commit/b42d874024f61dcdd19dc903ee20ce52b07f7a05))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 1c2c046 ([2db01b6](https://github.com/JeffResc/authentik-k8s-operator/commit/2db01b6d8417667dec92e7829ae6c2f89307982e))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 1c2c046 ([a03acf1](https://github.com/JeffResc/authentik-k8s-operator/commit/a03acf1a366f51d72b03a80398572dc380e98dae))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 25ac8f0 ([6b10ef8](https://github.com/JeffResc/authentik-k8s-operator/commit/6b10ef868d14b98edb9ef8e8589e60f580400643))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 25ac8f0 ([7067958](https://github.com/JeffResc/authentik-k8s-operator/commit/70679584c2c0fc5d34c7e8da4415a4e784bad87f))
* **deps:** update go-toolchain ([790a897](https://github.com/JeffResc/authentik-k8s-operator/commit/790a897a5a37d7092f56bd8f3d310cfa445f0679))
* **deps:** update go-toolchain ([f985223](https://github.com/JeffResc/authentik-k8s-operator/commit/f985223ee94ed8fd5e3a95e85cbe515ac54e1e21))
* **deps:** update golangci/golangci-lint-action digest to ba0d7d2 ([9561664](https://github.com/JeffResc/authentik-k8s-operator/commit/9561664be7d4603398fe2a076de888e625adb252))
* **deps:** update golangci/golangci-lint-action digest to ba0d7d2 ([a604354](https://github.com/JeffResc/authentik-k8s-operator/commit/a60435487361611519cc9aa0caa0da0e8ff9a038))
* **renovate:** group Go toolchain deps in lockstep and track deadcode version ([edbbad4](https://github.com/JeffResc/authentik-k8s-operator/commit/edbbad44a172b8420e6170d2262a5f5eb5269e7b))

## [0.2.5](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.4...v0.2.5) (2026-06-22)


### Bug Fixes

* **deps:** update kubernetes to v0.36.2 ([2d832c1](https://github.com/JeffResc/authentik-k8s-operator/commit/2d832c18ac2a3fd3c16a0fb399c59ca1acaf0053))
* **deps:** update kubernetes to v0.36.2 ([3e8d8dc](https://github.com/JeffResc/authentik-k8s-operator/commit/3e8d8dc76c0f5fd500a926920d0386dbaab345be))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.2 ([f898d7f](https://github.com/JeffResc/authentik-k8s-operator/commit/f898d7fb0c7fc2fd76f5e2ca5380f6af1694a9e8))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.2 ([34ebe82](https://github.com/JeffResc/authentik-k8s-operator/commit/34ebe82438ef24559df6e542f7edddc0279a7c4a))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.3 ([0706031](https://github.com/JeffResc/authentik-k8s-operator/commit/0706031fcf71f4a2be0a21f2d6b686ec6d5b2f5a))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.3 ([3c92d55](https://github.com/JeffResc/authentik-k8s-operator/commit/3c92d556a97555fd434056c160091771ad03e83d))


### Miscellaneous

* **deps:** update actions/checkout action to v7 ([7014f64](https://github.com/JeffResc/authentik-k8s-operator/commit/7014f6481b48f344475aaa44eb323c923a99a90e))
* **deps:** update actions/checkout action to v7 ([7c0047f](https://github.com/JeffResc/authentik-k8s-operator/commit/7c0047f3540ae0ce796a8790af64ac4db56b2f8f))
* **deps:** update actions/checkout digest to df4cb1c ([550ef16](https://github.com/JeffResc/authentik-k8s-operator/commit/550ef16df22265409968a6027437c2b1ad06f5c2))
* **deps:** update actions/checkout digest to df4cb1c ([41563c8](https://github.com/JeffResc/authentik-k8s-operator/commit/41563c8112b892731f4824a87e769b48f2a69213))
* **deps:** update codecov/codecov-action action to v7 ([85b44a5](https://github.com/JeffResc/authentik-k8s-operator/commit/85b44a55277bcda2eb87a9290fa057328fe5afb7))
* **deps:** update codecov/codecov-action action to v7 ([610dce9](https://github.com/JeffResc/authentik-k8s-operator/commit/610dce91cdd00317e9639b41d690d82217f70248))
* **deps:** update dependency go to v1.26.4 ([aee88da](https://github.com/JeffResc/authentik-k8s-operator/commit/aee88da0c4403e7246950e71d3a812565245836a))
* **deps:** update dependency go to v1.26.4 ([4ddeed5](https://github.com/JeffResc/authentik-k8s-operator/commit/4ddeed52590fd9fbc5c95681b98296ee6845acc3))
* **deps:** update dependency helm to v3.21.1 ([65d22ab](https://github.com/JeffResc/authentik-k8s-operator/commit/65d22ab53499daa524ca4b7d468a8bdfdda0819c))
* **deps:** update dependency helm to v3.21.1 ([faf8666](https://github.com/JeffResc/authentik-k8s-operator/commit/faf8666459962fb1cab0a461dfc89c7ab392ce63))
* **deps:** update dependency helm to v3.21.2 ([32ac059](https://github.com/JeffResc/authentik-k8s-operator/commit/32ac059fceb05857d5fc05c503bd40372ca4ab17))
* **deps:** update dependency helm to v3.21.2 ([e8b0cba](https://github.com/JeffResc/authentik-k8s-operator/commit/e8b0cba192e6f37b4048a1884affbdc2c5ff845e))
* **deps:** update dependency helm to v4 ([3dd6b25](https://github.com/JeffResc/authentik-k8s-operator/commit/3dd6b25f8a54f716119313af9f1698cbe9ce62ea))
* **deps:** update dependency helm to v4 ([855177e](https://github.com/JeffResc/authentik-k8s-operator/commit/855177e5baed7b8da68ec6172e6b42210172717e))
* **deps:** update docker/setup-qemu-action digest to 0611638 ([3d85bd7](https://github.com/JeffResc/authentik-k8s-operator/commit/3d85bd7de9be5bcd1ea765d31486065f43bb9bef))
* **deps:** update docker/setup-qemu-action digest to 0611638 ([3b7ebb7](https://github.com/JeffResc/authentik-k8s-operator/commit/3b7ebb7a9bc06b8f04b975f8b1f00b3fa695cc25))
* **deps:** update golang:1.26-alpine docker digest to 3ad5730 ([3144c96](https://github.com/JeffResc/authentik-k8s-operator/commit/3144c9631eaaa71d80940f75aaa0f7994da3c3fc))
* **deps:** update golang:1.26-alpine docker digest to 3ad5730 ([d2da960](https://github.com/JeffResc/authentik-k8s-operator/commit/d2da9606e82ff17f8b71fb763de0995fb4e57968))
* **deps:** update golang:1.26-alpine docker digest to 7a3e500 ([a7303fc](https://github.com/JeffResc/authentik-k8s-operator/commit/a7303fc17d6fce94210d8c1c76cae1b24d7669da))
* **deps:** update golang:1.26-alpine docker digest to 7a3e500 ([f549e93](https://github.com/JeffResc/authentik-k8s-operator/commit/f549e934764d07df1e589e95a7d306f5e32ac196))

## [0.2.4](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.3...v0.2.4) (2026-05-23)


### Bug Fixes

* adapt to goauthentik.io/api/v3 v3.2026050.0 breaking changes ([b9d458f](https://github.com/JeffResc/authentik-k8s-operator/commit/b9d458f3a173c07e1dfe72fc5eff54ecdc052cae))
* **authentik:** use errors.As for bodyError interface check ([d18b0d9](https://github.com/JeffResc/authentik-k8s-operator/commit/d18b0d9badb4e3c83849c3964e567f57a2c602b1))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.0 ([d15c587](https://github.com/JeffResc/authentik-k8s-operator/commit/d15c5872ecce432582637c865929b1f91d87fc47))
* **deps:** update module goauthentik.io/api/v3 to v3.2026050.0 ([f9eecb8](https://github.com/JeffResc/authentik-k8s-operator/commit/f9eecb80fa2d60803daaec2e101acd87bb41747a))


### Miscellaneous

* bump golang.org/x/net to v0.55.0 to fix GO-2026-5026 ([323a20f](https://github.com/JeffResc/authentik-k8s-operator/commit/323a20fd0b12cdea69243bc94bce3ceaa93c8146))
* change license to GPL3.0 ([50aed31](https://github.com/JeffResc/authentik-k8s-operator/commit/50aed313875ec012d0e0c19491c0371182ba0f52))
* change license to GPL3.0 ([e58a2c5](https://github.com/JeffResc/authentik-k8s-operator/commit/e58a2c5069aa1bd8830d9eb46dbaa8c3ee63ce63))
* **deps:** update docker/build-push-action digest to f9f3042 ([a105316](https://github.com/JeffResc/authentik-k8s-operator/commit/a1053169f77e2d361c9d4d5c4eecbce4ef843626))
* **deps:** update docker/build-push-action digest to f9f3042 ([c07f969](https://github.com/JeffResc/authentik-k8s-operator/commit/c07f969800dc2eb81655669d465962b2208d4d93))
* **deps:** update docker/login-action digest to 650006c ([31e8afe](https://github.com/JeffResc/authentik-k8s-operator/commit/31e8afe78f9fa191e9109855481706107184c638))
* **deps:** update docker/login-action digest to 650006c ([8c90c75](https://github.com/JeffResc/authentik-k8s-operator/commit/8c90c75e2b50a5089a9f2a772299f474c19556ac))
* **deps:** update docker/metadata-action digest to 80c7e94 ([5c6aadd](https://github.com/JeffResc/authentik-k8s-operator/commit/5c6aadd2aa0a71af9072e25424d3c218ab42292f))
* **deps:** update docker/metadata-action digest to 80c7e94 ([39dc535](https://github.com/JeffResc/authentik-k8s-operator/commit/39dc53527f38c07087a275230173f18876a7af0c))
* **deps:** update docker/setup-buildx-action digest to d7f5e7f ([3eda89b](https://github.com/JeffResc/authentik-k8s-operator/commit/3eda89b81b3e2c30d55415438d7a0bc1ab28ab8a))
* **deps:** update docker/setup-buildx-action digest to d7f5e7f ([70be957](https://github.com/JeffResc/authentik-k8s-operator/commit/70be957119a315acb7c2700276dded973417dad2))
* **deps:** update golangci/golangci-lint-action digest to 82606bf ([4d21dc7](https://github.com/JeffResc/authentik-k8s-operator/commit/4d21dc749b6fcc18e6ed26c1056839ca4015b602))
* **deps:** update golangci/golangci-lint-action digest to 82606bf ([df5239b](https://github.com/JeffResc/authentik-k8s-operator/commit/df5239ba7bc09e2d9e22abbf06b00f2678dfd8d3))
* fix govulncheck GO-2026-5026 ([2c47d3d](https://github.com/JeffResc/authentik-k8s-operator/commit/2c47d3d0806581f661f5b2466e7e23ff47acd905))

## [0.2.3](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.2...v0.2.3) (2026-05-19)


### Miscellaneous

* **deps:** update codecov/codecov-action digest to e79a696 ([18bf32d](https://github.com/JeffResc/authentik-k8s-operator/commit/18bf32da7a153d9ce80e3b762177daf48f16ca24))
* **deps:** update codecov/codecov-action digest to e79a696 ([e2afb1c](https://github.com/JeffResc/authentik-k8s-operator/commit/e2afb1cd853888e5731fa3ed9467fe1d38d0c833))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 963fa6c ([c8acbda](https://github.com/JeffResc/authentik-k8s-operator/commit/c8acbdab8428d2a0ad89c2c30c748cf19b679269))
* **deps:** update gcr.io/distroless/static:nonroot docker digest to 963fa6c ([baa3ef4](https://github.com/JeffResc/authentik-k8s-operator/commit/baa3ef4006d23834d7bdf87cf502972efc05804d))

## [0.2.2](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.1...v0.2.2) (2026-05-13)


### Bug Fixes

* **deps:** update kubernetes ([9e20579](https://github.com/JeffResc/authentik-k8s-operator/commit/9e205791c4abf2fc1aa082a155caebe2dfbe3b9b))
* **deps:** update kubernetes ([0482f76](https://github.com/JeffResc/authentik-k8s-operator/commit/0482f76bec55d8359933428971a5b2a7e8099279))
* **oauth2:** allow custom URI schemes in redirectUris ([a0fede6](https://github.com/JeffResc/authentik-k8s-operator/commit/a0fede628c13ec02301698662db3c63faae71e96))
* **oauth2:** allow custom URI schemes in redirectUris ([e622a6c](https://github.com/JeffResc/authentik-k8s-operator/commit/e622a6c1b855f40037338fbb094370ba67aba5a6))


### Miscellaneous

* **docs:** update CONTRIBUTING.md ([b07ff82](https://github.com/JeffResc/authentik-k8s-operator/commit/b07ff82ab9f3b5a600058d977f162e6a967f400a))

## [0.2.1](https://github.com/JeffResc/authentik-k8s-operator/compare/v0.2.0...v0.2.1) (2026-05-08)


### Miscellaneous

* **deps:** bump Go to 1.26.3 and golang.org/x/net to v0.53.0 ([f76fc55](https://github.com/JeffResc/authentik-k8s-operator/commit/f76fc5549fb0f58adb83f5f317c20b3cc310a841))
* **deps:** bump golang:1.26-alpine digest to Go 1.26.3 ([486dfdf](https://github.com/JeffResc/authentik-k8s-operator/commit/486dfdfd2debe4fc531e4ba044a492edcfb0e3ae))
* **deps:** bump k8s.io/* to v0.36.0 and controller-runtime to v0.24.0 ([ed9873a](https://github.com/JeffResc/authentik-k8s-operator/commit/ed9873a6e8aeaca4a85262ab4b76a1d030aeb81b))
* **deps:** update dependency golangci/golangci-lint to v2.12.1 ([f9a37ad](https://github.com/JeffResc/authentik-k8s-operator/commit/f9a37ad2afcfefd574fc86ee566fdb4f81701ae2))
* **deps:** update dependency golangci/golangci-lint to v2.12.1 ([74f5796](https://github.com/JeffResc/authentik-k8s-operator/commit/74f57961c375f6e6a968ad15a4affbd76f3456a4))
* **deps:** update dependency golangci/golangci-lint to v2.12.2 ([27ec365](https://github.com/JeffResc/authentik-k8s-operator/commit/27ec3654367561dd0032c088c189570c2a451d77))
* **deps:** update googleapis/release-please-action action to v5 ([ed58850](https://github.com/JeffResc/authentik-k8s-operator/commit/ed58850dcf51b5aa3b0414af0b8b9d656f3d498f))
* **deps:** update module k8s.io/apimachinery to v0.36.0 ([b714473](https://github.com/JeffResc/authentik-k8s-operator/commit/b714473707e1efa57244f36db6af5e487f95e33c))

## [0.2.0](https://github.com/JeffResc/authentik-k8s-operator/compare/0.1.0...v0.2.0) (2026-04-18)


### ⚠ BREAKING CHANGES

* The CRD kind has been renamed from AuthentikApplication to AuthentikOAuth2Application to clearly indicate the provider type. Existing AuthentikApplication resources must be recreated with the new kind. The Kubernetes resource name changes from authentikapplications to authentikoauth2applications.

### Features

* add admission webhook for SAML template validation ([5d6ce63](https://github.com/JeffResc/authentik-k8s-operator/commit/5d6ce63bd11a17c9cd38a6ab3b6ccdb56d8fa484))
* add admission webhook for template validation ([bc8a17e](https://github.com/JeffResc/authentik-k8s-operator/commit/bc8a17e17d5ee562c7d92450956561cc9344acd1))
* add AuthentikSAMLApplication CRD for SAML provider support ([87e0a80](https://github.com/JeffResc/authentik-k8s-operator/commit/87e0a80bfb0f465433011e4851973afe3720471f))
* add changelog-sections to release-please config ([730fa54](https://github.com/JeffResc/authentik-k8s-operator/commit/730fa543719e18fc65a7c4a64bfa71476b1a6b21))
* add changelog-sections to release-please config ([c5a2c2f](https://github.com/JeffResc/authentik-k8s-operator/commit/c5a2c2fec35573bd2549cfebaa40ebea0d977d1c))
* add client-side rate limiting for Authentik API calls ([4275b8f](https://github.com/JeffResc/authentik-k8s-operator/commit/4275b8ff5ed689923e91e785a4e01abf93438468))
* add custom Prometheus metrics for reconciliation ([0cfa0ec](https://github.com/JeffResc/authentik-k8s-operator/commit/0cfa0ec61dfb1f38fa2ac68abbaf72f5a41516e2))
* add custom Prometheus metrics for reconciliation ([e75948b](https://github.com/JeffResc/authentik-k8s-operator/commit/e75948b9cac409acc4b449c687ce792267ebfe17))
* add e2e test ([cf9dd83](https://github.com/JeffResc/authentik-k8s-operator/commit/cf9dd8308816d0b7f3002669cd7f4fa476efade7))
* add e2e test ([74712d4](https://github.com/JeffResc/authentik-k8s-operator/commit/74712d4f60ba4f46c5e2703e86aaed0608059c43))
* add MaxLength validation to CRD string fields ([023ccc3](https://github.com/JeffResc/authentik-k8s-operator/commit/023ccc33361348fe4695ee9afd0a77b899ef317d))
* add MaxLength validation to CRD string fields ([107582d](https://github.com/JeffResc/authentik-k8s-operator/commit/107582d0d23070e7d5524d62829fd5a69cca7c75)), closes [#58](https://github.com/JeffResc/authentik-k8s-operator/issues/58)
* add missingkey=error option to template parsing ([9b78006](https://github.com/JeffResc/authentik-k8s-operator/commit/9b7800620d17c6a7b62e69fec08d21dded9ed4df))
* add missingkey=error option to template parsing ([3ff274d](https://github.com/JeffResc/authentik-k8s-operator/commit/3ff274daa0e0380602eb81ae3661f36cfb3385f5)), closes [#53](https://github.com/JeffResc/authentik-k8s-operator/issues/53)
* add PodDisruptionBudget Helm template ([dfd44f5](https://github.com/JeffResc/authentik-k8s-operator/commit/dfd44f5964ee6ecfdebaa453856e2201956d8122))
* add PodDisruptionBudget Helm template ([f68837d](https://github.com/JeffResc/authentik-k8s-operator/commit/f68837ddf3d3ae7c00b7b411aeb04fc61f15a2f5)), closes [#54](https://github.com/JeffResc/authentik-k8s-operator/issues/54)
* add Prometheus metrics for Authentik API calls ([eefae26](https://github.com/JeffResc/authentik-k8s-operator/commit/eefae26a5e0961e984c8638a1648f51f6f6883ae))
* add Prometheus metrics for Authentik API calls ([d595060](https://github.com/JeffResc/authentik-k8s-operator/commit/d595060f3e6cc53a6e2530dc8006ee7f739013c3))
* add retry with exponential backoff for Authentik API calls ([3cf0032](https://github.com/JeffResc/authentik-k8s-operator/commit/3cf00324180be329a86567529ead4c336ff68230))
* add retry/backoff on Authentik API calls ([58ceddf](https://github.com/JeffResc/authentik-k8s-operator/commit/58ceddf7c255fd63ff09ce6ea53e2a9ebefc268f))
* add startup probe to deployment ([9e52361](https://github.com/JeffResc/authentik-k8s-operator/commit/9e523611a7d8841daf5e630e8b562d86b659ad91))
* add startup probe to deployment ([70ad936](https://github.com/JeffResc/authentik-k8s-operator/commit/70ad936923432690d86f7ba6aea9de71b586b098)), closes [#56](https://github.com/JeffResc/authentik-k8s-operator/issues/56)
* add topologySpreadConstraints and priorityClassName to Helm chart ([9ef688b](https://github.com/JeffResc/authentik-k8s-operator/commit/9ef688b085812e23c70c7bfcb3eb0da291a69662))
* add URL pattern validation to CRD fields ([5210cdb](https://github.com/JeffResc/authentik-k8s-operator/commit/5210cdb38940fbb7500ddb1ecdfe25185c301d78))
* add URL pattern validation to CRD fields ([bd01ea0](https://github.com/JeffResc/authentik-k8s-operator/commit/bd01ea0144d47a945768db3a6ae624aa1e2c3f68))
* add validating admission webhook for template validation ([dea7188](https://github.com/JeffResc/authentik-k8s-operator/commit/dea7188136eef9b51cf0b15abe73d35705720b32))
* cache Authentik client in readiness probe ([d6b3a29](https://github.com/JeffResc/authentik-k8s-operator/commit/d6b3a29eb60879ffbd7a117341280f5ca901f8bb))
* cache Authentik client in readiness probe ([248bd1b](https://github.com/JeffResc/authentik-k8s-operator/commit/248bd1b0cfb28aac8f482cdc3c51067e587a3e13)), closes [#46](https://github.com/JeffResc/authentik-k8s-operator/issues/46)
* define AuthentikClient interface for testability ([c48759c](https://github.com/JeffResc/authentik-k8s-operator/commit/c48759c4eda3fbfa3e080f098910e9b61970b264))
* define AuthentikClient interface for testability ([078e80e](https://github.com/JeffResc/authentik-k8s-operator/commit/078e80efde8834d12fe5df0ee0542d4f5438d459)), closes [#41](https://github.com/JeffResc/authentik-k8s-operator/issues/41)
* emit Kubernetes Events for reconciliation actions ([1b94510](https://github.com/JeffResc/authentik-k8s-operator/commit/1b9451056f95c2a2316b6a1d658991f59f62b663))
* emit Kubernetes Events for reconciliation actions ([346fc26](https://github.com/JeffResc/authentik-k8s-operator/commit/346fc2625bf18ec61a6759b489db6dade6437ab4)), closes [#100](https://github.com/JeffResc/authentik-k8s-operator/issues/100)
* limit concurrent reconciles to prevent Authentik API overload ([cf84f72](https://github.com/JeffResc/authentik-k8s-operator/commit/cf84f7257637005164eb146982d981fc202d3c66))
* limit concurrent reconciles to prevent Authentik API overload ([29592da](https://github.com/JeffResc/authentik-k8s-operator/commit/29592da1414d64ea46f32defb99de33e4032160b)), closes [#107](https://github.com/JeffResc/authentik-k8s-operator/issues/107)
* make readiness probe grace period configurable ([4f6abc8](https://github.com/JeffResc/authentik-k8s-operator/commit/4f6abc83199bacdbbd8b26049ee05da94959f9e6))
* make readiness probe grace period configurable ([9e668fb](https://github.com/JeffResc/authentik-k8s-operator/commit/9e668fb7b702603f439715aec698c0968f494169))
* make requeue delay configurable via --requeue-interval flag ([92c07c0](https://github.com/JeffResc/authentik-k8s-operator/commit/92c07c05912ea971186f14fabd090650c5b99216))
* make RequeueDelay configurable ([f682661](https://github.com/JeffResc/authentik-k8s-operator/commit/f682661c8f12e00901ca735ac08b6e65dbd5ab15))
* rate limit Authentik API calls ([af6919b](https://github.com/JeffResc/authentik-k8s-operator/commit/af6919b9746e783194ed07caa21f3d83faa8a7a5))
* rename AuthentikApplication to AuthentikOAuth2Application ([c66dd73](https://github.com/JeffResc/authentik-k8s-operator/commit/c66dd73a8145ec16a020ce6585aa97c1a8b7c7e1))
* resolve SAML property mapping names to UUIDs ([58607a8](https://github.com/JeffResc/authentik-k8s-operator/commit/58607a8914af8bd8ce1fed69f16be549a0643300))
* resolve SAML property mapping names to UUIDs ([0ac7a44](https://github.com/JeffResc/authentik-k8s-operator/commit/0ac7a4402e8e5678f64baf02f60183b0232eb946))
* set GOMAXPROCS automatically with uber-go/automaxprocs ([96753c5](https://github.com/JeffResc/authentik-k8s-operator/commit/96753c5a54fdd7b7a6574fdfa78c23e99057c7e9))
* set GOMAXPROCS automatically with uber-go/automaxprocs ([7f043b8](https://github.com/JeffResc/authentik-k8s-operator/commit/7f043b8d5fb0aedb123381faca5dfe02ecad75f0)), closes [#108](https://github.com/JeffResc/authentik-k8s-operator/issues/108)
* skip secret update when data is unchanged ([fda06f7](https://github.com/JeffResc/authentik-k8s-operator/commit/fda06f7c5e0397b5e3f50ac4a564798f0fe5fef8))
* skip secret update when data is unchanged ([4dc0b00](https://github.com/JeffResc/authentik-k8s-operator/commit/4dc0b00f9591bc75d939aec5cd64bfaacdcb6811)), closes [#101](https://github.com/JeffResc/authentik-k8s-operator/issues/101)
* support Authentik event webhooks for near-instant drift detection ([fbca30e](https://github.com/JeffResc/authentik-k8s-operator/commit/fbca30e3841fc8fcb240e513eb65634b58fb4ed4))
* support Authentik event webhooks for near-instant drift detection ([238bdb0](https://github.com/JeffResc/authentik-k8s-operator/commit/238bdb0408c527ed45de5cdd2a06c193fcd27f5c))
* use exponential backoff for transient Authentik API failures ([27b310a](https://github.com/JeffResc/authentik-k8s-operator/commit/27b310aefb2b2a18818f364bc240277989084bc3))
* use exponential backoff for transient Authentik API failures ([84aecfd](https://github.com/JeffResc/authentik-k8s-operator/commit/84aecfd7dcd55e688af548f2f3d78ee012650c93))
* use hashicorp/go-retryablehttp for Authentik API retry/backoff ([9a86391](https://github.com/JeffResc/authentik-k8s-operator/commit/9a86391587726ae9b0a599f56a2b6a41629d005c))
* use hashicorp/go-retryablehttp for Authentik API retry/backoff ([1250d06](https://github.com/JeffResc/authentik-k8s-operator/commit/1250d063ecac2c18412726f362d354bdc88a4a9a)), closes [#106](https://github.com/JeffResc/authentik-k8s-operator/issues/106)
* validate AUTHENTIK_URL format at startup ([e7d5798](https://github.com/JeffResc/authentik-k8s-operator/commit/e7d5798eafdfad9074c5587cd5048179fd7106ed))
* validate AUTHENTIK_URL format at startup ([305d121](https://github.com/JeffResc/authentik-k8s-operator/commit/305d12187776ef3e22a6d383b46aca44c46737c8)), closes [#45](https://github.com/JeffResc/authentik-k8s-operator/issues/45)


### Bug Fixes

* add cleanup pod logs to dump_debug for diagnosing e2e failures ([02e3c7d](https://github.com/JeffResc/authentik-k8s-operator/commit/02e3c7dd0d1c0f205bc4bdc89126818b6a888677))
* add missing secret parameter to NewReceiver test call ([fb040c8](https://github.com/JeffResc/authentik-k8s-operator/commit/fb040c8d31e685ab2569336aded5360f53824ecb))
* add missing secret parameter to NewReceiver test call ([d445bd0](https://github.com/JeffResc/authentik-k8s-operator/commit/d445bd078d1a6753e95617f322e5ce76be78ba87))
* add PageSize(1) to name-filtered API list calls ([9f01c3a](https://github.com/JeffResc/authentik-k8s-operator/commit/9f01c3aefea56a4acb3a2fcac38b490f007cfe7d))
* authentik e2e bootstrap ([1177892](https://github.com/JeffResc/authentik-k8s-operator/commit/1177892f57ab90d7b8a131626499700a0602d6f9))
* clean up event webhook config on shutdown and uninstall ([72a3d8c](https://github.com/JeffResc/authentik-k8s-operator/commit/72a3d8c479be332994d1de0275a53f57652c7aa1))
* clean up event webhook config on shutdown and uninstall ([886481c](https://github.com/JeffResc/authentik-k8s-operator/commit/886481cc343c409053fe130af95420547920d9f0))
* cleanup Job uses Go binary instead of curl/jq ([db4a987](https://github.com/JeffResc/authentik-k8s-operator/commit/db4a9870c0c801d00a113519d1593610bc8b5f86))
* cleanup Job uses Go binary instead of curl/jq ([adebe20](https://github.com/JeffResc/authentik-k8s-operator/commit/adebe20d9533d592049e67a7891f5c23736a7ab0))
* delete stale secret when spec.secret.name is changed ([e076445](https://github.com/JeffResc/authentik-k8s-operator/commit/e0764450407a103f065d96ef47b9724fd52b9670))
* e2e cleanup pod uses manifest instead of kubectl run ([da20fed](https://github.com/JeffResc/authentik-k8s-operator/commit/da20fed44f8f20d9f3f7182a8a10b071413a7011))
* e2e cleanup pod uses manifest instead of kubectl run ([ddc6301](https://github.com/JeffResc/authentik-k8s-operator/commit/ddc630148c36fd508a6f109679f2a8ec970b9332))
* event webhook receiver now enqueues SAML applications ([3d91896](https://github.com/JeffResc/authentik-k8s-operator/commit/3d91896790c2fa657407eb5619f4bcebb2fe4655))
* gofmt ([1b988d6](https://github.com/JeffResc/authentik-k8s-operator/commit/1b988d630fac185050b572f56332f9d2614409b2))
* gracefully shut down event webhook HTTP server ([a3508dd](https://github.com/JeffResc/authentik-k8s-operator/commit/a3508ddcd954fbec46a488f065a6742356b1c727))
* migrate SAML controller and SecretCleanup event to new events API ([754ec8a](https://github.com/JeffResc/authentik-k8s-operator/commit/754ec8a98e14a66cd3b4eac573b4f5628a73ee57))
* readiness probe tolerates transient Authentik downtime ([0a08b10](https://github.com/JeffResc/authentik-k8s-operator/commit/0a08b109d746160bb1ca80528758301e003475ee))
* readiness probe tolerates transient Authentik downtime ([1291566](https://github.com/JeffResc/authentik-k8s-operator/commit/1291566c010316faf825d9ccb082b9a30356256c))
* remove k3d cleanup from e2e ([b4f92d5](https://github.com/JeffResc/authentik-k8s-operator/commit/b4f92d5bd608e5d0a8187dcf68e99884da09252c))
* remove remaining result.Requeue deprecation in test ([cf06c1f](https://github.com/JeffResc/authentik-k8s-operator/commit/cf06c1f6f1c2665d08c623fa6e4226c106d96d6f))
* rename concrete struct to APIClient to resolve lint stutter ([8cdba60](https://github.com/JeffResc/authentik-k8s-operator/commit/8cdba609f2d5cb61521c7e4f5808c9a0c77ea572))
* replace sleep with wait_for loop for secret GC in e2e test ([44288ba](https://github.com/JeffResc/authentik-k8s-operator/commit/44288baffdca201fd95f393de9f75eb670137501))
* replace sleep with wait_for loop for secret GC in e2e test ([928bc49](https://github.com/JeffResc/authentik-k8s-operator/commit/928bc49e5f2d2aec9cc75290bea1f9d040f49dd6))
* replace sleep with wait_for loop for secret GC in e2e test ([b6cdcd7](https://github.com/JeffResc/authentik-k8s-operator/commit/b6cdcd7b0abf4b9fb1e860b951dda1ef15afc0db))
* replace sleep with wait_for loop for secret GC in e2e test ([1b13f77](https://github.com/JeffResc/authentik-k8s-operator/commit/1b13f77ed378d30e565c24aecd0847d889d4f521))
* replace sleep with wait_for loop for secret GC in e2e test ([d9d5fb4](https://github.com/JeffResc/authentik-k8s-operator/commit/d9d5fb4d79b8ab281997d7d3e6109d9a29d4b36a))
* replace sleep with wait_for loop for secret GC in e2e test ([7e2b311](https://github.com/JeffResc/authentik-k8s-operator/commit/7e2b311a220f556a47929daeca723c5ae5a1122f))
* resolve merge conflict, chain retry and metrics transports ([b99b957](https://github.com/JeffResc/authentik-k8s-operator/commit/b99b95788be21cb313a0bd7e8b0e2ae1e3c9ec57))
* resolve merge conflict, integrate requeue-interval with event webhook ([2bf7143](https://github.com/JeffResc/authentik-k8s-operator/commit/2bf71432d88ca94dbb5551a5319a4e3e22389ab2))
* resolve merge conflict, integrate retryablehttp with metrics transport ([d54d6ed](https://github.com/JeffResc/authentik-k8s-operator/commit/d54d6edd42fd842b5349b65ae7f9d470f6c356d8))
* resolve merge conflict, keep retryablehttp with metrics transport ([ba54a8b](https://github.com/JeffResc/authentik-k8s-operator/commit/ba54a8b893a35f89e372fce160fc9f6c0da500b6))
* resolve merge conflict, rename remaining references from event webhook ([e761caa](https://github.com/JeffResc/authentik-k8s-operator/commit/e761caaa1f3c603deb4b4f76ba1fcc6b660a3364))
* resolve merge conflicts, integrate admission and event webhooks ([a786032](https://github.com/JeffResc/authentik-k8s-operator/commit/a78603289d23cef80e1b93bda0768668e8275d67))
* return errors alongside RequeueAfter in controller error paths ([cc9497d](https://github.com/JeffResc/authentik-k8s-operator/commit/cc9497d4923e35007c69a50bd305f1095233a6c4))
* return errors alongside RequeueAfter in controller error paths ([9c2076d](https://github.com/JeffResc/authentik-k8s-operator/commit/9c2076da9387902814f40a797939beb1870cd670)), closes [#43](https://github.com/JeffResc/authentik-k8s-operator/issues/43)
* return status update errors from setCondition ([9e57a77](https://github.com/JeffResc/authentik-k8s-operator/commit/9e57a77fc20e618094969e297e1faa280af8014e))
* return status update errors from setCondition ([dd42ea4](https://github.com/JeffResc/authentik-k8s-operator/commit/dd42ea4ff625091033b25e16dbb2aac18dfbd30b)), closes [#44](https://github.com/JeffResc/authentik-k8s-operator/issues/44)
* set status conditions in handleDeletion on failure ([71aa12b](https://github.com/JeffResc/authentik-k8s-operator/commit/71aa12b09d37302e2294ddcb2797c4d8a8b13318))
* set status conditions in handleDeletion on failure ([0fbb859](https://github.com/JeffResc/authentik-k8s-operator/commit/0fbb85952cefecb98ca5e8e0d586de5529997060)), closes [#89](https://github.com/JeffResc/authentik-k8s-operator/issues/89)
* tolerate 405 from Authentik during webhook cleanup ([bf29ba1](https://github.com/JeffResc/authentik-k8s-operator/commit/bf29ba1613f3746ceea2657c2276f348cd6bbd5d))
* update SAML test struct literals for ApplicationBaseSpec embedding ([3e7a636](https://github.com/JeffResc/authentik-k8s-operator/commit/3e7a636e5e1f8710d11bda3659c0ba2b446bf2e3))
* use sync.Once for error tracker initialization to prevent data race ([5dd5110](https://github.com/JeffResc/authentik-k8s-operator/commit/5dd5110f144845f094a27b827b792c00436a17bb))
* use TARGETARCH in Dockerfile for multi-arch builds ([3264b67](https://github.com/JeffResc/authentik-k8s-operator/commit/3264b6728f6f61e0121f176b91f3fdac56405fc3))
* use TARGETARCH in Dockerfile for multi-arch builds ([a1edfb8](https://github.com/JeffResc/authentik-k8s-operator/commit/a1edfb84e0410ab60805de9dac1aad9aeb1b9e35)), closes [#99](https://github.com/JeffResc/authentik-k8s-operator/issues/99)
* wire SAML controller to event webhook channel and update flag description ([d872010](https://github.com/JeffResc/authentik-k8s-operator/commit/d872010cf114f67bf3379fe0cb2a33c1f963c1c4))


### Miscellaneous

* **deps:** update azure/setup-helm digest to dda3372 ([2754305](https://github.com/JeffResc/authentik-k8s-operator/commit/27543053d9fcd99b401295e3fa266fd69c2d72bf))
* **deps:** update golang:1.26-alpine docker digest to 27f8293 ([a0f6bb5](https://github.com/JeffResc/authentik-k8s-operator/commit/a0f6bb56387020611290ece4b08161acc836c1de))
* **deps:** update golang:1.26-alpine docker digest to 27f8293 ([6ec82e9](https://github.com/JeffResc/authentik-k8s-operator/commit/6ec82e912888386c4ae7e11b4f652d734a06a4a8))
* **deps:** update golang:1.26-alpine docker digest to f853308 ([a133181](https://github.com/JeffResc/authentik-k8s-operator/commit/a133181b0d027b1268a2463b68b243e72fc9e164))
* **deps:** update golang:1.26-alpine docker digest to f853308 ([e878c26](https://github.com/JeffResc/authentik-k8s-operator/commit/e878c264e30c563afb69741c6352c0549227b3fd))
* **deps:** update googleapis/release-please-action digest to 5c625bf ([7f27515](https://github.com/JeffResc/authentik-k8s-operator/commit/7f2751569819472937b90e2fe739c3c6b8da71ee))
* **deps:** update module golang.org/x/time to v0.15.0 ([68c05cc](https://github.com/JeffResc/authentik-k8s-operator/commit/68c05cc644b38f9b363a1e81dc86bab99d70ffef))
* **deps:** update module golang.org/x/time to v0.15.0 ([cfae915](https://github.com/JeffResc/authentik-k8s-operator/commit/cfae9151584166cea64bc85d7c285707cf140097))
* **deps:** update module k8s.io/api to v0.35.4 ([ee2d20e](https://github.com/JeffResc/authentik-k8s-operator/commit/ee2d20e52861118b9a9cf08b538ccdb33e81cb08))
* **deps:** update module k8s.io/api to v0.35.4 ([527ced8](https://github.com/JeffResc/authentik-k8s-operator/commit/527ced8518bb0875ec378ccbb6b2f78c7d38c4e6))
* **deps:** update module k8s.io/client-go to v0.35.4 ([ceae803](https://github.com/JeffResc/authentik-k8s-operator/commit/ceae803912964125502f160b8732cde2108719c1))
* **deps:** update module k8s.io/client-go to v0.35.4 ([49743f5](https://github.com/JeffResc/authentik-k8s-operator/commit/49743f5db23629d66ed055fc25262ea933310886))
* remove docker build from ci ([7aebe32](https://github.com/JeffResc/authentik-k8s-operator/commit/7aebe32df9144a18ff76f6f1b66c25de261bd93e))
