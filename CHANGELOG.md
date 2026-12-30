# Changelog

## [1.21.1](https://github.com/open-feature/go-sdk/compare/v1.21.0...v1.21.1) (2026-12-30)


### 🐛 Bug Fixes

* **memprovider:** keep the ContextEvaluator's error instead of reporting TYPE_MISMATCH ([#696](https://github.com/open-feature/go-sdk/issues/696)) ([db893e1](https://github.com/open-feature/go-sdk/commit/db893e128dbf916eecac676233a5b7f5459758f4))

## [1.21.0](https://github.com/open-feature/go-sdk/compare/v1.20.1...v1.21.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* **memprovider:** `InMemoryProvider.ObjectEvaluation` now returns the default value with `TYPE_MISMATCH` when a flag resolves to a scalar (boolean, string or number). Code that reads scalar variants through `ObjectValue` with `memprovider` or `TestProvider` must use the matching typed evaluation instead; maps, slices, structs and pointers are unaffected.

### 🐛 Bug Fixes

* avoid panic when replacing an uncomparable value-type provider ([#685](https://github.com/open-feature/go-sdk/issues/685)) ([b0da061](https://github.com/open-feature/go-sdk/commit/b0da061bf4cb997d46d7e15761923c1a29999e09))
* give each event handler its own copy of the event details ([#679](https://github.com/open-feature/go-sdk/issues/679)) ([a07784b](https://github.com/open-feature/go-sdk/commit/a07784bd5c72be2afdada4c12930de30fd9dde94))
* make client evaluation context and hooks concurrency-safe ([#682](https://github.com/open-feature/go-sdk/issues/682)) ([328b26e](https://github.com/open-feature/go-sdk/commit/328b26e3a6fc3e8a60713e41ad93da707d03118b))
* **memprovider:** return TYPE_MISMATCH for scalar object evaluations ([#667](https://github.com/open-feature/go-sdk/issues/667)) ([206bfaf](https://github.com/open-feature/go-sdk/commit/206bfaf6c1f3c2b5847885bd54c4bacea7076fac)), refs [#666](https://github.com/open-feature/go-sdk/issues/666)
* **multi:** copy provider flag metadata before adding strategy keys ([#687](https://github.com/open-feature/go-sdk/issues/687)) ([60e4766](https://github.com/open-feature/go-sdk/commit/60e4766268fc9454299d00368137069b1ea46182))
* **multi:** resolve the default comparator per evaluation in StrategyComparison ([#678](https://github.com/open-feature/go-sdk/issues/678)) ([da63c39](https://github.com/open-feature/go-sdk/commit/da63c396242750c4f0cc37a5f543022520556076))
* send PROVIDER_FATAL to error handlers registered in the fatal state ([#680](https://github.com/open-feature/go-sdk/issues/680)) ([d1bc7a5](https://github.com/open-feature/go-sdk/commit/d1bc7a571c54b209f7d07c276b9c33746b518cac)), refs [#676](https://github.com/open-feature/go-sdk/issues/676)
* **telemetry:** omit empty feature_flag.context.id ([#713](https://github.com/open-feature/go-sdk/issues/713)) ([7651a04](https://github.com/open-feature/go-sdk/commit/7651a04a38865f149e69dc56a7473a5e4013e0b9)), refs [#563](https://github.com/open-feature/go-sdk/issues/563)


### ✨ New Features

* add ContextWithEvaluationContext and EvaluationContextFromContext, and deprecate WithTransactionContext and TransactionContext ([#712](https://github.com/open-feature/go-sdk/issues/712)) ([055834c](https://github.com/open-feature/go-sdk/commit/055834cdd54be497b700041d03b168264679bfc3))
* add generic resolution error constructor and preserve wrapped causes ([#637](https://github.com/open-feature/go-sdk/issues/637)) ([40cc46b](https://github.com/open-feature/go-sdk/commit/40cc46b94e0d23091ee8fcddef7b34c1bcfcbdd2))


### 🧹 Chore

* **deps:** update dependency golangci-lint to v2.16.0 ([#690](https://github.com/open-feature/go-sdk/issues/690)) ([8b11c58](https://github.com/open-feature/go-sdk/commit/8b11c5857d013d92bf003147654cc98c31c312a4))
* **deps:** update dependency goreleaser to v2.20.4 ([#681](https://github.com/open-feature/go-sdk/issues/681)) ([23d2777](https://github.com/open-feature/go-sdk/commit/23d2777263745503be49c995ba93ad07846f887d))
* **deps:** update dependency goreleaser to v2.20.5 ([#686](https://github.com/open-feature/go-sdk/issues/686)) ([03550be](https://github.com/open-feature/go-sdk/commit/03550be1afc46eb0fa8f3448b3e3e6205db19cca))
* **deps:** update dependency goreleaser to v2.20.6 ([#698](https://github.com/open-feature/go-sdk/issues/698)) ([21cf2db](https://github.com/open-feature/go-sdk/commit/21cf2db4588842efd0e0dd897b5d3f35a651f41d))
* **deps:** update dependency goreleaser to v2.20.7 ([#716](https://github.com/open-feature/go-sdk/issues/716)) ([42343a7](https://github.com/open-feature/go-sdk/commit/42343a7e70f75fd762cb3e76e58a6207ecc26be4))
* **deps:** update googleapis/release-please-action action to v5.0.1 ([#689](https://github.com/open-feature/go-sdk/issues/689)) ([32cc9f7](https://github.com/open-feature/go-sdk/commit/32cc9f78490356ed4d39c49c63d8dad7c8930283))
* **deps:** update jdx/mise-action action to v5.6.0 ([#688](https://github.com/open-feature/go-sdk/issues/688)) ([f78e42a](https://github.com/open-feature/go-sdk/commit/f78e42a6dc97356ba670cb82be88d380644e7862))
* **deps:** update module go:golang.org/x/vuln/cmd/govulncheck to v1.11.0 ([#725](https://github.com/open-feature/go-sdk/issues/725)) ([5e1f02c](https://github.com/open-feature/go-sdk/commit/5e1f02c3bf0f51c102a26a1a74d01a7ebb9a92dc))
* **deps:** update module golang.org/x/text to v0.45.0 ([#692](https://github.com/open-feature/go-sdk/issues/692)) ([afe349f](https://github.com/open-feature/go-sdk/commit/afe349fd47d731e6077bd3e65d0b54bcefa41982))
* update release please pipeline to support release immutability ([#661](https://github.com/open-feature/go-sdk/issues/661)) ([ae28fb8](https://github.com/open-feature/go-sdk/commit/ae28fb8da3011db5473e11294c7da2f2f18f448b))

## [1.20.1](https://github.com/open-feature/go-sdk/compare/v1.20.0...v1.20.1) (2026-12-05)


### 🐛 Bug Fixes

* **multi:** avoid panics on uncomparable values in StrategyComparison ([#664](https://github.com/open-feature/go-sdk/issues/664)) ([d9e4cc9](https://github.com/open-feature/go-sdk/commit/d9e4cc9389a39e31ce40a57cb33f8b46eebb534c))
* **multi:** cancel the comparison strategy's group context on return ([#643](https://github.com/open-feature/go-sdk/issues/643)) ([d9be7cd](https://github.com/open-feature/go-sdk/commit/d9be7cd52fe2a939e73b8e39aa853fccd0c5b757))
* **multi:** preserve provider reason on successful evaluations ([#632](https://github.com/open-feature/go-sdk/issues/632)) ([b20d284](https://github.com/open-feature/go-sdk/commit/b20d2849797ee7a59bb0556f56d46942d5198804))
* pass the event error code to event handlers ([#673](https://github.com/open-feature/go-sdk/issues/673)) ([d6abde8](https://github.com/open-feature/go-sdk/commit/d6abde80cc8d2f5192df2520cd69fe9d7b93cadf))
* report after-hook failures in finally evaluation details ([#623](https://github.com/open-feature/go-sdk/issues/623)) ([4a5c1e1](https://github.com/open-feature/go-sdk/commit/4a5c1e1a2f9339b48441521b99d31fcea19732aa))
* run handlers added on registration outside the executor lock ([#618](https://github.com/open-feature/go-sdk/issues/618)) ([c25d0ae](https://github.com/open-feature/go-sdk/commit/c25d0ae6d4980564078776291b7e8a3ea0706a07))
* stop the event goroutine of a replaced shared provider ([#628](https://github.com/open-feature/go-sdk/issues/628)) ([346f1f8](https://github.com/open-feature/go-sdk/commit/346f1f8e9ba62192010caeefe280af83b6b38382))


### 🧹 Chore

* **deps:** lock file maintenance ([#635](https://github.com/open-feature/go-sdk/issues/635)) ([37dc7b2](https://github.com/open-feature/go-sdk/commit/37dc7b22569afea993aef15c54eb11303cedb837))
* **deps:** lock file maintenance ([#670](https://github.com/open-feature/go-sdk/issues/670)) ([8d5dbae](https://github.com/open-feature/go-sdk/commit/8d5dbaee52f3f44bb4c55795fc3bfb239ebf64ac))
* **deps:** pin open-feature/.github action to bf6b60b ([#674](https://github.com/open-feature/go-sdk/issues/674)) ([d0b1d1d](https://github.com/open-feature/go-sdk/commit/d0b1d1daa33061c0217ae7c4adf1ed2fed1d24c9))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.2 ([#647](https://github.com/open-feature/go-sdk/issues/647)) ([398b2b7](https://github.com/open-feature/go-sdk/commit/398b2b776fe965b5b6d5179140d70ec7b320ecac))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.3 ([#662](https://github.com/open-feature/go-sdk/issues/662)) ([18826ea](https://github.com/open-feature/go-sdk/commit/18826ea8426fc2cb75dd3bce67bb1a8358a1c935))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.4 ([#668](https://github.com/open-feature/go-sdk/issues/668)) ([9339c71](https://github.com/open-feature/go-sdk/commit/9339c710ede896c508d68926923b73d4c0a099d6))
* **deps:** update dependency goreleaser to v2.19.0 ([#633](https://github.com/open-feature/go-sdk/issues/633)) ([28127ef](https://github.com/open-feature/go-sdk/commit/28127ef981f1ee4790f9aa0e1422646524676c49))
* **deps:** update dependency goreleaser to v2.20.0 ([#646](https://github.com/open-feature/go-sdk/issues/646)) ([199feb0](https://github.com/open-feature/go-sdk/commit/199feb01cfa900c956253232238a3d91b86e619e))
* **deps:** update dependency goreleaser to v2.20.1 ([#653](https://github.com/open-feature/go-sdk/issues/653)) ([2c08961](https://github.com/open-feature/go-sdk/commit/2c0896134c44159b08c7a684560b6fd2efa918bc))
* **deps:** update dependency goreleaser to v2.20.2 ([#654](https://github.com/open-feature/go-sdk/issues/654)) ([f282b1d](https://github.com/open-feature/go-sdk/commit/f282b1d5ab81a8974f216d2f43fb74ad14461ae4))
* **deps:** update dependency goreleaser to v2.20.3 ([#660](https://github.com/open-feature/go-sdk/issues/660)) ([a8c33c5](https://github.com/open-feature/go-sdk/commit/a8c33c584144d871f81f733a4d2080eb86ac6c50))
* **deps:** update jdx/mise-action action to v5.2.10 ([#657](https://github.com/open-feature/go-sdk/issues/657)) ([6a2a9fb](https://github.com/open-feature/go-sdk/commit/6a2a9fb3b05c86f727033d56218b9b9ccdf9cbcf))
* **deps:** update jdx/mise-action action to v5.2.3 ([#639](https://github.com/open-feature/go-sdk/issues/639)) ([1804a4b](https://github.com/open-feature/go-sdk/commit/1804a4b59007c2b195f13fe9dbf239030ec869ed))
* **deps:** update jdx/mise-action action to v5.2.4 ([#641](https://github.com/open-feature/go-sdk/issues/641)) ([578a89d](https://github.com/open-feature/go-sdk/commit/578a89df55257fd854044d5f07b8325546aadc81))
* **deps:** update jdx/mise-action action to v5.2.5 ([#644](https://github.com/open-feature/go-sdk/issues/644)) ([86bd27c](https://github.com/open-feature/go-sdk/commit/86bd27c81172f7a6dae9abed67d264eddb2aed9b))
* **deps:** update jdx/mise-action action to v5.2.6 ([#645](https://github.com/open-feature/go-sdk/issues/645)) ([a2a5b4f](https://github.com/open-feature/go-sdk/commit/a2a5b4f0206841479283e0a826275ca6a604a9f0))
* **deps:** update jdx/mise-action action to v5.2.7 ([#650](https://github.com/open-feature/go-sdk/issues/650)) ([bb9889d](https://github.com/open-feature/go-sdk/commit/bb9889dd33bad2cf5fd9bc97c3e6994fdc49ca3c))
* **deps:** update jdx/mise-action action to v5.2.8 ([#655](https://github.com/open-feature/go-sdk/issues/655)) ([b90a98f](https://github.com/open-feature/go-sdk/commit/b90a98fac6e6e1ad74b16534774fe4ecb7ceaf37))
* **deps:** update jdx/mise-action action to v5.2.9 ([#656](https://github.com/open-feature/go-sdk/issues/656)) ([3bcf508](https://github.com/open-feature/go-sdk/commit/3bcf508df410c18f7f6d485da30e887d896dd5f0))
* **deps:** update jdx/mise-action action to v5.3.0 ([#663](https://github.com/open-feature/go-sdk/issues/663)) ([1d525e9](https://github.com/open-feature/go-sdk/commit/1d525e9e3b0c312cc988c5b63d0f479d00750ac9))
* **deps:** update jdx/mise-action action to v5.4.0 ([#671](https://github.com/open-feature/go-sdk/issues/671)) ([5f15fd2](https://github.com/open-feature/go-sdk/commit/5f15fd2b05297abe08f4844f2315daba057730f0))
* **deps:** update jdx/mise-action action to v5.5.0 ([#675](https://github.com/open-feature/go-sdk/issues/675)) ([9a4737b](https://github.com/open-feature/go-sdk/commit/9a4737b5437313dbb3b74a559f93b9209078d150))
* **deps:** update module golang.org/x/sync to v0.25.0 ([#651](https://github.com/open-feature/go-sdk/issues/651)) ([e60a125](https://github.com/open-feature/go-sdk/commit/e60a125749e6705917af8a1393179e01a91e5639))
* **deps:** update module golang.org/x/text to v0.44.0 ([#652](https://github.com/open-feature/go-sdk/issues/652)) ([79fc933](https://github.com/open-feature/go-sdk/commit/79fc933c0a53e0ea97cfb7624c9246db651d761e))


### 📚 Documentation

* note that event handler order is not guaranteed ([#658](https://github.com/open-feature/go-sdk/issues/658)) ([e0f368f](https://github.com/open-feature/go-sdk/commit/e0f368f18000b29f6741a96d9ee157c5f1670985))


### 🚀 Performance

* skip the redundant context copy after before hooks ([#659](https://github.com/open-feature/go-sdk/issues/659)) ([9428373](https://github.com/open-feature/go-sdk/commit/9428373f3ce1d8b51113aaf9f9f9d00d0a27c32d))

## [1.20.0](https://github.com/open-feature/go-sdk/compare/v1.19.0...v1.20.0) (2026-10-24)


### ⚠ BREAKING CHANGES

* **memprovider:** `NewInMemoryProvider` now returns `*InMemoryProvider`, and all its methods have pointer receivers. Code that names the type explicitly must use `*memprovider.InMemoryProvider`; `p := memprovider.NewInMemoryProvider(flags)` is unaffected.

### 🐛 Bug Fixes

* **multi:** clean up a failed init in Shutdown, not Init ([#604](https://github.com/open-feature/go-sdk/issues/604)) ([11d6784](https://github.com/open-feature/go-sdk/commit/11d6784a70f54dba2b7510b4f32d63a28b887562)), closes [#561](https://github.com/open-feature/go-sdk/issues/561)
* **multi:** map FLAG_NOT_FOUND and TARGETING_KEY_MISSING to ErrorReason ([#593](https://github.com/open-feature/go-sdk/issues/593)) ([5cc3ba2](https://github.com/open-feature/go-sdk/commit/5cc3ba2cd123825efa196e0b5aa0b71282625790))
* **multi:** report missing provider not-ready and fatal errors in resolution details ([#572](https://github.com/open-feature/go-sdk/issues/572)) ([6cd760c](https://github.com/open-feature/go-sdk/commit/6cd760c6a61cc3a0db60aa413ff4c65781a87158))
* preserve provider state on configuration changes ([#606](https://github.com/open-feature/go-sdk/issues/606)) ([136a6fe](https://github.com/open-feature/go-sdk/commit/136a6fe655a7ff0fe2bbe68687e8e88037e94803))
* report NOT_READY for a domain whose provider is initializing ([#570](https://github.com/open-feature/go-sdk/issues/570)) ([8641ee6](https://github.com/open-feature/go-sdk/commit/8641ee6d091e46137d0a7aa315337b6848bf813c)), closes [#550](https://github.com/open-feature/go-sdk/issues/550)
* run PROVIDER_ERROR handlers on registration when the provider is FATAL ([#600](https://github.com/open-feature/go-sdk/issues/600)) ([3c2b77b](https://github.com/open-feature/go-sdk/commit/3c2b77ba66520b80b11d00380a5d2a3e68a74bfb)), closes [#559](https://github.com/open-feature/go-sdk/issues/559)
* **telemetry:** validate flag metadata attribute types ([#624](https://github.com/open-feature/go-sdk/issues/624)) ([bd7ff55](https://github.com/open-feature/go-sdk/commit/bd7ff55b662d0c16eb13954ea8019b65b309078f))


### ✨ New Features

* **memprovider:** add a TrackingEvents accessor for recorded events ([#613](https://github.com/open-feature/go-sdk/issues/613)) ([37beb12](https://github.com/open-feature/go-sdk/commit/37beb124b02d5ea64dd4c03a496c46fb971a910d))
* **memprovider:** support updating the flag set ([#539](https://github.com/open-feature/go-sdk/issues/539)) ([3c83cde](https://github.com/open-feature/go-sdk/commit/3c83cdeaccbe319858c4a938e2e699ddcd8769f9)), closes [#530](https://github.com/open-feature/go-sdk/issues/530)


### 🧹 Chore

* **deps:** lock file maintenance ([#615](https://github.com/open-feature/go-sdk/issues/615)) ([c486380](https://github.com/open-feature/go-sdk/commit/c4863806b2b2c379f4d18ad81a87de5ba9c79a3a))
* **deps:** update dependency golangci-lint to v2.14.0 ([#608](https://github.com/open-feature/go-sdk/issues/608)) ([9420328](https://github.com/open-feature/go-sdk/commit/9420328836cbf78d94e552ab457b708646370af8))
* **deps:** update dependency golangci-lint to v2.15.0 ([#621](https://github.com/open-feature/go-sdk/issues/621)) ([471ccdc](https://github.com/open-feature/go-sdk/commit/471ccdced5c62d81456b4f662c9933d8ff284cbe))
* **deps:** update dependency goreleaser to v2.18.2 ([#607](https://github.com/open-feature/go-sdk/issues/607)) ([1ff295a](https://github.com/open-feature/go-sdk/commit/1ff295a7064433d69b82e71c3a84d3b4f1ed868e))
* **deps:** update dependency goreleaser to v2.18.3 ([#616](https://github.com/open-feature/go-sdk/issues/616)) ([0db5372](https://github.com/open-feature/go-sdk/commit/0db5372108e9873bac18d82cf884da9ee70224c3))
* **deps:** update jdx/mise-action action to v4.3.0 ([#609](https://github.com/open-feature/go-sdk/issues/609)) ([dbf5061](https://github.com/open-feature/go-sdk/commit/dbf506170e3c0b130319e77e706f32f306ecf771))
* **deps:** update jdx/mise-action action to v5 ([#611](https://github.com/open-feature/go-sdk/issues/611)) ([cd6fb9b](https://github.com/open-feature/go-sdk/commit/cd6fb9b002307cf8966b944a4be1318b15fae45c))
* **deps:** update jdx/mise-action action to v5.1.1 ([#612](https://github.com/open-feature/go-sdk/issues/612)) ([34162a2](https://github.com/open-feature/go-sdk/commit/34162a29c9095768d048c85b94e2d0a3fb369b6e))
* **deps:** update jdx/mise-action action to v5.1.2 ([#619](https://github.com/open-feature/go-sdk/issues/619)) ([e5bcfb6](https://github.com/open-feature/go-sdk/commit/e5bcfb6ab86af873c7cb6b2a1bb85b4bac0e45f2))
* **deps:** update jdx/mise-action action to v5.2.0 ([#622](https://github.com/open-feature/go-sdk/issues/622)) ([ffcbea9](https://github.com/open-feature/go-sdk/commit/ffcbea955a5a31cbc8e30e13f1f7652764e53bc9))
* **deps:** update jdx/mise-action action to v5.2.2 ([#629](https://github.com/open-feature/go-sdk/issues/629)) ([0471e6a](https://github.com/open-feature/go-sdk/commit/0471e6aa52da3800c7e7537b6053f3ee779b2ba6))
* **deps:** update module go:github.com/cyclonedx/cyclonedx-gomod/cmd/cyclonedx-gomod to v1.12.0 ([#610](https://github.com/open-feature/go-sdk/issues/610)) ([7407dca](https://github.com/open-feature/go-sdk/commit/7407dcaad9a8de92c238e2b44c6107a94c48063c))
* **deps:** update module golang.org/x/sync to v0.24.0 ([#614](https://github.com/open-feature/go-sdk/issues/614)) ([08c718e](https://github.com/open-feature/go-sdk/commit/08c718e448b3e896537d0a23db02fa9ca4118b4e))
* **deps:** update module golang.org/x/text to v0.43.0 ([#617](https://github.com/open-feature/go-sdk/issues/617)) ([5d62023](https://github.com/open-feature/go-sdk/commit/5d62023515e466126225b131e67bd18a25e401a5))
* standardize/update release please config ([#602](https://github.com/open-feature/go-sdk/issues/602)) ([2560258](https://github.com/open-feature/go-sdk/commit/256025846ea79ebea745bb6577234bab25d0d53e))

## [1.19.0](https://github.com/open-feature/go-sdk/compare/v1.18.0...v1.19.0) (2026-09-23)


⚠️ requires Go 1.26

### 🐛 Bug Fixes

* coerce int types to float64 in memprovider float evaluation ([#565](https://github.com/open-feature/go-sdk/issues/565)) ([a0892c2](https://github.com/open-feature/go-sdk/commit/a0892c296bd8b6d55188687e49dcc7692594f015)), closes [#564](https://github.com/open-feature/go-sdk/issues/564)
* copy flag metadata before returning evaluation details ([#601](https://github.com/open-feature/go-sdk/issues/601)) ([d8f757b](https://github.com/open-feature/go-sdk/commit/d8f757bf6ce4cd2efbdf4aed1d5887f1b9579f37))
* copy the caller's map in NewHookHints ([#573](https://github.com/open-feature/go-sdk/issues/573)) ([fcc5227](https://github.com/open-feature/go-sdk/commit/fcc52277d7518d375931dc0dfb38d80423861485)), closes [#562](https://github.com/open-feature/go-sdk/issues/562)
* merge before hook evaluation contexts instead of replacing them ([#569](https://github.com/open-feature/go-sdk/issues/569)) ([0f99e6d](https://github.com/open-feature/go-sdk/commit/0f99e6ddcb1ab341426d45a88b63a6789c5c639e))
* **multi:** buffer the comparison strategy's not-found channel ([#579](https://github.com/open-feature/go-sdk/issues/579)) ([5d64ff9](https://github.com/open-feature/go-sdk/commit/5d64ff9c5b4f362bc26cb8732d589155e9c6e2bd))
* **multi:** preserve fatal and not-ready provider states ([#580](https://github.com/open-feature/go-sdk/issues/580)) ([8f9f17d](https://github.com/open-feature/go-sdk/commit/8f9f17d56f469c34d2309aabdeb166c7424c9a23))
* **multi:** stop unchecked type assertions panicking out of flag evaluation ([#578](https://github.com/open-feature/go-sdk/issues/578)) ([86d35ff](https://github.com/open-feature/go-sdk/commit/86d35ff846b87cfdd63903c9b9494cfc99bf459b))
* populate EvaluationDetails on NOT_READY/FATAL short-circuit ([#541](https://github.com/open-feature/go-sdk/issues/541)) ([6b0824c](https://github.com/open-feature/go-sdk/commit/6b0824c6c7b9b69e40f26aedcc4406ad4d3a5cec))
* resolve disabled flags without an error ([#574](https://github.com/open-feature/go-sdk/issues/574)) ([9853ca0](https://github.com/open-feature/go-sdk/commit/9853ca0d646819d29fcf4c98862eb5b7b3fca113)), closes [#552](https://github.com/open-feature/go-sdk/issues/552)
* return an empty flag metadata record on evaluate's early returns ([#575](https://github.com/open-feature/go-sdk/issues/575)) ([5c9e08b](https://github.com/open-feature/go-sdk/commit/5c9e08b75303e88c1926de4c26dcdf53e699d16d))
* return default value from ObjectValueDetails on abnormal execution ([#566](https://github.com/open-feature/go-sdk/issues/566)) ([7fbae18](https://github.com/open-feature/go-sdk/commit/7fbae183c958a7ebc09cc0fa02d96e4765f2b1d9))
* set ErrorReason when typed accessors return TYPE_MISMATCH ([#538](https://github.com/open-feature/go-sdk/issues/538)) ([eef27af](https://github.com/open-feature/go-sdk/commit/eef27aff38ed6fd0ae7d18af005bcf46e80c9eeb))


### 🧹 Chore

* **deps:** update actions/cache action to v6.1.0 ([#588](https://github.com/open-feature/go-sdk/issues/588)) ([754400d](https://github.com/open-feature/go-sdk/commit/754400d96fcd8e45fb43884d2412a14bcfb993a9))
* **deps:** update actions/checkout action to v7.0.1 ([#587](https://github.com/open-feature/go-sdk/issues/587)) ([6381089](https://github.com/open-feature/go-sdk/commit/6381089baae9f466e11606a72e4df429b7719412))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.1 ([#589](https://github.com/open-feature/go-sdk/issues/589)) ([4286156](https://github.com/open-feature/go-sdk/commit/4286156cc04c2a2c0e0a7734be2c8602aedcb2c6))
* **deps:** update codecov/codecov-action action to v7.1.0 ([#590](https://github.com/open-feature/go-sdk/issues/590)) ([2c0c4cd](https://github.com/open-feature/go-sdk/commit/2c0c4cd05b152787f6320b061622dbe6ddfb6141))
* **deps:** update codecov/codecov-action action to v7.1.1 ([#599](https://github.com/open-feature/go-sdk/issues/599)) ([213d8f7](https://github.com/open-feature/go-sdk/commit/213d8f7e0ecd72945ffc6e7b481f90fb96d1ece5))
* **deps:** update golang/govulncheck-action action to v1.1.0 ([#585](https://github.com/open-feature/go-sdk/issues/585)) ([c60839e](https://github.com/open-feature/go-sdk/commit/c60839ed18a0d2a6952533dffc57ddd63a11e87a))
* **deps:** update golang/govulncheck-action digest to 032d455 ([#583](https://github.com/open-feature/go-sdk/issues/583)) ([9d8bab6](https://github.com/open-feature/go-sdk/commit/9d8bab69419f5bd9593471df46f368a530e4da1c))
* **deps:** update goreleaser/goreleaser-action action to v7 ([#534](https://github.com/open-feature/go-sdk/issues/534)) ([ffc9895](https://github.com/open-feature/go-sdk/commit/ffc98950d6bb707d02f1f78ea6c633f8a179ee4d))
* **deps:** update goreleaser/goreleaser-action action to v7.2.3 ([#586](https://github.com/open-feature/go-sdk/issues/586)) ([e18af7b](https://github.com/open-feature/go-sdk/commit/e18af7bf728114f123de9f74f2d2654a76820168))
* **deps:** update marocchino/sticky-pull-request-comment action to v3.0.5 ([#533](https://github.com/open-feature/go-sdk/issues/533)) ([65c97f1](https://github.com/open-feature/go-sdk/commit/65c97f128fd955e3c33a8fac0185df61bea1aa03))
* **deps:** update module golang.org/x/sync to v0.23.0 ([#591](https://github.com/open-feature/go-sdk/issues/591)) ([bb4f41f](https://github.com/open-feature/go-sdk/commit/bb4f41fa73a7932f9b2b1c64033db714a5577872))
* **deps:** update module golang.org/x/text to v0.42.0 ([#592](https://github.com/open-feature/go-sdk/issues/592)) ([f54203a](https://github.com/open-feature/go-sdk/commit/f54203a517761f74bb9e499ed1b74cdbf8b140f4))
* **deps:** update test-harness digest to b308c1b ([#584](https://github.com/open-feature/go-sdk/issues/584)) ([93be1b4](https://github.com/open-feature/go-sdk/commit/93be1b468ecb707639f6ff4386a91edd670562f4))
* upgrade Go to 1.26 and update dependencies ([#531](https://github.com/open-feature/go-sdk/issues/531)) ([3a6545b](https://github.com/open-feature/go-sdk/commit/3a6545be412dbe6b526a487eca96e692bede888f))

## [1.18.0](https://github.com/open-feature/go-sdk/compare/v1.17.2...v1.18.0) (2026-07-31)


### ⚠ BREAKING CHANGES

* **Removed the long-deprecated `github.com/open-feature/go-sdk/pkg/openfeature` package** (and its subpackage `pkg/openfeature/memprovider`). These were deprecated aliases that forwarded to the canonical packages; they've been marked `Deprecated:` since [#232](https://github.com/open-feature/go-sdk/pull/232), when the code moved from `pkg/openfeature` to the root `openfeature` package.

  **Migration:** update your import paths. The APIs are unchanged, so it's a drop-in replacement with no code changes beyond the imports:

  ```diff
  - github.com/open-feature/go-sdk/pkg/openfeature
  + github.com/open-feature/go-sdk/openfeature

  - github.com/open-feature/go-sdk/pkg/openfeature/memprovider
  + github.com/open-feature/go-sdk/openfeature/memprovider
  ```

  To migrate a whole module at once (one rule covers both, since the subpackage shares the prefix):

  ```sh
  grep -rl 'open-feature/go-sdk/pkg/openfeature' --include='*.go' . \
    | xargs perl -i -pe 's{open-feature/go-sdk/pkg/openfeature}{open-feature/go-sdk/openfeature}g'
  go mod tidy
  ```


### 🐛 Bug Fixes

* **event_executor:** update provider status before invoking API-level handlers ([#494](https://github.com/open-feature/go-sdk/issues/494)) ([42d65a5](https://github.com/open-feature/go-sdk/commit/42d65a5132de56e60533df1eb20786a8becac8ac))
* goroutine leaks in event executor shutdown handling ([#508](https://github.com/open-feature/go-sdk/issues/508)) ([703d1f8](https://github.com/open-feature/go-sdk/commit/703d1f8eb09bee960734d4de14e9e2f4ae688791))
* guard against nil ContextEvaluator func in memprovider Resolve ([#522](https://github.com/open-feature/go-sdk/issues/522)) ([eebb3bd](https://github.com/open-feature/go-sdk/commit/eebb3bda315bdbddc3ecb3b68dd46f4d86103f7d))


### ✨ New Features

* export EvaluationAPI and simplify provider/client its surface ([#511](https://github.com/open-feature/go-sdk/issues/511)) ([7d09980](https://github.com/open-feature/go-sdk/commit/7d09980f1530f9c2cc00072957041fd5126f7ee7))
* implement isolated API instances ([#492](https://github.com/open-feature/go-sdk/issues/492)) ([84afdff](https://github.com/open-feature/go-sdk/commit/84afdff542a41c0346fe6aa165b4d713c82a951d))


### 🧹 Chore

* delete deprecated pkg package ([#509](https://github.com/open-feature/go-sdk/issues/509)) ([95d4d71](https://github.com/open-feature/go-sdk/commit/95d4d71d3b20423079b8385e5552f3cda5968703))
* **deps:** replace google-github-actions/release-please-action action with googleapis/release-please-action v3 ([#496](https://github.com/open-feature/go-sdk/issues/496)) ([981609c](https://github.com/open-feature/go-sdk/commit/981609c013997827bba249eb576d4451d08b04b6))
* **deps:** update actions/cache action to v5 ([#501](https://github.com/open-feature/go-sdk/issues/501)) ([55795e8](https://github.com/open-feature/go-sdk/commit/55795e843ba7b35082bad50181fe92780dce6e42))
* **deps:** update actions/cache action to v6 ([#517](https://github.com/open-feature/go-sdk/issues/517)) ([da4da26](https://github.com/open-feature/go-sdk/commit/da4da26e4e1398402830019a3f91649f799de68b))
* **deps:** update actions/cache digest to 55cc834 ([#519](https://github.com/open-feature/go-sdk/issues/519)) ([10906e9](https://github.com/open-feature/go-sdk/commit/10906e9bc56a82543f8f65fd2e1e7d7b321abf8f))
* **deps:** update actions/checkout action to v6 ([#497](https://github.com/open-feature/go-sdk/issues/497)) ([0429a24](https://github.com/open-feature/go-sdk/commit/0429a24cf4491fc2318ae4811ba056b086fd0e3e))
* **deps:** update actions/checkout action to v7 ([#512](https://github.com/open-feature/go-sdk/issues/512)) ([f868dc0](https://github.com/open-feature/go-sdk/commit/f868dc05d48d525ad04f171a51f8931a0e1d5116))
* **deps:** update actions/checkout digest to 3d3c42e ([#524](https://github.com/open-feature/go-sdk/issues/524)) ([300ab7d](https://github.com/open-feature/go-sdk/commit/300ab7d6a8e86d6718b52c9ec9fdf210ef52b0d9))
* **deps:** update actions/checkout digest to df4cb1c ([#504](https://github.com/open-feature/go-sdk/issues/504)) ([ed17a45](https://github.com/open-feature/go-sdk/commit/ed17a45ffa708dad47273e4e8fe7d33b941a6620))
* **deps:** update actions/setup-go action to v6 ([#498](https://github.com/open-feature/go-sdk/issues/498)) ([d9440cf](https://github.com/open-feature/go-sdk/commit/d9440cf48a7ba382f8c70538b8f297b00c004c4f))
* **deps:** update actions/setup-go action to v7 ([#525](https://github.com/open-feature/go-sdk/issues/525)) ([0fb6f31](https://github.com/open-feature/go-sdk/commit/0fb6f31004d455c55bcba3ad8aac357163365a54))
* **deps:** update actions/setup-go digest to 924ae3a ([#516](https://github.com/open-feature/go-sdk/issues/516)) ([389dd22](https://github.com/open-feature/go-sdk/commit/389dd22bd00572ad71e2e99a521ad70de991a0fa))
* **deps:** update amannn/action-semantic-pull-request action to v6 ([#513](https://github.com/open-feature/go-sdk/issues/513)) ([1e5f48b](https://github.com/open-feature/go-sdk/commit/1e5f48bb871ad645d6170447f2808dc0482d090c))
* **deps:** update codecov/codecov-action action to v6 ([#502](https://github.com/open-feature/go-sdk/issues/502)) ([1322453](https://github.com/open-feature/go-sdk/commit/13224532ef1798f223672d2c107126d0e1633e45))
* **deps:** update codecov/codecov-action action to v7 ([#506](https://github.com/open-feature/go-sdk/issues/506)) ([ec83513](https://github.com/open-feature/go-sdk/commit/ec83513b2ab39115c081d90b3445942a20228be6))
* **deps:** update googleapis/release-please-action action to v5 ([#499](https://github.com/open-feature/go-sdk/issues/499)) ([a4354fe](https://github.com/open-feature/go-sdk/commit/a4354fe6ea4cb18b4e02e53df8ff06671e9d2f4c))
* **deps:** update marocchino/sticky-pull-request-comment action to v3 ([#514](https://github.com/open-feature/go-sdk/issues/514)) ([214b32d](https://github.com/open-feature/go-sdk/commit/214b32db5f00656da3bfaa52bec3f03e93732178))
* **deps:** update module golang.org/x/sync to v0.21.0 ([#505](https://github.com/open-feature/go-sdk/issues/505)) ([949e235](https://github.com/open-feature/go-sdk/commit/949e235c1998ed364c6e1df6846ad136f2184e77))
* **deps:** update module golang.org/x/text to v0.37.0 ([#500](https://github.com/open-feature/go-sdk/issues/500)) ([73988c5](https://github.com/open-feature/go-sdk/commit/73988c5227769bf8dfdd007b611b096a330831ed))
* **deps:** update module golang.org/x/text to v0.39.0 ([#520](https://github.com/open-feature/go-sdk/issues/520)) ([e75753b](https://github.com/open-feature/go-sdk/commit/e75753be11356eb56de653fb55c23a434ca0e25e))
* make govulncheck non-blocking ([#491](https://github.com/open-feature/go-sdk/issues/491)) ([16f2012](https://github.com/open-feature/go-sdk/commit/16f20122e28ba5d34df7ab48854253aab1854d2f))


### 📚 Documentation

* correct context-cancellation claim on non-blocking SetProviderWithContext ([#515](https://github.com/open-feature/go-sdk/issues/515)) ([bffe851](https://github.com/open-feature/go-sdk/commit/bffe851ece00522d25e35ae179d9f998a364c440))
* fix inaccuracies in README code examples ([#489](https://github.com/open-feature/go-sdk/issues/489)) ([96240cd](https://github.com/open-feature/go-sdk/commit/96240cd58e84d0debe5c7a083d77ccf6a1d6d137))
* simplify usage examples in README.md ([#510](https://github.com/open-feature/go-sdk/issues/510)) ([953d6f1](https://github.com/open-feature/go-sdk/commit/953d6f1b86f2cff8737f6cd1a3459d777d10906d))

## [1.17.2](https://github.com/open-feature/go-sdk/compare/v1.17.1...v1.17.2) (2026-04-03)


### 🐛 Bug Fixes

* broken link in hooks.go comment ([#476](https://github.com/open-feature/go-sdk/issues/476)) ([efd720a](https://github.com/open-feature/go-sdk/commit/efd720ab3356d930b6dbeae7dec3b5a0582ddaa4))
* consistent SetProviderAndWait init flow ([#474](https://github.com/open-feature/go-sdk/issues/474)) ([e6452ea](https://github.com/open-feature/go-sdk/commit/e6452ea7d9b383c54e6bd0adff2a7646033fbce5))
* **memprovider:** use int64 type in IntEvaluation to match API ([#464](https://github.com/open-feature/go-sdk/issues/464)) ([6085165](https://github.com/open-feature/go-sdk/commit/60851652f52051f901af3d4e0aa3ce7e0b7978c5))
* **multi:** forward ConfigurationChanged events from child providers ([#480](https://github.com/open-feature/go-sdk/issues/480)) ([20c5cb9](https://github.com/open-feature/go-sdk/commit/20c5cb9204bf2b77cbe094471dbc1885bef66dcf))
* **testing:** make test provider context-aware for goroutine ([#470](https://github.com/open-feature/go-sdk/issues/470)) ([b4e2cdf](https://github.com/open-feature/go-sdk/commit/b4e2cdfd2579ce40287630229f4612e5d10087c9))


### 🧹 Chore

* add govulncheck ([#462](https://github.com/open-feature/go-sdk/issues/462)) ([0a2fb41](https://github.com/open-feature/go-sdk/commit/0a2fb4110a078c3502bc5904d223917020c93a82))
* bump go to 1.25 ([3bfdb3e](https://github.com/open-feature/go-sdk/commit/3bfdb3e5b3e00715e5e254f8d37d3d96026795be))
* bump go to 1.25.0 ([#473](https://github.com/open-feature/go-sdk/issues/473)) ([3bfdb3e](https://github.com/open-feature/go-sdk/commit/3bfdb3e5b3e00715e5e254f8d37d3d96026795be))
* **deps:** update module golang.org/x/sync to v0.20.0 ([#484](https://github.com/open-feature/go-sdk/issues/484)) ([0dbfca4](https://github.com/open-feature/go-sdk/commit/0dbfca40f684cc032beaf309a46ddbbf91168f47))
* **deps:** update module golang.org/x/text to v0.33.0 ([#469](https://github.com/open-feature/go-sdk/issues/469)) ([f6d6d76](https://github.com/open-feature/go-sdk/commit/f6d6d7656c8340b1ded609a3be8ea830dcebe26d))
* **deps:** update module golang.org/x/text to v0.34.0 ([#478](https://github.com/open-feature/go-sdk/issues/478)) ([6567d33](https://github.com/open-feature/go-sdk/commit/6567d33e8cd1e78b6cbdabfe1b78286ae951f48f))
* **deps:** update module golang.org/x/text to v0.35.0 ([#485](https://github.com/open-feature/go-sdk/issues/485)) ([6980c98](https://github.com/open-feature/go-sdk/commit/6980c98d500e55cb617b3fa66170fb250ab1ca23))
* **deps:** update test-harness digest to ecb3d09 ([#477](https://github.com/open-feature/go-sdk/issues/477)) ([0a2825b](https://github.com/open-feature/go-sdk/commit/0a2825b8f0d61f55bd7adaf68366c8466a23f9ee))


### 📚 Documentation

* BooleanValue requires a context ([#466](https://github.com/open-feature/go-sdk/issues/466)) ([dfea225](https://github.com/open-feature/go-sdk/commit/dfea22532ce621854b1d280c442a3f8c7835bb32))
* correct NewTestProvider example ([#467](https://github.com/open-feature/go-sdk/issues/467)) ([5b45d60](https://github.com/open-feature/go-sdk/commit/5b45d609a9b911dcbc28b9b4a0aa4862935004f6))

## [1.17.1](https://github.com/open-feature/go-sdk/compare/v1.17.0...v1.17.1) (2026-01-13)


### 🐛 Bug Fixes

* ⚠️ correct execution order for the same level hooks  ([#458](https://github.com/open-feature/go-sdk/issues/458)) ([4ee43eb](https://github.com/open-feature/go-sdk/commit/4ee43eb182910694d9d018bed79f0a7e9509f154))
* Handle closed EventChannel from multiprovider ([#461](https://github.com/open-feature/go-sdk/issues/461)) ([e07a5e4](https://github.com/open-feature/go-sdk/commit/e07a5e4941113032ffc83274d0c0166cf377e493))


### 🧹 Chore

* add additional linters and fix findings ([#451](https://github.com/open-feature/go-sdk/issues/451)) ([4b3d6d9](https://github.com/open-feature/go-sdk/commit/4b3d6d953076f3056d78c512b31c9fc2ec29ab89))
* remove year from copyright ([#450](https://github.com/open-feature/go-sdk/issues/450)) ([e1a25e6](https://github.com/open-feature/go-sdk/commit/e1a25e6b7e819f67c516c203eed1d8246cd6997a))
* update golangci-lint to v2.8.0 and mockgen to v0.6.0 ([#459](https://github.com/open-feature/go-sdk/issues/459)) ([0c9d36c](https://github.com/open-feature/go-sdk/commit/0c9d36c2f4a6597c0c1bd7dd89f86a4032595d3d))
* update LICENSE and .gitignore ([#448](https://github.com/open-feature/go-sdk/issues/448)) ([1e080b2](https://github.com/open-feature/go-sdk/commit/1e080b2148f6268ca29b218cc9318c88c384209e))

## [1.17.0](https://github.com/open-feature/go-sdk/compare/v1.16.0...v1.17.0) (2025-11-05)


### 🐛 Bug Fixes

* **multi-provider:** correct provider state tracking and improve robustness ([#441](https://github.com/open-feature/go-sdk/issues/441)) ([7fd7ab6](https://github.com/open-feature/go-sdk/commit/7fd7ab6c25108def02a2459524139f26e30aabfa))


### ✨ New Features

* add error wrapping support to ResolutionError ([#438](https://github.com/open-feature/go-sdk/issues/438)) ([1c624c9](https://github.com/open-feature/go-sdk/commit/1c624c9a9e2b2e5be2a667aa8cd40969bfaf6871))
* add fatal error constructor ([#445](https://github.com/open-feature/go-sdk/issues/445)) ([c2034e5](https://github.com/open-feature/go-sdk/commit/c2034e52d7d129ab2bbaa9917e64d365f2f1c802))
* Adds ability to pass a context.Context to provider with new public methods. ([#442](https://github.com/open-feature/go-sdk/issues/442)) ([1a0d39e](https://github.com/open-feature/go-sdk/commit/1a0d39ea7e4f6c24a54127854a9b8cff64244450))
* Implement multiprovider ([#354](https://github.com/open-feature/go-sdk/issues/354)) ([c7c86d3](https://github.com/open-feature/go-sdk/commit/c7c86d342bb2469ea0eebf3e5b082521fb7969c1))
* **multi:** add tracking, functional options ([#446](https://github.com/open-feature/go-sdk/issues/446)) ([f12e483](https://github.com/open-feature/go-sdk/commit/f12e48354649fbe6cc131756e853cf18120d9770))


### 🧹 Chore

* **deps:** update module golang.org/x/text to v0.30.0 ([#440](https://github.com/open-feature/go-sdk/issues/440)) ([1be83ec](https://github.com/open-feature/go-sdk/commit/1be83ec5dff402a7fb7bfef478fd91420730d03c))

## [1.16.0](https://github.com/open-feature/go-sdk/compare/v1.15.1...v1.16.0) (2025-09-24)


### 🐛 Bug Fixes

* implement requirement 1.6.2 ([#400](https://github.com/open-feature/go-sdk/issues/400)) ([a9c3adc](https://github.com/open-feature/go-sdk/commit/a9c3adcf18db265ba452253ae88c9ea86a0d1f23))
* remove Status method from provider ([#395](https://github.com/open-feature/go-sdk/issues/395)) ([b9cc78b](https://github.com/open-feature/go-sdk/commit/b9cc78b46dc5ace5d1cc8dbaf4ebcf5f2bdc6f27))


### ✨ New Features

* expose generic resolution/evaluation details structs ([#403](https://github.com/open-feature/go-sdk/issues/403)) ([343f691](https://github.com/open-feature/go-sdk/commit/343f6914c61685ae2b05e8469c56161356e820e1))


### 🧹 Chore

* add 1m timeout to tests ([#399](https://github.com/open-feature/go-sdk/issues/399)) ([66e1173](https://github.com/open-feature/go-sdk/commit/66e1173d9e6e06ca90ad4f428a0acc9a73a17097))
* **config:** migrate config renovate.json ([9bd5e64](https://github.com/open-feature/go-sdk/commit/9bd5e64a8d16e440441fdb1878a8ea7d05cb18b2))
* **config:** migrate renovate config ([#426](https://github.com/open-feature/go-sdk/issues/426)) ([9bd5e64](https://github.com/open-feature/go-sdk/commit/9bd5e64a8d16e440441fdb1878a8ea7d05cb18b2))
* **deps:** update actions/cache digest to 0400d5f ([#427](https://github.com/open-feature/go-sdk/issues/427)) ([c466ed2](https://github.com/open-feature/go-sdk/commit/c466ed22fc1020642df2d51c80a67bbf59bc905e))
* **deps:** update actions/checkout digest to 08eba0b ([#428](https://github.com/open-feature/go-sdk/issues/428)) ([5c8d047](https://github.com/open-feature/go-sdk/commit/5c8d04777e6aa5071518ebfa97f3d0123a819e6d))
* **deps:** update amannn/action-semantic-pull-request digest to e32d7e6 ([#429](https://github.com/open-feature/go-sdk/issues/429)) ([b79da65](https://github.com/open-feature/go-sdk/commit/b79da65df73a90dcb54f324b4274fd03bb1579c8))
* **deps:** update codecov/codecov-action action to v5.5.0 ([#423](https://github.com/open-feature/go-sdk/issues/423)) ([9c2c904](https://github.com/open-feature/go-sdk/commit/9c2c904cb726d2bc962512cfe39d5865e43ab2bd))
* **deps:** update goreleaser/goreleaser-action digest to e435ccd ([#430](https://github.com/open-feature/go-sdk/issues/430)) ([c92e733](https://github.com/open-feature/go-sdk/commit/c92e733d660464ba435ecb8dfaef16b9715eb95f))
* **deps:** update marocchino/sticky-pull-request-comment digest to 7737449 ([#431](https://github.com/open-feature/go-sdk/issues/431)) ([53a89f3](https://github.com/open-feature/go-sdk/commit/53a89f3141430ebd8829cff5bed5560993dbb63b))
* **deps:** update module github.com/cucumber/godog to v0.15.1 ([#422](https://github.com/open-feature/go-sdk/issues/422)) ([2b96419](https://github.com/open-feature/go-sdk/commit/2b96419426f4d1f2b92884bd3e47ce5f577543d9))
* **deps:** update module go.uber.org/mock to v0.6.0 ([#424](https://github.com/open-feature/go-sdk/issues/424)) ([50ff997](https://github.com/open-feature/go-sdk/commit/50ff997d0e27b6cbb556454e54f41a89d2138666))
* **deps:** update module golang.org/x/text to v0.28.0 ([#425](https://github.com/open-feature/go-sdk/issues/425)) ([720be5f](https://github.com/open-feature/go-sdk/commit/720be5f46dd924ba35a9b69d54b316e53a459c00))
* **deps:** update module golang.org/x/text to v0.29.0 ([#434](https://github.com/open-feature/go-sdk/issues/434)) ([3d2b707](https://github.com/open-feature/go-sdk/commit/3d2b70740d26ff8904821337fd9c0292318da0dc))
* **deps:** update test-harness digest to 89c9af6 ([#432](https://github.com/open-feature/go-sdk/issues/432)) ([6879af3](https://github.com/open-feature/go-sdk/commit/6879af34832e5451ca0ec839e12d2c28b7d12f42))
* **deps:** update test-harness digest to cc576c1 ([#391](https://github.com/open-feature/go-sdk/issues/391)) ([9908b97](https://github.com/open-feature/go-sdk/commit/9908b97485749b3051ed3075c3d30c92fa8fb795))
* enable all staticcheck linter checks ([#405](https://github.com/open-feature/go-sdk/issues/405)) ([ce1a0f7](https://github.com/open-feature/go-sdk/commit/ce1a0f7a4e106b3fa89bcc3b864438eb86204279))
* enable gofumpt and gci ([#392](https://github.com/open-feature/go-sdk/issues/392)) ([d9cd757](https://github.com/open-feature/go-sdk/commit/d9cd757785be761e97c710cc3a58250e5c098652))
* enable intrange and copyloopvar linters ([#404](https://github.com/open-feature/go-sdk/issues/404)) ([569e99a](https://github.com/open-feature/go-sdk/commit/569e99a4a74d0cab7920de06547e25eba060bbbd))
* upgrade go from 1.23 to 1.24 ([#420](https://github.com/open-feature/go-sdk/issues/420)) ([c617b2d](https://github.com/open-feature/go-sdk/commit/c617b2d456b0a1ae17f415b0c64887689ba5e375))
* upgrade golangci-lint to the latest version ([#406](https://github.com/open-feature/go-sdk/issues/406)) ([137156b](https://github.com/open-feature/go-sdk/commit/137156b78d94ec03d3c466ab1b29803d9a824e2f))
* upgrade golangci-lint version to latest ([137156b](https://github.com/open-feature/go-sdk/commit/137156b78d94ec03d3c466ab1b29803d9a824e2f))


### 📚 Documentation

* move nolint directive to beginning of block ([#396](https://github.com/open-feature/go-sdk/issues/396)) ([bf2d408](https://github.com/open-feature/go-sdk/commit/bf2d408e2945f2de67a0d3e608adb630df5c0881))


### 🔄 Refactoring

* Deprecate GetApiInstance & Add Direct NewDefaultClient implementations ([#421](https://github.com/open-feature/go-sdk/issues/421)) ([9c5d833](https://github.com/open-feature/go-sdk/commit/9c5d8335db1fa44e470be172d2cebb077120a840))
* use slices package instead of append ([#402](https://github.com/open-feature/go-sdk/issues/402)) ([63bf987](https://github.com/open-feature/go-sdk/commit/63bf987c5f6cd5723f42690fc75aca94f262ea03))

## [1.15.1](https://github.com/open-feature/go-sdk/compare/v1.15.0...v1.15.1) (2025-06-16)


### 🐛 Bug Fixes

* **deps:** update module golang.org/x/text to v0.26.0 ([#385](https://github.com/open-feature/go-sdk/issues/385)) ([677bb63](https://github.com/open-feature/go-sdk/commit/677bb6306b59ba9e6fa7b6f9a5470497a5f1959e))


### 🧹 Chore

* **deps:** update test-harness digest to aa74d0e ([#336](https://github.com/open-feature/go-sdk/issues/336)) ([b169115](https://github.com/open-feature/go-sdk/commit/b169115ab8e59f431f5b8b518bb56c47ea827570))
* use `context.TODO()` in testable examples ([#379](https://github.com/open-feature/go-sdk/issues/379)) ([cd8efe5](https://github.com/open-feature/go-sdk/commit/cd8efe5119613d8d4206e96e21bca7fbb0625577))
* use mockgen build_constraint instead of sed logic in Makefile ([#386](https://github.com/open-feature/go-sdk/issues/386)) ([a40081f](https://github.com/open-feature/go-sdk/commit/a40081fe64ba9bb597488cfdaf74cd06b2e22ecb))


### 📚 Documentation

* fix doc links ([#382](https://github.com/open-feature/go-sdk/issues/382)) ([1d5ed74](https://github.com/open-feature/go-sdk/commit/1d5ed74ee95f6a9d785fbbcf3e88caf39cd8bdb8))
* fix the logging hook example in README ([#380](https://github.com/open-feature/go-sdk/issues/380)) ([ca8a527](https://github.com/open-feature/go-sdk/commit/ca8a52748519022a09ed836148ed7e72f7d9dc3b))
* use `context.TODO()` in README examples ([#378](https://github.com/open-feature/go-sdk/issues/378)) ([2f39d23](https://github.com/open-feature/go-sdk/commit/2f39d23117b1777127355b56088cd0554ffcf0ec))


### 🔄 Refactoring

* use `flatCtx` for vars/types of `FlattenedContext` ([#388](https://github.com/open-feature/go-sdk/issues/388)) ([5272447](https://github.com/open-feature/go-sdk/commit/52724472c11888cecee1cf865da5159f053baec1))
* use stdlib packages to get map values ([#381](https://github.com/open-feature/go-sdk/issues/381)) ([703c3ef](https://github.com/open-feature/go-sdk/commit/703c3ef2b342dd27536c6f3b2bf114adcf8817b4))

## [1.15.0](https://github.com/open-feature/go-sdk/compare/v1.14.1...v1.15.0) (2025-06-02)


### ⚠ BREAKING CHANGES

* simplify and improve logging hook ([#372](https://github.com/open-feature/go-sdk/issues/372))

### 🐛 Bug Fixes

* **deps:** update module github.com/go-logr/logr to v1.4.3 ([#375](https://github.com/open-feature/go-sdk/issues/375)) ([f1b6836](https://github.com/open-feature/go-sdk/commit/f1b683682405885ee08ffda4269449666b7d7c1f))
* **deps:** update module go.uber.org/mock to v0.5.2 ([#355](https://github.com/open-feature/go-sdk/issues/355)) ([1d6069a](https://github.com/open-feature/go-sdk/commit/1d6069a9c56ca0d89a093f7f74168103295ecee8))
* **deps:** update module golang.org/x/text to v0.22.0 ([#315](https://github.com/open-feature/go-sdk/issues/315)) ([06e9304](https://github.com/open-feature/go-sdk/commit/06e93041fc916d607b42f295498915a6ce5993e1))
* **deps:** update module golang.org/x/text to v0.25.0 ([#330](https://github.com/open-feature/go-sdk/issues/330)) ([42e33ba](https://github.com/open-feature/go-sdk/commit/42e33ba0542a59677389d5542b9ee3cc7f8fdb3d))
* remove `ITracking` interface in favour of `Tracker` ([#365](https://github.com/open-feature/go-sdk/issues/365)) ([3b4c49b](https://github.com/open-feature/go-sdk/commit/3b4c49b111b515a5fd84f04a6de68b1e64168092))


### ✨ New Features

* add evaluation details to finally hook ([#328](https://github.com/open-feature/go-sdk/issues/328)) ([63de64a](https://github.com/open-feature/go-sdk/commit/63de64af7fb1b82aa224e5991f4a17f111df83c3))
* add OTel event creation util func ([#325](https://github.com/open-feature/go-sdk/issues/325)) ([3c70dc2](https://github.com/open-feature/go-sdk/commit/3c70dc2b50d5f088a92926ee09bceaebfc8595a1))
* loosen test instance interface to support various test frameworks ([#317](https://github.com/open-feature/go-sdk/issues/317)) ([ce4920a](https://github.com/open-feature/go-sdk/commit/ce4920ad0dde1023da06082d81cb3b682b133c7c))
* loosen test instance interface to support various test frameworks [#316](https://github.com/open-feature/go-sdk/issues/316) ([#319](https://github.com/open-feature/go-sdk/issues/319)) ([344cd39](https://github.com/open-feature/go-sdk/commit/344cd39e3e834423846da4bf2e0e92273e27a9a4))
* Make Mocks Exportable ([#341](https://github.com/open-feature/go-sdk/issues/341)) ([f675d01](https://github.com/open-feature/go-sdk/commit/f675d018df7196043bc075a9992d7445bd9359c2))
* simplify and improve logging hook ([#372](https://github.com/open-feature/go-sdk/issues/372)) ([5043b24](https://github.com/open-feature/go-sdk/commit/5043b248933c8556282f56ab323f920412448dd4))
* update telemetry package to conform to latest spec ([#371](https://github.com/open-feature/go-sdk/issues/371)) ([5c69ff1](https://github.com/open-feature/go-sdk/commit/5c69ff122e650357701db1870eb501f4e87808df))


### 🧹 Chore

* add `misspell` and `dupword` linters ([#374](https://github.com/open-feature/go-sdk/issues/374)) ([1b1af45](https://github.com/open-feature/go-sdk/commit/1b1af4519c590426e3b975b2b3066d6f5b68daef))
* add global maintainers to codeowners ([#338](https://github.com/open-feature/go-sdk/issues/338)) ([6d1004c](https://github.com/open-feature/go-sdk/commit/6d1004c20ac94d994c67287f01049e401ca5ba68))
* add golangci-lint config file ([#366](https://github.com/open-feature/go-sdk/issues/366)) ([8844be4](https://github.com/open-feature/go-sdk/commit/8844be4153cffe4b9e730712748d1d90759425d1))
* add Makefile `docs` target ([#352](https://github.com/open-feature/go-sdk/issues/352)) ([0bdbe12](https://github.com/open-feature/go-sdk/commit/0bdbe1266cf9e77c9f9bcfd98edb55ede3cf90c1))
* **deps:** pin dependencies ([#335](https://github.com/open-feature/go-sdk/issues/335)) ([68d9cf3](https://github.com/open-feature/go-sdk/commit/68d9cf381ee2e3ce5be37d6a5d623018b633b413))
* **deps:** update codecov/codecov-action action to v5 ([#303](https://github.com/open-feature/go-sdk/issues/303)) ([44a74c3](https://github.com/open-feature/go-sdk/commit/44a74c3d603aa51d2cc36adad091c056bd2225d5))
* **deps:** update codecov/codecov-action action to v5.4.0 ([#329](https://github.com/open-feature/go-sdk/issues/329)) ([a55418d](https://github.com/open-feature/go-sdk/commit/a55418d9ab2bae4c4d8a922c6928fb441e79f5fa))
* **deps:** update codecov/codecov-action action to v5.4.2 ([#339](https://github.com/open-feature/go-sdk/issues/339)) ([05a6d97](https://github.com/open-feature/go-sdk/commit/05a6d97ad4f7c4d2391a239621e538cbbd81cb04))
* **deps:** update codecov/codecov-action action to v5.4.3 ([#356](https://github.com/open-feature/go-sdk/issues/356)) ([9ff5e20](https://github.com/open-feature/go-sdk/commit/9ff5e204c726f3a60c8c04c89f8841dc16a6ac53))
* require go 1.23.0 ([#351](https://github.com/open-feature/go-sdk/issues/351)) ([3c52fa7](https://github.com/open-feature/go-sdk/commit/3c52fa7fe1dc3f256954a4035c0d317bc076d5e7))
* update renovate config to utilize general openfeature one ([#334](https://github.com/open-feature/go-sdk/issues/334)) ([58a2a17](https://github.com/open-feature/go-sdk/commit/58a2a1743c8a461d3e073e1f8f6aa8c59648c1a9))
* update test-harness ([#376](https://github.com/open-feature/go-sdk/issues/376)) ([36241dc](https://github.com/open-feature/go-sdk/commit/36241dc6b60f165ad37c60654236998d50aa990d))


### 📚 Documentation

* add PR title and DCO rules to CONTRIBUTING.md ([#321](https://github.com/open-feature/go-sdk/issues/321)) ([c2eb5af](https://github.com/open-feature/go-sdk/commit/c2eb5af651dfec4dc099892bc53a5d8a84b895e1))
* deprecate identifiers correctly ([#357](https://github.com/open-feature/go-sdk/issues/357)) ([965e766](https://github.com/open-feature/go-sdk/commit/965e7665c7d53e2cf46c97f4de779e5002c7e3e8))
* format godoc lists correctly ([#353](https://github.com/open-feature/go-sdk/issues/353)) ([a905ce3](https://github.com/open-feature/go-sdk/commit/a905ce3adcf47ec5fd66fe870d0c0661929340f3))
* Use `SetProviderAndWait` in README ([#332](https://github.com/open-feature/go-sdk/issues/332)) ([a7dbd93](https://github.com/open-feature/go-sdk/commit/a7dbd931903eb9734ac1119fdd1226f233e3944d))
* Use `SetProviderAndWait` in README example ([#333](https://github.com/open-feature/go-sdk/issues/333)) ([74eaac3](https://github.com/open-feature/go-sdk/commit/74eaac3804c3041a0ae798bff14a30baa099608c))
* use shorthand eval syntax ([#331](https://github.com/open-feature/go-sdk/issues/331)) ([69d31fe](https://github.com/open-feature/go-sdk/commit/69d31fe089e96693375075a6ae600f3b88ae6422))


### 🔄 Refactoring

* remove dependency on golang.org/x/exp ([#320](https://github.com/open-feature/go-sdk/issues/320)) ([38e2300](https://github.com/open-feature/go-sdk/commit/38e2300c67a8316bfb0e319dddfaa95236bc9edc))
* simplify and improve logging hook ([#361](https://github.com/open-feature/go-sdk/issues/361)) ([5d41ca0](https://github.com/open-feature/go-sdk/commit/5d41ca06cdc9c8b66394ccd9ee19d9dbd4a5ad4d))

## [1.14.1](https://github.com/open-feature/go-sdk/compare/v1.14.0...v1.14.1) (2025-01-21)


### 🐛 Bug Fixes

* internal provider comparison causing race conditions in tests ([440072f](https://github.com/open-feature/go-sdk/commit/440072f917b4d767e2d4b7ad0a9c73b358d2818b))
* internal provider comparison causing race conditions in tests ([#312](https://github.com/open-feature/go-sdk/issues/312)) ([440072f](https://github.com/open-feature/go-sdk/commit/440072f917b4d767e2d4b7ad0a9c73b358d2818b))


### 📚 Documentation

* add missing entry for "tracking" in feature table ([#313](https://github.com/open-feature/go-sdk/issues/313)) ([890bfd0](https://github.com/open-feature/go-sdk/commit/890bfd0d00ee267890c67f7e3b1c88abd24ebb87))

## [1.14.0](https://github.com/open-feature/go-sdk/compare/v1.13.1...v1.14.0) (2024-12-04)


### 🐛 Bug Fixes

* consider default client when loading states ([d906d6f](https://github.com/open-feature/go-sdk/commit/d906d6fe3e228d18e93c2d07be53ef07fb787083))
* consider default client when loading states ([#309](https://github.com/open-feature/go-sdk/issues/309)) ([d906d6f](https://github.com/open-feature/go-sdk/commit/d906d6fe3e228d18e93c2d07be53ef07fb787083))
* **deps:** update module github.com/cucumber/godog to v0.15.0 ([#300](https://github.com/open-feature/go-sdk/issues/300)) ([dc66ed3](https://github.com/open-feature/go-sdk/commit/dc66ed366b781e09a56ddcfee7eec270ce13868c))
* **deps:** update module golang.org/x/text to v0.20.0 ([#301](https://github.com/open-feature/go-sdk/issues/301)) ([efab565](https://github.com/open-feature/go-sdk/commit/efab565e5679717bcb35cec2b9e5b106b7baed77))
* **deps:** update module golang.org/x/text to v0.21.0 ([#311](https://github.com/open-feature/go-sdk/issues/311)) ([3d1615a](https://github.com/open-feature/go-sdk/commit/3d1615a8f4e873a128f4060467a970b15bf1c15e))


### ✨ New Features

* add logging hook, rm logging from evaluation ([#289](https://github.com/open-feature/go-sdk/issues/289)) ([7850eec](https://github.com/open-feature/go-sdk/commit/7850eec993f7570ab2603c52edfccea7a36f8a09))
* Implement Tracking in Go ([#297](https://github.com/open-feature/go-sdk/issues/297)) ([dee5ec7](https://github.com/open-feature/go-sdk/commit/dee5ec72a9ec3da272804032a8fc8f469f36345c))
* make provider interface "stateless" as per spec 0.8.0 ([#299](https://github.com/open-feature/go-sdk/issues/299)) ([510b2a6](https://github.com/open-feature/go-sdk/commit/510b2a6fdb54567e4bce93a2cd3eeeab5ec0a168))
* TestProvider for easy, parallel-safe testing ([#295](https://github.com/open-feature/go-sdk/issues/295)) ([3e3d0b1](https://github.com/open-feature/go-sdk/commit/3e3d0b17b56938d09514ca30059403ab916d2291))


### 🧹 Chore

* fix coverage uploads to Codecov ([#306](https://github.com/open-feature/go-sdk/issues/306)) ([96d86ba](https://github.com/open-feature/go-sdk/commit/96d86bac249d8eb26cfbe445bd2739d12a5e5686))
* require go 1.21 ([#294](https://github.com/open-feature/go-sdk/issues/294)) ([ddfffdd](https://github.com/open-feature/go-sdk/commit/ddfffddf52c1cbd48e0c40a828f33d3342824706))
* run e2e tests in ci, add sm pull to makefile ([#298](https://github.com/open-feature/go-sdk/issues/298)) ([8675832](https://github.com/open-feature/go-sdk/commit/8675832174d876eccd73378ff86eb21ded2016b8))
* use correct term "domain" instead of name/clientName in code ([#305](https://github.com/open-feature/go-sdk/issues/305)) ([73c0e85](https://github.com/open-feature/go-sdk/commit/73c0e85795c8c0a0ccb70c7d3babee0f3c8e2fd5))


### 📚 Documentation

* update readme to be included in the docs ([13444e7](https://github.com/open-feature/go-sdk/commit/13444e73dec4c5a14136e6b88d776c68527d7963))

## [1.13.1](https://github.com/open-feature/go-sdk/compare/v1.13.0...v1.13.1) (2024-10-18)


### 🐛 Bug Fixes

* **deps:** update module golang.org/x/text to v0.19.0 ([#290](https://github.com/open-feature/go-sdk/issues/290)) ([cd5b89a](https://github.com/open-feature/go-sdk/commit/cd5b89a5c404b374612295c22f8ec31a409bc033))
* Prevent panic when setting non-comparable named providers ([#286](https://github.com/open-feature/go-sdk/issues/286)) ([01953bb](https://github.com/open-feature/go-sdk/commit/01953bb18a1f80e9ce3d90f2ed146332cf611d64))


### 🧹 Chore

* **deps:** update codecov/codecov-action action to v4.6.0 ([#287](https://github.com/open-feature/go-sdk/issues/287)) ([368336f](https://github.com/open-feature/go-sdk/commit/368336f303b80be2298441fcb7440c29205c9b0e))


### 📚 Documentation

* update Go package manager link ([#292](https://github.com/open-feature/go-sdk/issues/292)) ([3551f3c](https://github.com/open-feature/go-sdk/commit/3551f3c08610b5acd1a40fb4c30d88100bfbd258))

## [1.13.0](https://github.com/open-feature/go-sdk/compare/v1.12.0...v1.13.0) (2024-09-09)


### 🐛 Bug Fixes

* **deps:** update module golang.org/x/text to v0.16.0 ([#277](https://github.com/open-feature/go-sdk/issues/277)) ([80c0235](https://github.com/open-feature/go-sdk/commit/80c0235d26250a739781729855cb0264e19a4409))
* **deps:** update module golang.org/x/text to v0.18.0 ([#281](https://github.com/open-feature/go-sdk/issues/281)) ([ad9db29](https://github.com/open-feature/go-sdk/commit/ad9db29564e84b9c8c9bc51c9a3b0a8f93b8f2e6))


### ✨ New Features

* add TransactionContext ([#283](https://github.com/open-feature/go-sdk/issues/283)) ([788151d](https://github.com/open-feature/go-sdk/commit/788151d2fdc69429ef1841cba91ad5fc2103e0ca))


### 🧹 Chore

* **deps:** update codecov/codecov-action action to v4.5.0 ([#279](https://github.com/open-feature/go-sdk/issues/279)) ([881e019](https://github.com/open-feature/go-sdk/commit/881e019c67873f4b5477355ad90d26cd4530d017))

## [1.12.0](https://github.com/open-feature/go-sdk/compare/v1.11.0...v1.12.0) (2024-05-29)


### 🐛 Bug Fixes

* **deps:** update module github.com/cucumber/godog to v0.14.1 ([#267](https://github.com/open-feature/go-sdk/issues/267)) ([2cf5717](https://github.com/open-feature/go-sdk/commit/2cf5717eadbeff55923ae7a77428c03c3c9f6a70))
* **deps:** update module github.com/go-logr/logr to v1.4.2 ([#275](https://github.com/open-feature/go-sdk/issues/275)) ([aeb4f6c](https://github.com/open-feature/go-sdk/commit/aeb4f6c96535f379252afe797a2af5b0e88cec36))
* **deps:** update module golang.org/x/exp to v0.0.0-20240416160154-fe59bbe5cc7f ([#269](https://github.com/open-feature/go-sdk/issues/269)) ([45596a5](https://github.com/open-feature/go-sdk/commit/45596a5e063351e86ca178bac226d8950b51bbcd))
* **deps:** update module golang.org/x/exp to v0.0.0-20240506185415-9bf2ced13842 ([#272](https://github.com/open-feature/go-sdk/issues/272)) ([1c07c5b](https://github.com/open-feature/go-sdk/commit/1c07c5bdfce2d8fc99cf008b2e57b9262ffa4032))
* **deps:** update module golang.org/x/text to v0.15.0 ([#271](https://github.com/open-feature/go-sdk/issues/271)) ([dc28442](https://github.com/open-feature/go-sdk/commit/dc28442da78a8adadab7cad984549439ad864722))


### ✨ New Features

* Implement domain scoping ([#261](https://github.com/open-feature/go-sdk/issues/261)) ([a9e19dd](https://github.com/open-feature/go-sdk/commit/a9e19dd5ec52bf8d84a8b2e2f6d263d841059d61))
* isolate interfaces from SDK to improve testability  ([#268](https://github.com/open-feature/go-sdk/issues/268)) ([5e06c45](https://github.com/open-feature/go-sdk/commit/5e06c45fc9b2df1535a4a5d035b7b0c0412e6e6a))


### 🧹 Chore

* bump Go to version 1.20 ([#255](https://github.com/open-feature/go-sdk/issues/255)) ([fbec799](https://github.com/open-feature/go-sdk/commit/fbec7995ba57ba407cc43dcba0c4c558ddb0324f))
* **deps:** update codecov/codecov-action action to v4 ([#250](https://github.com/open-feature/go-sdk/issues/250)) ([a488697](https://github.com/open-feature/go-sdk/commit/a48869773e683bdc95dc61722419b95dba271b71))
* **deps:** update codecov/codecov-action action to v4.3.1 ([#270](https://github.com/open-feature/go-sdk/issues/270)) ([080a87b](https://github.com/open-feature/go-sdk/commit/080a87bfcac887c65b81fc5141d57000d407eec5))
* **deps:** update codecov/codecov-action action to v4.4.0 ([#273](https://github.com/open-feature/go-sdk/issues/273)) ([266cfc0](https://github.com/open-feature/go-sdk/commit/266cfc069ca674b3de0915c58106e772fd0a5867))
* **deps:** update codecov/codecov-action action to v4.4.1 ([#274](https://github.com/open-feature/go-sdk/issues/274)) ([c4ca1a8](https://github.com/open-feature/go-sdk/commit/c4ca1a8e6f8fb2f968e15cc961de2a6741a0a431))
* **deps:** update goreleaser/goreleaser-action action to v5 ([#219](https://github.com/open-feature/go-sdk/issues/219)) ([71854d4](https://github.com/open-feature/go-sdk/commit/71854d424c6c18ca89179ee0a802936935754a1b))

## [1.11.0](https://github.com/open-feature/go-sdk/compare/v1.10.0...v1.11.0) (2024-04-09)


### ✨ New Features

* Adding simplified evaluation methods ([#263](https://github.com/open-feature/go-sdk/issues/263)) ([7b610c7](https://github.com/open-feature/go-sdk/commit/7b610c7c5019535ffde98c0ad725a0e73e7703a1))


### 🧹 Chore

* **deps:** update actions/checkout action to v4 ([#212](https://github.com/open-feature/go-sdk/issues/212)) ([2944608](https://github.com/open-feature/go-sdk/commit/2944608562d04521fcf92000948a22012e630471))
* **deps:** update actions/setup-go action to v5 ([#237](https://github.com/open-feature/go-sdk/issues/237)) ([53d9e7e](https://github.com/open-feature/go-sdk/commit/53d9e7e4fd0127b4819de5d4d8c82735ee9d0c83))
* **deps:** update cyclonedx/gh-gomod-generate-sbom action to v2 ([#179](https://github.com/open-feature/go-sdk/issues/179)) ([b624a43](https://github.com/open-feature/go-sdk/commit/b624a43fc2fa132399543de79b9ecf5008312aaf))

## [1.10.0](https://github.com/open-feature/go-sdk/compare/v1.9.0...v1.10.0) (2024-02-07)


### 🐛 Bug Fixes

* **deps:** update module github.com/cucumber/godog to v0.14.0 ([#249](https://github.com/open-feature/go-sdk/issues/249)) ([bed4eaa](https://github.com/open-feature/go-sdk/commit/bed4eaa519cfea072041a130036f09b191190f09))
* **deps:** update module github.com/go-logr/logr to v1.4.0 ([#241](https://github.com/open-feature/go-sdk/issues/241)) ([72e4317](https://github.com/open-feature/go-sdk/commit/72e4317adc1987a932d0493463c673b09b0c4fe0))
* **deps:** update module github.com/go-logr/logr to v1.4.1 ([#243](https://github.com/open-feature/go-sdk/issues/243)) ([95f592a](https://github.com/open-feature/go-sdk/commit/95f592a50ff669b32a071625029b0566c750c534))


### ✨ New Features

* blocking provider mutator ([#251](https://github.com/open-feature/go-sdk/issues/251)) ([6f71fe4](https://github.com/open-feature/go-sdk/commit/6f71fe40505f07fc241953ee9da8ea4edc6e4d35))
* update to go 1.19 ([#252](https://github.com/open-feature/go-sdk/issues/252)) ([47f8a46](https://github.com/open-feature/go-sdk/commit/47f8a46b7992ce8943170dd7135eb73a9de6d9e2))


### 🧹 Chore

* **deps:** update actions/cache action to v4 ([#246](https://github.com/open-feature/go-sdk/issues/246)) ([eaefcc8](https://github.com/open-feature/go-sdk/commit/eaefcc8875693dd08ee634f47d7f053b7b7fc9cf))
* improve eventing ([#248](https://github.com/open-feature/go-sdk/issues/248)) ([d2c1636](https://github.com/open-feature/go-sdk/commit/d2c1636cd5ea46a4f15083e5d4f90ce54b5fb493))

## [1.9.0](https://github.com/open-feature/go-sdk/compare/v1.8.0...v1.9.0) (2023-11-21)


### 🐛 Bug Fixes

* change typo in readme ([#228](https://github.com/open-feature/go-sdk/issues/228)) ([6795fe1](https://github.com/open-feature/go-sdk/commit/6795fe16c24c695d58474b82284cf8b697a04a3a))
* **deps:** update module github.com/go-logr/logr to v1.3.0 ([#230](https://github.com/open-feature/go-sdk/issues/230)) ([6ab7984](https://github.com/open-feature/go-sdk/commit/6ab79842758518ed63dc712c11d824ba11110dc2))
* **deps:** update module golang.org/x/text to v0.14.0 ([#231](https://github.com/open-feature/go-sdk/issues/231)) ([34fb9d9](https://github.com/open-feature/go-sdk/commit/34fb9d968e6d3b34bd2adca5c1f9aaa833e9e437))


### ✨ New Features

* Repackage SDK from `pkg/openfeature` to `openfeature`. ([#232](https://github.com/open-feature/go-sdk/issues/232)) ([991726c](https://github.com/open-feature/go-sdk/commit/991726ced66913de916ec47ed5dd1837b6daf203))


### 🧹 Chore

* update package usage ([#235](https://github.com/open-feature/go-sdk/issues/235)) ([97204a4](https://github.com/open-feature/go-sdk/commit/97204a47766913e9156cae1976ed13ec291cdea0))
* update spec release link ([b8cb413](https://github.com/open-feature/go-sdk/commit/b8cb4132e5f03aacea2e9e519420e0848748be1c))

## [1.8.0](https://github.com/open-feature/go-sdk/compare/v1.7.0...v1.8.0) (2023-09-26)


### 🐛 Bug Fixes

* **deps:** update module github.com/cucumber/godog to v0.13.0 ([#210](https://github.com/open-feature/go-sdk/issues/210)) ([33c5f2f](https://github.com/open-feature/go-sdk/commit/33c5f2f5de478ee7123ccf0ffe594fcaf4d2555b))
* **deps:** update module golang.org/x/text to v0.13.0 ([#211](https://github.com/open-feature/go-sdk/issues/211)) ([d850ebc](https://github.com/open-feature/go-sdk/commit/d850ebc5c831ccee5edd490e3c2f019e2188b4ad))


### ✨ New Features

* run event handlers immediately, add STALE (0.7.0 compliance) ([#221](https://github.com/open-feature/go-sdk/issues/221)) ([9c0012f](https://github.com/open-feature/go-sdk/commit/9c0012f6762926489d2763b60e486170fdce9c09))


### 🧹 Chore

* bump spec badge in readme to v0.7.0 ([#223](https://github.com/open-feature/go-sdk/issues/223)) ([403275e](https://github.com/open-feature/go-sdk/commit/403275e925d5715e8f90d87296b7e3f626f8fb14))
* **deps:** update codecov/codecov-action action to v4 ([#222](https://github.com/open-feature/go-sdk/issues/222)) ([1ac250b](https://github.com/open-feature/go-sdk/commit/1ac250bc21996d247c38639eb96099e64b10541c))
* fix golangci-lint version ([#216](https://github.com/open-feature/go-sdk/issues/216)) ([e79382a](https://github.com/open-feature/go-sdk/commit/e79382a748fb914e0fa94a61d292e509094cdc46))
* fix logo rendering outside of github ([#226](https://github.com/open-feature/go-sdk/issues/226)) ([e2b3586](https://github.com/open-feature/go-sdk/commit/e2b35865b9ca48a5fe772307dd206b46553da51a))
* revert to CodeCov Action to v3 ([#225](https://github.com/open-feature/go-sdk/issues/225)) ([152416d](https://github.com/open-feature/go-sdk/commit/152416df30e01fe22112105358481eeb2d03a160))
* sort imports of go files ([#214](https://github.com/open-feature/go-sdk/issues/214)) ([a98950d](https://github.com/open-feature/go-sdk/commit/a98950d3f51a1e3ff4660a8ffeb5dcee50876304))
* update comments for named provider related function ([#213](https://github.com/open-feature/go-sdk/issues/213)) ([2e670b2](https://github.com/open-feature/go-sdk/commit/2e670b27391e6a1d5b77ad78a18db23e41c43a50))


### 📚 Documentation

* Update README.md ([#218](https://github.com/open-feature/go-sdk/issues/218)) ([a2ea804](https://github.com/open-feature/go-sdk/commit/a2ea804bcf53307ee1e3bf92b52de812d1358a4f))


### 🔄 Refactoring

* write [T]Value in terms of [T]ValueDetails ([#224](https://github.com/open-feature/go-sdk/issues/224)) ([f554876](https://github.com/open-feature/go-sdk/commit/f554876e5ed32cdb45aaf396ae2214bad28c3c26))

## [1.7.0](https://github.com/open-feature/go-sdk/compare/v1.6.0...v1.7.0) (2023-08-11)


### 🐛 Bug Fixes

* **deps:** update golang.org/x/exp digest to 89c5cff ([#195](https://github.com/open-feature/go-sdk/issues/195)) ([61680ed](https://github.com/open-feature/go-sdk/commit/61680ed2b4dfcff45758e714c348703da82beea3))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.15 ([#206](https://github.com/open-feature/go-sdk/issues/206)) ([6916ff9](https://github.com/open-feature/go-sdk/commit/6916ff9e33332b03d2aeca332c1c65ff032fe786))
* **deps:** update module github.com/open-feature/go-sdk-contrib/tests/flagd to v1.2.4 ([#201](https://github.com/open-feature/go-sdk/issues/201)) ([ddcc2d4](https://github.com/open-feature/go-sdk/commit/ddcc2d423478256ac62e6ba9ccc75bea86d4110c))
* **deps:** update module golang.org/x/text to v0.12.0 ([#207](https://github.com/open-feature/go-sdk/issues/207)) ([fc2bc30](https://github.com/open-feature/go-sdk/commit/fc2bc3088dd9dde099a74cdcc68ffb3a12bf5b4f))


### ✨ New Features

* in-memory provider for sdk testing ([#192](https://github.com/open-feature/go-sdk/issues/192)) ([366674f](https://github.com/open-feature/go-sdk/commit/366674fe62b9dd0921c0295a7cc47d548618b510))


### 🧹 Chore

* fix deps ([#208](https://github.com/open-feature/go-sdk/issues/208)) ([9d0f271](https://github.com/open-feature/go-sdk/commit/9d0f271eaa716a41edf02acfb3adb6d1a667e0aa))
* fixed link in readme ([dc65937](https://github.com/open-feature/go-sdk/commit/dc659372608ff6828317a648dd5fd73fd58c391e))
* fixed link to CII best pratices ([439bb02](https://github.com/open-feature/go-sdk/commit/439bb0286e89e4c493c322856215a12e0740d8ec))
* update readme for inclusion in the docs ([#193](https://github.com/open-feature/go-sdk/issues/193)) ([1152826](https://github.com/open-feature/go-sdk/commit/115282638daa0cecbb408bc04c0c99583ec3ee73))

## [1.6.0](https://github.com/open-feature/go-sdk/compare/v1.5.1...v1.6.0) (2023-07-28)


### Features

* EvaluationContext add constructor without TargetingKey ([#204](https://github.com/open-feature/go-sdk/issues/204)) ([07f4974](https://github.com/open-feature/go-sdk/commit/07f49743ec6ade051a2f5a0aea1662146048b240))


### Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.14 ([#196](https://github.com/open-feature/go-sdk/issues/196)) ([a2987b8](https://github.com/open-feature/go-sdk/commit/a2987b80569c78441b2068f5683d53feef014a1a))

## [1.5.1](https://github.com/open-feature/go-sdk/compare/v1.5.0...v1.5.1) (2023-07-18)


### Bug Fixes

* broken release process ([#199](https://github.com/open-feature/go-sdk/issues/199)) ([3990314](https://github.com/open-feature/go-sdk/commit/3990314592a672f04b466ef49e4f56e0e57cbadd))

## [1.5.0](https://github.com/open-feature/go-sdk/compare/v1.4.0...v1.5.0) (2023-07-17)


### Features

* eventing implementation ([#188](https://github.com/open-feature/go-sdk/issues/188)) ([220dc33](https://github.com/open-feature/go-sdk/commit/220dc33fbb015a6493f8d285c681761968523fa8))
* Initialize and shutdown behavior  ([#185](https://github.com/open-feature/go-sdk/issues/185)) ([609af46](https://github.com/open-feature/go-sdk/commit/609af46881a371dd1b18ce065164b9f116acdb7f))
* named client support ([#180](https://github.com/open-feature/go-sdk/issues/180)) ([c6720f9](https://github.com/open-feature/go-sdk/commit/c6720f9dbf75160438447f730a2a44ef7fd5dedf))
* provider client 1:n binding support ([#190](https://github.com/open-feature/go-sdk/issues/190)) ([940cb8b](https://github.com/open-feature/go-sdk/commit/940cb8b1a4e01304698f572831c4c26a5de32eae))


### Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.13 ([#194](https://github.com/open-feature/go-sdk/issues/194)) ([501c34b](https://github.com/open-feature/go-sdk/commit/501c34bbc9afd3f910d58e20a5992678e7fb2fe1))
* **deps:** update module golang.org/x/text to v0.10.0 ([#181](https://github.com/open-feature/go-sdk/issues/181)) ([d93f58b](https://github.com/open-feature/go-sdk/commit/d93f58bfb9ea92fbcbb0faa7cd7880bb629a6ebe))
* **deps:** update module golang.org/x/text to v0.11.0 ([#191](https://github.com/open-feature/go-sdk/issues/191)) ([713a102](https://github.com/open-feature/go-sdk/commit/713a1021a8534208046cebcebf067575af465c17))

## [1.4.0](https://github.com/open-feature/go-sdk/compare/v1.3.0...v1.4.0) (2023-05-24)


### Features

* add flag metadata field ([#178](https://github.com/open-feature/go-sdk/issues/178)) ([e3b299d](https://github.com/open-feature/go-sdk/commit/e3b299db80e036c569abd04d0e173b6e843e914d))


### Bug Fixes

* **deps:** update module github.com/go-logr/logr to v1.2.4 ([#171](https://github.com/open-feature/go-sdk/issues/171)) ([6ff22f1](https://github.com/open-feature/go-sdk/commit/6ff22f1084f5604099574c9443b0006f885c71e2))
* **deps:** update module golang.org/x/text to v0.8.0 ([#167](https://github.com/open-feature/go-sdk/issues/167)) ([33334fa](https://github.com/open-feature/go-sdk/commit/33334fa7939f5d95bec25a0228800fb43c827d80))
* **deps:** update module golang.org/x/text to v0.9.0 ([#172](https://github.com/open-feature/go-sdk/issues/172)) ([8bc9d7e](https://github.com/open-feature/go-sdk/commit/8bc9d7ef6f800b6593b0223840416a7debbc54fa))

## [1.3.0](https://github.com/open-feature/go-sdk/compare/v1.2.0...v1.3.0) (2023-03-02)


### Features

* go context in hook calls ([#163](https://github.com/open-feature/go-sdk/issues/163)) ([fc569ec](https://github.com/open-feature/go-sdk/commit/fc569ec81c0fe64779cf04ed6b8b7fd14d21b395))


### Bug Fixes

* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.5 ([#154](https://github.com/open-feature/go-sdk/issues/154)) ([ae3f3da](https://github.com/open-feature/go-sdk/commit/ae3f3da27b8b226f9f3b44a5300f4d2fba3d59df))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.6 ([#156](https://github.com/open-feature/go-sdk/issues/156)) ([2432c20](https://github.com/open-feature/go-sdk/commit/2432c200332559816ddc237dbb9ff8fd9b3bbfcc))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.7 ([#161](https://github.com/open-feature/go-sdk/issues/161)) ([cfe1d74](https://github.com/open-feature/go-sdk/commit/cfe1d7432ee96c4f18fa2d7eb5e18d502b21f693))
* **deps:** update module golang.org/x/text to v0.7.0 ([#157](https://github.com/open-feature/go-sdk/issues/157)) ([6857bb3](https://github.com/open-feature/go-sdk/commit/6857bb3c2b4fabb451aba0e04ba6fbfbbaf3f920))

## [1.2.0](https://github.com/open-feature/go-sdk/compare/v1.1.0...v1.2.0) (2023-02-02)


### ⚠ NOTE

* upgraded Go version to 1.18 ([#140](https://github.com/open-feature/go-sdk/issues/140))

### Features

* add STATIC, CACHED reasons ([#136](https://github.com/open-feature/go-sdk/issues/136)) ([ffdde63](https://github.com/open-feature/go-sdk/commit/ffdde638926e7f68837fd160c45fdc6cf1b34687))
* upgrade Go to 1.18 ([#140](https://github.com/open-feature/go-sdk/issues/140)) ([c4c3c82](https://github.com/open-feature/go-sdk/commit/c4c3c828e581bdc3a29b4ec7859e1688ad9d9554))


### Bug Fixes

* **deps:** update module github.com/open-feature/flagd to v0.3.1 ([#137](https://github.com/open-feature/go-sdk/issues/137)) ([7f2652f](https://github.com/open-feature/go-sdk/commit/7f2652fcbbf26f962a902fd85945e5093d796f16))
* **deps:** update module github.com/open-feature/flagd to v0.3.2 ([#145](https://github.com/open-feature/go-sdk/issues/145)) ([2f20979](https://github.com/open-feature/go-sdk/commit/2f20979e0c25a54710ac27759688c7824bf22429))
* **deps:** update module github.com/open-feature/flagd to v0.3.4 ([#149](https://github.com/open-feature/go-sdk/issues/149)) ([31bd8b7](https://github.com/open-feature/go-sdk/commit/31bd8b7cc73279a58cb329f4d2f16064c1115e5a))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.3 ([#144](https://github.com/open-feature/go-sdk/issues/144)) ([1b9fd94](https://github.com/open-feature/go-sdk/commit/1b9fd94537c95e4ef53b24c24e5dc6e63026f71e))
* **deps:** update module github.com/open-feature/go-sdk-contrib/providers/flagd to v0.1.4 ([#146](https://github.com/open-feature/go-sdk/issues/146)) ([a45f288](https://github.com/open-feature/go-sdk/commit/a45f2888493f86759fbd513d3e06480ec83c30be))
* validate that a flag key is valid UTF-8 & implemented fuzzing tests ([#141](https://github.com/open-feature/go-sdk/issues/141)) ([e3e7f82](https://github.com/open-feature/go-sdk/commit/e3e7f829c978a706297365bb72492785be09f39c))

## [1.1.0](https://github.com/open-feature/go-sdk/compare/v1.0.1...v1.1.0) (2023-01-10)


### Features

* HookContext constructor ([#130](https://github.com/open-feature/go-sdk/issues/130)) ([1701648](https://github.com/open-feature/go-sdk/commit/1701648c5f137a78d850a613db2b159f44a19f86))
* NewClientMetadata constructor  ([#133](https://github.com/open-feature/go-sdk/issues/133)) ([fa8b15b](https://github.com/open-feature/go-sdk/commit/fa8b15b4a66c1f606dcc3e631e427631ad63b8c5))


### Bug Fixes

* **deps:** update module github.com/cucumber/godog to v0.12.6 ([#121](https://github.com/open-feature/go-sdk/issues/121)) ([780d5a4](https://github.com/open-feature/go-sdk/commit/780d5a419ffbef2701d018531bbe30676d3bef4d))
* **deps:** update module golang.org/x/text to v0.6.0 ([#115](https://github.com/open-feature/go-sdk/issues/115)) ([728cd4b](https://github.com/open-feature/go-sdk/commit/728cd4bbe4e71eaf03f93edfcd1d1255a616c675))

## [1.0.1](https://github.com/open-feature/go-sdk/compare/v1.0.0...v1.0.1) (2022-12-09)


### Bug Fixes

* allow nil value for object evaluation ([f45dba0](https://github.com/open-feature/go-sdk/commit/f45dba0678eac07eda8923842bae9b15cb8b99af))
* allow nil value for object evaluation ([#118](https://github.com/open-feature/go-sdk/issues/118)) ([f45dba0](https://github.com/open-feature/go-sdk/commit/f45dba0678eac07eda8923842bae9b15cb8b99af))

## [1.0.0](https://github.com/open-feature/go-sdk/compare/v0.6.0...v1.0.0) (2022-10-19)


### Miscellaneous Chores

* release 1.0.0 ([#101](https://github.com/open-feature/go-sdk/issues/101)) ([665d670](https://github.com/open-feature/go-sdk/commit/665d6703fc39b33f0f11d3c427b479855c322c1b))

## [0.6.0](https://github.com/open-feature/go-sdk/compare/v0.5.1...v0.6.0) (2022-10-11)


### ⚠ BREAKING CHANGES

* made EvaluationContext fields unexported with a constructor and setters to enforce immutability (#91)

### Features

* made EvaluationContext fields unexported with a constructor and setters to enforce immutability ([#91](https://github.com/open-feature/go-sdk/issues/91)) ([691a1e3](https://github.com/open-feature/go-sdk/commit/691a1e360e1966280d1b03579ea5e9f03afadf94))


### Bug Fixes

* locks on singleton and client state to ensure thread safety ([#93](https://github.com/open-feature/go-sdk/issues/93)) ([9dbd6b0](https://github.com/open-feature/go-sdk/commit/9dbd6b0f13bf9b22b2dace6445051f55f8031367))
* resolution error only includes the code ([#96](https://github.com/open-feature/go-sdk/issues/96)) ([524b054](https://github.com/open-feature/go-sdk/commit/524b05478a08f17bf7892905352c1a5cf47a69a9))

## [0.5.1](https://github.com/open-feature/go-sdk/compare/v0.5.0...v0.5.1) (2022-10-03)


### Bug Fixes

* Client uses value returned by provider ([#85](https://github.com/open-feature/go-sdk/issues/85)) ([436a712](https://github.com/open-feature/go-sdk/commit/436a7129668b558eb54b80121a75ef9e4b44deba))

## [0.5.0](https://github.com/open-feature/go-sdk/compare/v0.4.0...v0.5.0) (2022-09-30)


### ⚠ BREAKING CHANGES

* changed client details signatures to return new type (#84)
* spec v0.5.0 compliance (#82)
* defined type for provider interface evaluation context (#74)
* replaced EvaluationOptions with variadic option setter in client functions (#77)
* introduced context.Context to client and provider api (#75)

### Features

* changed client details signatures to return new type ([#84](https://github.com/open-feature/go-sdk/issues/84)) ([25ecdac](https://github.com/open-feature/go-sdk/commit/25ecdacb8303f95ec88656a7f47c8bd2ef0c019a))
* introduced context.Context to client and provider api ([#75](https://github.com/open-feature/go-sdk/issues/75)) ([d850c88](https://github.com/open-feature/go-sdk/commit/d850c8873d617aec7d1013aa1c751aa5bf0dce92))
* replaced EvaluationOptions with variadic option setter in client functions ([#77](https://github.com/open-feature/go-sdk/issues/77)) ([fc4b871](https://github.com/open-feature/go-sdk/commit/fc4b8716f6d3c904b464d34176d0c6ed67f741fc))
* spec v0.5.0 compliance ([#82](https://github.com/open-feature/go-sdk/issues/82)) ([69b8f8e](https://github.com/open-feature/go-sdk/commit/69b8f8e534ad0b99bf3de67cca531720f4bfc2de))


### Bug Fixes

* add reason indicating pseudorandom split ([#76](https://github.com/open-feature/go-sdk/issues/76)) ([e843f5d](https://github.com/open-feature/go-sdk/commit/e843f5d101041e6e3ba785168b8526fcf7f50c8e))


### Code Refactoring

* defined type for provider interface evaluation context ([#74](https://github.com/open-feature/go-sdk/issues/74)) ([69988c0](https://github.com/open-feature/go-sdk/commit/69988c097f16f3aaca9bdae07ea33fbce148872d))

## [0.4.0](https://github.com/open-feature/go-sdk/compare/v0.3.0...v0.4.0) (2022-09-20)


### ⚠ BREAKING CHANGES

* rename module to go-sdk (#66)

### Features

* rename module to go-sdk ([#66](https://github.com/open-feature/go-sdk/issues/66)) ([75a901a](https://github.com/open-feature/go-sdk/commit/75a901a330ab7517e4c92def5f7bf854391203d6))


### Bug Fixes

* ensure default client logger is updated when global logger changes ([#61](https://github.com/open-feature/go-sdk/issues/61)) ([f8e2827](https://github.com/open-feature/go-sdk/commit/f8e2827639d7e7f1206de933d4ed043489eadd7d))
* return error code from client given by provider ([#67](https://github.com/open-feature/go-sdk/issues/67)) ([f0822b6](https://github.com/open-feature/go-sdk/commit/f0822b6ce9522cbbb10ed5168cecad2df6c29e40))

## [0.3.0](https://github.com/open-feature/golang-sdk/compare/v0.2.0...v0.3.0) (2022-09-14)


### ⚠ BREAKING CHANGES

* remove duplicate Value field from ResolutionDetail structs (#58)

### Bug Fixes

* remove duplicate Value field from ResolutionDetail structs ([#58](https://github.com/open-feature/golang-sdk/issues/58)) ([945bd96](https://github.com/open-feature/golang-sdk/commit/945bd96c808246614ad5a8ab846b0b530ff313cc))

## [0.2.0](https://github.com/open-feature/golang-sdk/compare/v0.1.0...v0.2.0) (2022-09-02)


### ⚠ BREAKING CHANGES

* flatten evaluationContext object (#51)

### Features

* implemented structured logging ([#54](https://github.com/open-feature/golang-sdk/issues/54)) ([04649c5](https://github.com/open-feature/golang-sdk/commit/04649c5b954531601dc3e8a474bbff66094d3b1c))
* introduce UnimplementedHook to avoid authors having to define empty functions ([#55](https://github.com/open-feature/golang-sdk/issues/55)) ([0c0bd32](https://github.com/open-feature/golang-sdk/commit/0c0bd32894346babe8d180b086362e95fd3670ef))
* remove EvaluationOptions from FeatureProvider func signatures. ([91aaeb5](https://github.com/open-feature/golang-sdk/commit/91aaeb5893a79ae7ebc9949c7c59aa72b7651e09))


### Code Refactoring

* flatten evaluationContext object ([#51](https://github.com/open-feature/golang-sdk/issues/51)) ([b8383e1](https://github.com/open-feature/golang-sdk/commit/b8383e148184c1d8e58ff74217cffc99e713d29f))
