# Changelog

<!-- heraut-release: v1.4.0 -->
## [1.4.0](https://github.com/adaouat/heraut/compare/v1.3.0..v1.4.0) - 2026-12-16

### 🚀 Features

- *(conventionalcommit)* Pair reverts with the commits they undo - ([4ab09ba](https://github.com/adaouat/heraut/commit/4ab09ba35dbc5f2e2ff7e14d898c1f717dd28b0b)) by @bchatard

- *(generators/native)* Mark commits reverted in their release - ([35915a5](https://github.com/adaouat/heraut/commit/35915a5ab2112606ea09916b1804bf50e2ad1058)) by @bchatard

- *(versioning)* Leave reverted pairs out of the bump - ([dca2566](https://github.com/adaouat/heraut/commit/dca2566efd366752e8ba786690421e75ede2b7a5)) by @bchatard


### 🐛 Bug Fixes

- *(conventionalcommit)* Hash links pair regardless of log order - ([c1b0ca3](https://github.com/adaouat/heraut/commit/c1b0ca39796c5fc191a74e19d372f34a01c25f91)) by @bchatard

- *(versioning)* Merge commits no longer hide an all-reverted range - ([0cbf4eb](https://github.com/adaouat/heraut/commit/0cbf4eb35c0ee83fc63f2671cb32b01f87bcd76d)) by @bchatard

- *(versioning)* Name the tag when reading commits fails - ([ced8ea6](https://github.com/adaouat/heraut/commit/ced8ea63db569ba633c7f2a72122946974510a13)) by @bchatard


### 📚 Documentation

- *(adr)* Propose 0084, a revert cancels the commit it reverts - ([d92a12b](https://github.com/adaouat/heraut/commit/d92a12b7c8470c627713a65e4981c25404e2efb9)) by @bchatard

- *(adr)* Rework 0084, mark a reverted commit instead of hiding it - ([618f58e](https://github.com/adaouat/heraut/commit/618f58e89f5ab1bd0f141b0b5b18c1329b5b5f27)) by @bchatard

- *(adr)* Accept 0084 and plan T568 - ([abe5358](https://github.com/adaouat/heraut/commit/abe535805100e6a7469e388d1be92a7acc0e7f6b)) by @bchatard

- *(install)* Say the macOS binaries are notarized from 1.3.0 - ([dcca056](https://github.com/adaouat/heraut/commit/dcca05673654220d04e2dfed617692f85c168288)) by @bchatard

- *(roadmap)* Close T570, darwin binaries notarized in v1.3.0 - ([5859c3b](https://github.com/adaouat/heraut/commit/5859c3b1bb8a8c4c54204e1859e946bded113506)) by @bchatard

- Reverted commits are marked and leave the bump - ([0207a8f](https://github.com/adaouat/heraut/commit/0207a8f235f80143cdb0c4844f09d0cb7071cdf3)) by @bchatard

- Settle the revert pairing edge cases in ADR-0084 and Spec 02 - ([2b22876](https://github.com/adaouat/heraut/commit/2b228763d0efd139a2bf74021a102afc47fce979)) by @bchatard


### 🧪 Testing

- *(e2e)* Reverted pairs in one release - ([1d71bf9](https://github.com/adaouat/heraut/commit/1d71bf9fcf28b0f03fc44d9b3dfc0f78dc32aadd)) by @bchatard

<!-- heraut-release: v1.3.0 -->
## [1.3.0](https://github.com/adaouat/heraut/compare/v1.2.0..v1.3.0) - 2026-12-11

### 🚀 Features

- *(conventionalcommit)* Read the subjects git revert writes - ([52f35f3](https://github.com/adaouat/heraut/commit/52f35f3fa31ab19fa92ef5ccc708c0178de71d51)) by @bchatard

- *(skill)* Revert a commit through the commit-msg hook - ([06035fb](https://github.com/adaouat/heraut/commit/06035fb1fa42c59af029bfc7f720ed7cf243a188)) by @bchatard


### 🐛 Bug Fixes

- *(pipeline)* Push the release commit and its tag atomically - ([e25a168](https://github.com/adaouat/heraut/commit/e25a16846869fa11aa53612c8ced21f7f630eb16)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0083 one atomic push for the release commit and tag - ([0d68eab](https://github.com/adaouat/heraut/commit/0d68eabeabc9c78d9b8070aa747d578b317f90a1)) by @bchatard

- *(guides)* Build and push a Docker image from release hooks - ([8187c99](https://github.com/adaouat/heraut/commit/8187c99be98af3535f738d44ce282f0cde04bedc)) by @bchatard

- *(roadmap)* Add and complete T569, the atomic release push - ([b6ebc0f](https://github.com/adaouat/heraut/commit/b6ebc0f15fdf14639fabcf3ccf4ad7f852340271)) by @bchatard

- Describe the atomic push of the release commit and tag - ([ffc70ec](https://github.com/adaouat/heraut/commit/ffc70ec48bed019b2e4b8c4537eff436017dd6e5)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Sign and notarize the macOS binaries - ([cc5804f](https://github.com/adaouat/heraut/commit/cc5804f219c791835ddfd22e07d20a7969af8469)) by @bchatard

- Bump forge shared workflows and actions to v0.20.4 - ([57755d3](https://github.com/adaouat/heraut/commit/57755d396ac3c70ba1f8ffe2f3effe657d1246b2)) by @bchatard

- Bump forge shared workflows and actions to v0.20.5 - ([8cc9c95](https://github.com/adaouat/heraut/commit/8cc9c958d962885b0c863fa8b646c45f19adec26)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.20.4 - ([ab959a7](https://github.com/adaouat/heraut/commit/ab959a74f05d63920499fd9604ed20274216f9e8)) by @bchatard

- *(deps)* Bump Go to 1.27.5 and golang.org/x/net to v0.64.0 - ([24e16ab](https://github.com/adaouat/heraut/commit/24e16abdb084d4296124723c93c1aab54acf2bb0)) by @bchatard

- *(deps)* Bump forge to v0.20.5 - ([c230d0b](https://github.com/adaouat/heraut/commit/c230d0bbad75ea961245a3845071c7df87046e43)) by @bchatard

<!-- heraut-release: v1.2.0 -->
## [1.2.0](https://github.com/adaouat/heraut/compare/v1.1.1..v1.2.0) - 2026-12-02

### 🚀 Features

- *(cmd)* Group the root commands in heraut --help - ([2b0e14c](https://github.com/adaouat/heraut/commit/2b0e14c12ba52f97e66acea288e882e1655c91da)) by @bchatard


### 🐛 Bug Fixes

- *(versioning/semver)* Stop BumpVersion wrapping past the int range - ([e61db09](https://github.com/adaouat/heraut/commit/e61db09c178a2d1a84007b25521a5a6cd8054506)) by @bchatard


### 🧪 Testing

- *(versioning/semver)* Fuzz Parse, Compare and BumpVersion - ([234a1e6](https://github.com/adaouat/heraut/commit/234a1e647a6e029d029a48e663a9ef2f4e6b021a)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Bump forge shared workflows and actions to v0.20.3 - ([1ecb185](https://github.com/adaouat/heraut/commit/1ecb185fb91abf3f95749377189ed1f683b422f3)) by @bchatard

- Refresh the pinned GitHub Actions - ([bf03e4a](https://github.com/adaouat/heraut/commit/bf03e4a51eba686c9e9369f9db1cc70c66430a19)) by @bchatard


### 💼 Other

- *(deps)* Move the GitLab client to client-go v3 - ([9d7c33e](https://github.com/adaouat/heraut/commit/9d7c33efc6cc50fc529b97f7b7aab70a98440c8f)) by @bchatard

- *(deps)* Bump forge to v0.20.3 - ([47fc6cb](https://github.com/adaouat/heraut/commit/47fc6cb611aa694502a546cf6ee7368687b1ed0e)) by @bchatard

- *(deps)* Bump jsonschema to v6.0.3 - ([e323dee](https://github.com/adaouat/heraut/commit/e323deedfeffdd93f34fed5087055ffa76843fb0)) by @bchatard

<!-- heraut-release: v1.1.1 -->
## [1.1.1](https://github.com/adaouat/heraut/compare/v1.1.0..v1.1.1) - 2026-12-02

### 🐛 Bug Fixes

- *(pkl)* Build the published commit_verify step against hk 2 - ([d6057a1](https://github.com/adaouat/heraut/commit/d6057a1ca1b9fb03dcf268f275d54679ab0cf51a)) by @bchatard

- *(skill)* Separate what an agent runs from what it shows people - ([d5d6739](https://github.com/adaouat/heraut/commit/d5d673923eaae469b6098ddee5df3fbf23098612)) by @bchatard in [#3](https://github.com/adaouat/heraut/pull/3)


### 📚 Documentation

- *(adr)* The Pkl builtin follows hk's current major - ([a0e308f](https://github.com/adaouat/heraut/commit/a0e308f1338a2a258249677440683c22116e3ff6)) by @bchatard

- *(roadmap)* Add T561, the Pkl builtin on hk 2 - ([c183882](https://github.com/adaouat/heraut/commit/c1838828191cd77f392694aa32e6c52aad6ae28e)) by @bchatard


### 🧪 Testing

- *(cmd)* Check that every flag the agent skill names exists - ([c9ad11c](https://github.com/adaouat/heraut/commit/c9ad11c7e3f5f241f4a8dc3d7f024a71618a895f)) by @bchatard in [#3](https://github.com/adaouat/heraut/pull/3)


### ⚙️ Miscellaneous Tasks

- Move to hk 2, golangci-lint 2.15 and jactionlint - ([6262096](https://github.com/adaouat/heraut/commit/6262096f608b338ae6ae100cb8fe5613baa81f6f)) by @bchatard

- Keep the Docker build cache in the release workflow - ([4c59e4b](https://github.com/adaouat/heraut/commit/4c59e4b07346f86f1402c1760bbcdfadea291847)) by @bchatard

- Add shellcheck so jactionlint checks run scripts - ([016287d](https://github.com/adaouat/heraut/commit/016287d796fea45b9ae18c3d6d1e23ab6d53cc6d)) by @bchatard

- Bump forge shared workflows and actions to v0.20.2 - ([fd140ab](https://github.com/adaouat/heraut/commit/fd140ab0c6e0e94e9a3cedff3103cb00882a1f15)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.20.2 - ([8f66122](https://github.com/adaouat/heraut/commit/8f6612261d390eab60e0928e6036dd1fe6ae4c0a)) by @bchatard

<!-- heraut-release: v1.1.0 -->
## [1.1.0](https://github.com/adaouat/heraut/compare/v1.0.1..v1.1.0) - 2026-11-13

### 🚀 Features

- *(config)* Add the deny_breaking commit rule - ([c63ab95](https://github.com/adaouat/heraut/commit/c63ab95c8a699649b9af35a098b22759412a4147)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(config)* Replace deny_breaking with is_breaking and refuse - ([f66989a](https://github.com/adaouat/heraut/commit/f66989a8f9add4ffa31c06bdee3053a0c8ed10ff)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(config)* Let require_ticket rules name their tickets - ([63ef3be](https://github.com/adaouat/heraut/commit/63ef3be78ec703dde5d897e2b2c40949937e6881)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(config)* Add except_types and except_scopes rule filters - ([425ea28](https://github.com/adaouat/heraut/commit/425ea28401956af3ab9cda49f7d39509c84a4d17)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)


### 🐛 Bug Fixes

- *(config)* Reject an empty ticket name in a rule's tickets list - ([163e721](https://github.com/adaouat/heraut/commit/163e721e277257f11a7f4c0ddcd4b8ec0051de6e)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)


### 📚 Documentation

- *(adr)* Amend 0056 with the deny_breaking rule kind - ([280919a](https://github.com/adaouat/heraut/commit/280919a1863e0310d9d4553a5de13e451196b681)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(adr)* Revise 0056 addendum for is_breaking, refuse, named tickets - ([a815f01](https://github.com/adaouat/heraut/commit/a815f01861287b504971e8db693bdcc059706367)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(config)* Bring validateCommitRules' comment up to date - ([6da11c0](https://github.com/adaouat/heraut/commit/6da11c038407ed9d785f0f833341546fd78b984c)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(guides)* Add a Commit rules guide - ([3b01ada](https://github.com/adaouat/heraut/commit/3b01ada749b8859a6d4b9d2dc7e31c71842b895f)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(guides)* Cover is_breaking, refuse and named tickets - ([510f93d](https://github.com/adaouat/heraut/commit/510f93d4f1f75c41d25216c0e4824da05d8940b5)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(guides)* Show except_types and except_scopes in Commit rules - ([7b4c52c](https://github.com/adaouat/heraut/commit/7b4c52cb9fc4aae842c8be43689c1ffec0be2cc0)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(roadmap)* Record the v1 cut and close T555 - ([6bb6e7a](https://github.com/adaouat/heraut/commit/6bb6e7a0e4a8663372629b10ff31c588622cbbfc)) by @bchatard in [#1](https://github.com/adaouat/heraut/pull/1)

- *(roadmap)* Plan T557 deny_breaking rule and the T558 follow-up - ([c01acda](https://github.com/adaouat/heraut/commit/c01acda76a2bb8ad65b52c42b9016c2ad78a272b)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(roadmap)* Complete T557 - ([2b64a06](https://github.com/adaouat/heraut/commit/2b64a06fbae1ff9433ab68d645c14f128de8caa4)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(roadmap)* Complete T558 - ([d8dced5](https://github.com/adaouat/heraut/commit/d8dced52af8deb14b2b46dce5b0e67e3551ae7ab)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(roadmap)* Complete T559 - ([adc7fdf](https://github.com/adaouat/heraut/commit/adc7fdf1e1e1604d68cab314213598ca2aa036ba)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(rules)* Make the post-v1 branching rule the current one - ([d2e387d](https://github.com/adaouat/heraut/commit/d2e387d6371d971a4e5f68f2c0f799707ec87cf9)) by @bchatard in [#1](https://github.com/adaouat/heraut/pull/1)

- *(superpowers)* Design commit-rule filters and named tickets - ([e33bf75](https://github.com/adaouat/heraut/commit/e33bf758f9de71e95d6268f33b1ca95028ea30b9)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)


### 🧪 Testing

- *(e2e)* Cover commit rules through the built binary - ([08581f5](https://github.com/adaouat/heraut/commit/08581f5c7965d5afda208550767e38c60ef5d4bb)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(e2e)* Cover the except_types and except_scopes filters - ([4b18abd](https://github.com/adaouat/heraut/commit/4b18abd04d4b57b6bda864bcad19c7036eb62837)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)


### ⚙️ Miscellaneous Tasks

- *(config)* Drop stay_at_v0 now that heraut is past 1.0 - ([a744b36](https://github.com/adaouat/heraut/commit/a744b3604e07752eeed9db6b2d9b674a9622c431)) by @bchatard in [#1](https://github.com/adaouat/heraut/pull/1)

- *(config)* Refuse breaking-change commits in heraut's own config - ([6e8f145](https://github.com/adaouat/heraut/commit/6e8f145a11a0909df1f51756a0a2281f024d685f)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- Bump forge shared workflows and actions to v0.20.1 - ([6350a8e](https://github.com/adaouat/heraut/commit/6350a8eeeb91689368e03d751e17597a9b54c9f1)) by @bchatard


### 💼 Other

- *(deps)* Bump Go to 1.27.4 - ([cd26810](https://github.com/adaouat/heraut/commit/cd2681054af64dc5d5d49044cea14b3ef7a6b0b1)) by @bchatard in [#2](https://github.com/adaouat/heraut/pull/2)

- *(deps)* Bump forge to v0.20.1 - ([7cec6cc](https://github.com/adaouat/heraut/commit/7cec6cc0233566ee1035f95798704d6cd5de6091)) by @bchatard

<!-- heraut-release: v1.0.1 -->
## [1.0.1](https://github.com/adaouat/heraut/compare/v0.84.0..v1.0.1) - 2026-11-09

### 🚀 Features

- *(app)* Refuse to release from a shallow clone - ([360b7bd](https://github.com/adaouat/heraut/commit/360b7bd242a41d91aff642e4c87d0e574d56fb37)) by @bchatard

- *(app)* Warn when version tags use another prefix - ([eda0c2a](https://github.com/adaouat/heraut/commit/eda0c2a6d4ac9c47925985d986c9b25f16e41d11)) by @bchatard

- *(app)* Tag only when the config has no release: block - ([3e71319](https://github.com/adaouat/heraut/commit/3e713194b3e3971802b2d35dccd09eab75ac3004)) by @bchatard

- *(app)* Name the forge heraut asks for PR data in check runtime - ([162db2b](https://github.com/adaouat/heraut/commit/162db2be3aa1ac65fc1c13de0e505d84a136d152)) by @bchatard

- *(cmd)* [**breaking**] Make --force mean "release from here" - ([10166cb](https://github.com/adaouat/heraut/commit/10166cbfc17c4ea88c54414195adb22f641a20e5)) by @bchatard

- *(cmd)* [**breaking**] Exit 5 when there is nothing to release - ([50f2582](https://github.com/adaouat/heraut/commit/50f2582234a73f895b3b353ab6f3dd99d6ddf79d)) by @bchatard

- *(config)* [**breaking**] Refuse keys heraut would silently ignore - ([1e2a024](https://github.com/adaouat/heraut/commit/1e2a024d1cb14a568ccc2912480ec20bb0fdf850)) by @bchatard

- *(config)* Make revert a built-in commit type - ([c5a9732](https://github.com/adaouat/heraut/commit/c5a9732c5ad6ea07f94b75fabf1cdd50575fd537)) by @bchatard

- *(platforms/github)* Mark only the highest release as Latest - ([a8d3904](https://github.com/adaouat/heraut/commit/a8d39042a14e5860bc2968ced4ccc03b7c3d0925)) by @bchatard

- *(platforms/github)* Retry a transient publish error - ([9707913](https://github.com/adaouat/heraut/commit/9707913840b80d4834859ade2b5fbc4cc6287259)) by @bchatard

- *(platforms/github)* Check that the token may push before tagging - ([803da30](https://github.com/adaouat/heraut/commit/803da309fff57b838c95849511d3bd2c2aec2bfe)) by @bchatard

- *(platforms/gitlab)* Recover a release created behind a lost answer - ([08c4283](https://github.com/adaouat/heraut/commit/08c428350b51ccd830e307f964e5db0dd03f0c22)) by @bchatard

- *(platforms/gitlab)* Check the token's api scope before tagging - ([d17f229](https://github.com/adaouat/heraut/commit/d17f229ab0fd1fe0e0f8d6e465990616188b6447)) by @bchatard

- *(scaffold)* Init --defaults leaves the forge to auto-detection - ([4f319a3](https://github.com/adaouat/heraut/commit/4f319a381ab2213811c59b0c36cf97cb99367287)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Push the release commit to the CI branch from a detached HEAD - ([66caf3b](https://github.com/adaouat/heraut/commit/66caf3b2bca361cbb24106d49796212aa57ceaa1)) by @bchatard

- *(app)* Scope a per-env changelog to its tags without {env} - ([ac6a472](https://github.com/adaouat/heraut/commit/ac6a4723701012a3fbf51ef562a5056aa20d49cd)) by @bchatard

- *(app)* Match heraut notes tags to the strategy's own - ([94a6ed6](https://github.com/adaouat/heraut/commit/94a6ed6770582fcc6227ebabca23c93bd1ae0fd0)) by @bchatard

- *(app)* Pick the highest CalVer tag for version current - ([7fea9d4](https://github.com/adaouat/heraut/commit/7fea9d4f9d22f0437f6abdf193d6814e69663f6a)) by @bchatard

- *(app)* Report degraded enrichment for a rotating changelog - ([29ae192](https://github.com/adaouat/heraut/commit/29ae19294f6ec4872ec4b7380345ff929a5d3db9)) by @bchatard

- *(app)* Keep the origin URL out of the --verbose log - ([9757bd0](https://github.com/adaouat/heraut/commit/9757bd0533ad59d9c302860caa9446c2a46a97b0)) by @bchatard

- *(app)* Say "no commits yet" on a branch with no commit - ([7d4f963](https://github.com/adaouat/heraut/commit/7d4f963fc6110c2e0908f5045b2827ec070fc9de)) by @bchatard

- *(app)* Order CalVer tags by their format for changelog sections - ([12e6f4a](https://github.com/adaouat/heraut/commit/12e6f4a4e39882a6a24d75375e08e373f12b7129)) by @bchatard

- *(cmd)* Emit no data in a failed --json envelope - ([6240d65](https://github.com/adaouat/heraut/commit/6240d65b1762e851e3ac1ff30ae9b876057bed54)) by @bchatard

- *(cmd)* Skip the update hint on dry, offline and json runs - ([5b0d9b5](https://github.com/adaouat/heraut/commit/5b0d9b584369342f075de6821db78e83dee42038)) by @bchatard

- *(cmd)* Refuse version sprint bump without a SPRINT format - ([891e2e5](https://github.com/adaouat/heraut/commit/891e2e525d9a986b03d5e9ff64799b2031ff8a5d)) by @bchatard

- *(cmd)* Exit 3, not 2, when git fails while building the resolver - ([66a9e76](https://github.com/adaouat/heraut/commit/66a9e76bbdb1542808e113f3f98a4195e1f4c631)) by @bchatard

- *(cmd)* Exit 70 when a command reads a flag it never declared - ([068c33f](https://github.com/adaouat/heraut/commit/068c33fe9943a8aa70ec8418d9e87f3441093c97)) by @bchatard

- *(config)* Require enrichment_forge with two forges, even no commits - ([1812079](https://github.com/adaouat/heraut/commit/18120795e8d9c40e1ae2e705dc4d5b8664b1267a)) by @bchatard

- *(config)* Check hook templates when validating the config - ([5a38787](https://github.com/adaouat/heraut/commit/5a3878773d522ba4e970e8292be1a0a43cfc27cc)) by @bchatard

- *(config)* Validate rendering.excludes in every driver - ([b222088](https://github.com/adaouat/heraut/commit/b222088be094be5b2c5ccc8d24339e4050793acc)) by @bchatard

- *(config)* Name the key and suggest one for an unknown key - ([b0e88ac](https://github.com/adaouat/heraut/commit/b0e88ace0fd1a6ee57493e7cf421d8b032d1ffbe)) by @bchatard

- *(config)* [**breaking**] Accept only true or false for boolean keys - ([241dbc8](https://github.com/adaouat/heraut/commit/241dbc8cfd192f4dbf954a3f0d2b12c923387644)) by @bchatard

- *(config)* Keep the changelog.output description within 300 chars - ([9ebe7a6](https://github.com/adaouat/heraut/commit/9ebe7a6b8db7c7b322d8d00df1e5eb6c24f09a79)) by @bchatard

- *(conventionalcommit)* Accept CRLF line endings - ([9a5d1bc](https://github.com/adaouat/heraut/commit/9a5d1bcdc2c62edac9e08b339b6445b946280480)) by @bchatard

- *(forge)* Read GH_TOKEN for GitHub pull-request data too - ([e1f4cfd](https://github.com/adaouat/heraut/commit/e1f4cfd33f811e7413f883e966ba425048e32189)) by @bchatard

- *(forge)* Take CI values only for a forge on the CI's instance - ([94c8424](https://github.com/adaouat/heraut/commit/94c8424090c47e597b4febdf0e09df7c030b68dc)) by @bchatard

- *(forge)* Recognise ssh://, ported and mixed-case origin URLs - ([cbabb0f](https://github.com/adaouat/heraut/commit/cbabb0f84d23b7e69fc1dbc2c39bbf0b4116dad2)) by @bchatard

- *(forge/azure)* Escape project and repository names in links - ([ca2d452](https://github.com/adaouat/heraut/commit/ca2d4525c0f96fa150d4d41e3fafe90dff543926)) by @bchatard

- *(forge/github)* Credit a commit to its merged pull request - ([f69f3e1](https://github.com/adaouat/heraut/commit/f69f3e1ab383a12dbc5c7a2372bc7f370c81ed49)) by @bchatard

- *(forge/github)* Keep a chunk's enrichment when one commit errors - ([e8b1d64](https://github.com/adaouat/heraut/commit/e8b1d646c04a213534eb130fd888d5f9c9440327)) by @bchatard

- *(forge/gitlab)* Page through the commits of a long merge request - ([ade464e](https://github.com/adaouat/heraut/commit/ade464e7cd79c850048d7234e15c08f1cdbba912)) by @bchatard

- *(generators/native)* Read commit authors through .mailmap - ([84fd74c](https://github.com/adaouat/heraut/commit/84fd74cd74a46bf8a380e512dc354d66c4292da1)) by @bchatard

- *(generators/native)* One New Contributors entry per forge handle - ([16a9a2a](https://github.com/adaouat/heraut/commit/16a9a2aa8211d4b98db148c35dbc91e4a259135b)) by @bchatard

- *(generators/native)* Re-render a tagged version from its own range - ([0c61d94](https://github.com/adaouat/heraut/commit/0c61d94615e7b46637cfc47e8742e6611437a191)) by @bchatard

- *(generators/native)* Skip rewriting when only the footer changes - ([26406df](https://github.com/adaouat/heraut/commit/26406df370572d3458a15a20b85608a0a6970161)) by @bchatard

- *(generators/native)* Keep the changelog inside the repository - ([38644d2](https://github.com/adaouat/heraut/commit/38644d2bd0df05f5d4b1e4384f5e20f8cb340b06)) by @bchatard

- *(pipeline)* Print the degraded-enrichment notes as warnings - ([6877a63](https://github.com/adaouat/heraut/commit/6877a63b74bdd0eb74665d064800d6dd8f7fac76)) by @bchatard

- *(pipeline)* Commit a rotating changelog under its resolved name - ([aa32b74](https://github.com/adaouat/heraut/commit/aa32b741a4246383807f9595bce3a36f62365122)) by @bchatard

- *(pipeline)* Run the gates when planning a --json dry run - ([5a6420e](https://github.com/adaouat/heraut/commit/5a6420eddb37adb6147c233b80128f5647d69698)) by @bchatard

- *(pipeline)* Push the release tag by its full ref - ([e38e6fa](https://github.com/adaouat/heraut/commit/e38e6fa326e95ef70ac0e12f357ce4086ba67221)) by @bchatard

- *(pipeline)* Make the changelog step messages say what happened - ([35d3b90](https://github.com/adaouat/heraut/commit/35d3b902610bea84be6e587999ff4cca5221254e)) by @bchatard

- *(platforms)* Publish through forges[].api_url when it is set - ([f7ad774](https://github.com/adaouat/heraut/commit/f7ad7745e65e5225879d716bf2042693f4b94044)) by @bchatard

- *(platforms/github)* Create the release on the tagged commit - ([34c0cbd](https://github.com/adaouat/heraut/commit/34c0cbd980d4e0d39e211d4b6c4d18bf3df4df5b)) by @bchatard

- *(platforms/gitlab)* Send the job token only to the job's instance - ([bed96fa](https://github.com/adaouat/heraut/commit/bed96fa893ded70b89d2dce19845478e18eb725a)) by @bchatard

- *(platforms/gitlab)* Refuse an asset name the package registry rejects - ([7fe81a9](https://github.com/adaouat/heraut/commit/7fe81a94558168d9defe07608d8ecb4596c9d328)) by @bchatard

- *(scaffold)* Keep every setting init doesn't ask about on update - ([02c5a42](https://github.com/adaouat/heraut/commit/02c5a42e911e80c143c0e42e1d17515886bb0295)) by @bchatard

- *(versioning/branch)* Read the CI branch in the per-env branch guard - ([b82c432](https://github.com/adaouat/heraut/commit/b82c43272238c04c642850d68e5e2744b4fbc045)) by @bchatard

- *(versioning/calver)* [**breaking**] Require a commit since the current tag - ([d5c7d3b](https://github.com/adaouat/heraut/commit/d5c7d3ba70d7625aa59b495dcf95351badab92f7)) by @bchatard

- *(versioning/perenv)* End E001 and E002 with a sentence, not a command - ([24923f4](https://github.com/adaouat/heraut/commit/24923f45c0ac06de4f1a7b92b8d1817864be14ca)) by @bchatard

- *(versioning/perenv)* Read calver-per-env tags through the format - ([c93fd58](https://github.com/adaouat/heraut/commit/c93fd5899ace9d4f51614890aa40feebbc822037)) by @bchatard

- *(versioning/tagfmt)* Strip a spelled-out env from changelog headings - ([988e45c](https://github.com/adaouat/heraut/commit/988e45c47190ce492b86d7162b11e109057112f6)) by @bchatard


### 🚜 Refactor

- *(pipeline)* Remove code no binary path reaches - ([b5f7555](https://github.com/adaouat/heraut/commit/b5f7555bdd5ec4e3147531d2bedcce174faf2a5c)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0021 addendum, PR/MR links follow the enrichment forge - ([780894a](https://github.com/adaouat/heraut/commit/780894affdee65db493ae29d340a0b045ee7d60e)) by @bchatard

- *(adr)* Add 0080, compatibility after 1.0 - ([0ff3b84](https://github.com/adaouat/heraut/commit/0ff3b84c70352663f7c6c72c56a56e93ed8076f3)) by @bchatard

- *(adr)* Align ADR statuses with the index and add amendments - ([750aa2a](https://github.com/adaouat/heraut/commit/750aa2a5b5540178c330524968c55a37c13c13e5)) by @bchatard

- *(cmd)* Describe every command in --help with an example - ([2f52ec9](https://github.com/adaouat/heraut/commit/2f52ec9c1e57813d22ca65c85211076b8113e4c8)) by @bchatard

- *(cmd)* Say what check runtime checks in its one-line help - ([4da88f5](https://github.com/adaouat/heraut/commit/4da88f5933e8fe79284d081628e53c94c12b6be3)) by @bchatard

- *(concepts)* Add How a release runs - ([c42ce0a](https://github.com/adaouat/heraut/commit/c42ce0af33b2fd037baf82f232d22d068549dbf5)) by @bchatard

- *(concepts)* Add Choose a versioning strategy - ([7f96c82](https://github.com/adaouat/heraut/commit/7f96c8274b50584b1dd407649c8a6095aef9d8c7)) by @bchatard

- *(concepts)* Add How the next version is found - ([b50b145](https://github.com/adaouat/heraut/commit/b50b145771c106d45ff954b0bb50e50f54819813)) by @bchatard

- *(concepts)* Add What goes into the changelog - ([b72bfea](https://github.com/adaouat/heraut/commit/b72bfea547dada8213c6129ad8dfa06b900db3f8)) by @bchatard

- *(contributing)* Add CONTRIBUTING.md, complete T453 - ([041133b](https://github.com/adaouat/heraut/commit/041133b56af435b734b15a0363d2b7937dff80eb)) by @bchatard

- *(guides)* Add Release from GitHub Actions, complete T457 - ([d97ca83](https://github.com/adaouat/heraut/commit/d97ca833159b551ea29d6114502f39286fd39f4f)) by @bchatard

- *(guides)* Add Release from GitLab CI/CD, complete T458 - ([46118a6](https://github.com/adaouat/heraut/commit/46118a6fd680f384baca873317242641221ada06)) by @bchatard

- *(guides)* Add Publish to GitHub from GitLab CI/CD - ([2465cdd](https://github.com/adaouat/heraut/commit/2465cdd88b72448437dcd35ea431267a14365f54)) by @bchatard

- *(guides)* Add Self-hosted GitLab - ([cb46262](https://github.com/adaouat/heraut/commit/cb46262d1e4cc2b2c47530ed86ef4d65da4eae3f)) by @bchatard

- *(guides)* Add Keep the release commit from running CI - ([43e434a](https://github.com/adaouat/heraut/commit/43e434a0f3a7a51266ec78460bd0a5ca700d7a62)) by @bchatard

- *(guides)* Add Several environments - ([981962d](https://github.com/adaouat/heraut/commit/981962dd9b617f79eeb10313fb796effc33da63b)) by @bchatard

- *(guides)* Add Pre-releases - ([c260bf5](https://github.com/adaouat/heraut/commit/c260bf5050c9256384b5a5d0023e7e377e9b4f23)) by @bchatard

- *(guides)* Add Attach files to a release - ([e94343d](https://github.com/adaouat/heraut/commit/e94343da1c2716872b7a776d4e3e067ffe50db2b)) by @bchatard

- *(guides)* Add Pull request data in the changelog - ([a8b095f](https://github.com/adaouat/heraut/commit/a8b095fe71a43652a0759007dec23a656718f370)) by @bchatard

- *(guides)* Add Link tickets - ([5efca73](https://github.com/adaouat/heraut/commit/5efca732917025e85c77e8d581cfa05b1fa47072)) by @bchatard

- *(guides)* Add Check commit messages - ([67e9a09](https://github.com/adaouat/heraut/commit/67e9a090c01ceb542776b7a68b3155f967a19435)) by @bchatard

- *(guides)* Add Let an AI agent drive heraut - ([d9a4da1](https://github.com/adaouat/heraut/commit/d9a4da16b8448f1bb106a93a51eaada2a62526e6)) by @bchatard

- *(guides)* Point Release notes for an app store at the user reference - ([d74ef5a](https://github.com/adaouat/heraut/commit/d74ef5a3ecd6c87989844b748ee73c55827ebe4c)) by @bchatard

- *(guides)* Point Maintenance branches at the user reference - ([b084ac1](https://github.com/adaouat/heraut/commit/b084ac14b13992d3ca7fe5efe5fae0fc6cfd4d48)) by @bchatard

- *(guides)* Retitle Recover from a failed release - ([43ade13](https://github.com/adaouat/heraut/commit/43ade1329575ca73bfb596d85f461f2eb8a90a7f)) by @bchatard

- *(guides)* Retitle Mobile apps: build numbers in tags - ([abfdd14](https://github.com/adaouat/heraut/commit/abfdd14193350934ccad90c94034a65e1a49afc0)) by @bchatard

- *(guides)* Rewrite the hooks guide as Run your own steps - ([3117b98](https://github.com/adaouat/heraut/commit/3117b98e603936f847bdd574c2e483c0bf52b3ad)) by @bchatard

- *(guides)* Rewrite the templates guide for users, refresh the index - ([ac13b67](https://github.com/adaouat/heraut/commit/ac13b67179e6c0ef73376df2b38860276417693c)) by @bchatard

- *(guides)* Add the guide for adopting heraut on a project - ([421d718](https://github.com/adaouat/heraut/commit/421d718815d24b298dfe290922ce67d998ff2539)) by @bchatard

- *(guides)* Add troubleshooting and FAQ, and a Windows install - ([f62ec08](https://github.com/adaouat/heraut/commit/f62ec083c7b3930c8c23bbf39b80ea9cc394d407)) by @bchatard

- *(readme)* Make the README the user front door, complete T454 - ([f3c0b0d](https://github.com/adaouat/heraut/commit/f3c0b0def9fb78839c807d8d6cdcf203eaf66479)) by @bchatard

- *(reference)* List every environment variable heraut reads - ([4489439](https://github.com/adaouat/heraut/commit/448943960c1aef271371ca062e28ff242f75f7a2)) by @bchatard

- *(reference)* Explain every exit code and what to do about it - ([8c213de](https://github.com/adaouat/heraut/commit/8c213dede5cc689f4d18cec32780f037675499fb)) by @bchatard

- *(reference)* Generate the commands reference from --help - ([276a5ae](https://github.com/adaouat/heraut/commit/276a5ae4beaa45bbe9bff03104c25e14d521d917)) by @bchatard

- *(reference)* Generate the configuration reference from schema.json - ([2c3d940](https://github.com/adaouat/heraut/commit/2c3d940bc7f5b8ab5cc0fe8fd285dd5e2d49c446)) by @bchatard

- *(reference)* Show each key's default and whether it is required - ([e3cb22e](https://github.com/adaouat/heraut/commit/e3cb22eabff3336039e66b44d4a6a1fc48f004b8)) by @bchatard

- *(roadmap)* Plan Phase 88, enrichment forge check and docs - ([a21ad1e](https://github.com/adaouat/heraut/commit/a21ad1e88c5254dd84d9117588fcc89c3a616b17)) by @bchatard

- *(roadmap)* Correct the T452 note on what the ADRs record - ([6d64ed4](https://github.com/adaouat/heraut/commit/6d64ed4ac9302db4b2bd77e5d82bbee7bb5bdc2e)) by @bchatard

- *(roadmap)* Plan Phase 89, user documentation - ([78bdce8](https://github.com/adaouat/heraut/commit/78bdce8f6b68dfcb94486d01d832a439203730b2)) by @bchatard

- *(roadmap)* Add Phase 90, CI checkout pitfalls and init defaults - ([ba988cf](https://github.com/adaouat/heraut/commit/ba988cf02aeb768b53518520cec1c7a98c55193a)) by @bchatard

- *(roadmap)* Add Phase 91 and T486, follow-ups from Phase 89b - ([04b2881](https://github.com/adaouat/heraut/commit/04b288120c16c75283906d9ca1e4572cb4628e64)) by @bchatard

- *(roadmap)* Add Phase 92, follow-ups from the Phase 89c guides - ([ae07a8f](https://github.com/adaouat/heraut/commit/ae07a8f68dddfc21776e117fb866b74432ea0fcf)) by @bchatard

- *(roadmap)* Add Phase 93, one New Contributors entry per person - ([912c5e1](https://github.com/adaouat/heraut/commit/912c5e11ba25cfafde042ccf0a1d33f3050b89d9)) by @bchatard

- *(roadmap)* Add the v1.0 readiness roadmap, Phases 94-101 - ([62408d8](https://github.com/adaouat/heraut/commit/62408d821f6d9063b537b07c0a0de0336c667e6a)) by @bchatard

- *(roadmap)* Record the five Phase 95 decisions - ([6fdffc5](https://github.com/adaouat/heraut/commit/6fdffc515e5577dc2b768c0b676a23fce951779c)) by @bchatard

- *(roadmap)* Record the Phase 96 decisions - ([749bdf6](https://github.com/adaouat/heraut/commit/749bdf6f63c6c31951fd9c29cc5afe0c01676e1a)) by @bchatard

- *(roadmap)* Phase 96 done but T520's Docker image check - ([6510a77](https://github.com/adaouat/heraut/commit/6510a7760fa40bd5cabf8a166546988b1c2ac6bb)) by @bchatard

- *(roadmap)* T520 verified with a local image build - ([fd48891](https://github.com/adaouat/heraut/commit/fd488912d8b4b25e83ca0a617bf96efced50b66d)) by @bchatard

- *(roadmap)* Housekeeping before 1.0 - ([0fbcd61](https://github.com/adaouat/heraut/commit/0fbcd61b19176d94741b3e1e0a0cca45eddb2109)) by @bchatard

- *(roadmap)* Record T542 and the Phase 100 approvals - ([d826afe](https://github.com/adaouat/heraut/commit/d826afe473c6bd385ba4ef3396ab962c8e9a330b)) by @bchatard

- *(roadmap)* Record the T552 findings settled so far - ([ed9753e](https://github.com/adaouat/heraut/commit/ed9753e78a3ed8182f75e533563f075747d31eaa)) by @bchatard

- *(roadmap)* Close T552 - ([9f73946](https://github.com/adaouat/heraut/commit/9f73946e25ad2756ead4e4d85966d8cd33e4681a)) by @bchatard

- *(roadmap)* Mark Phase 100 done - ([88be220](https://github.com/adaouat/heraut/commit/88be220a8b30acf4c8185cded0f5afcf3b22c3fa)) by @bchatard

- *(roadmap)* Record the Lane B run after Phase 100 - ([8450449](https://github.com/adaouat/heraut/commit/8450449fd910507331c8b0ad01a41924713f3dad)) by @bchatard

- *(sample)* Rewrite heraut.sample.yml's comments for users - ([e97645f](https://github.com/adaouat/heraut/commit/e97645ffd318d0b25c751ac9f309273b1b3e6067)) by @bchatard

- *(schema)* Describe every .heraut.yml key for the people writing it - ([56d1425](https://github.com/adaouat/heraut/commit/56d14254de11103709f8c45d62124a7149012401)) by @bchatard

- *(skill)* Name the checkout refusals under exit code 3 - ([4750d5b](https://github.com/adaouat/heraut/commit/4750d5beecdf93ff6e0aee1033f868b0fac46290)) by @bchatard

- *(specs)* One forge enriches every target, complete T452 - ([eac1594](https://github.com/adaouat/heraut/commit/eac1594de7a85bfce3fa7bb88a540572afa5cf3a)) by @bchatard

- *(specs)* Drop the first-forge default from Spec 05 enrichment - ([481034a](https://github.com/adaouat/heraut/commit/481034aad8fc3fdefdabac158f7a25ccb255165d)) by @bchatard

- *(specs)* Make the specs say what the code does - ([3012056](https://github.com/adaouat/heraut/commit/3012056082eb8992ac9faebeacbcd04e749bae53)) by @bchatard

- Make docs/README.md the user docs home, complete T455 - ([2762eda](https://github.com/adaouat/heraut/commit/2762eda9a2374295e667113c9b8a11d0c8cd2bc0)) by @bchatard

- Add Your first release, complete T456 - ([c3d0052](https://github.com/adaouat/heraut/commit/c3d0052b855ef5197019867674ad4272f55e17af)) by @bchatard

- Keep user docs current and check every documentation link - ([86dcca6](https://github.com/adaouat/heraut/commit/86dcca6dce60d5a7ff4922c115b74e20d58612bc)) by @bchatard

- Quote the output heraut prints today - ([cfd3a4e](https://github.com/adaouat/heraut/commit/cfd3a4efe6a73104294f1e26122f42b665cd0cfd)) by @bchatard

- Say when commit links appear in the changelog - ([d0a0b49](https://github.com/adaouat/heraut/commit/d0a0b49bbf1d3fe50e219abb8013ca4e88f670be)) by @bchatard

- Fix the facts the review found wrong in the user pages - ([ea286f4](https://github.com/adaouat/heraut/commit/ea286f41c0afa87b79f712db4a758a746d984f9f)) by @bchatard

- Rewrite contributor jargon in user pages and help text - ([8420ab0](https://github.com/adaouat/heraut/commit/8420ab069c34176fb17c2fbd51120c6f3b3c568b)) by @bchatard

- Bring CLAUDE.md, the rules and the task indexes up to date - ([c5fcb91](https://github.com/adaouat/heraut/commit/c5fcb91e6893e4f4d276a01b460a6532f3081c2f)) by @bchatard

- Add a package comment to every package but the GitLab driver - ([3fae393](https://github.com/adaouat/heraut/commit/3fae39378fc252538e4752db8d4424811f7d8241)) by @bchatard


### 🧪 Testing

- *(app)* Assert what the pipeline builders wire - ([3beb543](https://github.com/adaouat/heraut/commit/3beb5435543761bc3457f59b439235ab7be35088)) by @bchatard

- *(cmd)* Run three release/version tests in a throwaway repository - ([448da58](https://github.com/adaouat/heraut/commit/448da58ac100915fe6a9589f50b85e350ff14ce3)) by @bchatard

- *(cmd)* Expect no data in a failed writeJSON envelope - ([f444ede](https://github.com/adaouat/heraut/commit/f444ede18609041b76645313bd063c3ba90e57c2)) by @bchatard

- *(e2e)* Push the tag to GitHub before B6 publishes there - ([737907f](https://github.com/adaouat/heraut/commit/737907fc6d35b5b249eb044191e133656feadd9f)) by @bchatard

- *(e2e)* Release under every strategy against the fake forge - ([9d5c7ad](https://github.com/adaouat/heraut/commit/9d5c7ad2c52bf611e9862a8973ea7542e36e75d8)) by @bchatard

- *(e2e)* Expect the bare version in a literal-prefix per-env heading - ([8798721](https://github.com/adaouat/heraut/commit/8798721699c80ea6cd7bd4926e38031334603806)) by @bchatard

- *(pipeline)* Cover failures after the tag push - ([76f3c8a](https://github.com/adaouat/heraut/commit/76f3c8acf7791bf039ce61c0d153e8717157ab8d)) by @bchatard

- Cover the nothing-to-render and no-releasable guards - ([38338c8](https://github.com/adaouat/heraut/commit/38338c8f35e3fdef4a2ef1a47decdd65979cd090)) by @bchatard

- Keep the developer's environment out of the tests - ([fb0b6dc](https://github.com/adaouat/heraut/commit/fb0b6dc3166adfa4c8f22f40ebdb780b8517d21c)) by @bchatard

- Pin the notes git calls, atomic-write cleanup and sprint output - ([10ba2e7](https://github.com/adaouat/heraut/commit/10ba2e7b88825fba3219c8a447fe629fab4db6e9)) by @bchatard

- Cover the wizards' decisions and whatsnew's offline fallback - ([01262b4](https://github.com/adaouat/heraut/commit/01262b4c1cffb790d80fe8849ae7acf545a96b93)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(docker)* Trust the bind-mounted repository in the image - ([95dd491](https://github.com/adaouat/heraut/commit/95dd491cc867fe433f4e103699c634d9f704105a)) by @bchatard

- Bump forge shared workflows and actions to v0.20.0 - ([0c99029](https://github.com/adaouat/heraut/commit/0c99029cab3250582ab840eebd3d9a1fff457067)) by @bchatard

- Give CI a read-only token and build releases with -trimpath - ([9e45936](https://github.com/adaouat/heraut/commit/9e45936cb90fa0ad4850a6a2b36f048611d98232)) by @bchatard

- Build the Docker image from the release tag - ([9d33094](https://github.com/adaouat/heraut/commit/9d33094d1d9ae1242f696032d94b5bbbec1cc4e2)) by @bchatard


### ◀️ Revert

- Check that the GitHub token may push before tagging - ([2a73f5f](https://github.com/adaouat/heraut/commit/2a73f5f35fae82335784e45eac712791ad5bab43)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.20.0 - ([ecd4bbe](https://github.com/adaouat/heraut/commit/ecd4bbebf814b43552d09e015ba2659b5a22537c)) by @bchatard

- Bump golang.org/x/net to v0.62.0 for two html CVEs - ([e18fe26](https://github.com/adaouat/heraut/commit/e18fe262abf43f35282fb5a642f0c6710e7722c2)) by @bchatard

<!-- heraut-release: v0.84.0 -->
## [0.84.0](https://github.com/adaouat/heraut/compare/v0.83.0..v0.84.0) - 2026-11-04

### 🚀 Features

- *(config)* Add git.push_options, overridable per environment - ([bd02cd4](https://github.com/adaouat/heraut/commit/bd02cd44f75aa4885b294ca4c471b1258bf0ef7f)) by @bchatard

- *(pipeline)* Pass git.push_options to the release pushes - ([d8ec61d](https://github.com/adaouat/heraut/commit/d8ec61d5e83911e43385e0eb1666be93dfbb6115)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0079 push options, plan Phase 86 - ([383e9a7](https://github.com/adaouat/heraut/commit/383e9a78764d48f67b4b9b5ed810603593ccc00a)) by @bchatard

- *(roadmap)* Add T450, GitHub workflow skip for the release commit - ([ffb7bc4](https://github.com/adaouat/heraut/commit/ffb7bc48b5bc5f941660060a84d0c20850cd96c1)) by @bchatard

- *(roadmap)* Move T450 to Phase 87, close Phase 86 - ([25ea568](https://github.com/adaouat/heraut/commit/25ea568387142ea918fda80914b6713c38aa3a09)) by @bchatard

- Describe git.push_options, complete T448 - ([661b2b6](https://github.com/adaouat/heraut/commit/661b2b687ec8035352ce99ae6c84ee6d8714ee17)) by @bchatard

- Record push option results per forge, complete T449 - ([62f7b68](https://github.com/adaouat/heraut/commit/62f7b68ade6f2fd640cb74e6d591071063635296)) by @bchatard

- Skip only the release commit's GitHub workflow, complete T450 - ([762ec21](https://github.com/adaouat/heraut/commit/762ec217fded7637b3621c013ac886c2a089e4c5)) by @bchatard


### 🧪 Testing

- *(e2e)* Push options reach the remote, push by push - ([ebbdc70](https://github.com/adaouat/heraut/commit/ebbdc70aa79ff4062f6d4cb45ab56419f8a94224)) by @bchatard

<!-- heraut-release: v0.83.0 -->
## [0.83.0](https://github.com/adaouat/heraut/compare/v0.82.1..v0.83.0) - 2026-11-02

### 🚀 Features

- *(forge)* Stop pull-request lookups on Ctrl-C - ([179a452](https://github.com/adaouat/heraut/commit/179a45214473dd24163ff3ef024026c9fb5a6c32)) by @bchatard

- *(pipeline)* Refuse a major bump that confirm_major gates - ([45929d3](https://github.com/adaouat/heraut/commit/45929d30c3fce6e7bd49606ac968fce687b1c6f6)) by @bchatard

- *(platforms)* Stop the preflight checks on Ctrl-C, bound GitLab - ([55d64e4](https://github.com/adaouat/heraut/commit/55d64e4ed5b17a4377add33cd85de239d709e033)) by @bchatard

- *(versioning/semver)* Mark a major bump that confirm_major gates - ([3780571](https://github.com/adaouat/heraut/commit/37805715067c1e5879692e0b2ef41ceb55aececa)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Report an interrupted lookup as an interrupt - ([433b8ef](https://github.com/adaouat/heraut/commit/433b8efc26d4af09e173837bb5a54577c128ba8e)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0078 confirm major bumps, plan Phase 85 - ([f07be82](https://github.com/adaouat/heraut/commit/f07be826b6c8b72b8f2c0a2bab9cbb398872c474)) by @bchatard

- *(forge/azure)* Describe the identity shape the query URL relies on - ([12eec4d](https://github.com/adaouat/heraut/commit/12eec4ddc427780e79a1b855f7583b5f9066661a)) by @bchatard

- *(roadmap)* Mark Phase 85 in progress - ([c3e76f3](https://github.com/adaouat/heraut/commit/c3e76f357f241ab10a285f7552ea55dc2c19dfac)) by @bchatard

- Record the missing Azure DevOps e2e sandbox in ideas - ([fb4f746](https://github.com/adaouat/heraut/commit/fb4f74608cedcebc9638ab0b4fdb6927564769e9)) by @bchatard

- Describe Ctrl-C during checks and lookups, complete T440 - ([2aeb4eb](https://github.com/adaouat/heraut/commit/2aeb4eb0632fe0cc2162ddb0752d208e43fea602)) by @bchatard

- Describe confirm_major, complete T446 and Phase 85 - ([805d8b4](https://github.com/adaouat/heraut/commit/805d8b45ff00a74e9c83196a626d7a8446ab8aea)) by @bchatard


### 🧪 Testing

- *(e2e)* Ctrl-C during the token check and the pull-request lookups - ([a21fa74](https://github.com/adaouat/heraut/commit/a21fa744575d3365e13e749d5b75b5a4f528bf9f)) by @bchatard

<!-- heraut-release: v0.82.1 -->
## [0.82.1](https://github.com/adaouat/heraut/compare/v0.82.0..v0.82.1) - 2026-11-01

### 🐛 Bug Fixes

- *(forge)* Detect Azure DevOps from every clone URL it shows - ([ec294b5](https://github.com/adaouat/heraut/commit/ec294b5ace88401becc63782ea16b47d769fdf6a)) by @bchatard

- *(forge)* Name the Azure organization once when CI fills a field - ([f189f07](https://github.com/adaouat/heraut/commit/f189f07ffe5b86ce815f880786a49ce07a7fcb2e)) by @bchatard

- *(forge/azure)* Count "approved with suggestions" as an approval - ([ffb72fe](https://github.com/adaouat/heraut/commit/ffb72fe6054dacb7577f22a51b927328edaf61c8)) by @bchatard

- *(platforms)* Refuse an asset whose file type changed after the check - ([f0cc20a](https://github.com/adaouat/heraut/commit/f0cc20af4f6e75e2fb3eb7847de87c5f7cf1cf5c)) by @bchatard


### 📚 Documentation

- *(adr)* Note the file-type check next to SameFile in ADR-0077 - ([138b5cb](https://github.com/adaouat/heraut/commit/138b5cb0df74262813059391e9e24213f0e5c8a9)) by @bchatard

- *(roadmap)* Add Phase 84, Azure DevOps enrichment fixes (T441–T443) - ([64e3ae9](https://github.com/adaouat/heraut/commit/64e3ae998b4498679864f362898fbbd6aa7a4d13)) by @bchatard

- Catch up the specs and coding rule with the ctx publish contract - ([acafe66](https://github.com/adaouat/heraut/commit/acafe6613e932b55f8ab27aedd8c5512a2d68384)) by @bchatard

- Move shipped ideas out of ideas.md - ([3ba1b79](https://github.com/adaouat/heraut/commit/3ba1b79d5225a6c0472c31622b82462d3434d7bf)) by @bchatard

- List the Azure origin forms and complete T441 - ([b376ad3](https://github.com/adaouat/heraut/commit/b376ad3b4df632d6d67604cd716ee7231d104689)) by @bchatard

- Fix the rendering.trailers anchor in Spec 05 and a guide - ([be35013](https://github.com/adaouat/heraut/commit/be350130d9d41cae1a38fa764dab1e7b840822c3)) by @bchatard

- Describe the Azure CI split and complete T444 - ([20ed79d](https://github.com/adaouat/heraut/commit/20ed79dd17e768b51a3bcfd59398ed1d89192f30)) by @bchatard


### ⚡ Performance

- *(forge/azure)* Split the pull-request query into chunks of 100 - ([47d7fe3](https://github.com/adaouat/heraut/commit/47d7fe36d8e07caae572f43f16e849e8d2d31f3d)) by @bchatard

<!-- heraut-release: v0.82.0 -->
## [0.82.0](https://github.com/adaouat/heraut/compare/v0.81.0..v0.82.0) - 2026-10-28

### 🚀 Features

- *(app)* Stop probing gh in check runtime - ([4ff0b48](https://github.com/adaouat/heraut/commit/4ff0b48a223dbeecafeca1bfc25d7d16ffbdefab)) by @bchatard

- *(cmd)* [**breaking**] Refuse to replace an existing notes --output file - ([21cf83f](https://github.com/adaouat/heraut/commit/21cf83fdd3a179ee4fc3d32da10802083356b4b6)) by @bchatard

- *(config)* Derive the GitHub API root from base_url - ([75594b9](https://github.com/adaouat/heraut/commit/75594b9cb732e8bbdf5c21ac392ebeccda35c594)) by @bchatard

- *(forge)* Derive the GitHub API root as publishing does - ([9a5b7df](https://github.com/adaouat/heraut/commit/9a5b7dfa64069ad1d439e823d9099712056e8a10)) by @bchatard

- *(pipeline)* Stop publishing on Ctrl-C and bound GitHub requests - ([2b88be3](https://github.com/adaouat/heraut/commit/2b88be3f61cddc3de27e624f92c0e8a580d0b515)) by @bchatard

- *(platforms)* Open release assets once, inside the repository root - ([e9d50a0](https://github.com/adaouat/heraut/commit/e9d50a0c5a55930cc6ddd6a61390d3dab2789347)) by @bchatard

- *(platforms/github)* Add a go-github publish client - ([3a1d82a](https://github.com/adaouat/heraut/commit/3a1d82a81d9023230f1d20053d7bd6598353b2c4)) by @bchatard

- *(platforms/github)* Publish through the in-process client - ([541c7b6](https://github.com/adaouat/heraut/commit/541c7b6790a7b85d96ef88c195b9deba5f11658d)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Wrap the notes --output refusal and require --output - ([0530063](https://github.com/adaouat/heraut/commit/0530063b86f7a9167276fb11700b4779259b01ce)) by @bchatard

- *(generators/native)* Remove temp files an interrupted write left - ([edc48ba](https://github.com/adaouat/heraut/commit/edc48ba6df3063da39c39610e7cb330506b12419)) by @bchatard

- *(platforms)* Refuse non-regular assets and never block on a FIFO - ([94f81f2](https://github.com/adaouat/heraut/commit/94f81f2b28919171477baeede601c790fe5c59ac)) by @bchatard

- *(platforms)* Refuse duplicate and non-regular assets before commit - ([adddf4f](https://github.com/adaouat/heraut/commit/adddf4f2e787e71278d5b75d513ea4a47ffaf505)) by @bchatard

- *(platforms/github)* Refuse assets GitHub would publish as one - ([0b03773](https://github.com/adaouat/heraut/commit/0b03773d7e409e29fe4ba84a34205fa5387af271)) by @bchatard

- *(platforms/gitlab)* Upload assets from the files opened once - ([a01fe4b](https://github.com/adaouat/heraut/commit/a01fe4b84d67d28d5eb41f78f749cb8342069c7d)) by @bchatard

- *(scaffold)* Keep the default GitHub token chain in heraut init - ([1d6c4ae](https://github.com/adaouat/heraut/commit/1d6c4ae561cbe17fd92f1af74309487000be74a4)) by @bchatard


### 🚜 Refactor

- *(config)* Export SameOrigin - ([32ad21d](https://github.com/adaouat/heraut/commit/32ad21d4a293759763b83b0e2ef1d773a3da75b9)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0077 GitHub publish transport without gh - ([b0821b4](https://github.com/adaouat/heraut/commit/b0821b4f183b11ed509723179e81f0565a6dcdf1)) by @bchatard

- *(adr)* Accept 0077 with go-github as the GitHub transport - ([df519dc](https://github.com/adaouat/heraut/commit/df519dc1af8f6e405898c35e7d103deda66485bf)) by @bchatard

- *(adr)* Record the GITHUB_API_URL rules approved in T424 - ([ee82f5b](https://github.com/adaouat/heraut/commit/ee82f5bf04b05aef1b5330b3950c508492c582d8)) by @bchatard

- *(roadmap)* Plan the GitHub client epic as Phase 80 - ([15a270b](https://github.com/adaouat/heraut/commit/15a270b3744814eb795dce63db1d562e1d4357b9)) by @bchatard

- *(roadmap)* Complete T423, the GitHub transport gate - ([65fc633](https://github.com/adaouat/heraut/commit/65fc633c52c23319d8b23b992caaa0a613f78e64)) by @bchatard

- *(roadmap)* Add T432, refuse late asset errors in the preflight - ([70d5e2f](https://github.com/adaouat/heraut/commit/70d5e2f882563ccb70d94a6de543c95a28bff040)) by @bchatard

- *(roadmap)* Complete T432 and close Phase 80 - ([d57704c](https://github.com/adaouat/heraut/commit/d57704c4256f7f0951a37a9ac9ee67b464467e05)) by @bchatard

- *(roadmap)* Add T433 to drop Lane A's fake-binary helper - ([f95c902](https://github.com/adaouat/heraut/commit/f95c902b9129f288554e582433c5f7cd36dbb289)) by @bchatard

- *(roadmap)* Complete T433 - ([9770040](https://github.com/adaouat/heraut/commit/9770040b5b44220527a6f5b930c0b55668ed9fdd)) by @bchatard

- *(roadmap)* Schedule the last open security findings - ([2db4fb2](https://github.com/adaouat/heraut/commit/2db4fb28bcbdc18481c32651eef305f0b3347d0c)) by @bchatard

- *(roadmap)* Fix stale epic statuses - ([cfa9459](https://github.com/adaouat/heraut/commit/cfa9459b0b245e9012915c6ffd1767fc026ca111)) by @bchatard

- *(roadmap)* Add Phase 83 for the code review follow-ups - ([eb64df3](https://github.com/adaouat/heraut/commit/eb64df34e906e114728768ef29344add8cda0767)) by @bchatard

- *(roadmap)* Complete T437 - ([d5a865d](https://github.com/adaouat/heraut/commit/d5a865d679bbc4c437617c5b7e166940834d0c99)) by @bchatard

- Describe the in-process GitHub driver - ([5506e4a](https://github.com/adaouat/heraut/commit/5506e4aea87f106a1d39f7d884af833b1bb490bb)) by @bchatard

- Drop gh as a runtime tool - ([d5e247c](https://github.com/adaouat/heraut/commit/d5e247c0079b52f5b356dd2a4e905fdbb3cd467d)) by @bchatard

- Record Lane B on GitHub with the in-process driver - ([ca05be5](https://github.com/adaouat/heraut/commit/ca05be5c0873ec88b7e2834201c238977f95dbf3)) by @bchatard

- Describe the shared GitHub API root for enrichment - ([9031f61](https://github.com/adaouat/heraut/commit/9031f61d29028fb79246e1db729fbe1a59df5059)) by @bchatard

- Record T431 and resolve NEW-002 for GitLab - ([5930fe3](https://github.com/adaouat/heraut/commit/5930fe3d44bfa2a50a10d0f789bcb47d1d8e5023)) by @bchatard

- Record T434 and resolve NEW-005 - ([e8e0385](https://github.com/adaouat/heraut/commit/e8e0385c26d660cd74e1485fc157d4d95d574a42)) by @bchatard

- Record T435 and resolve SEC-002 - ([f84416f](https://github.com/adaouat/heraut/commit/f84416f022cf3b9ddd576426ebfdd0944d66681c)) by @bchatard

- Leave token_env out of the GitHub examples - ([155d50e](https://github.com/adaouat/heraut/commit/155d50e756889cd22ac9a0ddb6647194af175c79)) by @bchatard

- Record GitHub's asset renaming and complete T438 - ([5d5c28c](https://github.com/adaouat/heraut/commit/5d5c28cb16c4408c3ed45f0234a73cbd96cd02ab)) by @bchatard

- Describe Ctrl-C during publishing and complete T439 - ([be8acdf](https://github.com/adaouat/heraut/commit/be8acdfa8bddc6c5344c2a95c95cecac237051d6)) by @bchatard


### 🧪 Testing

- *(e2e)* Drop the fake-binary helper from the Lane A harness - ([f957429](https://github.com/adaouat/heraut/commit/f957429a09bdeb1e80de9cd2462f6b57b4ac1ed6)) by @bchatard

- *(e2e/harness)* Add a loopback GitHub stand-in - ([f1b0fb6](https://github.com/adaouat/heraut/commit/f1b0fb66bec701f826ae9ffcaf6e3c4f7eff2e40)) by @bchatard

- *(platforms)* Check earlier assets are closed when a later one fails - ([24ac6de](https://github.com/adaouat/heraut/commit/24ac6dea47db5623c30f183f5c800194ab514c52)) by @bchatard

- *(platforms/github)* Pin the documented loopback contract test - ([4e3286c](https://github.com/adaouat/heraut/commit/4e3286cdcd7e3538d0f4e2871db6d0765ee7a040)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Drop gh from the Docker image - ([b0a85af](https://github.com/adaouat/heraut/commit/b0a85af592bd784769b4a097e3f660df8fed2060)) by @bchatard

<!-- heraut-release: v0.81.0 -->
## [0.81.0](https://github.com/adaouat/heraut/compare/v0.80.0..v0.81.0) - 2026-10-24

### 🚀 Features

- *(generators/native)* File security commits by type, not by body - ([baa0ddb](https://github.com/adaouat/heraut/commit/baa0ddb29692115734c4ae0de9c759e8370466c4)) by @bchatard

- *(versioning/semver)* Warn when a release has an empty changelog - ([4e6b35e](https://github.com/adaouat/heraut/commit/4e6b35ea850442050c0d77f0b0893e9bccd86886)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Probe for an existing tag on every --set-version run - ([0cc3676](https://github.com/adaouat/heraut/commit/0cc3676171e9e86616119a76a10825acbd2d2726)) by @bchatard

- *(app)* Restrict build IDs and --env, which reach tags and hooks - ([d27a332](https://github.com/adaouat/heraut/commit/d27a332d45391ff2f4085c5b3c17142e6d66a735)) by @bchatard

- *(app)* Require a canonical CalVer --set-version - ([7bc1bab](https://github.com/adaouat/heraut/commit/7bc1bab4f5bddc547eac758d48775b888340abde)) by @bchatard

- *(cmd)* Stop ignoring flag-read errors in the command constructors - ([28134f4](https://github.com/adaouat/heraut/commit/28134f4ecf0a72ae234323af31568cb478c69692)) by @bchatard

- *(config)* Refuse plain http for hosts that receive a forge token - ([1868679](https://github.com/adaouat/heraut/commit/1868679cff8b7387d8a6d014662a75eb2c48e2e1)) by @bchatard

- *(config)* Validate environments in name order - ([64ebf6b](https://github.com/adaouat/heraut/commit/64ebf6b0980775eda129119ba757e0ac93570209)) by @bchatard

- *(config)* Keep sprint bump inside the versioning block - ([c36d226](https://github.com/adaouat/heraut/commit/c36d2263c6f0cabeb867ea2b43b6ae290a9e5dc1)) by @bchatard

- *(config)* Reject hook stage when no changelog commit can happen - ([5b8b1b4](https://github.com/adaouat/heraut/commit/5b8b1b4831b649d16fd2a78e396b7bd3c97f2de9)) by @bchatard

- *(forge)* Github and azure clients drop the token on a downgrade - ([c8d76a7](https://github.com/adaouat/heraut/commit/c8d76a70d684c612422056114b7c3f6abccb739b)) by @bchatard

- *(forge/gitlab)* Keep the token off cross-host redirects - ([f826273](https://github.com/adaouat/heraut/commit/f826273ce1e40458a87e0cb2675014b7568766b1)) by @bchatard

- *(generators/native)* Write the changelog atomically - ([d42b755](https://github.com/adaouat/heraut/commit/d42b755a2d94ff6ad25e04237f8db7558e7afec3)) by @bchatard

- *(generators/native)* A rewritten changelog keeps its file mode - ([150d8da](https://github.com/adaouat/heraut/commit/150d8da54e706f5e31aef5f37d84a2bf3d20a8dc)) by @bchatard

- *(pipeline)* Check release assets before anything is pushed - ([905ad40](https://github.com/adaouat/heraut/commit/905ad40f2d4573625d7002bfdc6fdd9344d992d1)) by @bchatard

- *(platforms)* Refuse release assets that resolve outside the repo - ([5651dd1](https://github.com/adaouat/heraut/commit/5651dd101889446102dd67154bfaf1b0f0fd7d9f)) by @bchatard

- *(platforms)* Refuse an asset pattern that matches no file - ([b4b8cb0](https://github.com/adaouat/heraut/commit/b4b8cb0372f6d474718979c24505fcd0f161c7c4)) by @bchatard

- *(platforms/github)* Refuse an asset path containing '#' - ([45ddc9a](https://github.com/adaouat/heraut/commit/45ddc9adf2e99e07f333285711eba85a80fef09f)) by @bchatard

- *(platforms/gitlab)* Keep the token off cross-host redirects - ([ba4b684](https://github.com/adaouat/heraut/commit/ba4b6843367c177373c4a6190f515fca80586e01)) by @bchatard

- *(versioning/calver)* Base the next version on the highest parsed tag - ([4026853](https://github.com/adaouat/heraut/commit/4026853b420b9bc777b8cff1acede730fdc2d9c1)) by @bchatard

- *(versioning/calver)* Derive calendar fields from the UTC instant - ([24dc222](https://github.com/adaouat/heraut/commit/24dc222ae2c1bd206f0f573547588e61824d62d4)) by @bchatard

- *(versioning/perenv)* Report only a destination tag that is a version - ([b28ce7b](https://github.com/adaouat/heraut/commit/b28ce7bee82bd84092f9a3461e2fb31ee6abca13)) by @bchatard

- *(versioning/perenv)* Order calver-per-env tags by calendar value - ([b62ed9f](https://github.com/adaouat/heraut/commit/b62ed9f7f324a9ef790c9babd0017b2cdf582b8e)) by @bchatard

- *(versioning/semver)* Reject leading zeros and signs in versions - ([f03c911](https://github.com/adaouat/heraut/commit/f03c911cbe89fdde212577a1e8007f17441b8a6f)) by @bchatard

- *(versioning/tagfmt)* --set-version accepts only [0-9A-Za-z._+/-] - ([04767e7](https://github.com/adaouat/heraut/commit/04767e7e264c2c0a4e65f76b7019f897f8cca960)) by @bchatard


### 🚜 Refactor

- *(app)* Move branch rules and the origin lookup to their owners - ([2c52d2e](https://github.com/adaouat/heraut/commit/2c52d2ef4605208c0f00890d3ada240dd512d8e6)) by @bchatard

- *(config)* Split the validator by concern - ([4cd30e9](https://github.com/adaouat/heraut/commit/4cd30e9601ac1ea2207523e7b94195cdb870f25f)) by @bchatard

- *(config)* Define the forge host URLs once - ([d21013e](https://github.com/adaouat/heraut/commit/d21013e679ca8d2703f8eea387f393637275edae)) by @bchatard

- *(config)* Define the CI and token env var names once - ([77fe08e](https://github.com/adaouat/heraut/commit/77fe08e400d228c170bfbdc4735526bb9fa0f351)) by @bchatard

- *(forge)* Use the shared CI and token env var names - ([d9f581f](https://github.com/adaouat/heraut/commit/d9f581feaa7949c026733967a7258ccf297f7517)) by @bchatard

- *(pipeline)* Describe each release step once - ([1ad6f7b](https://github.com/adaouat/heraut/commit/1ad6f7bc4f4dc227e61451483d2c9f6f488d4ccf)) by @bchatard

- *(pipeline)* Drive heraut changelog from the same step list - ([db67dfd](https://github.com/adaouat/heraut/commit/db67dfdedb3851447659495927c39d220c03828d)) by @bchatard

- *(pipeline)* Use the shared CI env var names - ([f52c377](https://github.com/adaouat/heraut/commit/f52c3778d606e1e6d3225437dae4597fc5cf046c)) by @bchatard

- *(platforms)* Use the shared CI and token env var names - ([0373b37](https://github.com/adaouat/heraut/commit/0373b37d66414f8d0a0fd1a68b119c0c76cf8147)) by @bchatard

- *(scaffold)* Separate the wizard's decisions from its forms - ([124727a](https://github.com/adaouat/heraut/commit/124727a8802314bac3da6c84a6f27bb9fb893d5f)) by @bchatard

- *(scaffold)* Read the git origin through forge.GitOriginURL - ([03f60b7](https://github.com/adaouat/heraut/commit/03f60b7eb7fbbd08c076da4164484bf18905366e)) by @bchatard

- *(scaffold)* Split the platform wizard into steps - ([a40ae7b](https://github.com/adaouat/heraut/commit/a40ae7babfbdf6d2f4165097b834f86fecd74873)) by @bchatard

- Use the shared env var names in branch rules, scaffold, init - ([72b791f](https://github.com/adaouat/heraut/commit/72b791f6d94b87da3cc9d5c35e6201ec9d05f43e)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0075 security as a built-in commit type - ([04edac5](https://github.com/adaouat/heraut/commit/04edac56059894f935b7cfede5025ff0d75d5628)) by @bchatard

- *(adr)* Extend 0074 to --set-version under CalVer - ([32bd927](https://github.com/adaouat/heraut/commit/32bd9270e12f6c20880f980566cf8e36a128219a)) by @bchatard

- *(adr)* Extend 0061 to stage with no changelog commit - ([90452b0](https://github.com/adaouat/heraut/commit/90452b0eb02cc2cd625ad9082ae1a5d507093351)) by @bchatard

- *(adr)* Add 0076 a release asset pattern must match a file - ([ce25921](https://github.com/adaouat/heraut/commit/ce25921ca6d92f8b965bacde2bf9fa0b0ebb3c0c)) by @bchatard

- *(adr)* 0074 addendum, --set-version character allowlist - ([9b737ca](https://github.com/adaouat/heraut/commit/9b737caf22f1fa5eebbd7525a1767df7abca2137)) by @bchatard

- *(audit)* Keep the modernization findings and decisions - ([4088628](https://github.com/adaouat/heraut/commit/4088628016c591f97a1153da394098665cafb1e2)) by @bchatard

- *(guides)* Add a failure-recovery guide for a part-way release - ([b66c782](https://github.com/adaouat/heraut/commit/b66c78249263a88fe42463bf464246484432d9c8)) by @bchatard

- *(hooks)* State the unquoted-variable contract and the trust boundary - ([0db53b1](https://github.com/adaouat/heraut/commit/0db53b1b549b1b5387cba816883dc546dc61ad7d)) by @bchatard

- *(roadmap)* Add the hardening and refactor epic (Phases 70-73) - ([ee5633f](https://github.com/adaouat/heraut/commit/ee5633f0b2065aadd010a178db3182f8016ece78)) by @bchatard

- *(roadmap)* Draft hardening-2 from the rule review (T402-T409) - ([6d13770](https://github.com/adaouat/heraut/commit/6d1377060c0c2ab534839e1a9e066813ca37f156)) by @bchatard

- *(roadmap)* Draft hardening-3 for the brief follow-ups (T410-T412) - ([537f07f](https://github.com/adaouat/heraut/commit/537f07fd16efcc3e1326f3bd0ea91c2be878911a)) by @bchatard

- *(roadmap)* Draft hardening-4 for e2e coverage (T413-T418) - ([dd22524](https://github.com/adaouat/heraut/commit/dd22524ce6e3721275db656f596d01540b5b0d72)) by @bchatard

- *(roadmap)* Draft hardening-5 for the security follow-ups (T419-T420) - ([556b896](https://github.com/adaouat/heraut/commit/556b8966a244501b55e6d1db499e89122412ea58)) by @bchatard

- *(roadmap)* Draft hardening-6 for NEW-003 and NEW-004 (T421-T422) - ([592460f](https://github.com/adaouat/heraut/commit/592460f3cba62338feeb34020068a9931aebeea9)) by @bchatard

- *(roadmap)* T418 ran green on both forge sandboxes - ([26553d7](https://github.com/adaouat/heraut/commit/26553d74a215716e3ef3af5f969e1990bee89a63)) by @bchatard

- *(roadmap)* Note the e2e coverage of the pre_release skip - ([6744a43](https://github.com/adaouat/heraut/commit/6744a43cdbd280c6aaad3364c7185e2144f889df)) by @bchatard

- *(rules)* Document the remote and the real layer imports - ([f98af21](https://github.com/adaouat/heraut/commit/f98af210b3ea279e6bfd41c4129eefa9b3bca459)) by @bchatard

- *(specs)* State the CalVer UTC and highest-tag rules - ([8e285e5](https://github.com/adaouat/heraut/commit/8e285e58a88a38a2adc062a84db4a11536a24b26)) by @bchatard


### 🧪 Testing

- *(cmd)* Shell syntax in --set-version gets the allowlist message - ([c626ece](https://github.com/adaouat/heraut/commit/c626eced6b716eee3f4ac9aedd31c58132cf6006)) by @bchatard

- *(e2e)* A CalVer --set-version must be canonical - ([df3ff8c](https://github.com/adaouat/heraut/commit/df3ff8cb76f5f8aa30819646d0e8b5eeb9236bee)) by @bchatard

- *(e2e)* Command-line build IDs and --env are restricted - ([66e6013](https://github.com/adaouat/heraut/commit/66e6013b38747318683a459a6fbfc2ad1bfd4dd8)) by @bchatard

- *(e2e)* The built-in security commit type - ([b268fb0](https://github.com/adaouat/heraut/commit/b268fb0a86e56862d388a15b080681f7762555c8)) by @bchatard

- *(e2e)* The changelog write is atomic and refused read-only - ([08b2472](https://github.com/adaouat/heraut/commit/08b2472c5bb6a217906a915d140271b2901f4573)) by @bchatard

- *(e2e)* Sprint bump stays inside the versioning block - ([bd309c2](https://github.com/adaouat/heraut/commit/bd309c2598f64efba07c943c2176a3f75443bedb)) by @bchatard

- *(e2e)* The asset gate against the real forges (Lane B) - ([8ac15ba](https://github.com/adaouat/heraut/commit/8ac15bab00ae7e57b5a0d1dac8b7cfc3cf2a77a8)) by @bchatard

- *(pipeline)* The plan, the dry run and a real run list the same steps - ([cb9adc2](https://github.com/adaouat/heraut/commit/cb9adc2676f5878106451c30215275826bf2bd3f)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Bump forge shared workflows and actions to v0.19.6 - ([afad7c3](https://github.com/adaouat/heraut/commit/afad7c3af990ce1cda3389272b887da9d88f35f5)) by @bchatard

- Bump forge shared workflows and actions to v0.19.7 - ([51e58b4](https://github.com/adaouat/heraut/commit/51e58b48fb7cef7b29670802afbd8bdcd9a22aab)) by @bchatard

- Ignore analysis/ now that docs/audit/ holds the results - ([d4e05db](https://github.com/adaouat/heraut/commit/d4e05db637cbc8904421828e61ebe86cc7f2d021)) by @bchatard


### 💼 Other

- *(deps)* Bump Go to 1.27.3 - ([905de72](https://github.com/adaouat/heraut/commit/905de72745aa6198194a911690886388e8df77a6)) by @bchatard

- *(deps)* Bump forge to v0.19.6 - ([1e5f408](https://github.com/adaouat/heraut/commit/1e5f4083394635e9b86df60eb70199449d63e595)) by @bchatard

- *(deps)* Drop goreleaser from mise - ([c63a539](https://github.com/adaouat/heraut/commit/c63a53987a9c89c61245121550e9d306be51eb5a)) by @bchatard

- *(release)* Use cask install_steps hook, bump goreleaser to 2.19.0 - ([ad751ed](https://github.com/adaouat/heraut/commit/ad751ed8576d997a8859367413b97678541b23fd)) by @bchatard

<!-- heraut-release: v0.80.0 -->
## [0.80.0](https://github.com/adaouat/heraut/compare/v0.79.0..v0.80.0) - 2026-10-13

### 🚀 Features

- *(cmd)* Add the --json envelope helper and ADR-0071 - ([26bdd76](https://github.com/adaouat/heraut/commit/26bdd760936926367e7bb95abfbcc1a06faaf80e)) by @bchatard

- *(cmd)* Add --json to version next and version current - ([8ba0e35](https://github.com/adaouat/heraut/commit/8ba0e35a352bdfd59d1251c0bd2318e293d94e51)) by @bchatard

- *(cmd)* Add --json to check and commit verify - ([bffb5c1](https://github.com/adaouat/heraut/commit/bffb5c171fadcba626badd9d50cc2446fdfb563d)) by @bchatard

- *(cmd)* Add release --dry-run --json plan - ([e02a5dc](https://github.com/adaouat/heraut/commit/e02a5dc9c56233f9c10ee1c3a1b4d471889fb825)) by @bchatard

- *(cmd)* Add heraut skill install and print - ([1023891](https://github.com/adaouat/heraut/commit/1023891f25c1f8904f424338affbb3376314b0d7)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Fail fast without a terminal and name the alternative - ([694325d](https://github.com/adaouat/heraut/commit/694325d7446937a3323c052ce175be0942c7ad6d)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add Phase 69 agent-friendly CLI - ([9131de1](https://github.com/adaouat/heraut/commit/9131de153c3fffdecc7c4b912a5d5a3da5295b84)) by @bchatard

<!-- heraut-release: v0.79.0 -->
## [0.79.0](https://github.com/adaouat/heraut/compare/v0.78.0..v0.79.0) - 2026-10-13

### 🚀 Features

- *(app)* Generate release notes for a tag - ([9958bbd](https://github.com/adaouat/heraut/commit/9958bbddef07ab37adb1b0602ea46453e551038d)) by @bchatard

- *(cmd)* Add the notes command - ([82a2aba](https://github.com/adaouat/heraut/commit/82a2abac6a77767a1254228474aeaba3e43f6b5a)) by @bchatard

- *(config)* Add the notes block - ([0e34f0c](https://github.com/adaouat/heraut/commit/0e34f0cabafb109161a6d519a4014cbe9480cede)) by @bchatard

- *(generators/native)* Add the notes mode - ([e2ff74c](https://github.com/adaouat/heraut/commit/e2ff74cd2a76eda1975771cc1a231e13a65e9854)) by @bchatard

- *(generators/native)* Convert markdown to plain text - ([20fc8c8](https://github.com/adaouat/heraut/commit/20fc8c8d4414d79acf9997fb3b86b95b7eadfb21)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Notes review fixes - ([d84d68c](https://github.com/adaouat/heraut/commit/d84d68c04eb39632b4fdc2ee45004a9e89f692ca)) by @bchatard

- *(cmd)* Tighten notes tag checks and text conversion - ([7c15b2d](https://github.com/adaouat/heraut/commit/7c15b2d7d4b2bd87019ef7c19634228f01b0bfe4)) by @bchatard

- Never pass an option-shaped tag to git - ([a1fd0aa](https://github.com/adaouat/heraut/commit/a1fd0aa1ac832e25916c51e76ca4df54285dd16c)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T372 option-shaped refs - ([475fe08](https://github.com/adaouat/heraut/commit/475fe08197ce6ebb7084bd0add858a133b8d4ac2)) by @bchatard

- Design spec for heraut notes - ([fb8c6de](https://github.com/adaouat/heraut/commit/fb8c6de2a99c7260d0d337adc4eb1073c03793cf)) by @bchatard

- Notes default layout and --format text - ([d0e1120](https://github.com/adaouat/heraut/commit/d0e1120d39930fec1bac8c3dac81c8638135c817)) by @bchatard

- Clarify where notes text conversion runs - ([967aa58](https://github.com/adaouat/heraut/commit/967aa58bc87be067a1639a2355eaafd256cacb56)) by @bchatard

- Implementation plan for the notes command - ([14e08a2](https://github.com/adaouat/heraut/commit/14e08a258c72e09dccbe313beb0a1565907f7178)) by @bchatard

- Document the notes command and close T371 - ([c49e310](https://github.com/adaouat/heraut/commit/c49e31025d61619d16df39940b5aedbfdc2debfa)) by @bchatard


### 🧪 Testing

- *(e2e)* Cover notes range bounds and per-env - ([e677870](https://github.com/adaouat/heraut/commit/e677870e39a9d62ec3e7cbbf63782af86df643a1)) by @bchatard

<!-- heraut-release: v0.78.0 -->
## [0.78.0](https://github.com/adaouat/heraut/compare/v0.77.0..v0.78.0) - 2026-10-13

### 🚀 Features

- *(app)* Match version branches in versioning.branches - ([48054ad](https://github.com/adaouat/heraut/commit/48054ad7fff14fb2a7b78e02ded11dfafa2de01f)) by @bchatard

- *(app)* Resolve version branches end to end - ([87a68ba](https://github.com/adaouat/heraut/commit/87a68baf2d03e589a36796b89b4728e877b88d4f)) by @bchatard

- *(config)* Derive a version from a branch name - ([0646a7c](https://github.com/adaouat/heraut/commit/0646a7cceb235be075b583ca76acc20f1c0c21f4)) by @bchatard

- *(versioning/semver)* Resolve a fixed branch version - ([01c98e6](https://github.com/adaouat/heraut/commit/01c98e6a69ce8f3071897198604a4bdc9c68e7db)) by @bchatard


### 🐛 Bug Fixes

- *(versioning/semver)* Version branch review fixes - ([22a5a00](https://github.com/adaouat/heraut/commit/22a5a006155d959d46bcc3c6f4fdb4fceb11d571)) by @bchatard

- *(versioning/semver)* Version branch edge cases - ([616757f](https://github.com/adaouat/heraut/commit/616757f5965845506c81b827f6421fc7bb8e06dc)) by @bchatard

- *(versioning/semver)* Keep would-be versions parallel to warnings - ([5be408d](https://github.com/adaouat/heraut/commit/5be408d6b2bff7d340f92bdd9024bccc966a2527)) by @bchatard


### 📚 Documentation

- *(plans)* Implementation plan for version branches (T348) - ([3fbdad8](https://github.com/adaouat/heraut/commit/3fbdad8c98569f92fbb8b775933e9aa768ddb650)) by @bchatard

- *(roadmap)* Add T369 version branch follow-ups - ([55a3d6c](https://github.com/adaouat/heraut/commit/55a3d6c77ce623f243bdcd00b2052af873df5197)) by @bchatard

- *(specs)* Design for version branches (T348) - ([0a94763](https://github.com/adaouat/heraut/commit/0a9476346400ed2ee25da61382e15f939376c336)) by @bchatard

- Document version branches and close T348 - ([08666ff](https://github.com/adaouat/heraut/commit/08666ff881c6e2e77ba4aa640d467df950ad8750)) by @bchatard


### 🧪 Testing

- *(e2e)* Version branch scenarios on the built binary - ([e112ec4](https://github.com/adaouat/heraut/commit/e112ec4083300dd7cdc3a3245f997adff6f50af9)) by @bchatard

- *(e2e)* Follow the new version branch re-release hint - ([561ef3e](https://github.com/adaouat/heraut/commit/561ef3e16c72ee3f6955a8330d5f400e3df64c9e)) by @bchatard

- *(e2e)* Retry a lane B run after a rejected push - ([8d777dc](https://github.com/adaouat/heraut/commit/8d777dc6eb445e2abce85867c176b7c8f5fca029)) by @bchatard

<!-- heraut-release: v0.77.0 -->
## [0.77.0](https://github.com/adaouat/heraut/compare/v0.76.0..v0.77.0) - 2026-10-12

### 🚀 Features

- *(generators/native)* Bound CalVer changelogs by HEAD's history - ([4a2436f](https://github.com/adaouat/heraut/commit/4a2436f449344541f23b0ecd7630e2d0a45171cd)) by @bchatard

- *(platforms/gitlab)* Add a client-go release client - ([279f40c](https://github.com/adaouat/heraut/commit/279f40c58dcf417bd126c6d182a88e15b00992d3)) by @bchatard

- *(platforms/gitlab)* Add access checks to the release client - ([e45ee59](https://github.com/adaouat/heraut/commit/e45ee594be54f544230a9ae8f497862a54e917c9)) by @bchatard

- *(platforms/gitlab)* Publish over the REST API instead of glab - ([3678835](https://github.com/adaouat/heraut/commit/3678835391d0ba33976979fbac45d4ce882d0d4e)) by @bchatard


### 🚜 Refactor

- *(app)* Stop probing glab in the runtime check - ([bedc147](https://github.com/adaouat/heraut/commit/bedc1471502de2ad75be81af9a80c189174f9c91)) by @bchatard

- *(perenv)* Type the --env selection error - ([34d3225](https://github.com/adaouat/heraut/commit/34d32250202fde8cfd908bd702e5ae23ec82f137)) by @bchatard


### 📚 Documentation

- *(roadmap)* Record the live validation of the GitLab driver - ([5d696d2](https://github.com/adaouat/heraut/commit/5d696d214f75b6a012113d1394903297f1137eee)) by @bchatard

- *(roadmap)* Mark Phase 61 done - ([0c8d573](https://github.com/adaouat/heraut/commit/0c8d573352c0a23fca35a5bc114faa7a7434b026)) by @bchatard

- Describe GitLab publishing over the REST API, not glab - ([d3e9fec](https://github.com/adaouat/heraut/commit/d3e9fec1acd2e61492192293d8b2a15a4c5e51b6)) by @bchatard


### 🧪 Testing

- *(e2e)* Delete GitLab asset packages with their release - ([2159809](https://github.com/adaouat/heraut/commit/21598090c556623cc2a73943f80301154672afbf)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(docker)* Drop glab from the image - ([2d44a59](https://github.com/adaouat/heraut/commit/2d44a5950ac80ad0f67b89e3b235ca673d19e72d)) by @bchatard

<!-- heraut-release: v0.76.0 -->
## [0.76.0](https://github.com/adaouat/heraut/compare/v0.75.0..v0.76.0) - 2026-10-12

### 🚀 Features

- *(generators/native)* Take the changelog clock from the app seam - ([f4db087](https://github.com/adaouat/heraut/commit/f4db087201a1ecc7cda7dc0ce197ba2dae299b80)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Probe --set-version collisions only when the run tags - ([abea486](https://github.com/adaouat/heraut/commit/abea48628a18c91412ba7859e7ac65a3ae1a50c0)) by @bchatard

- *(cmd)* Exit 2 for a missing or unknown --env and the branch guard - ([6e61d2a](https://github.com/adaouat/heraut/commit/6e61d2ade09940138cb2fe8a8e22770955a46a57)) by @bchatard

- *(cmd)* Head changelog failures with "changelog failed" - ([7e5c149](https://github.com/adaouat/heraut/commit/7e5c14940f91241dba5a8f923c6fb029007f6f57)) by @bchatard

- *(deps)* Bump forge to v0.19.4 to keep error identifiers verbatim - ([e8442dc](https://github.com/adaouat/heraut/commit/e8442dce66df5a4f9dae8cdae911139a40fb3a56)) by @bchatard

- *(e2e)* Keep Lane A off the network and close review findings - ([98eb3e6](https://github.com/adaouat/heraut/commit/98eb3e6d69f767d3e1ea9054c86220ae9642db39)) by @bchatard

- *(e2e)* Close T345b1 review findings and record the T358 duplicate tag - ([b0e148b](https://github.com/adaouat/heraut/commit/b0e148b74851dc742421e7a227e908ab4fcab474)) by @bchatard

- *(e2e)* Close T345b2 review findings - ([0e99ade](https://github.com/adaouat/heraut/commit/0e99adef4e3f0d70873abe1cfb3faf4c34d714e3)) by @bchatard

- *(e2e)* Close T345b3 review findings - ([7a88cdc](https://github.com/adaouat/heraut/commit/7a88cdceba47516f108604420f6cf6a6cd15ff3d)) by @bchatard

- *(e2e)* Close T345b4a review findings and file T360 - ([fd12636](https://github.com/adaouat/heraut/commit/fd126366930bb15073a27a496311c1d569a18e07)) by @bchatard

- *(e2e)* Close T345b4b review findings - ([4d26f67](https://github.com/adaouat/heraut/commit/4d26f674088c2ebb774aefb6d457f74683df1ba6)) by @bchatard

- *(e2e)* Close T345b4c review findings - ([8c93553](https://github.com/adaouat/heraut/commit/8c9355375aa0c1fcfef3b34126b2b964302477ce)) by @bchatard

- *(e2e)* Close T345b5 review findings - ([c543686](https://github.com/adaouat/heraut/commit/c543686762d2b2ce9d6bc235b3f56d7dc8bcdfea)) by @bchatard

- *(e2e)* Close T345c review findings - ([8419210](https://github.com/adaouat/heraut/commit/84192108d8b54cee266e85b7f7ef488df2803e41)) by @bchatard

- *(e2e)* Close T345d review findings - ([524252f](https://github.com/adaouat/heraut/commit/524252f29d40a441624bb251c0931c0428f85098)) by @bchatard

- *(pipeline)* Push HEAD even when the changelog stages nothing - ([b4543b3](https://github.com/adaouat/heraut/commit/b4543b3f75e629336a9e8c44aac6ddfc9fdf7427)) by @bchatard

- *(pipeline)* Push an unstaged retry only when ahead of upstream - ([be60a0d](https://github.com/adaouat/heraut/commit/be60a0d180376d630859fbc5dcdbbfcbdaa95c3b)) by @bchatard

- *(versioning/calver)* Use the ISO year when the format has WW - ([6799586](https://github.com/adaouat/heraut/commit/6799586a37dbba617fae8b50c7e9cd619b713145)) by @bchatard

- *(versioning/perenv)* Say --env is required when it is empty - ([4533edc](https://github.com/adaouat/heraut/commit/4533edcf1d8a5230409618ab0437ccda8c03874d)) by @bchatard

- Expand ~ in --config and HERAUT_FILE (bump forge to v0.19.3) - ([4d17b19](https://github.com/adaouat/heraut/commit/4d17b1956e59d25598d12793cb6b3052842c14f6)) by @bchatard


### 🚜 Refactor

- *(app)* Route the CalVer clock through a build-tagged seam - ([d5fe8cb](https://github.com/adaouat/heraut/commit/d5fe8cbe10990cf45cea2473619709c8c1f3a384)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0066 e2e test lanes and the testing-rule amendment - ([eecc114](https://github.com/adaouat/heraut/commit/eecc114f06008b12bf52fb3ec5f6caaf7eddef07)) by @bchatard

- *(adr)* Add 0068 and close T359 - ([6a5cd9b](https://github.com/adaouat/heraut/commit/6a5cd9bfa83ad8110d6b7b53406b3feef5bdb2ab)) by @bchatard

- *(adr)* Propose 0069 GitLab publish transport - ([a14cc12](https://github.com/adaouat/heraut/commit/a14cc12c83396128ebe38d70d1d351a5d7740fbf)) by @bchatard

- *(adr)* Accept 0069, use client-go for GitLab publishing - ([07d2b9e](https://github.com/adaouat/heraut/commit/07d2b9e156d32b773008684e42e22058594068b5)) by @bchatard

- *(guides)* Document the dedicated GitLab user for the e2e lane - ([a38e985](https://github.com/adaouat/heraut/commit/a38e98520f2cd74c63eb4b8b0aa8905ae3a7cc79)) by @bchatard

- *(plans)* Add the T345a e2e Lane A foundation plan - ([ab42196](https://github.com/adaouat/heraut/commit/ab4219673e857f9cebf235f99fbf9c2501db2fdf)) by @bchatard

- *(plans)* Add the T345b1 CalVer e2e plan - ([43bf6cb](https://github.com/adaouat/heraut/commit/43bf6cb74b2e86cbe97ccf0c420e8f087d733061)) by @bchatard

- *(plans)* Add the T345b2 semver-per-env e2e plan - ([7272454](https://github.com/adaouat/heraut/commit/72724548f848f0ae3864a51069a00bbe9e144c6a)) by @bchatard

- *(plans)* Add the T345b3 maintenance-branches e2e plan - ([4b06f32](https://github.com/adaouat/heraut/commit/4b06f3273ed3ae8b5c2f6c6cb5cfda163bdaed85)) by @bchatard

- *(plans)* Add the T345b4a changelog-flow e2e plan - ([69b6e9f](https://github.com/adaouat/heraut/commit/69b6e9ff429b53e629a22c73d5de3f10e16eaa15)) by @bchatard

- *(plans)* Add the T345b4b hooks e2e plan - ([15760f9](https://github.com/adaouat/heraut/commit/15760f90b34d934c5206e0a3c3baa32b4205e394)) by @bchatard

- *(plans)* Add the T345b4c release-with-fake-CLIs e2e plan - ([2c9770a](https://github.com/adaouat/heraut/commit/2c9770a3ca3a37ee9f49a3897b174eceee92ff0a)) by @bchatard

- *(plans)* Add the T345b5 CLI-surface e2e plan - ([f140370](https://github.com/adaouat/heraut/commit/f1403702b5da85ac167748bef831d0de7005ad72)) by @bchatard

- *(plans)* Add the T345c forge-lane e2e plan - ([d49fa3f](https://github.com/adaouat/heraut/commit/d49fa3f131e48fca490a8b68745a91ae5f025d6d)) by @bchatard

- *(plans)* Add the T345d forge-lane scenarios, workflow and guide plan - ([9ff065b](https://github.com/adaouat/heraut/commit/9ff065b4a56f0e9f9c5a0a5b92b132501606eec6)) by @bchatard

- *(roadmap)* Split T345 into T345a-d, close T345a, file T357 - ([43557d9](https://github.com/adaouat/heraut/commit/43557d95ad031f831a433e8a48fd78c88df5db4f)) by @bchatard

- *(roadmap)* Split T345b into five parts and file T358 - ([85831a5](https://github.com/adaouat/heraut/commit/85831a5848bba4cd0d26cf649d6a0bc960fad0b5)) by @bchatard

- *(roadmap)* Close T345b1 - ([39e2e0d](https://github.com/adaouat/heraut/commit/39e2e0d35f294478b68dcf74ef45c2e426717592)) by @bchatard

- *(roadmap)* Close T345b2 and file T359 - ([11d9d4d](https://github.com/adaouat/heraut/commit/11d9d4dccdecc9e46523e34346675aae64a26b71)) by @bchatard

- *(roadmap)* Close T345b3 - ([d960cbb](https://github.com/adaouat/heraut/commit/d960cbba93cb99e99ef09337780ad1059dbf7b79)) by @bchatard

- *(roadmap)* Close T345b4a and split the rest of T345b4 - ([21f2727](https://github.com/adaouat/heraut/commit/21f2727f8d74362d9d1527775a43f66c298454c7)) by @bchatard

- *(roadmap)* Close T345b4b - ([13587ee](https://github.com/adaouat/heraut/commit/13587ee7fce2c36f67d691b3bce17a6d3f901107)) by @bchatard

- *(roadmap)* Close T345b4c and T345b4 - ([71dcc96](https://github.com/adaouat/heraut/commit/71dcc96060e084b0eb725f8ccf06c05e953d7d8e)) by @bchatard

- *(roadmap)* Close T345b5 and T345b - ([992b7ba](https://github.com/adaouat/heraut/commit/992b7bad6377af647ae017002e60e86c0ab77974)) by @bchatard

- *(roadmap)* Correct the T345b5 test count - ([2587e04](https://github.com/adaouat/heraut/commit/2587e04c65c142385555377619c429a60f4673d0)) by @bchatard

- *(roadmap)* Close T345c - ([8b1abde](https://github.com/adaouat/heraut/commit/8b1abde6eeb7267466e2311179882f1bd8d5278d)) by @bchatard

- *(roadmap)* Close T345d - ([aaa9060](https://github.com/adaouat/heraut/commit/aaa90606618d05693a073c6a8533233b0ffd8d4b)) by @bchatard

- *(roadmap)* Close T360 - ([4b35ce8](https://github.com/adaouat/heraut/commit/4b35ce8402854e931f12ff7278824545643029a3)) by @bchatard

- *(roadmap)* Close T361 - ([2d099fb](https://github.com/adaouat/heraut/commit/2d099fbd69ea6a6f6c8ab5a17471cff47c06e66e)) by @bchatard

- *(roadmap)* Add T362 for the hook panel heading and the B6 flake - ([f984bfc](https://github.com/adaouat/heraut/commit/f984bfca858b00db7851a07aa28cf57279660645)) by @bchatard

- *(roadmap)* Close T347, add T364-T368 for the GitLab port - ([1e82f5c](https://github.com/adaouat/heraut/commit/1e82f5c6042862c041ba5c1b0df67696492fe659)) by @bchatard

- *(specs)* Add e2e test suite design for T345 - ([6e92351](https://github.com/adaouat/heraut/commit/6e9235132cdfdda6d83e5f09877222c9892f6902)) by @bchatard

- *(specs)* Resolve the e2e design's open questions - ([0658462](https://github.com/adaouat/heraut/commit/06584623b0b715c2cba6785fb94b98ffd4d1784f)) by @bchatard

- *(specs)* List failing hooks and publishes under exit code 3 - ([cb56126](https://github.com/adaouat/heraut/commit/cb56126338d09e181350d3b6f1a2af9b57b3701a)) by @bchatard


### 🧪 Testing

- *(e2e)* Add the harness that builds and drives the heraut binary - ([f40239b](https://github.com/adaouat/heraut/commit/f40239bfa09f725ff500d58aec641fd6a807a56b)) by @bchatard

- *(e2e)* Cover SemVer resolution, stay_at_v0 and pre-releases end to end - ([4346292](https://github.com/adaouat/heraut/commit/4346292cfd0ef470f453fb7e328553a9878b0075)) by @bchatard

- *(e2e)* Cover CalVer period boundaries, sprint and calver-per-env - ([301c0b4](https://github.com/adaouat/heraut/commit/301c0b45a5255c77bd6767da26e8c3a8830b277c)) by @bchatard

- *(e2e)* Add Repo.Checkout to the harness - ([58e8965](https://github.com/adaouat/heraut/commit/58e89656b7759732cc2d586b44aaedcbdb79ca59)) by @bchatard

- *(e2e)* Cover semver-per-env bumps, promotion guards and branch rules - ([454ab81](https://github.com/adaouat/heraut/commit/454ab81b4a4360a0868ce83f4ec0d38b4ae68c21)) by @bchatard

- *(e2e)* Add Switch, Detach and MergeNoFF to the harness - ([11adf32](https://github.com/adaouat/heraut/commit/11adf3211860dac171497c9148488ed46936e6ca)) by @bchatard

- *(e2e)* Cover maintenance-branch resolution and branch rules - ([b79e5e7](https://github.com/adaouat/heraut/commit/b79e5e7969b6bbb46157343a280b087f95026b2b)) by @bchatard

- *(e2e)* Cover history-aware changelog bounds on maintenance lines - ([65a9032](https://github.com/adaouat/heraut/commit/65a90326d19168e3880857a1bfb4bcc0180f3009)) by @bchatard

- *(e2e)* Add a bare remote and git helpers to the harness - ([51b30de](https://github.com/adaouat/heraut/commit/51b30de9bd90ba6f66df28ea8e4980640ff34925)) by @bchatard

- *(e2e)* Cover the changelog commit, tag and push flow on a bare remote - ([af4e3e5](https://github.com/adaouat/heraut/commit/af4e3e5e578eb22d69e3b85a0628350c092910bb)) by @bchatard

- *(e2e)* Cover release-lifecycle hooks through the real binary - ([d30bdf2](https://github.com/adaouat/heraut/commit/d30bdf25d33248d38d47c0f603bdd5e278049379)) by @bchatard

- *(e2e)* Add recording fake CLIs to the harness - ([1563b28](https://github.com/adaouat/heraut/commit/1563b2886f11606c8ca8d3d901345f29d7fdb83b)) by @bchatard

- *(e2e)* Cover the full release flow against recording fake gh/glab - ([adbe07b](https://github.com/adaouat/heraut/commit/adbe07b6851e65423fa830e262c2dee584c9cfbb)) by @bchatard

- *(e2e)* Expose HOME, the fake dir and stdin in the harness - ([8850c07](https://github.com/adaouat/heraut/commit/8850c0748db4346f83c60a62733063ecc88d7a84)) by @bchatard

- *(e2e)* Cover check, config discovery, ~ expansion and commit linting - ([aaad692](https://github.com/adaouat/heraut/commit/aaad692e4566cb53dcae0ce352222761cd1cc501)) by @bchatard

- *(e2e)* Add the forge lane's configuration, guards and tokens - ([162043a](https://github.com/adaouat/heraut/commit/162043ac449292856880e878d1198646a1b4a8a7)) by @bchatard

- *(e2e)* Add GitHub and GitLab sandbox clients for the forge lane - ([0908dad](https://github.com/adaouat/heraut/commit/0908dad862291feef2001726d408b88ea102eabe)) by @bchatard

- *(e2e)* Add the forge lane's workspace with guarded cleanup - ([499e7d5](https://github.com/adaouat/heraut/commit/499e7d5a27c68792c16ed6e15405032e4b2552e6)) by @bchatard

- *(e2e)* Cover final, pre-release, build-metadata and per-env releases live - ([60d46b6](https://github.com/adaouat/heraut/commit/60d46b68cb807dbecd90c396087e335889e67db9)) by @bchatard

- *(e2e)* Add a sweeper for stale forge sandbox resources - ([af3c697](https://github.com/adaouat/heraut/commit/af3c697de0a42852a3ca7eda1f61bbf0770b2f38)) by @bchatard

- *(e2e)* Extend the forge harness for mirrors, merges and polling - ([a2cf0c8](https://github.com/adaouat/heraut/commit/a2cf0c8308d0f7004cd241ba69496bf3b660b6e9)) by @bchatard

- *(e2e)* Cover CalVer, cross-forge, draft, maintenance and dry-run live - ([53f358f](https://github.com/adaouat/heraut/commit/53f358ffdd729ee38adfbea20813dd454e8e81ec)) by @bchatard

- *(e2e)* Cover PR/MR enrichment against the dedicated sandbox pair - ([b0b5adc](https://github.com/adaouat/heraut/commit/b0b5adc15373acb0c2df365e69dcbe2b91b11642)) by @bchatard

- *(e2e)* Cover a retry after a failed changelog push - ([ba83f39](https://github.com/adaouat/heraut/commit/ba83f390fed1dcc175610066ca1c95076730be46)) by @bchatard

- *(e2e)* Pin the exit code of --env selection errors and the guard - ([11b7653](https://github.com/adaouat/heraut/commit/11b7653a8ec8bf58096510613525e86383d341a2)) by @bchatard

- *(e2e)* Pin the --env is required message for version next - ([8762482](https://github.com/adaouat/heraut/commit/876248253b0cc2c1202600f3723f254b2b0b471d)) by @bchatard

- *(e2e)* Ignore the notes generation time when comparing B6 targets - ([95790f5](https://github.com/adaouat/heraut/commit/95790f5c2ed06976657b7a8302510b90245495cf)) by @bchatard

- *(e2e)* Pin exit 3 for failing hooks and failed publishes - ([d40870b](https://github.com/adaouat/heraut/commit/d40870bb1d16d5d66440b07ad4c513e8567446c4)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(config)* Enforce the 72-character commit subject limit - ([0cf3e11](https://github.com/adaouat/heraut/commit/0cf3e11e3d56b478b85b2a3602b04fae2339d6ff)) by @bchatard

- *(e2e)* Add the advisory forge-lane workflow and the setup guide - ([ae2f57b](https://github.com/adaouat/heraut/commit/ae2f57b2aa9580853a685e9d505052296f1e1a54)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.19.5 - ([e0c9e2e](https://github.com/adaouat/heraut/commit/e0c9e2e9ad0e4c3774e7f2d180e7ba9eaa69a3a8)) by @bchatard

<!-- heraut-release: v0.75.0 -->
## [0.75.0](https://github.com/adaouat/heraut/compare/v0.74.0..v0.75.0) - 2026-10-07

### 🚀 Features

- *(app)* Detect branch and guard unlisted publishes (T350) - ([5073768](https://github.com/adaouat/heraut/commit/5073768e16f8610caf137872c0b02c374c7bf858)) by @bchatard

- *(config)* Add versioning.branches for maintenance lines (T349) - ([26af349](https://github.com/adaouat/heraut/commit/26af3496c26d596de35130038dba37997fc05fd6)) by @bchatard

- *(versioning/semver)* Resolve versions on maintenance lines (T351) - ([d19bef9](https://github.com/adaouat/heraut/commit/d19bef9408454ee0387f0d88562ef8db730155cc)) by @bchatard

- *(versioning/semver)* Pre-releases and current on maintenance (T353) - ([18a724f](https://github.com/adaouat/heraut/commit/18a724f04a68436b7bccad42c0036cd31e5e0e57)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Keep commit check working on underivable branches (T353) - ([aca36b1](https://github.com/adaouat/heraut/commit/aca36b1eb9e6d2365e450b35a13c54b5f1f1eaf6)) by @bchatard

- *(app)* Read Azure branch from BUILD_SOURCEBRANCH branch refs - ([00c7918](https://github.com/adaouat/heraut/commit/00c7918d4750efdc16111b08ecc502fae13b8372)) by @bchatard

- *(app)* Apply the maintenance collision guard to --set-version - ([0ea6ef6](https://github.com/adaouat/heraut/commit/0ea6ef64305fe2369886e8363ce772beaeaad7b6)) by @bchatard

- *(generators/native)* Bound changelog sections by ancestry (T352) - ([1f706f3](https://github.com/adaouat/heraut/commit/1f706f3007c7b72a56f194d5359e05c9a7c609dd)) by @bchatard

- *(generators/native)* Let same-commit tags bound each other - ([b2750b8](https://github.com/adaouat/heraut/commit/b2750b89412ea0b017f125f278358ace345a58d6)) by @bchatard

- *(platforms/gitlab)* Escape "/" in per-env release URL tags - ([029a7ba](https://github.com/adaouat/heraut/commit/029a7baf5206e6f66575cf6eb88d22ec29068592)) by @bchatard

- *(versioning/semver)* Count +build tags as collisions on a line - ([bb8e909](https://github.com/adaouat/heraut/commit/bb8e909c25873e22ac4e9fc716a6bc17429be552)) by @bchatard


### 🚜 Refactor

- *(platforms)* Remove unreachable UploadAssets path - ([a2e47d8](https://github.com/adaouat/heraut/commit/a2e47d8a2cff1e1e3e071fb88ab9957542e52d57)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0065 branch-aware SemVer resolution (T355) - ([e1d4561](https://github.com/adaouat/heraut/commit/e1d45617d74330005fc727741a33dc05f0ff08aa)) by @bchatard

- *(roadmap)* File T345 e2e smoke tests against forge sandboxes - ([0a0a8d7](https://github.com/adaouat/heraut/commit/0a0a8d72163962ce5818d43019b7014dc1ffa0fb)) by @bchatard

- *(roadmap)* File T346 and T347 GitLab publish follow-ups - ([0f55031](https://github.com/adaouat/heraut/commit/0f550311ccafd949c8d27edd338153a877c78ce9)) by @bchatard

- *(roadmap)* Fold real-data fixture cleanup into T344 - ([c7751c0](https://github.com/adaouat/heraut/commit/c7751c02b0d77ce4607b7acb1f3575590754749b)) by @bchatard

- *(roadmap)* File SemVer v2 Phase 3 tasks T349-T355 - ([1abbef6](https://github.com/adaouat/heraut/commit/1abbef697de15b8fc7ab82ec1fdd42540c76d5c6)) by @bchatard

- *(specs)* Design maintenance branches for SemVer (T344) - ([7065e17](https://github.com/adaouat/heraut/commit/7065e1721b99bf11011c3994ca691b8821e636c9)) by @bchatard

- Keep --set-version on underivable branches; file T348 - ([087a08b](https://github.com/adaouat/heraut/commit/087a08b74f185b7f7c2b9091bdde9aad9919facb)) by @bchatard

- Plan SemVer v2 Phase 3, maintenance branches (T344) - ([e1e063a](https://github.com/adaouat/heraut/commit/e1e063a0eada4f7af227f1673ab8badfc1aed3ba)) by @bchatard

- Maintenance-branch review fixes in ADR-0065, specs and guide - ([1a638c8](https://github.com/adaouat/heraut/commit/1a638c803be638517493c2346710ad2d49afaff4)) by @bchatard


### 🧪 Testing

- *(app)* End-to-end maintenance-branch scenarios (T354) - ([1083ce7](https://github.com/adaouat/heraut/commit/1083ce7d62e9f278ce8b37e1722d31b12cd182ae)) by @bchatard

- Replace real host and project in fixtures - ([6373770](https://github.com/adaouat/heraut/commit/63737701711fd86cdf5d2793c1b3f11fe58ff966)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(hk)* Pass yamlfmt config to the check command too - ([7c6494c](https://github.com/adaouat/heraut/commit/7c6494ce02c199b6c895436956ce47ca8e62bf00)) by @bchatard

<!-- heraut-release: v0.74.0 -->
## [0.74.0](https://github.com/adaouat/heraut/compare/v0.73.0..v0.74.0) - 2026-10-04

### 🚀 Features

- *(app)* Skip CHANGELOG.md for pre-release runs (T340) - ([e5d1942](https://github.com/adaouat/heraut/commit/e5d1942eaabf969d48d7d4fc3a3ff940fc9da50d)) by @bchatard

- *(cmd)* Add --pre-release to release and version next (T339) - ([db5f612](https://github.com/adaouat/heraut/commit/db5f612f9560d0b836107a9c24af30e4d07a0d55)) by @bchatard

- *(generators/native)* Pre-release notes span previous tag (T341) - ([9a1e259](https://github.com/adaouat/heraut/commit/9a1e259d9d781e343c79e4391272376102849f80)) by @bchatard

- *(versioning/semver)* Resolve pre-release series (T338) - ([2fbd2c4](https://github.com/adaouat/heraut/commit/2fbd2c4afff8551aa93637394059ac64929fc9b3)) by @bchatard


### 🐛 Bug Fixes

- *(pipeline)* Accurate summary when the changelog step is skipped - ([b56019b](https://github.com/adaouat/heraut/commit/b56019bb389441e1fc079822d04d34603708954a)) by @bchatard

- *(versioning/semver)* Accurate pre-release hold warning and errors - ([dcba228](https://github.com/adaouat/heraut/commit/dcba228e072d390a06b2be6504cc1d289d91044c)) by @bchatard


### 📚 Documentation

- *(adr)* Record SemVer v2 Phase 2 delivery (T343) - ([343fc52](https://github.com/adaouat/heraut/commit/343fc52905aff34315eb5fe8351992da07dc90c0)) by @bchatard

- *(roadmap)* Record Phase 2 handoff notes for SemVer v2 - ([e3269e3](https://github.com/adaouat/heraut/commit/e3269e32872a626fc333ed309ef45309be5647d8)) by @bchatard

- *(roadmap)* File SemVer v2 Phase 2 tasks T338-T344 - ([5da58a6](https://github.com/adaouat/heraut/commit/5da58a63a678aa5ad9c273002843d1abcc0979c1)) by @bchatard

- *(specs)* State label-switch exemption; cover its boundary - ([ad5d668](https://github.com/adaouat/heraut/commit/ad5d668110464fb80b97f9a94052907e6dddd3bb)) by @bchatard

- Reconcile pre-release spec, ADR and roadmap wording - ([876d796](https://github.com/adaouat/heraut/commit/876d7966fedc946c6d348d8b83d76f7024e17f74)) by @bchatard


### 🧪 Testing

- *(app)* Cover pre-release notes wiring and absent-tag range - ([0a67638](https://github.com/adaouat/heraut/commit/0a676380ba3b1f3ad7d0d1f11882a1fbe5005a4a)) by @bchatard

- *(app)* End-to-end pre-release lifecycle on a real repo (T342) - ([2dfa7ca](https://github.com/adaouat/heraut/commit/2dfa7ca323880aec29812bcf9703aa27c7a7e94a)) by @bchatard

- *(versioning/semver)* Cover merged-tag bound and no-final series - ([8922d21](https://github.com/adaouat/heraut/commit/8922d21db4887ad9e789f3f8f16c15c1d49d5d66)) by @bchatard

- Make pre-release tests independent of CI env and /bin/sh - ([e7da58b](https://github.com/adaouat/heraut/commit/e7da58bc51e2851d4edb15f775061c80884412dd)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Bump goreleaser to 2.18.2 and packslip to v1.4.0 - ([5a04898](https://github.com/adaouat/heraut/commit/5a04898b0326a89b578cd9a05b9dd45d1597dd8e)) by @bchatard

- *(release)* Use forge's shared release actions - ([0cbd8ce](https://github.com/adaouat/heraut/commit/0cbd8cefd8f2ad1fa12ad550dfe6ae80956c2022)) by @bchatard

<!-- heraut-release: v0.73.0 -->
## [0.73.0](https://github.com/adaouat/heraut/compare/v0.72.0..v0.73.0) - 2026-10-03

### 🚀 Features

- *(app)* [**breaking**] Validate --set-version as SemVer under SemVer strategies (T336) - ([018c982](https://github.com/adaouat/heraut/commit/018c9827b906cf41569ad7d44cea604060122e0b)) by @bchatard

- [**breaking**] Derive GitHub pre-release flag from the version (T337) - ([3b0246d](https://github.com/adaouat/heraut/commit/3b0246dcb674ecce56471da29b7cb28bc860c67f)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Name configured tag_prefix in --set-version error - ([7163c52](https://github.com/adaouat/heraut/commit/7163c52f469ed74e2a3e8945e4a7341a31ddd252)) by @bchatard

- *(config)* Drop prerelease from release.platforms migration hint - ([27c068c](https://github.com/adaouat/heraut/commit/27c068cfce8aea6209c935bccce013c5cb47764d)) by @bchatard

- *(config)* Tolerate shape mismatches in targets[] removed-key probe - ([ba5a8a8](https://github.com/adaouat/heraut/commit/ba5a8a8ce3ae8da186491be33365c1f9cfe02d5d)) by @bchatard

- *(pipeline)* Gate GitHub pre-release flag on SemVer strategies - ([298f15a](https://github.com/adaouat/heraut/commit/298f15a712afd1bc1a888e39899687304402a0c5)) by @bchatard


### 📚 Documentation

- *(adr)* Fix CalVer pre-release reasoning in ADR-0064 and Spec 05 - ([71007bc](https://github.com/adaouat/heraut/commit/71007bc2903d1289de309f66f688c702ed808d42)) by @bchatard

- *(roadmap)* Note final review fixes on T337 - ([1a53804](https://github.com/adaouat/heraut/commit/1a538041a2b15b46130a279255154c123c03384c)) by @bchatard

- *(specs)* Fix stale --set-version rel- example in Spec 03 - ([341cefe](https://github.com/adaouat/heraut/commit/341cefe2b420c40439c7cf60d274b2ddac83729a)) by @bchatard

- Plan SemVer v2 Phase 1.5, T336 and T337 - ([34a6090](https://github.com/adaouat/heraut/commit/34a60908d029ff2d98a554c797d77bd5ec97b8d7)) by @bchatard


### 🎨 Styling

- Drop review labels from Phase 1.5 test comments - ([fc1bca8](https://github.com/adaouat/heraut/commit/fc1bca82ffcd591f1736a8c4de11873807bd654c)) by @bchatard

<!-- heraut-release: v0.72.0 -->
## [0.72.0](https://github.com/adaouat/heraut/compare/v0.71.2..v0.72.0) - 2026-10-01

### 🚀 Features

- *(app)* Support --set-build-id on plain semver as build metadata (T329) - ([7e9454e](https://github.com/adaouat/heraut/commit/7e9454e170df38d02ca2ae53aa70eef7663a99b5)) by @bchatard

- *(app)* [**breaking**] Require SemVer build IDs under semver-per-env (T333) - ([13db21d](https://github.com/adaouat/heraut/commit/13db21da0644ecb3fa2f4543a4e322cc01ebece9)) by @bchatard

- *(cmd)* Add version current --include-pre-release (T330) - ([1947869](https://github.com/adaouat/heraut/commit/1947869112099f4af42de3e3296ff6a6bf0da775)) by @bchatard

- *(config)* [**breaking**] Require {build} to directly follow + in tag_format (T328) - ([0b3adf1](https://github.com/adaouat/heraut/commit/0b3adf1aff2ebfae720210971fd255a98b79c494)) by @bchatard

- *(versioning/perenv)* Order semver-per-env tags by precedence (T327) - ([f8e5a93](https://github.com/adaouat/heraut/commit/f8e5a93f262e7e20dac46f8d8625dcd33bf31dce)) by @bchatard

- *(versioning/semver)* Add strict SemVer v2 Parse and Compare (T325) - ([cf6ff25](https://github.com/adaouat/heraut/commit/cf6ff2585814b6449b9afa1f9dfe969cf22f34d5)) by @bchatard

- *(versioning/semver)* Order release tags by SemVer precedence (T326) - ([74cf5fb](https://github.com/adaouat/heraut/commit/74cf5fbad7dcc61f03fe7f1c3119e49a91854518)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Validate plain-semver --set-build-id forms valid SemVer - ([7d836ad](https://github.com/adaouat/heraut/commit/7d836adf21d951c5880a1cdbb8d3fc783177096e)) by @bchatard

- *(app)* Keep --bare stripping build metadata on plain semver - ([7134a64](https://github.com/adaouat/heraut/commit/7134a64a64e40cccd7c6899a68d2a546ce912473)) by @bchatard

- *(app)* Bound changelog and notes by SemVer precedence (T334) - ([9553936](https://github.com/adaouat/heraut/commit/9553936e40cc9d538b10d8f7eb1b3f4a4b62b168)) by @bchatard

- *(app)* Cover plain semver tag_format in build-ID validation - ([38aede1](https://github.com/adaouat/heraut/commit/38aede15ec5689891802c1bd34baf63ede4f2056)) by @bchatard

- *(cmd)* Reject + in --set-version when --set-build-id is set (T329) - ([cc86a1a](https://github.com/adaouat/heraut/commit/cc86a1a8bcd6ca61ce1884193a4010880c1cfc97)) by @bchatard

- *(config)* Reject ++ before {build} in tag_format - ([57f9e0e](https://github.com/adaouat/heraut/commit/57f9e0e5c24ea51c86bd0105c3b28c53a5e294b9)) by @bchatard

- *(generators/native)* Bound fallback previous tag by ancestry (T334) - ([b5e949f](https://github.com/adaouat/heraut/commit/b5e949fc48899816aedd39af1a257fd0426e6a9f)) by @bchatard

- *(generators/native)* Drop English-only stderr probe in fallback - ([4fd21fa](https://github.com/adaouat/heraut/commit/4fd21fafb28f876b802ac886d563aec3fdce5e67)) by @bchatard

- *(port)* Escape + in tag names inside generated URLs (T331) - ([00e4255](https://github.com/adaouat/heraut/commit/00e4255d8949391e57271b00a4a194dbd52afa79)) by @bchatard

- *(versioning/perenv)* Report release-only CurrentTag on promote - ([6ea7804](https://github.com/adaouat/heraut/commit/6ea7804c86d776b415dd26a7f82155277939b1ba)) by @bchatard


### 📚 Documentation

- *(adr)* Record final-notes range rule in ADR-0064 - ([f12d50b](https://github.com/adaouat/heraut/commit/f12d50bfeb7dcfedb0b10cef76752f4b54f87b49)) by @bchatard

- *(generators)* Correct doc comments on link/resolver ordering - ([ed3ace2](https://github.com/adaouat/heraut/commit/ed3ace2526cf6fc89b4beb668405d9eb7664f455)) by @bchatard

- *(roadmap)* Close T332/T333, file T335 (SemVer v2) - ([78f6f1c](https://github.com/adaouat/heraut/commit/78f6f1cbc48174ced3299cb4d775206fcd8d895e)) by @bchatard

- *(roadmap)* Note final-review fixes, extend Phase 2 scope - ([9065297](https://github.com/adaouat/heraut/commit/9065297e58b6aefe8c9796fc29b23e353d3b1dc5)) by @bchatard

- Design for SemVer v2 compliance and pre-release lifecycle - ([5615408](https://github.com/adaouat/heraut/commit/5615408ec296cfea9632348b179afdf3583f8980)) by @bchatard

- Plan SemVer v2 Phase 1 (compliance), T324-T330 - ([44553a9](https://github.com/adaouat/heraut/commit/44553a9455d55d5662be14aed3885c5289c54311)) by @bchatard

- File SemVer v2 roadmap (T324-T330) and ADR-0064 - ([54af6b2](https://github.com/adaouat/heraut/commit/54af6b2b56c4309e76877e8172d640a47ec85443)) by @bchatard

- Add T331 to SemVer v2 Phase 1 plan: escape + in tag URLs - ([8a0f168](https://github.com/adaouat/heraut/commit/8a0f1681c9916528f9900fd836a2345ce33e6d1f)) by @bchatard

- Qualify SemVer §11 ordering claims, add T334 follow-up - ([b67e6e7](https://github.com/adaouat/heraut/commit/b67e6e7392fffe7aca9405ed07e67f5889d06fcf)) by @bchatard

- Plan SemVer v2 Phase 1 follow-ups T334 and T333 - ([1ca2c10](https://github.com/adaouat/heraut/commit/1ca2c103c8d24b263e0f59267bbdfd8380bee1a7)) by @bchatard

- Qualify pre-release changelog claim, document fallback filter - ([ad3e591](https://github.com/adaouat/heraut/commit/ad3e591454bccbe2bb78ebbd01d13c17e0370938)) by @bchatard


### 🎨 Styling

- Drop session review labels from code comments - ([82e3978](https://github.com/adaouat/heraut/commit/82e3978bc790364b457acf6fd776e0321f659a6e)) by @bchatard


### 🧪 Testing

- *(app)* Fix ${version} typo in per-env CurrentTag fixture - ([05ccc66](https://github.com/adaouat/heraut/commit/05ccc662306f318b6545a66e53712e8d3f29e1ff)) by @bchatard

<!-- heraut-release: v0.71.2 -->
## [0.71.2](https://github.com/adaouat/heraut/compare/v0.71.1..v0.71.2) - 2026-09-27

### 🐛 Bug Fixes

- *(release)* Strip quarantine from the Homebrew cask's staged binary - ([a5ae46c](https://github.com/adaouat/heraut/commit/a5ae46ce6fb5560a6b0ec121a18ea0bc5ec5b617)) by @bchatard

<!-- heraut-release: v0.71.1 -->
## [0.71.1](https://github.com/adaouat/heraut/compare/v0.71.0..v0.71.1) - 2026-09-27

### 🐛 Bug Fixes

- *(ci)* Upload T323's homebrew tar.gz archives as release assets - ([34011ca](https://github.com/adaouat/heraut/commit/34011ca6d03cd0c897d1f298774c01904a9b659e)) by @bchatard


### 📚 Documentation

- *(roadmap)* Record T323's asset-glob fix and the cask-vs-formula call - ([91e8b02](https://github.com/adaouat/heraut/commit/91e8b022f2316b981607372accd61ad2a4121532)) by @bchatard

<!-- heraut-release: v0.71.0 -->
## [0.71.0](https://github.com/adaouat/heraut/compare/v0.70.0..v0.71.0) - 2026-09-26

### 🚀 Features

- *(release)* Generate an SBOM for each raw binary via syft - ([331c7a8](https://github.com/adaouat/heraut/commit/331c7a880eb6bbbaaeaeb5920efb80c83d6e88e6)) by @bchatard


### 🐛 Bug Fixes

- *(ci)* Publish the packslip bundle before heraut release, not after - ([cf4e028](https://github.com/adaouat/heraut/commit/cf4e0284a1a4bd95e6b4367227ede3a8c8e2a26c)) by @bchatard

- *(ci)* Pass mise trust vars through to syft in the sboms pipe - ([16ec47c](https://github.com/adaouat/heraut/commit/16ec47c3cdcda31aeafbb19abff739afa1283e7d)) by @bchatard

- *(deps)* Bump forge to v0.19.1 - ([b62967e](https://github.com/adaouat/heraut/commit/b62967eab19798ef6dd3f99b930e86c6eb4fdd02)) by @bchatard


### 📚 Documentation

- *(adr)* Note T323's Homebrew cask archive addition on ADR-0013 - ([914352f](https://github.com/adaouat/heraut/commit/914352f37f942761fdd0ebcf90cb02fcd7b9574d)) by @bchatard

- *(roadmap)* Add T323 — Homebrew formula + tar.gz archive for completions - ([b6a9321](https://github.com/adaouat/heraut/commit/b6a9321c44d7b30a86aa4cf0a4c2e44c5b298297)) by @bchatard

- *(roadmap)* Complete T323 - ([eb9e97d](https://github.com/adaouat/heraut/commit/eb9e97df9f9d0e9def155c3e7940b0477eb8d654)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Bundle completions and man page into the Homebrew cask - ([da04d52](https://github.com/adaouat/heraut/commit/da04d5247b65798bca009789dba6e6306cf22aba)) by @bchatard

<!-- heraut-release: v0.70.0 -->
## [0.70.0](https://github.com/adaouat/heraut/compare/v0.69.1..v0.70.0) - 2026-09-25

### 📚 Documentation

- *(readme)* Document the packslip-verified mise install, keep github: as fallback - ([bf2182f](https://github.com/adaouat/heraut/commit/bf2182fbc34a596fad047d83cd22588e82787903)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Publish a signed packslip manifest alongside each release - ([dd9be6f](https://github.com/adaouat/heraut/commit/dd9be6f08ba3b08bd28dd8e99d7d7c00db0f52db)) by @bchatard

<!-- heraut-release: v0.69.1 -->
## [0.69.1](https://github.com/adaouat/heraut/compare/v0.69.0..v0.69.1) - 2026-09-25

### ⚙️ Miscellaneous Tasks

- *(release)* Normalize manual version override before GoReleaser build - ([6302dfd](https://github.com/adaouat/heraut/commit/6302dfdec9df668c111ab5042c5a714c6d0c90e0)) by @bchatard

<!-- heraut-release: v0.69.0 -->
## [0.69.0](https://github.com/adaouat/heraut/compare/v0.68.0..v0.69.0) - 2026-09-22

### 🚀 Features

- *(app)* Surface resolver warnings and add WithAllowMajor - ([f2969d6](https://github.com/adaouat/heraut/commit/f2969d6cd0dc554819af72a71e63cada76f428c8)) by @bchatard

- *(cmd)* Add --skip-hook / HERAUT_SKIP_HOOKS for per-point skips - ([6f90ad7](https://github.com/adaouat/heraut/commit/6f90ad7a661e0a51ff5cd3886c36fea7dbf1a577)) by @bchatard

- *(cmd)* Add --allow-major to release, changelog and version next - ([2b88e22](https://github.com/adaouat/heraut/commit/2b88e2285fda728609da53a91cebd780da2bc352)) by @bchatard

- *(cmd)* Add --set-version and --set-build-id to version next (T309) - ([e44385e](https://github.com/adaouat/heraut/commit/e44385e1538e0cdbd5e839badaa711e782ac7f41)) by @bchatard

- *(config)* Add versioning.bump.stay_at_v0 - ([74d7617](https://github.com/adaouat/heraut/commit/74d7617ac18203074e3d467d6fac030eae763054)) by @bchatard

- *(pipeline)* Print resolver warnings after the resolve step - ([1d3a947](https://github.com/adaouat/heraut/commit/1d3a9475d749019894fcad597bb15827a56f9b1b)) by @bchatard

- *(ui)* Add WarnLines for multi-line warnings - ([fec15d9](https://github.com/adaouat/heraut/commit/fec15d925d45d3c7e8d19bcdbcdaf2e1384a4276)) by @bchatard

- *(versioning/semver)* Hold a major bump at v0 under stay_at_v0 - ([c560df7](https://github.com/adaouat/heraut/commit/c560df717c9af2b5461c0edc8b02348a1e7c3dea)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Keep resolver warnings when wrapping a Result - ([80ccd2b](https://github.com/adaouat/heraut/commit/80ccd2bb08503ad84d382267d8d4ef63ea8a05ae)) by @bchatard

- *(app)* Guard empty wouldBeVersion, fix T317 review nits - ([536edc5](https://github.com/adaouat/heraut/commit/536edc51a81cb631f97baf86dc2724c0c87eb619)) by @bchatard

- *(cmd)* Exit 2 for a missing {build} ID on every path (T312) - ([c8ba8ac](https://github.com/adaouat/heraut/commit/c8ba8ac313a9053f0e731fdc863ca1e8718ea222)) by @bchatard

- *(perenv)* Degrade E002's suggested tag instead of going blank (T313) - ([512d3bf](https://github.com/adaouat/heraut/commit/512d3bf204e18327f3853c4de3bfe8f813c591af)) by @bchatard

- *(tagfmt)* Reword the missing-build-ID error for both paths (T315) - ([a1da776](https://github.com/adaouat/heraut/commit/a1da776669b76a52b44ec77749c340af21a3b379)) by @bchatard

- *(versioning)* Show the real tag in the stay_at_v0 warning (T317) - ([e7e86ae](https://github.com/adaouat/heraut/commit/e7e86aeb562f0ceb004954653068aaa12022d4b4)) by @bchatard

- *(versioning)* Say "this run" not "re-run" in the stay_at_v0 warning - ([a26194d](https://github.com/adaouat/heraut/commit/a26194d251018d3dc84c08fb5ff0e596ef10426c)) by @bchatard


### 🚜 Refactor

- *(cmd)* Converge naming and exit-code assertion style (T314) - ([119c5dd](https://github.com/adaouat/heraut/commit/119c5dd5984251d049bf4dc084e9a6d60d8068c0)) by @bchatard

- Harden Phase 53 warning plumbing and rename two helpers (T306) - ([4840178](https://github.com/adaouat/heraut/commit/4840178e18f6883cce31a04ecb14ddbced0e7df7)) by @bchatard

- Clarify a shadowed err name and a synthetic test fixture - ([b94c544](https://github.com/adaouat/heraut/commit/b94c544a8136c0c3929cd74651deff891e33e66c)) by @bchatard


### 📚 Documentation

- *(roadmap)* Mark T302 done (stay_at_v0 config + resolver logic) - ([222e61f](https://github.com/adaouat/heraut/commit/222e61f8a1d5d7fe424010ab7f1e18641a26ef3f)) by @bchatard

- *(roadmap)* Mark T303 and Phase 53 done (--allow-major, ADR-0063) - ([4592605](https://github.com/adaouat/heraut/commit/459260592934a1bbc84b53ec478f6451d519362f)) by @bchatard

- *(roadmap)* File Phase 54 follow-ups from the Phase 53 reviews - ([495b5fa](https://github.com/adaouat/heraut/commit/495b5fa76c8f42530b49067dfc3c53d2061959d4)) by @bchatard

- *(roadmap)* File T311-T312 from the T309 review - ([746629b](https://github.com/adaouat/heraut/commit/746629bc8eac44f237642303f38fcda4605aed5b)) by @bchatard

- *(roadmap)* Close T310 with no workflow change - ([147e8cc](https://github.com/adaouat/heraut/commit/147e8ccbebdc7e04707e86813e596dc4dd689463)) by @bchatard

- *(roadmap)* File Phase 55 — four items from the T309-T312 reviews - ([2612668](https://github.com/adaouat/heraut/commit/2612668bcd6c7cdf2789f078ae98670d7ad4e68b)) by @bchatard

- *(roadmap)* File T317 — real tag + clearer wording in the hold-back warning - ([1563212](https://github.com/adaouat/heraut/commit/1563212fe9dd1060d5640f4bb506f432cee4452f)) by @bchatard

- *(roadmap)* File T318 — say "this run", not "re-run", in the warning - ([46010b8](https://github.com/adaouat/heraut/commit/46010b8f59e0810a7b192f4247e63325d9afda8a)) by @bchatard

- *(roadmap)* Correct Phase 55's intro attribution - ([30c9d94](https://github.com/adaouat/heraut/commit/30c9d947d82b169044b19004f0b1e1428e25432d)) by @bchatard

- ADR-0062, spec and guide for --skip-hook (T301) - ([139e457](https://github.com/adaouat/heraut/commit/139e45750c47044d2e83359caa321090c3aa022e)) by @bchatard

- Design for holding major bumps at v0 (stay_at_v0, --allow-major) - ([1f2adbf](https://github.com/adaouat/heraut/commit/1f2adbf2f4672b11f925ffff36e7eb1351b7126d)) by @bchatard

- Plan Phase 53 (stay at v0) and file T302-T304 in the roadmap - ([329d3d6](https://github.com/adaouat/heraut/commit/329d3d63e0af9bdc7e4014f6115c5ad711aeaf70)) by @bchatard

- Record T302 forward references, fold follow-ups into T303 plan - ([6753a6b](https://github.com/adaouat/heraut/commit/6753a6b65283233f0e7777f93e7146f0c2d15623)) by @bchatard

- ADR-0063, spec and dogfooding for stay_at_v0 / --allow-major - ([3f9f764](https://github.com/adaouat/heraut/commit/3f9f7642fe943f05257ce3d4a9df3b64abb49dc3)) by @bchatard

- Fix ADR-0063 and spec accuracy after final review - ([7e64ec2](https://github.com/adaouat/heraut/commit/7e64ec298d3861a457a340051bf44772d087ab51)) by @bchatard

- Stop claiming version next accepts --set-version (T305) - ([cf443dd](https://github.com/adaouat/heraut/commit/cf443dd78eaa5c1153393dade86fc5dc0803d41c)) by @bchatard

- Polish Phase 53 docs — Spec 03, ADR-0063, sample, roadmap (T308) - ([4ef6d18](https://github.com/adaouat/heraut/commit/4ef6d1834d8b9799760db2dc129d6decdbfd3c70)) by @bchatard

- Correct roadmap notes and Spec 03 --set-version row after review - ([531a328](https://github.com/adaouat/heraut/commit/531a328218b833f2922d9f97d4bbecd157ae6f90)) by @bchatard


### 🧪 Testing

- *(app)* Pin IsBuildIDRequired against a real Render call (T316) - ([8fece6f](https://github.com/adaouat/heraut/commit/8fece6f755a0ac6a4d01f5a57f5f822a2b4feda2)) by @bchatard

- *(cmd)* Cover release --allow-major wiring - ([7029d24](https://github.com/adaouat/heraut/commit/7029d2410047b5516a0adcc7cb35c56d7cae53dd)) by @bchatard

- *(versioning/semver)* Guard Resolve warning reset and five-commit cap - ([e91a0cc](https://github.com/adaouat/heraut/commit/e91a0ccca7f7631d779a07935a2a904a183a25b3)) by @bchatard

- Close Phase 53 test-breadth gaps (T307) - ([80a2609](https://github.com/adaouat/heraut/commit/80a2609f9192b9d0f768e82cd30f12d1881638d1)) by @bchatard

- Pin version next exit code and branch guard, align docs (T311) - ([5413377](https://github.com/adaouat/heraut/commit/54133773c354c41d87310ebbda257ed66b5509ec)) by @bchatard

<!-- heraut-release: v0.68.0 -->
## [0.68.0](https://github.com/adaouat/heraut/compare/v0.67.0..v0.68.0) - 2026-09-19

### 🚀 Features

- *(config,pipeline,app)* Stage hook-declared files into changelog commit (T295-T298) - ([d6890c0](https://github.com/adaouat/heraut/commit/d6890c0021be61ae9d8b0cfb4a478c003b5a9fcb)) by @bchatard


### 🐛 Bug Fixes

- *(pipeline)* Stage-aware nothing-to-commit warning, labeled hook render errors - ([00ac5f6](https://github.com/adaouat/heraut/commit/00ac5f6ce6b0a0654ea5c587e97ff30f8d35772e)) by @bchatard


### 📚 Documentation

- *(roadmap)* File Phase 51 and T295-T300 for hook file staging - ([e4f7afd](https://github.com/adaouat/heraut/commit/e4f7afd4f5507faf0e6fc0778cd69d9c836ef6c4)) by @bchatard

- Commit hook-file-staging design, extend ADR-0053 hooks - ([b78fed1](https://github.com/adaouat/heraut/commit/b78fed10bd723344c6c1f78fef7132b9823880b2)) by @bchatard

- ADR-0061, hook stage field, epic completion notes (T300) - ([e8fd3f8](https://github.com/adaouat/heraut/commit/e8fd3f8be9d03c6a2728cd09f8b691ba02781f9b)) by @bchatard

- Stage only stages into a commit that actually happens this run - ([8756368](https://github.com/adaouat/heraut/commit/875636817b7b780bb71f9da6622eba9d5a53bdfb)) by @bchatard


### 🧪 Testing

- *(cmd)* Real-git-repo proof of hook-declared file staging (T299) - ([c1d717c](https://github.com/adaouat/heraut/commit/c1d717cf872e2c8eeb57de781d06a551ca47f408)) by @bchatard

- *(pipeline)* Prove combined post_bump/pre_changelog stage reaches git add - ([1fa09df](https://github.com/adaouat/heraut/commit/1fa09df6b910f6d82c84354e36e8c5cdf1f7a420)) by @bchatard

<!-- heraut-release: v0.67.0 -->
## [0.67.0](https://github.com/adaouat/heraut/compare/v0.66.0..v0.67.0) - 2026-09-14

### 🚀 Features

- *(app)* Propagate effective rendering.trailers to content drivers - ([e799399](https://github.com/adaouat/heraut/commit/e799399721455b335e91f836588b789dd2d7049e)) by @bchatard

- *(app)* Merge built-in Co-Authored-By default into effectiveTrailers, close T287 (ADR-0058) - ([53eb544](https://github.com/adaouat/heraut/commit/53eb544ac282b8502c7208d531456b7ae1bd6499)) by @bchatard

- *(config)* Add rendering.trailers schema and validation - ([7d758be](https://github.com/adaouat/heraut/commit/7d758be768b9fd936a0d303a43d3d6fd4890928c)) by @bchatard

- *(config)* Add DefaultTrailers built-in Co-Authored-By rule - ([e85564f](https://github.com/adaouat/heraut/commit/e85564f01d004c2a77d41dc0200a3560aeb8e5d9)) by @bchatard

- *(generators/native)* Render commit footers via rendering.trailers, close T284 (ADR-0057) - ([cf5e071](https://github.com/adaouat/heraut/commit/cf5e0715e43759513684ea48752a339e01f11420)) by @bchatard


### 🐛 Bug Fixes

- *(config)* Correct rendering.commit.trailers to rendering.templates.commit.trailers (ADR-0060) - ([3110bc0](https://github.com/adaouat/heraut/commit/3110bc04c1de7f152937170573badc4dfbe596f6)) by @bchatard


### 🚜 Refactor

- *(config)* Move rendering.trailers to rendering.commit.trailers (ADR-0060), close T293 - ([df9bb56](https://github.com/adaouat/heraut/commit/df9bb56de5f4ca43ac1625f4eb7c3e17c53b0b8f)) by @bchatard

- *(generators/native)* Namespace rendering.templates blocks into release.*/commit.* (ADR-0059), close T290 - ([e5204f7](https://github.com/adaouat/heraut/commit/e5204f7a3359f2bc76467a686e2997efa0fa538f)) by @bchatard


### 📚 Documentation

- *(adr)* Accept ADR-0057, close T283 — rendering.trailers - ([4a33560](https://github.com/adaouat/heraut/commit/4a33560c42994734986cbded9814bdeaa7bf0be2)) by @bchatard

- *(adr)* Accept ADR-0058, close T286 — default Co-Authored-By trailer - ([b700924](https://github.com/adaouat/heraut/commit/b700924584cdd2f077e223639d69fe46a6271cd3)) by @bchatard

- *(adr)* Namespace rendering.templates into release.*/commit.* (ADR-0059), close T289 - ([7e303ae](https://github.com/adaouat/heraut/commit/7e303ae46d19a7c2432934f39c507e57a8ba0337)) by @bchatard

- *(adr)* Move rendering.trailers to rendering.commit.trailers (ADR-0060), close T292 - ([97c5e84](https://github.com/adaouat/heraut/commit/97c5e84010e91422847fd0a889e807a069fca0e2)) by @bchatard

- Rendering.trailers spec, schema, sample config, guide, close T285 (ADR-0057) - ([f776d50](https://github.com/adaouat/heraut/commit/f776d50dc75b85106a46fe04f86dfe46f034f880)) by @bchatard

- Co-Authored-By built-in default — spec, sample config, guide, close T288 (ADR-0058) - ([c5dba17](https://github.com/adaouat/heraut/commit/c5dba17d841dcf8da1ba4e1dae5e161bdb162dda)) by @bchatard

- Namespace rendering.templates docs to release.*/commit.* (ADR-0059), close T291 - ([09802c3](https://github.com/adaouat/heraut/commit/09802c30bd24cb64efd0fc0bc88b75f096de2b21)) by @bchatard

- Move rendering.trailers docs to rendering.commit.trailers (ADR-0060), close T294 - ([1b0b38b](https://github.com/adaouat/heraut/commit/1b0b38bc77d411902d48b0d127104cb4990ecb1e)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(config)* Block the session-link commit trailer via commits.rules - ([0a5a9b8](https://github.com/adaouat/heraut/commit/0a5a9b8544510c2f384cc8d1a32636a9dcc57c93)) by @bchatard

<!-- heraut-release: v0.66.0 -->
## [0.66.0](https://github.com/adaouat/heraut/compare/v0.65.0..v0.66.0) - 2026-09-13

### 🚀 Features

- *(app)* Enforce commits.rules in VerifyCommit, close T281 (ADR-0056) - ([afc767d](https://github.com/adaouat/heraut/commit/afc767d2682016749e1427e3741f187090418b21)) by @bchatard

- *(config)* Add commits.rules schema and validation (T281, ADR-0056) - ([67c9248](https://github.com/adaouat/heraut/commit/67c92487c28f16105d788689ddf9d320d89832e2)) by @bchatard

- *(pipeline)* Thread active env into hook template context, close T278 - ([678c646](https://github.com/adaouat/heraut/commit/678c646700ba7e4868c4cb4aba415e9b76589341)) by @bchatard


### 📚 Documentation

- *(adr)* Accept ADR-0055, close T277 — env hook template variable decision - ([df3a393](https://github.com/adaouat/heraut/commit/df3a39380109408f73bd63d47571eeae17e0b117)) by @bchatard

- *(adr)* Accept ADR-0056, close T280 — commits.rules commit-message pattern rules - ([9cf2bc7](https://github.com/adaouat/heraut/commit/9cf2bc7f9dc2703c59f25cce8f82a9fbbac66396)) by @bchatard

- *(roadmap)* Add phase 45 — env hook template variable - ([5a7b264](https://github.com/adaouat/heraut/commit/5a7b2644c2dd5baa1c41934866fe4602058bac83)) by @bchatard

- Document {{ .Env }} hook template variable, close T279 - ([611eacf](https://github.com/adaouat/heraut/commit/611eacfb039c53bcd18cfbdf200f205227be20c6)) by @bchatard

- Add {{ .Env }} to remaining hook template-variable references (T279) - ([e0008c5](https://github.com/adaouat/heraut/commit/e0008c551aaf5c7772fd175cc60f48a73bb294ce)) by @bchatard

- Document commits.rules, close T282 (ADR-0056) - ([1ec0b22](https://github.com/adaouat/heraut/commit/1ec0b224d91d050910a5b19d4c5c08cd9640c2fd)) by @bchatard

<!-- heraut-release: v0.65.0 -->
## [0.65.0](https://github.com/adaouat/heraut/compare/v0.64.0..v0.65.0) - 2026-09-12

### 🚀 Features

- *(pipeline)* Select hook shell per GOOS, close T275 - ([844f865](https://github.com/adaouat/heraut/commit/844f865aba1f335b72b12afa932a4225b6243ee5)) by @bchatard


### 📚 Documentation

- *(adr)* Accept ADR-0054, close T274 — windows hook shell decision - ([e727ba5](https://github.com/adaouat/heraut/commit/e727ba5e9b1c34367266c63a1f25dec1c92f7580)) by @bchatard

- *(roadmap)* Add phase 44 — windows hook execution - ([a457f7c](https://github.com/adaouat/heraut/commit/a457f7c00693bffecc2fd24469f0190436c79494)) by @bchatard

- Add release pipeline and hook-position guide - ([8bf0e65](https://github.com/adaouat/heraut/commit/8bf0e65c825ca75eef57b577174cbab0f20ba3bf)) by @bchatard

- Sync hooks docs to per-OS shell execution, close T276 - ([b658750](https://github.com/adaouat/heraut/commit/b6587504ea9ed88e89086175b9a9ed688d28eafe)) by @bchatard

<!-- heraut-release: v0.64.0 -->
## [0.64.0](https://github.com/adaouat/heraut/compare/v0.63.0..v0.64.0) - 2026-09-11

### 🚀 Features

- *(cmd)* [**breaking**] Rename --version/--build override flags to --set-version/--set-build-id (T263) - ([bad4968](https://github.com/adaouat/heraut/commit/bad4968ad07fdb33a2290382b7e1acb3a806dcb4)) by @bchatard

- *(cmd)* [**breaking**] Scope CLI flags to commands that use them, not root - ([e048b82](https://github.com/adaouat/heraut/commit/e048b82c8dc7eb3e43a85367226916681903955f)) by @bchatard

- *(config)* Add hooks schema for release lifecycle commands (T267) - ([e533570](https://github.com/adaouat/heraut/commit/e5335701fce56b360d4d0a3718337a37871a6743)) by @bchatard

- *(pipeline)* Add hook execution helper via sh -c (T268) - ([e532e13](https://github.com/adaouat/heraut/commit/e532e13399877f3acb0e64074357b6d25610924a)) by @bchatard

- *(pipeline)* Wire pre_release/post_release hooks per platform (T270) - ([ee63143](https://github.com/adaouat/heraut/commit/ee63143d06856c7ec5c3e9c6c54fc5aeefa56893)) by @bchatard

- *(pipeline)* Render all six hooks during --dry-run (T271) - ([908a322](https://github.com/adaouat/heraut/commit/908a322d666c709092019b5041ca2b7e22bfda70)) by @bchatard

- *(pipeline,cmd)* Wire post_bump/pre_changelog/pre_tag/post_tag hooks (T269) - ([56e8908](https://github.com/adaouat/heraut/commit/56e8908eea3f69dd08093637ccbb1c3a462c05d8)) by @bchatard


### 🐛 Bug Fixes

- *(pipeline)* Use `--set-version` instead of `--version` - ([cb8deb4](https://github.com/adaouat/heraut/commit/cb8deb4aa9fb1e3fee3d9b0cc91fec269d28fd1b)) by @bchatard


### 📚 Documentation

- *(roadmap)* File Phase 43 and T267-T273 for release lifecycle hooks - ([8fcd0e1](https://github.com/adaouat/heraut/commit/8fcd0e1da5c4403e56ba082ee8255eb9d4dfe42c)) by @bchatard

- Commit release-hooks design, supersede exploration notes - ([d53c447](https://github.com/adaouat/heraut/commit/d53c447c52455c2dfd8aa3fee7b1c80b0a577424)) by @bchatard

- Add ADR-0053 and hooks reference, close release-hooks epic (T273) - ([4721571](https://github.com/adaouat/heraut/commit/4721571bad84fe1f38120488d80ab5e57e352d9c)) by @bchatard


### 🧪 Testing

- *(cmd)* Real-git-repo integration test for hook execution (T272) - ([82265b3](https://github.com/adaouat/heraut/commit/82265b38e8bfdc735c48da2c1637465dbeed9f59)) by @bchatard

<!-- heraut-release: v0.63.0 -->
## [0.63.0](https://github.com/adaouat/heraut/compare/v0.62.1..v0.63.0) - 2026-09-10

### 🚀 Features

- *(generators/native)* Credit every PR a first-time contributor opened - ([bdf5146](https://github.com/adaouat/heraut/commit/bdf514690b67bc153b41c1433b779cfb94213f3c)) by @bchatard

- *(versioning)* Add configurable per-commit bump-level overrides - ([9d18dbb](https://github.com/adaouat/heraut/commit/9d18dbb09baff76f3330f305b7784152157cb20c)) by @bchatard

<!-- heraut-release: v0.62.1 -->
## [0.62.1](https://github.com/adaouat/heraut/compare/v0.62.0..v0.62.1) - 2026-09-09

### 🐛 Bug Fixes

- *(generators/native)* Bound oldest scoped release against true prev tag - ([ca3baad](https://github.com/adaouat/heraut/commit/ca3baad140ffab46e74aa26d488fb8842eeee95f)) by @bchatard

- *(pipeline)* Run GPG-signing git calls through an interactive runner - ([1b6245e](https://github.com/adaouat/heraut/commit/1b6245e0d3d8218667679770e2e6bcd273f6892d)) by @bchatard

- *(scaffold)* Live-validate wizard fields config.Validate later rejects - ([63411bf](https://github.com/adaouat/heraut/commit/63411bf3ec4e0e871dd1225408c1c1e7710e75ee)) by @bchatard


### 🚜 Refactor

- *(versioning/tagfmt)* Bundle env/version/build into a Tokens struct - ([53b501f](https://github.com/adaouat/heraut/commit/53b501f4b6212069b0d485922d78aff8103d38c6)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add Phase 37/38 for version-bump and contributor gaps - ([13cc39d](https://github.com/adaouat/heraut/commit/13cc39d2c9465cd2fd73248f6f1253478d16d626)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Pin goreleaser to 2.18.0 - ([bf2069d](https://github.com/adaouat/heraut/commit/bf2069dc1b07f5405161e0bc8694ff559e2d8675)) by @bchatard

<!-- heraut-release: v0.62.0 -->
## [0.62.0](https://github.com/adaouat/heraut/compare/v0.61.0..v0.62.0) - 2026-08-31

### 🚀 Features

- *(generators/native)* Add visual separator before footer - ([8197117](https://github.com/adaouat/heraut/commit/8197117c1207f3481cf359e15093290cd97f2f7f)) by @bchatard

<!-- heraut-release: v0.61.0 -->
## [0.61.0](https://github.com/adaouat/heraut/compare/v0.60.0..v0.61.0) - 2026-08-31

### 🚀 Features

- *(generators/native)* Split footer block, always refresh preamble - ([f308c40](https://github.com/adaouat/heraut/commit/f308c406de303967504585f5dbaa612413ca6217)) by @bchatard

<!-- heraut-release: v0.60.0 -->
## [0.60.0](https://github.com/adaouat/heraut/compare/v0.59.0..v0.60.0) - 2026-08-31

### 🚀 Features

- *(generators/native)* Add title/subtitle document-level template blocks - ([fe13795](https://github.com/adaouat/heraut/commit/fe13795fd96ae978f6d4f246061060a0cf4b360b)) by @bchatard

- *(generators/native)* Extend title/subtitle blocks to release notes - ([69692fb](https://github.com/adaouat/heraut/commit/69692fb85279085564d62824534baa45e1ed8670)) by @bchatard

- *(generators/native)* Default footer credits heraut with version + timestamp - ([a8d243e](https://github.com/adaouat/heraut/commit/a8d243ebf5177e493b7501748d8aae67027943ed)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Correct stale comments and redundant error wraps - ([b5e9662](https://github.com/adaouat/heraut/commit/b5e96620bfdf1a0b930f77334ba4fbf39f9657b5)) by @bchatard

- *(generators/native)* Null empty/whitespace overrides for every block - ([dc29c50](https://github.com/adaouat/heraut/commit/dc29c50f8450ad249eff5dc42c3f81eb10d09719)) by @bchatard


### 🚜 Refactor

- *(generators/native)* Rename header block to release_header, release-notes to release_notes - ([a4380f1](https://github.com/adaouat/heraut/commit/a4380f11751478882fae02cdf2805d6d1ddd6ada)) by @bchatard


### 📚 Documentation

- *(cmd)* Drop stale generator-choice framing from --regenerate-changelog help - ([0cffdcf](https://github.com/adaouat/heraut/commit/0cffdcf8f1af07133f4b91ec0709e0009ee5f37b)) by @bchatard

- *(guides)* Fix title/subtitle worked example and link the guide from the index - ([645c2d6](https://github.com/adaouat/heraut/commit/645c2d693a180f8c86d65c85b962a248636a21b0)) by @bchatard

- *(roadmap)* Close out Phase 30 — title/subtitle template blocks - ([33daad3](https://github.com/adaouat/heraut/commit/33daad384d48d5ccecef29ad6cc1ccd4c700a014)) by @bchatard

- *(roadmap)* Correct Phase 30 note, file Phase 31 for the parked precedence gap - ([2744990](https://github.com/adaouat/heraut/commit/2744990ae24b15f912159100ff9404c582e6e575)) by @bchatard

- *(roadmap)* File and resolve T250 design spike for Phase 31 - ([ba5c6bd](https://github.com/adaouat/heraut/commit/ba5c6bdb802952dae7f55b6925a09e172cd875e9)) by @bchatard

- *(roadmap)* Close out T251 and Phase 31 - ([f2eb089](https://github.com/adaouat/heraut/commit/f2eb0893ad6fc5d72d485506ac8433931e93a19b)) by @bchatard

- *(specs)* Drop residual multi-generator framing - ([b5fe601](https://github.com/adaouat/heraut/commit/b5fe601f457f432d7705fde1de2ccdabf0d94eb7)) by @bchatard

- *(tasks)* Archive completed dedicated-roadmap task detail - ([27be298](https://github.com/adaouat/heraut/commit/27be29887ede557ed53ba5b58f7365672894003f)) by @bchatard

- *(tasks)* Archive roadmap.md's closed phases (348K -> 20K) - ([d94a216](https://github.com/adaouat/heraut/commit/d94a2163819144c08d37a5776a66246d040fc460)) by @bchatard

- Document title/subtitle blocks and the header/release-notes rename - ([1fb5648](https://github.com/adaouat/heraut/commit/1fb56485075451ef17992fd0bafc4ac58dcae85f)) by @bchatard

- Commit design spec + plan for changelog title/subtitle blocks - ([f4fe321](https://github.com/adaouat/heraut/commit/f4fe321ad374d6607a8923ead1bb62d9583e3393)) by @bchatard

- Fix stale block names, broken anchors, and sample examples - ([6d45b4c](https://github.com/adaouat/heraut/commit/6d45b4c3907ddff102e18e1d8a59ac84e0e12311)) by @bchatard

- Rework README for a user-first pitch, trim reference tables - ([ec1a10a](https://github.com/adaouat/heraut/commit/ec1a10a65ae2c35511f0562013c19e1b0915f9cc)) by @bchatard


### 🧪 Testing

- *(config)* Cover title/subtitle/release_header in schema fixtures - ([6c6e527](https://github.com/adaouat/heraut/commit/6c6e527db5193ae1b4564352b9320c2dc90e770c)) by @bchatard

<!-- heraut-release: v0.59.0 -->
## [0.59.0](https://github.com/adaouat/heraut/compare/v0.58.0..v0.59.0) - 2026-08-28

### 🚀 Features

- *(app,cmd)* Cocogitto-style recap on heraut commit verify - ([0fbf8cd](https://github.com/adaouat/heraut/commit/0fbf8cd2d195bcbafe9e88c75a607f2324304f6d)) by @bchatard

- *(app,pipeline)* Resolve rotating changelog output at generate time - ([992d692](https://github.com/adaouat/heraut/commit/992d6922f7e628b77161840aa009b8ae7f26764e)) by @bchatard

- *(cmd,app,generators/native)* Add heraut commit tickets - ([079c769](https://github.com/adaouat/heraut/commit/079c769afa83f90cc6730180e255b9d92af9bfc2)) by @bchatard

- *(config)* Validate rotation tokens in changelog.output - ([3dbb183](https://github.com/adaouat/heraut/commit/3dbb1838e845c7bb914d52e39c1fcc815eb8ccef)) by @bchatard

- *(config,app)* Add versioning.commit_message - ([92ff020](https://github.com/adaouat/heraut/commit/92ff0205fd563fe68fb094ca7f3a356d4cbdea9a)) by @bchatard

- *(generators/native)* Add dedicated ticket template block - ([1b3847a](https://github.com/adaouat/heraut/commit/1b3847a701832af701e036f41d69702614a59189)) by @bchatard

- *(versioning/calver)* Add rotation bucket-key + tag-scoping regex helpers - ([e482873](https://github.com/adaouat/heraut/commit/e482873df1cf7de461b43953ec7555bf924c4849)) by @bchatard

- *(versioning/semver)* Add MAJOR/MINOR extraction helper - ([b226cdb](https://github.com/adaouat/heraut/commit/b226cdb0d67a1969e0e63868c13617f5e1fc7e51)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Treat driver-less forges as non-resolvable publish targets - ([b99b840](https://github.com/adaouat/heraut/commit/b99b8404f6032415bf9df4841da8a78f3ece2fe2)) by @bchatard

- *(app)* Apply tag_prefix/tag_format to --version and --build overrides - ([648a08b](https://github.com/adaouat/heraut/commit/648a08bb12a7bc710a6a4f607c3e9016af29ed96)) by @bchatard

- *(app)* Make target-declared release assets lenient too - ([35c3119](https://github.com/adaouat/heraut/commit/35c3119cb306375d9caefd6de70bba6641765ade)) by @bchatard

- *(app)* Wire up per-driver rendering.excludes - ([d50b8b5](https://github.com/adaouat/heraut/commit/d50b8b5b9586e1aad60b1f428ca75872a0f2e6e5)) by @bchatard

- *(cmd)* Require --force to overwrite an existing config with init --defaults - ([b203628](https://github.com/adaouat/heraut/commit/b203628e5780a08e552beef8e488e97eab07445e)) by @bchatard

- *(cmd)* Print version next/current config errors to stderr - ([a8e5d07](https://github.com/adaouat/heraut/commit/a8e5d070760f40226c5069f2e5d4a88287976101)) by @bchatard

- *(cmd)* Stop repeating the detailed error in fang's error panel - ([a23eafd](https://github.com/adaouat/heraut/commit/a23eafd98e0776fd7b45c486e071db703596812e)) by @bchatard

- *(config)* Validate root versioning.bump enum and sprint requiredness - ([6bfa750](https://github.com/adaouat/heraut/commit/6bfa750edb49e86abfb7ef02ab768b36a0bad4cd)) by @bchatard

- *(config,app)* Default-populate per-env release.notes (ADR-0046 gap) - ([bc52c66](https://github.com/adaouat/heraut/commit/bc52c668b25c2ca6276edf13f40a004ba5726e9b)) by @bchatard

- *(versioning/perenv)* Skip pre-release tags when promoting - ([2f32b1a](https://github.com/adaouat/heraut/commit/2f32b1abf230fd4c92a2ee8f72f98527bc05486d)) by @bchatard


### 📚 Documentation

- *(adr)* Reconcile README index and stale ADR bodies - ([5589f6d](https://github.com/adaouat/heraut/commit/5589f6debc4bd6c7f4588c1c970a9c915fb70f0a)) by @bchatard

- *(adr)* Document changelog rotation — schema, sample, spec, ADR-0047 - ([93f6d58](https://github.com/adaouat/heraut/commit/93f6d586f3fe8e74c65a91a8aabfe2aaf0d2eb5f)) by @bchatard

- *(roadmap)* File T221 — publish-target driver-support awareness - ([ba7d887](https://github.com/adaouat/heraut/commit/ba7d8876e0ad3c0805a5873f354e61e12675b76f)) by @bchatard

- *(roadmap)* File T222-T238 — documentation vs. code audit reconciliation - ([0ce48a7](https://github.com/adaouat/heraut/commit/0ce48a7c691dd2f61988ee83bd11833072a76d10)) by @bchatard

- *(roadmap)* Fix stale overview - cog, three generators, cliff tooling - ([9887c14](https://github.com/adaouat/heraut/commit/9887c1443ab32b475cf3c981ef95f0d0128c68c5)) by @bchatard

- *(roadmap)* Replace stale Architecture section with a CLAUDE.md pointer - ([1c70b36](https://github.com/adaouat/heraut/commit/1c70b36a59013e4d5b6e87e3bf4b687be413bf2a)) by @bchatard

- *(roadmap)* File T239-T243 - commit tooling enhancements - ([6022a43](https://github.com/adaouat/heraut/commit/6022a43ce798d856b74ac9a1716b3c6369acc188)) by @bchatard

- *(roadmap)* Settle T243 design — rotating changelog file naming - ([6c4015f](https://github.com/adaouat/heraut/commit/6c4015f9cbd1506bf9e785201e721d3bf0e87081)) by @bchatard

- *(rules)* Reconcile .claude/rules with current architecture - ([75ba74a](https://github.com/adaouat/heraut/commit/75ba74aa6e82e762faaef96b65cb32b0519fc181)) by @bchatard

- *(schema)* Fix stale ScopeRule.remove and git-cliff references - ([4d3b988](https://github.com/adaouat/heraut/commit/4d3b9889e9b8caa6c08ea53535ed33d66a9cf1d9)) by @bchatard

- *(specs)* Reconcile 01-overview.md with current architecture - ([7aa063c](https://github.com/adaouat/heraut/commit/7aa063c522437de97f817227f81e14ebeb2fe6df)) by @bchatard

- *(specs)* Reconcile 02-configuration.md with current config model - ([60e0ea3](https://github.com/adaouat/heraut/commit/60e0ea3770ee919378cb4cf26f0bf3476abf1cbb)) by @bchatard

- *(specs)* Reconcile 03-commands.md with current CLI behavior - ([e89f1c9](https://github.com/adaouat/heraut/commit/e89f1c9c849b0df263ead60ead10acc466c8928f)) by @bchatard

- *(specs)* Reconcile 04-versioning.md with resolver behavior - ([6c44ac5](https://github.com/adaouat/heraut/commit/6c44ac58df8644dd054d4165b5ff0546ab6aa0ab)) by @bchatard

- *(specs)* Reconcile 05-generators-and-platforms.md with current drivers - ([3a869ef](https://github.com/adaouat/heraut/commit/3a869efeccbb7630b4da4e7cbb53d5c738d549e6)) by @bchatard

- *(specs)* Reconcile 06-dx-and-testing.md with current test/CI setup - ([5b349fe](https://github.com/adaouat/heraut/commit/5b349fe2d0584fb8e85a668cc8001448c3af7a65)) by @bchatard

- Reconcile CLAUDE.md and README.md with current architecture - ([0c8d0ad](https://github.com/adaouat/heraut/commit/0c8d0ad9e53b76cfef640a266a6236ac9b21fe44)) by @bchatard

- Fix remaining docs-audit nits (schema URL, check config, zero-config example) - ([9f1d71a](https://github.com/adaouat/heraut/commit/9f1d71a608448ba6e611bde0263d6b6559ba3a88)) by @bchatard


### 🧪 Testing

- *(app)* Real-git-repo proof of changelog rotation across a period boundary - ([79eb3d7](https://github.com/adaouat/heraut/commit/79eb3d7839c7a1d2a6bcf0b21c6ead2fcd341568)) by @bchatard


### 💼 Other

- Bump Go toolchain to 1.27, forge to v0.17.4 - ([427da07](https://github.com/adaouat/heraut/commit/427da0781da967ddeda7d121a7f76906e080db36)) by @bchatard

<!-- heraut-release: v0.58.0 -->
## [0.58.0](https://github.com/adaouat/heraut/compare/v0.57.0..v0.58.0) - 2026-08-26

### 🚀 Features

- *(config,app)* Release block atomicity — default-populate notes, drop T214 gate - ([d6559bc](https://github.com/adaouat/heraut/commit/d6559bca030c732c49245992708cee39899f221f)) by @bchatard

- *(config,app)* Rename per-env disable_notes to disable_release - ([80de909](https://github.com/adaouat/heraut/commit/80de9096c3550f7b54e106f77296417f737094b0)) by @bchatard

- *(scaffold)* Collapse wizard notes/publish questions into one - ([a871e70](https://github.com/adaouat/heraut/commit/a871e70f637565eb6887c7cf8833760c92807718)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Notes-only release config no longer synthesizes a publish target - ([3452198](https://github.com/adaouat/heraut/commit/345219817f1b09148b466c633dfdad28d188734d)) by @bchatard

- *(forge/gitlab)* Anchor GraphQL enrichment on the real range tip - ([c8c9794](https://github.com/adaouat/heraut/commit/c8c9794829570a717c6552b6a3318f90fe85076c)) by @bchatard

- *(platforms/gitlab)* Trust CI autologin for a self-hosted target matching CI_SERVER_URL - ([9931092](https://github.com/adaouat/heraut/commit/9931092a100ade0c2f8b16e2042e94667434a5b4)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0046 — release block is one intent, not two - ([ba8c162](https://github.com/adaouat/heraut/commit/ba8c16296d3d0c9d4f0e11eee4f4449683dbd201)) by @bchatard

- *(config)* Document release block atomicity in spec, sample, schema - ([233db19](https://github.com/adaouat/heraut/commit/233db1939fa77b424cd6b15a3810c3ba87f084ff)) by @bchatard

- *(roadmap)* File T214/T215 — publish-target synthesis and self-hosted CI regression - ([e4a497e](https://github.com/adaouat/heraut/commit/e4a497ec3c7d81ed7dd176c1abfd5591735b6e7f)) by @bchatard

- *(roadmap)* Close out T215 and T214 - ([15c129b](https://github.com/adaouat/heraut/commit/15c129bd587a62b4f61a993a20663454f98ab492)) by @bchatard

- *(roadmap)* Approve release config atomicity design, file T216-T220 - ([26484c0](https://github.com/adaouat/heraut/commit/26484c0d93644f040f7002ca8a5a894d69284bc5)) by @bchatard

<!-- heraut-release: v0.57.0 -->
## [0.57.0](https://github.com/adaouat/heraut/compare/v0.56.0..v0.57.0) - 2026-08-22

### 🚀 Features

- *(app)* Build publish platforms from resolved forge identities (T163) - ([83b6622](https://github.com/adaouat/heraut/commit/83b662273898d8ac74d842e35ab1cddfee8f25e9)) by @bchatard

- *(app)* Empty ContentDriver.Generator builds native - ([cbe2670](https://github.com/adaouat/heraut/commit/cbe26702272a69a4929b79a42aa5beb616a7ce72)) by @bchatard

- *(cmd)* Remove the heraut cliff command - ([bd309d7](https://github.com/adaouat/heraut/commit/bd309d779c9dbd03bf9998fa4680651c41b1a639)) by @bchatard

- *(cmd)* Remove heraut check cliff and the git-cliff/communique runtime probes - ([2580336](https://github.com/adaouat/heraut/commit/258033613eec8e7b164c053376e93ad5300cfe99)) by @bchatard

- *(config)* Add EffectiveTargets with per-env replacement (T163) - ([db371de](https://github.com/adaouat/heraut/commit/db371de411dfa2b9b505584d9e6f7eb5930fa593)) by @bchatard

- *(config)* [**breaking**] Publish via release.targets, remove release.platforms (T163) - ([366906b](https://github.com/adaouat/heraut/commit/366906b1a5bb528fb9aa0a01311d083d98dadbe6)) by @bchatard

- *(config)* Reject generator:/config: keys, native is now implicit - ([5a5a069](https://github.com/adaouat/heraut/commit/5a5a0697683a396d1999f23a9a7b83eda05aaf51)) by @bchatard

- *(forge)* Export DetectForWizard for wizard platform pre-fill - ([997d538](https://github.com/adaouat/heraut/commit/997d538b039159b1e07439ad9e17edaad1a954b1)) by @bchatard

- *(scaffold)* Pre-fill platform type from CI/git-origin detection - ([cc17e28](https://github.com/adaouat/heraut/commit/cc17e281e60ef052bb115e8ddefb1d618f6aebe7)) by @bchatard

- *(scaffold)* Decouple platform setup from notes generation - ([dc01655](https://github.com/adaouat/heraut/commit/dc01655b0a3dd61b8d60fcaf28a54267f9b0928f)) by @bchatard

- *(scaffold)* Add api_mode prompt for GitLab platforms - ([abc399b](https://github.com/adaouat/heraut/commit/abc399be5362dba5aa00738dd838500f49b1306c)) by @bchatard

- *(scaffold)* Add enrichment policy/forge prompts - ([d377486](https://github.com/adaouat/heraut/commit/d3774861feb90fcbc07c9019f38c75416bae14ea)) by @bchatard

- *(schema)* Drop generator/config from ContentDriver - ([8d141e3](https://github.com/adaouat/heraut/commit/8d141e39b577e215be029598267d0610bd6384ab)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Only fail a release when forge resolution is consumed (T163) - ([b7199ca](https://github.com/adaouat/heraut/commit/b7199caa3848ed7725dc5f533c65fc7a9e2673cc)) by @bchatard

- *(app)* Label zero-config publish targets and prove assets propagation (I2, I3) - ([9213fa8](https://github.com/adaouat/heraut/commit/9213fa83807ff55abe8e97042358ab7d39809f06)) by @bchatard

- *(app)* Warn instead of failing check when no publishing is configured (T172) - ([7bf144e](https://github.com/adaouat/heraut/commit/7bf144eae01275829a4840b609d6559586172055)) by @bchatard

- *(app)* Degrade instead of hard-fail on forge resolution errors - ([aba0877](https://github.com/adaouat/heraut/commit/aba08777a5dbcb807b5288223bcc293efdc04920)) by @bchatard

- *(config)* Validate/normalize forges[].base_url and per-env targets (C1, I4) - ([38da631](https://github.com/adaouat/heraut/commit/38da631d7f842830a5d306212668ae070b7add40)) by @bchatard

- *(config)* Reject unsatisfiable release.targets and fix the migration hint (T171) - ([6da4139](https://github.com/adaouat/heraut/commit/6da41397631b67df7cd3ab238abc8edda5733a3c)) by @bchatard

- *(config)* Detect target/forge collisions by normalized destination (T171) - ([fbcf50a](https://github.com/adaouat/heraut/commit/fbcf50a19b35a1258d7ec7bf80f4426837f255d0)) by @bchatard

- *(config)* Reject forges: entries that resolve to the same destination - ([fcd6d61](https://github.com/adaouat/heraut/commit/fcd6d611f016305dca423c24425e1eafaf0624d7)) by @bchatard

- *(config)* Drop the generator-required check — can't wait for T180 - ([d79fdb5](https://github.com/adaouat/heraut/commit/d79fdb501f6bae6ef70ab5356a11e913c39ed1fb)) by @bchatard

- *(forge/gitlab)* Render the author handle from the email local-part (T170) - ([95b8fc9](https://github.com/adaouat/heraut/commit/95b8fc9011db6af4eaa7bc0ec2f85ccb7fc33eed)) by @bchatard

- *(scaffold)* Preserve commits.enrichment_forge across heraut init reruns (I7) - ([ea42609](https://github.com/adaouat/heraut/commit/ea426091a446c8633a773aee8895d836e180162a)) by @bchatard

- *(scaffold)* Stop heraut init from generating unloadable configs - ([9ffd37d](https://github.com/adaouat/heraut/commit/9ffd37dd9a4b8db33c51fea352fe5a1d8932af7a)) by @bchatard

- *(scaffold)* Stop pre-selecting "None" for existing changelog/notes - ([90d94ad](https://github.com/adaouat/heraut/commit/90d94ad69e1598b683996ac0b03b5da822cde427)) by @bchatard

- *(scaffold)* Clear platforms when publish is declined - ([160e805](https://github.com/adaouat/heraut/commit/160e8051ee9fd3b2419ca177207722d75115a3b2)) by @bchatard

- *(scaffold)* Re-seed TokenEnv/APIMode from snapshot before Step 3 - ([32d6d39](https://github.com/adaouat/heraut/commit/32d6d39007066186ba1f6441de5f0d67eb092a25)) by @bchatard


### 🚜 Refactor

- *(app)* P3 cleanup cluster — dead guard, nil panic, double resolution, dedup - ([733e4af](https://github.com/adaouat/heraut/commit/733e4af2663a11a5ae1d3698293e23e241f5e17c)) by @bchatard

- *(app)* Collapse buildGenerator to native-only, delete usesNative - ([eec5e62](https://github.com/adaouat/heraut/commit/eec5e62323f29cd8d79fe6d53ee3053ca75d42e0)) by @bchatard

- *(config)* Drop generator-required/enum validation - ([4bc1448](https://github.com/adaouat/heraut/commit/4bc14484f59ce9e7ff5b82c247af82ca9a76fbe1)) by @bchatard

- *(config)* Drop template/tickets/rendering generator gates - ([11c2336](https://github.com/adaouat/heraut/commit/11c2336fdc2878b6a52ee9bba113bff320fe0f7e)) by @bchatard

- *(config)* Drop MergeContentDriver's generator-switch branch - ([b1643d6](https://github.com/adaouat/heraut/commit/b1643d6ee1fd92fc4ace36fb92f28f4632b35c8a)) by @bchatard

- *(config)* Delete gitcliff/communique packages and ContentDriver.Generator/.Config fields - ([3c82886](https://github.com/adaouat/heraut/commit/3c82886f9d00ce4aad643ee315280fa4e9c208e6)) by @bchatard

- *(generators)* Delete gitcliff/communique packages (T188) - ([3636186](https://github.com/adaouat/heraut/commit/3636186b09f08b89064b507f7332a65dfb0845bc)) by @bchatard

- *(port,app,config,pipeline,platforms)* Drop git-cliff leftovers from final review - ([31d164f](https://github.com/adaouat/heraut/commit/31d164f3675d031a8e12d15add7e91ab89ee2dc2)) by @bchatard

- *(scaffold)* Replace decorative generator selects with confirms - ([49308cd](https://github.com/adaouat/heraut/commit/49308cd856c19b0a3e0bda5eb0efd295bbff15ac)) by @bchatard

- *(scaffold)* Rename Answers.RemoteMetadata to EnrichmentPolicy - ([5dc546e](https://github.com/adaouat/heraut/commit/5dc546e1482356edef1e84dd4b5f36dd6c606add)) by @bchatard

- *(scaffold)* Unify platform-snapshot-matching into one lookup - ([2ba6942](https://github.com/adaouat/heraut/commit/2ba69420e34af85c3607cc302f7724f4b74f53b9)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0045, native as heraut's sole content generator - ([ab268eb](https://github.com/adaouat/heraut/commit/ab268eb40f256d60d67108ff4bb79ba09951e37a)) by @bchatard

- *(adr)* Drop git-cliff/communique from ADR-0016's bundled-CLI inventory - ([b355617](https://github.com/adaouat/heraut/commit/b3556172f90d9f6f034f46e5794eeb5a594f0b63)) by @bchatard

- *(ci)* Fix stale git-cliff attribution in release.yml comments - ([59beeac](https://github.com/adaouat/heraut/commit/59beeac935246a8b7f667772e4503eb2ace452bc)) by @bchatard

- *(claude,specs,adr)* Drop git-cliff leftovers from final review - ([dc0861f](https://github.com/adaouat/heraut/commit/dc0861fca1080a69ea4b5f882ba7a4dc818462cc)) by @bchatard

- *(cmd)* Fix CLAUDE.md staleness left by heraut cliff/check cliff removal - ([8b74989](https://github.com/adaouat/heraut/commit/8b7498979c21967f9b328449beaa54740a98e330)) by @bchatard

- *(generators/gitcliff)* Document required policy's forge-resolution gap - ([c229863](https://github.com/adaouat/heraut/commit/c2298631e6768b4da9940103d8dadfb9d9d4f6cb)) by @bchatard

- *(guides)* Fix broken git-cliff example in mobile-ci-tagging guide - ([90053b2](https://github.com/adaouat/heraut/commit/90053b2b959a165dd3c723cc26efd4e66b154545)) by @bchatard

- *(plans)* P3 — publishing via release.targets (T163) - ([126a35d](https://github.com/adaouat/heraut/commit/126a35daf5e57ba3c30f00fd1674eb22631293b3)) by @bchatard

- *(plans)* Forge hardening — user-facing fixes (T169–T173) - ([72461c6](https://github.com/adaouat/heraut/commit/72461c686b4a4b0b96b9231494b33d5754d7a5d5)) by @bchatard

- *(plans)* Add native-only-generator Phase B implementation plan - ([208eba7](https://github.com/adaouat/heraut/commit/208eba77126d80ba511bc4ac0aaea6cd90b001e4)) by @bchatard

- *(plans)* Add Phase C implementation plan (T195-T202) - ([8d6f607](https://github.com/adaouat/heraut/commit/8d6f607db1d21a4ef9a5c15cf7115e13865147e7)) by @bchatard

- *(port)* Mark Forge's link methods as reserved surface, drop dead lc param - ([e74ef87](https://github.com/adaouat/heraut/commit/e74ef8783bf65d5c89fa897e94162bf2bd461009)) by @bchatard

- *(readme)* Fix versioning.prefix -> tag_prefix in the quickstart - ([b42516f](https://github.com/adaouat/heraut/commit/b42516f3fc8a82143f2c7b579b2f8aa473f9872b)) by @bchatard

- *(readme)* Drop git-cliff/communique, native is heraut's sole generator - ([c4cf2d8](https://github.com/adaouat/heraut/commit/c4cf2d8b330d7b215c910585732db6b8ed654a84)) by @bchatard

- *(roadmap)* Log T171-T173 from P3's final review - ([de6d293](https://github.com/adaouat/heraut/commit/de6d293e63463d3c9fab9ed4300863a11ea3d776)) by @bchatard

- *(roadmap)* Log T174 — required policy unenforced for git-cliff - ([1b2f56a](https://github.com/adaouat/heraut/commit/1b2f56a97cd67e146f0af8e0c9c55256744da10d)) by @bchatard

- *(roadmap)* Log T175/T176 from the hardening final review - ([7ca0450](https://github.com/adaouat/heraut/commit/7ca0450edf328086bc8a5278bc2389d8e6ff3a2e)) by @bchatard

- *(roadmap)* Open Phase 2.5 — remove the git-cliff package - ([f0836b6](https://github.com/adaouat/heraut/commit/f0836b6f2ac1484c657420c368a2eb5fc38eb818)) by @bchatard

- *(roadmap)* Close out Phase A with final-review findings + Phase B scope - ([79fbd73](https://github.com/adaouat/heraut/commit/79fbd73b1686d6e5f28eb9d660a9d6ff835e37be)) by @bchatard

- *(roadmap)* Mark T185 complete (buildGenerator collapse) - ([739405e](https://github.com/adaouat/heraut/commit/739405e64822c8ae99d8e52c56c442c17c8c87c3)) by @bchatard

- *(roadmap)* Mark T186 complete (delete heraut cliff command) - ([11eb39c](https://github.com/adaouat/heraut/commit/11eb39cb33e27c22a39b9ce5df79e0fd233fe0d2)) by @bchatard

- *(roadmap)* Mark T187 complete (delete heraut check cliff) - ([f6383c1](https://github.com/adaouat/heraut/commit/f6383c17e8f7362b8b3e7a487e3464b63f2fd08e)) by @bchatard

- *(roadmap)* Mark T188 complete (delete gitcliff/communique packages) - ([efa50aa](https://github.com/adaouat/heraut/commit/efa50aad0161020f2c56c9924089b06af96638fb)) by @bchatard

- *(roadmap)* Mark T189 complete (remove smoke-test docs) - ([8a13517](https://github.com/adaouat/heraut/commit/8a13517d543a46ae3042f3685afc51a756521828)) by @bchatard

- *(roadmap)* Mark T190 complete (rewrite README.md) - ([56baefb](https://github.com/adaouat/heraut/commit/56baefbb6195c21f36c8ecb298c0404e50308861)) by @bchatard

- *(roadmap)* Mark T191 complete (rewrite specs/02 table) - ([0393ff5](https://github.com/adaouat/heraut/commit/0393ff58b7273dedbf43701a72f59c44922cb6b6)) by @bchatard

- *(roadmap)* Mark T192 complete (rewrite specs/05) - ([463e2ab](https://github.com/adaouat/heraut/commit/463e2ab7e8a359e2c910b9c32b4157bfa58734cb)) by @bchatard

- *(roadmap)* Drop git-cliff/communique from the build-roadmap intro line - ([5fc4522](https://github.com/adaouat/heraut/commit/5fc45222f6e1bf37cc8e08d973cc51f1eef9846b)) by @bchatard

- *(roadmap)* Mark T193 complete (roadmap.md intro line) - ([eb7f292](https://github.com/adaouat/heraut/commit/eb7f292e782eefa7d9ac863b92781751e7db7fc4)) by @bchatard

- *(roadmap)* Mark T194 complete, close out Phase B (native-only-generator epic) - ([a2d06d5](https://github.com/adaouat/heraut/commit/a2d06d5ff1782dbaa4406149619776adac64508f)) by @bchatard

- *(roadmap)* Close out Phase B with final-review outcome + Phase C scope note - ([e621910](https://github.com/adaouat/heraut/commit/e6219109c319f65405bc7b4888da966610ad1c47)) by @bchatard

- *(roadmap)* Register Phase C tasks (T195-T202), point T164 at it - ([fda4fce](https://github.com/adaouat/heraut/commit/fda4fce58ec4c56d9cb195389cabc8fa37c2ed0e)) by @bchatard

- *(roadmap)* Mark T203 done - ([d300857](https://github.com/adaouat/heraut/commit/d300857a41bb9283a3bb41263c3e265390a96399)) by @bchatard

- *(roadmap)* File T204 to unify platform-snapshot-matching algorithms - ([29c37dd](https://github.com/adaouat/heraut/commit/29c37dd59d4440a82a0a784853c8a48e617c6c4b)) by @bchatard

- *(roadmap)* Mark T204 done - ([af3d0e6](https://github.com/adaouat/heraut/commit/af3d0e6335e27bfc9cf782951b5f006683a9420d)) by @bchatard

- *(roadmap)* File T205-T208 for Phase D infra housekeeping - ([16d0f5e](https://github.com/adaouat/heraut/commit/16d0f5e0063acc44eaf49c456685e06a81a56fca)) by @bchatard

- *(roadmap)* Close out Phase D and the native-only-generator epic - ([54125ff](https://github.com/adaouat/heraut/commit/54125ff91565e59906d6b5a1564cbaa71cef7ca1)) by @bchatard

- *(roadmap)* File T212 and correct Phase D's closing-summary overstatement - ([269f00d](https://github.com/adaouat/heraut/commit/269f00d5101b09780f462cc49d18f6d109ac9a0f)) by @bchatard

- *(sample)* Drop generator:/config: from heraut.sample.yml and README - ([37a8bd5](https://github.com/adaouat/heraut/commit/37a8bd5e397e5c617250af754e8f80fd068fbe39)) by @bchatard

- *(sample)* Fix broken tag_pattern comment nesting under release.notes - ([78b91be](https://github.com/adaouat/heraut/commit/78b91be0b9cf961aea74717994dcc6932a8ccce8)) by @bchatard

- *(scaffold)* Fix stale test name, comments, and layer-rule table - ([a214151](https://github.com/adaouat/heraut/commit/a21415138766ad0fdd02e0351b10d453d74af8fb)) by @bchatard

- *(specs)* Design P3 — publishing config unification (release.targets) - ([b5c1f31](https://github.com/adaouat/heraut/commit/b5c1f3110cfb4c4fdeaee39d021249e98ae71e30)) by @bchatard

- *(specs)* Fix self-hosted auto-detection fallback chain claims - ([063564a](https://github.com/adaouat/heraut/commit/063564a3d316d1b3cfb952eda9bfb191da6a773a)) by @bchatard

- *(specs)* Drop generator/config fields from Spec 02's content-generation table - ([1542d38](https://github.com/adaouat/heraut/commit/1542d380f42634fabcc32bd51210a158ecc8556c)) by @bchatard

- *(specs)* Fix stale generator: naming-convention example in Spec 02 - ([bd9ac7b](https://github.com/adaouat/heraut/commit/bd9ac7b47f85f56c5290e3154dc87816b634d8b7)) by @bchatard

- *(specs)* Rewrite Spec 05 for native as heraut's sole generator - ([e65dac9](https://github.com/adaouat/heraut/commit/e65dac9a7ac67039088d54a587d06d7ef69f24db)) by @bchatard

- *(specs)* Fix heading-depth inconsistency under Spec 05's native section - ([00cc496](https://github.com/adaouat/heraut/commit/00cc4967bc008e538e5e80e6e2f2727cadd5f77a)) by @bchatard

- *(specs)* Add Phase C wizard design (native-only-generator epic) - ([8ebb385](https://github.com/adaouat/heraut/commit/8ebb385d4f0d6cedf6ac704fd7ad876f827898b3)) by @bchatard

- *(specs)* Correct Phase C spec — keep the first-forge fallback - ([0bbf6d4](https://github.com/adaouat/heraut/commit/0bbf6d48cf61cf7d4ade3c9488a38092de69533b)) by @bchatard

- *(specs)* Correct Phase C spec — keep parseRemoteProject too - ([285f81f](https://github.com/adaouat/heraut/commit/285f81ffc222bdc6f38e8dc556d7cb78462cff60)) by @bchatard

- *(specs)* Correct Phase C spec — no forced default-seeding - ([2851654](https://github.com/adaouat/heraut/commit/2851654cae50e15f5011a57ebecf1d23fefa4888)) by @bchatard

- *(specs)* Drop heraut cliff / git-cliff / communique from specs 01, 03, README - ([73164ee](https://github.com/adaouat/heraut/commit/73164ee6bb71cc05aaa9a532aa97a921c3a7984c)) by @bchatard

- *(specs)* Drop the last generator: native keys from spec 05's examples - ([1ba7a6e](https://github.com/adaouat/heraut/commit/1ba7a6e30190323b2b8de4e2a34f4535eaa97748)) by @bchatard

- *(superpowers)* Design — drop git-cliff and communique, native only - ([6eca7cb](https://github.com/adaouat/heraut/commit/6eca7cbeb0db96ee7d27dde197ab0cedd6610782)) by @bchatard

- *(superpowers)* Implementation plan for Phase A config cutover - ([f526dd9](https://github.com/adaouat/heraut/commit/f526dd9211ba9676edf353303b447e04b72eb1a4)) by @bchatard

- *(superpowers)* Amend Phase A plan — split T178 into 2a/2b - ([cd6158a](https://github.com/adaouat/heraut/commit/cd6158ad904ff9cb012ea14e73946b4835a37b86)) by @bchatard

- *(superpowers)* Amend Phase A plan — add T178c for internal/scaffold - ([d2de63b](https://github.com/adaouat/heraut/commit/d2de63ba09bba4132a622924e8b1e072d78bcd2b)) by @bchatard

- *(superpowers)* Amend Phase A plan — Task 2a's own scope surfaced 3 more gaps - ([6deb79d](https://github.com/adaouat/heraut/commit/6deb79d0d0441737e89269242a6a9b7702947165)) by @bchatard

- *(superpowers)* Amend Phase A plan — Task 2b found a T179 dependency + a second fixture copy - ([7b46616](https://github.com/adaouat/heraut/commit/7b46616fe1d98d012a3697bb003aa2d3590d5c90)) by @bchatard

- *(superpowers)* Amend Phase A plan — T178c's own test needs one fix - ([8e9a2a0](https://github.com/adaouat/heraut/commit/8e9a2a0829c85a82236884f1f6d8aa605cd08f3f)) by @bchatard

- *(testing)* Drop the git-cliff real-CLI smoke-test exception - ([2952385](https://github.com/adaouat/heraut/commit/29523850dc25d97fedf09be3f72adf805e664c68)) by @bchatard

- Migrate release.platforms references to forges/release.targets - ([edf9054](https://github.com/adaouat/heraut/commit/edf905402a2435402c301862874c90df4e0416df)) by @bchatard

- Fix sample.yml indentation drift and document zero-config GH_TOKEN need (I6, I5) - ([003723e](https://github.com/adaouat/heraut/commit/003723e2403024558c7e09042060e3bab50c13f9)) by @bchatard

- Document self-hosted enrichment requirement and fix ADR drift (T169) - ([04a40f4](https://github.com/adaouat/heraut/commit/04a40f403af9e02b4728728b2362dfbc0dd38ce6)) by @bchatard

- Correct Degraded() claim in T169's self-hosted enrichment note - ([d10581f](https://github.com/adaouat/heraut/commit/d10581f61b3cce191074c76492fe1fbce130b1d6)) by @bchatard

- Scope T169 enrichment claims per generator, fix stale glab transport - ([1d5c1d1](https://github.com/adaouat/heraut/commit/1d5c1d17d08e3c649ff11b222afff919fed16eab)) by @bchatard


### 🧪 Testing

- *(app)* Cover the forges-configured half of the check warn/error rule (T172) - ([66bb1bd](https://github.com/adaouat/heraut/commit/66bb1bd52e7a387b5d96fb10278dce4742ed734a)) by @bchatard

- *(cmd)* Fix collateral damage from the generator:/config: cutover - ([149a2b0](https://github.com/adaouat/heraut/commit/149a2b0ab34f4923494cd77c59ce91445bd44714)) by @bchatard

- *(config)* Tighten two migration/validator assertions - ([e13b620](https://github.com/adaouat/heraut/commit/e13b6204c4cf19ba4d81e9dbc353e84d740f804b)) by @bchatard

- *(config)* Fix collateral damage from the generator:/config: cutover - ([3018320](https://github.com/adaouat/heraut/commit/3018320064569c1918485e48403134c698ca6186)) by @bchatard

- *(config)* Guard docs/heraut.sample.yml against nil changelog/notes - ([40bbe31](https://github.com/adaouat/heraut/commit/40bbe31e1f69bb025c0e10ee22ba92b5498eb41d)) by @bchatard

- *(scaffold)* Add regression test for publish-decline platform clearing - ([4a120ec](https://github.com/adaouat/heraut/commit/4a120ec8c3c28e4b27cfbc026a8d548b32817d28)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(docker)* Drop git-cliff/communique from the bundled image - ([6281cdf](https://github.com/adaouat/heraut/commit/6281cdf70f64947709ea10482fdaab714bb1c87e)) by @bchatard

- *(mise)* Drop the git-cliff dev-toolchain pin - ([d65d6bc](https://github.com/adaouat/heraut/commit/d65d6bc8e6be006286dde41c0d14be02434b2d7f)) by @bchatard

- *(renovate)* Drop orphaned git-cliff/communique custom managers - ([6f3f1cf](https://github.com/adaouat/heraut/commit/6f3f1cff30c96188f685c2f55c02b7f2cb494f6d)) by @bchatard

- *(scaffold)* Delete dead git-cliff scaffold helper - ([472fa07](https://github.com/adaouat/heraut/commit/472fa076e2b0a8a98d59df6ff89701fe5f4dc282)) by @bchatard


### 💼 Other

- *(deps)* Drop go-toml/v2, orphaned since the gitcliff generator's removal - ([cbf15a9](https://github.com/adaouat/heraut/commit/cbf15a9e7a6cb415d57443efd8b266a95358448d)) by @bchatard

- *(deps)* Bump forge to v0.17.3 - ([4821c90](https://github.com/adaouat/heraut/commit/4821c908eabb3c03415d132641f75ad69e966b9a)) by @bchatard

<!-- heraut-release: v0.56.0 -->
## [0.56.0](https://github.com/adaouat/heraut/compare/v0.55.0..v0.56.0) - 2026-07-27

### 🚀 Features

- *(forge/azure)* Implement port.Forge and retire the enrich switch (T162) - ([df4d94b](https://github.com/adaouat/heraut/commit/df4d94b72543f1d2eeaeeb9a25ee9de53ce921b3)) by @bchatard

- *(forge/github)* Implement port.Forge over native net/http (T161) - ([4730514](https://github.com/adaouat/heraut/commit/4730514aec2b0f25516e18c7597414eee4b4a80e)) by @bchatard


### 🐛 Bug Fixes

- *(forge)* Parse legacy Azure visualstudio.com SYSTEM_COLLECTIONURI - ([95af7dd](https://github.com/adaouat/heraut/commit/95af7dd92c909be21e507b708607c780191133b9)) by @bchatard

- *(forge)* Correct GHES GraphQL endpoint and Azure org duplication - ([b832ea3](https://github.com/adaouat/heraut/commit/b832ea3cab8addc6d8f67c512149e66942e4940d)) by @bchatard


### 📚 Documentation

- *(plans)* P2 — GitHub + Azure onto port.Forge (T161, T162) - ([fba116a](https://github.com/adaouat/heraut/commit/fba116a3ccbdd04b0f55e7642ae35dd80bbfe92d)) by @bchatard

- *(roadmap)* Log T168-T170 from P2's final review - ([7824198](https://github.com/adaouat/heraut/commit/78241986bd7f3481280db662ae2bedeccc611de0)) by @bchatard

<!-- heraut-release: v0.55.0 -->
## [0.55.0](https://github.com/adaouat/heraut/compare/v0.54.0..v0.55.0) - 2026-07-26

### 🚀 Features

- *(app)* Wire the resolved forge into native enrichment (T160a) - ([6b24d01](https://github.com/adaouat/heraut/commit/6b24d0101864960c0b6db69f661a6f38219dc0b6)) by @bchatard

- *(config)* Add forges/release.targets/commits.enrichment_* (additive) - ([8e992a1](https://github.com/adaouat/heraut/commit/8e992a12d06bf6ac369f84307b1aa0db5771bfc2)) by @bchatard

- *(config)* Validate forges/enrichment_forge/targets (additive) - ([6f4be94](https://github.com/adaouat/heraut/commit/6f4be941d1b7400cce494880812ac059ce21864a)) by @bchatard

- *(config)* [**breaking**] Remove changelog.remote, rename remote_metadata (T160) - ([7a9e15f](https://github.com/adaouat/heraut/commit/7a9e15f1a23e5c47a079080f32140017591350f1)) by @bchatard

- *(forge)* Resolve ForgeIdentity from config/CI/git with ambiguity guard - ([4330f11](https://github.com/adaouat/heraut/commit/4330f117f5c20540505363a29f022e87f3e1c0ed)) by @bchatard

- *(forge/gitlab)* REST enrichment over native net/http (T158) - ([aa89c24](https://github.com/adaouat/heraut/commit/aa89c240329556c368d4957775722d1ff0caa47b)) by @bchatard

- *(forge/gitlab)* Opt-in GraphQL mode + job-token guard (T159) - ([9b0765d](https://github.com/adaouat/heraut/commit/9b0765d5d0051a97d2eda4e6d681fe1075a91938)) by @bchatard

- *(generators/native)* Azure commit-author by @ from local git email - ([5032b27](https://github.com/adaouat/heraut/commit/5032b270a62f86f7350deca3e60267f814a219a7)) by @bchatard

- *(port)* Add Forge contract + ADR-0043 (forge abstraction) - ([0512b43](https://github.com/adaouat/heraut/commit/0512b43a305e87cb29a3b8352adac6becb8fd63f)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Inject getenv into forge resolution so CI env cannot leak into tests - ([0f9f201](https://github.com/adaouat/heraut/commit/0f9f201a65edc504001e43e3e7d27d3ae27b55de)) by @bchatard

- *(config)* State that changelog.remote's forges: replacement is native-only (T166) - ([37dc0ef](https://github.com/adaouat/heraut/commit/37dc0efecc5d9ee58255d674cc7c7804e848cb4d)) by @bchatard

- *(forge)* Guard partial identities, dry-run resolution, and disabled-policy errors - ([622484d](https://github.com/adaouat/heraut/commit/622484d6062d60879a2747426a1df8463c5badcd)) by @bchatard

- *(forge/gitlab)* Bound and paginate GraphQL enrichment (T167) - ([25eacef](https://github.com/adaouat/heraut/commit/25eacefdca20d2b8f3fe21a24477322542f8eb93)) by @bchatard

- *(generators/native)* Honour the injected forge in policy + changelog links - ([dcc4bb1](https://github.com/adaouat/heraut/commit/dcc4bb193df8f6c09d9244cf2f9e90c7e921fa91)) by @bchatard


### 📚 Documentation

- *(adr)* Note 0039 GitHub-only scope superseded for GitLab + Azure - ([c954e6a](https://github.com/adaouat/heraut/commit/c954e6a62909621ffc8e96694696ed62b2423f0f)) by @bchatard

- *(plans)* Implementation plan for Azure commit-author by @ (T151) - ([bcd0694](https://github.com/adaouat/heraut/commit/bcd069439b6d364021a3cdc40d7ca5b1f1afd403)) by @bchatard

- *(plans)* P1 foundation plan for the forge abstraction (T154–T157) - ([cb3095d](https://github.com/adaouat/heraut/commit/cb3095deff69aef6bdb4000119c7d806e87507e0)) by @bchatard

- *(plans)* Number forge-foundation tasks (T154–T157) for SDD tooling - ([2ec25d8](https://github.com/adaouat/heraut/commit/2ec25d871d594b57630244d0801a0d7e2fdd7683)) by @bchatard

- *(plans)* Plan B — GitLab forge + enrichment cutover (T158–T160) - ([da74ae0](https://github.com/adaouat/heraut/commit/da74ae078a01e2afca08927feacd6ec88ccb28b0)) by @bchatard

- *(plans)* P1 follow-ups — T167, T166, T165 - ([1c3193d](https://github.com/adaouat/heraut/commit/1c3193d5eb1ae0f4aa565e34e8fc9a0d6a77c0bb)) by @bchatard

- *(roadmap)* Add Forge Abstraction roadmap (T154–T164) - ([8cd4182](https://github.com/adaouat/heraut/commit/8cd418279c61bf6aa95561bbc9f49d5f8bc89e4a)) by @bchatard

- *(roadmap)* Mark T154 done in forge-abstraction roadmap - ([a3c05e2](https://github.com/adaouat/heraut/commit/a3c05e267cc7c3417da9ef9fd149976e470848f3)) by @bchatard

- *(roadmap)* Mark T155 done + note Plan A/B additive-vs-cutover split - ([2d7c556](https://github.com/adaouat/heraut/commit/2d7c556884cf68354526c04b6c2b1deeaa908a9d)) by @bchatard

- *(roadmap)* Mark T156 done + flag migration-error scope conflict - ([32be3ab](https://github.com/adaouat/heraut/commit/32be3ab58859e047542cb4b1fb23a1c9ddbcce0f)) by @bchatard

- *(roadmap)* Reconcile T156 scope (migration error -> T160) - ([603e2ff](https://github.com/adaouat/heraut/commit/603e2ffc506c7b5f4494392b77ae96121226782a)) by @bchatard

- *(roadmap)* Assign the graphql+job-token guard to T159 - ([faa096e](https://github.com/adaouat/heraut/commit/faa096e3d4c7e4e2b2c984d5f03688668b5ff516)) by @bchatard

- *(roadmap)* Add T165 — dedicated forges: section in spec 02 - ([d06ad1b](https://github.com/adaouat/heraut/commit/d06ad1b07e540d3dedbda7301659581a438de95f)) by @bchatard

- *(roadmap)* Log T166/T167 from Plan B's final review - ([c438cd8](https://github.com/adaouat/heraut/commit/c438cd8042ae52953a9b469476bdb8d9b5be2330)) by @bchatard

- *(specs)* Design Azure commit-author by @ from local git (T151) - ([ad7f22d](https://github.com/adaouat/heraut/commit/ad7f22dcf79d3f9bb40ded7d9316d68b727c7f12)) by @bchatard

- *(specs)* Design the Forge abstraction + unified forges: config - ([ca9d117](https://github.com/adaouat/heraut/commit/ca9d117d8c0725c66f73150879aa5ed93d6a3ca6)) by @bchatard

- *(specs)* Migrate remote_metadata/changelog.remote to forges model - ([af9e350](https://github.com/adaouat/heraut/commit/af9e35005f2cd9076fc649bb3c4c4c9012d71ffb)) by @bchatard

- *(specs)* Specify the forges: configuration surface (T165) - ([9978b37](https://github.com/adaouat/heraut/commit/9978b378e90f6c4654b52b65648f6ea97e9aa657)) by @bchatard

- *(specs)* Correct the verbatim ambiguity error and forges heading (T165) - ([24511db](https://github.com/adaouat/heraut/commit/24511dbbef6fa34c029dd19a093062b91a39814c)) by @bchatard

- Mark T151 done — Azure commit-author from local git email - ([c4d95e6](https://github.com/adaouat/heraut/commit/c4d95e66391201f84baa68547d8ad1980ee4b803)) by @bchatard

- Defer P3 publishing-client choice (stdlib vs SDK) to its own ADR - ([a28b03d](https://github.com/adaouat/heraut/commit/a28b03d15ce29181d145907a5cc31ff4746f1757)) by @bchatard

- Fix forge detect.go provenance comment + Plan B handoff notes - ([78f78f0](https://github.com/adaouat/heraut/commit/78f78f0380251a847a1d97461b5fe402eb6a5d52)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.17.2 - ([8bd98a7](https://github.com/adaouat/heraut/commit/8bd98a774e180d42eb1a6d116f99c364c7563458)) by @bchatard

<!-- heraut-release: v0.54.0 -->
## [0.54.0](https://github.com/adaouat/heraut/compare/v0.53.0..v0.54.0) - 2026-07-23

### 🚀 Features

- *(generators/native)* Fetch GitLab commit-author handles via GraphQL - ([4eeb2a3](https://github.com/adaouat/heraut/commit/4eeb2a3df12b7d951bd1b98d1e311718352953ed)) by @bchatard

- *(generators/native)* Fetch GitLab MRs via GraphQL, invert to sha map - ([b5a564b](https://github.com/adaouat/heraut/commit/b5a564bf1e7edf0c53512f501e3053b0b22c85df)) by @bchatard

- *(generators/native)* GitLab enrichment via batched GraphQL (authors + MR refs) - ([e8dcbaa](https://github.com/adaouat/heraut/commit/e8dcbaacab52ad169add9eaecfa5ab3e9f0778b4)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Restore GitLab MR CreatedAt + pagination guards - ([5e643e3](https://github.com/adaouat/heraut/commit/5e643e39463566a9f28d8096f73b1a734bc67ed0)) by @bchatard

- *(generators/native)* Escape interpolated GraphQL query values - ([edb074d](https://github.com/adaouat/heraut/commit/edb074d7bce6db5ef30ac23d189bb9511eaa2698)) by @bchatard

- *(pipeline)* Surface enrichment degrade as a step sub-result - ([a9295c7](https://github.com/adaouat/heraut/commit/a9295c731f33398027071d535d046f8a5c3c7392)) by @bchatard


### 🚜 Refactor

- *(pipeline)* Drop GitLab regen rate-limit warning (now batched) - ([ecc3cf5](https://github.com/adaouat/heraut/commit/ecc3cf514411a4c58ea401011a1eb35bfe1a0429)) by @bchatard


### 📚 Documentation

- *(adr)* 0042 GitLab enrichment via batched GraphQL - ([18c526f](https://github.com/adaouat/heraut/commit/18c526fbc8a97239496195e2b1687ee6cf0c2c07)) by @bchatard

- *(plans)* Implementation plan for GitLab GraphQL enrichment - ([c7436f7](https://github.com/adaouat/heraut/commit/c7436f790497a7d376f9d1d73bba4cd37ddd9c19)) by @bchatard

- *(plans)* Fix Args[3] query-string index in Task 3 test (matches glab call shape) - ([b6110d2](https://github.com/adaouat/heraut/commit/b6110d288fb11356d1fe6b23a696ee183b454adc)) by @bchatard

- *(roadmap)* Add T153 — GitLab enrichment ref-anchor follow-up - ([1079752](https://github.com/adaouat/heraut/commit/10797525a0762eb68d52105baeb240c18cde6bf3)) by @bchatard

- *(specs)* Design GitLab commit-author attribution via batched GraphQL - ([9d96785](https://github.com/adaouat/heraut/commit/9d967858a873087e3a518cfdb32ac700c54c77c3)) by @bchatard

- *(specs)* Revise GitLab enrichment design to keep MR refs (batched) - ([08aaf7b](https://github.com/adaouat/heraut/commit/08aaf7b9b38455c20609463c651314b9849cfd5f)) by @bchatard


### 🧪 Testing

- *(config)* Replace real host/project data with synthetic placeholders - ([f10acef](https://github.com/adaouat/heraut/commit/f10acef2483524fdf586d4a9b3fdce72846439cb)) by @bchatard

<!-- heraut-release: v0.53.0 -->
## [0.53.0](https://github.com/adaouat/heraut/compare/v0.52.0..v0.53.0) - 2026-07-23

### 🚀 Features

- *(cmd)* --force downgrades remote_metadata: required to optional - ([a24286a](https://github.com/adaouat/heraut/commit/a24286a81f0ff46bc6b23876ee08b292ec0d3a82)) by @bchatard

- *(config)* Enumerate rendering.templates blocks; reject unknown keys - ([4857706](https://github.com/adaouat/heraut/commit/4857706ab55a5993d0e8283188dfb3378a8b8038)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Drop redundant "loading config" prefix on config-load errors - ([5e98727](https://github.com/adaouat/heraut/commit/5e98727a6d63291c60a64bf61134c0f5708cc03c)) by @bchatard

- *(generators/native)* Enforce remote_metadata: required with no remote - ([3c7283e](https://github.com/adaouat/heraut/commit/3c7283ebc6c0834548ea8169e17521223dd81bda)) by @bchatard


### 📚 Documentation

- *(adr)* 0041 remote_metadata required enforcement + --force override - ([35c270c](https://github.com/adaouat/heraut/commit/35c270caab46b1f993115a41695b10e581d275fb)) by @bchatard

<!-- heraut-release: v0.52.0 -->
## [0.52.0](https://github.com/adaouat/heraut/compare/v0.51.1..v0.52.0) - 2026-07-22

### 🚀 Features

- *(config)* Base_url host override on changelog.remote (replaces api_url) - ([74d5ccd](https://github.com/adaouat/heraut/commit/74d5ccd819d87fa5ccd56a7ce22fb406dd1570d8)) by @bchatard

- *(config)* Allow changelog.remote with the native generator - ([6843367](https://github.com/adaouat/heraut/commit/6843367db8c729a6fec7c4bf792555a5c2407e96)) by @bchatard


### 📚 Documentation

- *(adr)* 0040 changelog.remote for native + base_url - ([8e292b8](https://github.com/adaouat/heraut/commit/8e292b83167b8dd737b8de7c7b01da37a61986fe)) by @bchatard

- *(config)* Sync schema + sample + fixtures for remote base_url - ([3b5b29d](https://github.com/adaouat/heraut/commit/3b5b29dc250a2c1a6ffb56f95afd83410c562a93)) by @bchatard

- *(plans)* Implementation plan for changelog.remote native + base_url - ([d88a09f](https://github.com/adaouat/heraut/commit/d88a09f57db649e846c7ba6cca5490c1d70116a4)) by @bchatard

- *(roadmap)* Annotate T114 example as superseded by ADR-0040 - ([28f4060](https://github.com/adaouat/heraut/commit/28f40603508df23833328a6da1f0a6380f0a0569)) by @bchatard

- *(specs)* Design changelog.remote for native + base_url host override - ([96f647b](https://github.com/adaouat/heraut/commit/96f647b818e55636948c9c83cc583f06cc27c40a)) by @bchatard


### 💼 Other

- *(deps)* Bump golang.org/x/text to v0.39.0 (GO-2026-5970) - ([32865e2](https://github.com/adaouat/heraut/commit/32865e23b4f42411a197af6e344cc7f652a4d588)) by @bchatard

<!-- heraut-release: v0.51.1 -->
## [0.51.1](https://github.com/adaouat/heraut/compare/v0.51.0..v0.51.1) - 2026-07-19

### 🐛 Bug Fixes

- *(pipeline)* Populate ambient LinkContext Owner/Repo for native enrichment - ([7ccd80e](https://github.com/adaouat/heraut/commit/7ccd80e56c9d0de2cf7f2a8cf6e1bfa0e4c3cb19)) by @bchatard

<!-- heraut-release: v0.51.0 -->
## [0.51.0](https://github.com/adaouat/heraut/compare/v0.50.0..v0.51.0) - 2026-07-19

### 🚀 Features

- *(generators/native)* Resolve commit-author handle (GitHub) - ([b0b8aca](https://github.com/adaouat/heraut/commit/b0b8aca53bc8bc035ef6fc349d1ef94146cdfe30)) by @bchatard

- *(generators/native)* Carry commit-author handle onto commits - ([038f25e](https://github.com/adaouat/heraut/commit/038f25ee3214e61371243f64408ea0ec53c22870)) by @bchatard

- *(generators/native)* Credit the commit author on commit lines - ([afe8d0d](https://github.com/adaouat/heraut/commit/afe8d0d135fb52c98e017856b9c81ab6be4a769b)) by @bchatard


### 📚 Documentation

- *(adr)* 0039 commit-author attribution; spec, roadmap, follow-ups - ([ef3b050](https://github.com/adaouat/heraut/commit/ef3b050661c08692ac7d195c87f6c5bc8d452afd)) by @bchatard

- *(roadmap)* Correct the Phase 2.10 golden note - ([79f696b](https://github.com/adaouat/heraut/commit/79f696b6efbb36e0451bbc4962a54d9c80a5fde4)) by @bchatard

- Commit-author attribution design (native, GitHub-first) - ([2dbd5c4](https://github.com/adaouat/heraut/commit/2dbd5c49bc656966aca33a876444f1e356d8e1a1)) by @bchatard

- Commit-author attribution implementation plan - ([3a0346d](https://github.com/adaouat/heraut/commit/3a0346d3bcdb482d51fb5a5b30003c5d2533567e)) by @bchatard

<!-- heraut-release: v0.50.0 -->
## [0.50.0](https://github.com/adaouat/heraut/compare/v0.49.0..v0.50.0) - 2026-07-15

### 🚀 Features

- *(cmd)* --regenerate / --regenerate-changelog flags for native changelog - ([9df9683](https://github.com/adaouat/heraut/commit/9df9683c9daae4e1a38cace1f40b3faaa80191dd)) by @bchatard

- *(generators/native)* Changelog splice engine (anchors) - ([a48dea8](https://github.com/adaouat/heraut/commit/a48dea84e985dfa6d2fcf62f10d215e720fb022e)) by @bchatard

- *(generators/native)* Incremental changelog with --regenerate rebuild - ([ca86d55](https://github.com/adaouat/heraut/commit/ca86d558adb34014cd5ba23742bb44e4be118b02)) by @bchatard

- *(pipeline)* Warn on GitLab full changelog regeneration - ([382a422](https://github.com/adaouat/heraut/commit/382a422cb812814d0d5c30c3a979e31344cbe1b5)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Route unlabeled types into the Other catch-all - ([7145b94](https://github.com/adaouat/heraut/commit/7145b9400eb967c632f496a72a6c996c3413f971)) by @bchatard

- *(generators/native)* Check anchors before enriching; name both regenerate flags - ([3851114](https://github.com/adaouat/heraut/commit/38511143aa68b976d45b92276edf01f16c3fe799)) by @bchatard


### 📚 Documentation

- *(adr)* 0038 incremental changelog; specs, roadmap, CI migration - ([cb0c796](https://github.com/adaouat/heraut/commit/cb0c7962bc89b743b28be831395cf6b95183e6c2)) by @bchatard

- Incremental changelog generation design (native) - ([f272286](https://github.com/adaouat/heraut/commit/f2722860f71471a2c449b763eff214791add715c)) by @bchatard

- Add CI migration handling to incremental changelog spec - ([5de833a](https://github.com/adaouat/heraut/commit/5de833a9fa9a7f9e983ee809433144438e95e5a7)) by @bchatard

- Incremental changelog implementation plan - ([d2be9ad](https://github.com/adaouat/heraut/commit/d2be9adb50c1f71477eddc2dcb4d292735359aa3)) by @bchatard

- Correct full-regen enrichment cost (per-section, not global) - ([e603f66](https://github.com/adaouat/heraut/commit/e603f66e37891e3f22f53e547de637d7678f867b)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Dogfood the native generator for heraut's own changelog + notes - ([696e6d7](https://github.com/adaouat/heraut/commit/696e6d79ac4ef6e23de9edfe7d084706d9174dbf)) by @bchatard


### 💼 Other

- *(deps)* Bump Go to 1.26.5 and goldmark to 1.7.17 (security) - ([e6619e2](https://github.com/adaouat/heraut/commit/e6619e2ba519b4ac982f7e5cc803f0a7ae50191c)) by @bchatard

- *(deps)* Pin go 1.26.5 in the mise lockfile - ([17b5627](https://github.com/adaouat/heraut/commit/17b5627dabbbd58bbc9849fb528c19e8d907f705)) by @bchatard

<!-- heraut-release: v0.49.0 -->
## [0.49.0](https://github.com/adaouat/heraut/compare/v0.48.0..v0.49.0) - 2026-07-07

### 🚀 Features

- *(config)* Rendering.templates + per-driver rendering overrides - ([c42fca5](https://github.com/adaouat/heraut/commit/c42fca54dcf0402a81512d9ff96067a05f13a98e)) by @bchatard

- *(generators/native)* Add PR review fields to the model - ([899f606](https://github.com/adaouat/heraut/commit/899f60621353e4c32919f66a1fa86cf79755613b)) by @bchatard

- *(generators/native)* Fetch PR dates/mergedBy/approvers (GitHub) - ([9f8ce17](https://github.com/adaouat/heraut/commit/9f8ce17653834c6f409825f28cee22996faab941)) by @bchatard

- *(generators/native)* Fetch MR dates/mergedBy (GitLab) - ([8a62add](https://github.com/adaouat/heraut/commit/8a62add4d5196f0899927222c1055c2b372d1c90)) by @bchatard

- *(generators/native)* Fetch PR dates/mergedBy/approvers (Azure) - ([8e4632e](https://github.com/adaouat/heraut/commit/8e4632e6e472507a24384362d83af61d65a3e4b1)) by @bchatard

- *(generators/native)* Public template model structs - ([728729f](https://github.com/adaouat/heraut/commit/728729f89ad76a3e7115cafd4395ef9788db02d2)) by @bchatard

- *(generators/native)* BuildRelease template-model builder - ([868cd52](https://github.com/adaouat/heraut/commit/868cd52cd1dd9a8acb9d0e4f7289d3fe5b48f8c3)) by @bchatard

- *(generators/native)* Template func map - ([2134de5](https://github.com/adaouat/heraut/commit/2134de54ed3d9ac847197d429ae3e49c2c4387b4)) by @bchatard

- *(generators/native)* Layer user snippets + template file over built-ins - ([e10b991](https://github.com/adaouat/heraut/commit/e10b9911f10b075c14156e76670530d0754d6b0b)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Wire heraut version into .Heraut.Version - ([a1a1385](https://github.com/adaouat/heraut/commit/a1a13855901b7c39e8e55e8d28b6c65b37037e51)) by @bchatard


### 🚜 Refactor

- *(generators/native)* Render built-ins from the template model - ([2ad3820](https://github.com/adaouat/heraut/commit/2ad38208e3d66d48aa07fa2e236ae9d932967674)) by @bchatard


### 📚 Documentation

- *(adr)* 0037 native template API; e2e override tests - ([0897a95](https://github.com/adaouat/heraut/commit/0897a95b4622c53443bf7170a622b3cba16c4c42)) by @bchatard

- User-customizable templates design (native generator) - ([8908d73](https://github.com/adaouat/heraut/commit/8908d732b0e7d386cc7b812ac3ae79d1a2bd52eb)) by @bchatard

- Refine templates spec per review - ([94894f0](https://github.com/adaouat/heraut/commit/94894f049df9ceb517f41781e5ac374e9fa58174)) by @bchatard

- Restore full-template file entry point in templates spec - ([fab50e7](https://github.com/adaouat/heraut/commit/fab50e77484b1107788327c8a5398a527e006278)) by @bchatard

- User-customizable templates implementation plan - ([86dc9d6](https://github.com/adaouat/heraut/commit/86dc9d6a1feb0ced6083fcad1395e9af9c889361)) by @bchatard

<!-- heraut-release: v0.48.0 -->
## [0.48.0](https://github.com/adaouat/heraut/compare/v0.47.1..v0.48.0) - 2026-07-03

### 🚀 Features

- *(generators/native)* GitLab New Contributors block (T137) - ([80c1e25](https://github.com/adaouat/heraut/commit/80c1e255794e1fa194c9297ed3ad54715c38f143)) by @bchatard

- *(generators/native)* Azure DevOps enrichment via net/http (T129) - ([8e25e35](https://github.com/adaouat/heraut/commit/8e25e35ab7f243a647651ccf1606a2e10a89d856)) by @bchatard

- *(generators/native)* Support per-env strategies (T138) - ([31306b0](https://github.com/adaouat/heraut/commit/31306b07bbda347ae8de5a39925e47ad3e2d89e4)) by @bchatard

- *(generators/native)* Honor explicit tag_pattern as a regex (T139) - ([bd3c749](https://github.com/adaouat/heraut/commit/bd3c749d32ba82e3af278ae646fc58efe2964aae)) by @bchatard

- *(generators/native)* Days-between-releases stat in notes (T140) - ([027be7e](https://github.com/adaouat/heraut/commit/027be7e817ad4fb9a724c638579b2afa6b047cb1)) by @bchatard

- *(generators/native)* Local git tier for contributors + first_time - ([a8ba356](https://github.com/adaouat/heraut/commit/a8ba35685f0a0d613afef8e79f8de18bbaa57b73)) by @bchatard

- *(generators/native)* Render New Contributors from local tier - ([d299ecd](https://github.com/adaouat/heraut/commit/d299ecdb631bcef63389f641391c37fa14e37d3b)) by @bchatard

- *(generators/native)* Fetch PR title + labels for GitHub - ([0ecbd47](https://github.com/adaouat/heraut/commit/0ecbd475169b2cb0b377008783ad339d9dae6170)) by @bchatard

- *(generators/native)* Fetch MR title + labels for GitLab - ([38e5e4f](https://github.com/adaouat/heraut/commit/38e5e4f6bf0257d59b5f06695615b72cbff462ed)) by @bchatard

- *(generators/native)* Fetch PR title + labels for Azure DevOps - ([7a12303](https://github.com/adaouat/heraut/commit/7a123035e081f83168c431cbbed482336dc30ce6)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Overlay PR from first PR-bearing commit (T149) - ([4647c1d](https://github.com/adaouat/heraut/commit/4647c1d1e74969175a45eab4dd6c6070dfcd502a)) by @bchatard

- *(generators/native)* Contributors from rendered commits only (T149) - ([560cc71](https://github.com/adaouat/heraut/commit/560cc71eba6f518718d37e8570657d5dff73713a)) by @bchatard

- *(pipeline)* Skip changelog commit when nothing staged - ([1b3e3d2](https://github.com/adaouat/heraut/commit/1b3e3d27a3c2a715e031d671c0c2363ef8a1c687)) by @bchatard


### 🚜 Refactor

- *(generators/native)* Rename prInfo to PullRequest model - ([00d57ec](https://github.com/adaouat/heraut/commit/00d57ec6dc4305f2e6704a09becd2b27986a272d)) by @bchatard

- *(generators/native)* Remove per-platform first-timer paths - ([4e5aa3f](https://github.com/adaouat/heraut/commit/4e5aa3f3dfe2491530948628b360769b1ade051f)) by @bchatard


### 📚 Documentation

- *(adr)* 0035 Azure enrichment via native net/http - ([40ba73c](https://github.com/adaouat/heraut/commit/40ba73c1bae96bde2b6e55dc67bd4479f6b16c26)) by @bchatard

- *(adr)* 0036 unified enrichment model; close Phase 2.7 - ([a838fec](https://github.com/adaouat/heraut/commit/a838fec4e7b1fa784ca223bbb159ba5348feeba8)) by @bchatard

- *(roadmap)* Plan Phase 2.6 native/git-cliff parity (T138-T141) - ([ab36c57](https://github.com/adaouat/heraut/commit/ab36c57e1a48339d676d9e98a5d5ccffffe05931)) by @bchatard

- *(roadmap)* File T149 native enrichment follow-ups - ([6611765](https://github.com/adaouat/heraut/commit/6611765cd2fa2518d0f4e1215b90c91e97e105eb)) by @bchatard

- Unified cross-platform enrichment model design - ([bbfb7e6](https://github.com/adaouat/heraut/commit/bbfb7e68407f11effcafdfa5e04d1bb5ced2d743)) by @bchatard

- Unified enrichment model implementation plan (Phase 2.7) - ([4f72d4a](https://github.com/adaouat/heraut/commit/4f72d4a0d4457166f9c6656df8666d0033e97625)) by @bchatard

- Fix ADR-0036/roadmap/spec accuracy nits - ([d52b977](https://github.com/adaouat/heraut/commit/d52b9779ad0b8bac5800fa1680b576faa6475b1b)) by @bchatard

- Mark T149 done; ADR-0036 contributor-scope resolved - ([7969d26](https://github.com/adaouat/heraut/commit/7969d26325529402b89d45e674ca7dde115c239f)) by @bchatard

<!-- heraut-release: v0.47.1 -->
## [0.47.1](https://github.com/adaouat/heraut/compare/v0.47.0..v0.47.1) - 2026-06-30

### 🐛 Bug Fixes

- *(scaffold)* Guard DroppedPlatformFields and DroppedEnvFields against nil cfg - ([e62b6d8](https://github.com/adaouat/heraut/commit/e62b6d8653ef5d06a543dbf22423c51be7a8d030)) by @bchatard

<!-- heraut-release: v0.47.0 -->
## [0.47.0](https://github.com/adaouat/heraut/compare/v0.46.0..v0.47.0) - 2026-06-30

### 🚀 Features

- *(generators/native)* Add GitHub enrichment data layer (T127a) - ([9cb3670](https://github.com/adaouat/heraut/commit/9cb3670642e3a82c0b566c0bb4e0f571d9f9268a)) by @bchatard

- *(generators/native)* Wire GitHub PR enrichment + policy (T127b) - ([ab3e018](https://github.com/adaouat/heraut/commit/ab3e018316ded8c84f003c190e17624af86dacfd)) by @bchatard

- *(generators/native)* Add GitLab MR enrichment (T128) - ([3888057](https://github.com/adaouat/heraut/commit/38880575954ed74153abde75c8118afddba4f4a1)) by @bchatard

- *(port)* Add LinkContext.APIEnv() for CLI auth env construction - ([6774dd2](https://github.com/adaouat/heraut/commit/6774dd2ad61f2e11448837c5627d640e622fcd70)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Address T127b review findings - ([67a55a0](https://github.com/adaouat/heraut/commit/67a55a0f4361c8430236f7b8a7a893643b0123d6)) by @bchatard

- *(generators/native)* Bound changelog enrichment to the new release - ([4870205](https://github.com/adaouat/heraut/commit/48702050486771e65de59f83f72e241821ba5d04)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0034 native remote enrichment (Phase 2 design) - ([a41893b](https://github.com/adaouat/heraut/commit/a41893be9337769ca07184e01199caed562475b4)) by @bchatard


### 🎨 Styling

- *(generators/native)* Address T127a review nits - ([e2a4445](https://github.com/adaouat/heraut/commit/e2a4445d3f3ef270e9ddd1b64531e6ed722edc6a)) by @bchatard


### 🧪 Testing

- *(generators/native)* Fill T128 GitLab test gaps from review - ([951ac9a](https://github.com/adaouat/heraut/commit/951ac9af556e9f91725c479c90e9810a83c4a695)) by @bchatard

<!-- heraut-release: v0.46.0 -->
## [0.46.0](https://github.com/adaouat/heraut/compare/v0.45.0..v0.46.0) - 2026-06-29

### 🚀 Features

- *(app)* Enforce scopes_restricted in commit verify (T131) - ([6e51cc6](https://github.com/adaouat/heraut/commit/6e51cc65406e7a18b02b27a3b164e0b7d07bbdd5)) by @bchatard

- *(cmd)* Show positive summary when all commits pass check - ([d5a1237](https://github.com/adaouat/heraut/commit/d5a123732310bbfa76208bf157fbbb96dad91ca0)) by @bchatard

- *(config)* Add commits.types merge over built-in defaults - ([a0ab7db](https://github.com/adaouat/heraut/commit/a0ab7db0882bf953d1eeaf131f1b7d1c69e61883)) by @bchatard

- *(config)* Unify commit config into commits + rendering (T130) - ([2fbdcca](https://github.com/adaouat/heraut/commit/2fbdccac611cc38b76eb7ee70f1635e96759536b)) by @bchatard

- *(config)* Object commits.scopes + type/scope descriptions (T135) - ([2ef6e18](https://github.com/adaouat/heraut/commit/2ef6e189c7314b1f966871aae2c56a2e072093fc)) by @bchatard

- *(config)* Built-in default scopes deps/deps-dev/release (T136) - ([e0b27d2](https://github.com/adaouat/heraut/commit/e0b27d2366e17ea090b6fa7fb3c735c2b1257e50)) by @bchatard

- *(config)* Reject native generator under per-env strategy - ([a6414d2](https://github.com/adaouat/heraut/commit/a6414d27ef00fe105195a9defa6112e2eb98c633)) by @bchatard

- *(generators/native)* Commit collection + previous-tag resolution - ([718880a](https://github.com/adaouat/heraut/commit/718880a263116849f3bb4b21e6522c895b611286)) by @bchatard

- *(generators/native)* Classify/group/skip engine (T123) - ([2549665](https://github.com/adaouat/heraut/commit/2549665b9c4ae2b2787b2c24c1a36e34b77d68a7)) by @bchatard

- *(generators/native)* Add T124 Go template renderer + view model - ([e94486d](https://github.com/adaouat/heraut/commit/e94486d848ebb7b0a55addfc549335d59f9ba18e)) by @bchatard

- *(generators/native)* Drive taxonomy from commits config (T132) - ([a2f98aa](https://github.com/adaouat/heraut/commit/a2f98aae3058802770fb67eadf2d5041c01df654)) by @bchatard

- *(generators/native)* Wire types_heading_level into render (T133) - ([a46e870](https://github.com/adaouat/heraut/commit/a46e870d03d5f5f490059d65f2c894ab993cd65c)) by @bchatard

- *(generators/native)* Wire generator: native end-to-end (T125) - ([895142b](https://github.com/adaouat/heraut/commit/895142b4713c7a6527c9bc70a159ac58bd718971)) by @bchatard


### 🐛 Bug Fixes

- *(generators/native)* Collect commits oldest-first with --reverse - ([f2ef9d5](https://github.com/adaouat/heraut/commit/f2ef9d528e9c6d0b0e1026a5a08f6572266cccee)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0032 built-in (native) content generator - ([5156d49](https://github.com/adaouat/heraut/commit/5156d49910dc83031e58123607122225e587d6e5)) by @bchatard

- *(adr)* Add 0033 native config model (commits + rendering) - ([b911206](https://github.com/adaouat/heraut/commit/b9112061a3a77bf9131427807e25d68851719086)) by @bchatard

- *(roadmap)* Add native-generator roadmap + phase 23 pointer - ([cea8ad4](https://github.com/adaouat/heraut/commit/cea8ad4882b66917899c0f135d4bbf67e15afd3d)) by @bchatard

- *(roadmap)* Restructure native Phase 1 around config model (ADR-0033) - ([0d85089](https://github.com/adaouat/heraut/commit/0d85089e0760e24615608db4b283a26b197c863b)) by @bchatard

- *(roadmap)* Add T134 catch-all Other group for unmatched commits - ([ea867e4](https://github.com/adaouat/heraut/commit/ea867e46f8d2c2ca33d37f48b9643386180bce24)) by @bchatard

- *(roadmap)* Mark native Phase 1 complete - ([5217e1a](https://github.com/adaouat/heraut/commit/5217e1aa8868b5e9b2aa52421edb2c05f6c1d7db)) by @bchatard

- *(rules)* Allow generators to import conventionalcommit - ([5dabf28](https://github.com/adaouat/heraut/commit/5dabf28d65eab21f570d784c2be46830b645f54e)) by @bchatard

- *(specs)* Update 02/03/05 for commits + rendering (ADR-0033) - ([5ed7385](https://github.com/adaouat/heraut/commit/5ed73856a3374a19885afb15d509f6cb4ad06b7b)) by @bchatard


### 🧪 Testing

- *(generators/native)* Real-git integration test for native (T126) - ([981c6d5](https://github.com/adaouat/heraut/commit/981c6d5fa553e0051d60fd373d6321ac6ab53a49)) by @bchatard

<!-- heraut-release: v0.45.0 -->
## [0.45.0](https://github.com/adaouat/heraut/compare/v0.44.0..v0.45.0) - 2026-06-26

### 🚀 Features

- *(app)* Add ResolveFromLatestTag for commit check - ([0566ee6](https://github.com/adaouat/heraut/commit/0566ee6159de4989c7082d32fc8701f30d3fbda1)) by @bchatard

- *(cmd)* Add --from-latest-tag to heraut commit check - ([fb7b567](https://github.com/adaouat/heraut/commit/fb7b56737ac588a3b0b38c77b2fdb0249d6c22cf)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Use errNoTagsFound sentinel instead of error string-match - ([70f6d4d](https://github.com/adaouat/heraut/commit/70f6d4dce2a55fd2ff036e29e8a9142561f42e26)) by @bchatard

- *(app)* Use errors.New for errNoTagsFound sentinel; update T121 note - ([1d319ae](https://github.com/adaouat/heraut/commit/1d319aea1ef49570a38045100d980708341e38e8)) by @bchatard


### 📚 Documentation

- *(plans)* Add implementation plan for commit check --from-latest-tag - ([fbf9ea6](https://github.com/adaouat/heraut/commit/fbf9ea6083b945a559346a476e0e41b708f8f9b1)) by @bchatard

- *(specs)* Add design for heraut commit check --from-latest-tag - ([95da2a4](https://github.com/adaouat/heraut/commit/95da2a4b844d8ccd50b4b040a493904aadc4f6e2)) by @bchatard

<!-- heraut-release: v0.44.0 -->
## [0.44.0](https://github.com/adaouat/heraut/compare/v0.43.0..v0.44.0) - 2026-06-26

### 🚀 Features

- *(cmd)* Add heraut commit create wizard - ([ac15649](https://github.com/adaouat/heraut/commit/ac15649bcefd285412ff7a5260e3543e6ea7e55a)) by @bchatard

- *(commitwizard)* Add Answers, Assemble, footer parsing - ([8ea29ef](https://github.com/adaouat/heraut/commit/8ea29efbc61f7f22e3a4261a5ecd69550ce15f71)) by @bchatard

- *(commitwizard)* Add git staging and commit helpers - ([6924876](https://github.com/adaouat/heraut/commit/69248764eac79a6c39e4dc14210548ef863fe5e5)) by @bchatard

- *(commitwizard)* Add finalize with verify guard and dry-run - ([1a90aef](https://github.com/adaouat/heraut/commit/1a90aef72f9f7f2581b63285e4f11c38e60d3784)) by @bchatard

- *(commitwizard)* Add interactive form and Run orchestrator - ([edacee2](https://github.com/adaouat/heraut/commit/edacee269ab51dfbb5d4db57b1c81f4a32d75323)) by @bchatard

- *(config)* Add wizard-only commit_lint.scopes - ([f27752e](https://github.com/adaouat/heraut/commit/f27752eb495f7841843aa2ae3cc975061614f698)) by @bchatard

- *(conventionalcommit)* Add Format and ParseFooterLine - ([f9bd6e7](https://github.com/adaouat/heraut/commit/f9bd6e7b98b6ff49c684d27b8a64fbaaee32419a)) by @bchatard


### 🐛 Bug Fixes

- *(commitwizard)* Trim whitespace from subject and breaking description - ([ceab3a3](https://github.com/adaouat/heraut/commit/ceab3a36b2615e12358d1e1f1864a228c746da41)) by @bchatard

- *(commitwizard)* Abort commit create on a clean working tree - ([753bdf6](https://github.com/adaouat/heraut/commit/753bdf6d7fd9faa0b1d03fbdc6a1d222dc479336)) by @bchatard


### 🚜 Refactor

- *(app)* Extract AllowedCommitTypes from VerifyCommit - ([7738d41](https://github.com/adaouat/heraut/commit/7738d417020375330f382e64149508ff6c8441de)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0031 interactive commit wizard; complete T120 - ([a66b3da](https://github.com/adaouat/heraut/commit/a66b3dae417139d50a3c0a16e926ffef5f444ba7)) by @bchatard

- *(adr)* Correct Format/Assemble description in 0031 - ([1180aa9](https://github.com/adaouat/heraut/commit/1180aa9d8808aa737fd076e433249f2914e5351c)) by @bchatard

- *(commit)* Add commit-wizard brainstorm design doc - ([11b7124](https://github.com/adaouat/heraut/commit/11b7124de9f7ae284a5990e23ab6bc552da30dcf)) by @bchatard

- *(plans)* Add commit-wizard implementation plan (T120) - ([12748b3](https://github.com/adaouat/heraut/commit/12748b380bdfa830fef590d9fe43f388554c0153)) by @bchatard

- Note cmd imports scaffold/commitwizard in the layer table - ([c1c04fc](https://github.com/adaouat/heraut/commit/c1c04fc1bcd48f9504ab736ee9b5693b3d9ec0f9)) by @bchatard


### 🧪 Testing

- *(app)* Lock that commit_lint.scopes is not enforced by verify - ([f8e4e8a](https://github.com/adaouat/heraut/commit/f8e4e8a045b00853bb8332183363267ab81f407f)) by @bchatard

- *(commitwizard)* Lock guard-before-dry-run ordering in finalize - ([dac523e](https://github.com/adaouat/heraut/commit/dac523e77b98c3f24779142c15ea3eeeb6c0222b)) by @bchatard

- *(commitwizard)* Round-trip a real git commit -F message - ([5b423dd](https://github.com/adaouat/heraut/commit/5b423ddf201c5e974fac620ac23793bc133fea0a)) by @bchatard

<!-- heraut-release: v0.43.0 -->
## [0.43.0](https://github.com/adaouat/heraut/compare/v0.42.0..v0.43.0) - 2026-06-26

### 🚀 Features

- *(app)* Add CheckCommitRange for rev-range commit validation (ADR-0030) - ([b3efbac](https://github.com/adaouat/heraut/commit/b3efbacbfada4c8709e47c56332ae830032e7deb)) by @bchatard

- *(cmd)* Add heraut commit check (ADR-0030) - ([7677ad6](https://github.com/adaouat/heraut/commit/7677ad66b75ba75a7d2b08d7b91b111579b8e3d7)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0030 for heraut commit check (rev-range validation) - ([a9fc66b](https://github.com/adaouat/heraut/commit/a9fc66bb3f1444f5fb7d92f8ed77377b01d49181)) by @bchatard

- *(adr)* Document exitcode.Usage divergence in commit check; add wiring integration test - ([5229cbd](https://github.com/adaouat/heraut/commit/5229cbde862e8954c2d6ccfebc2c78de2f204a1b)) by @bchatard

- *(plans)* Add T119 implementation plan - ([65fef36](https://github.com/adaouat/heraut/commit/65fef363230f69dd936abc80b55fe01e65731acd)) by @bchatard

- *(roadmap)* Add T119 task stub for heraut commit check - ([d040916](https://github.com/adaouat/heraut/commit/d040916f668d5617c982f4a0af482a805eaccb17)) by @bchatard

- *(specs)* Design heraut commit check (cog check equivalent) - ([5a2e5cc](https://github.com/adaouat/heraut/commit/5a2e5cc853b2830a48658b59e7473fdca8ab719d)) by @bchatard

- Document heraut commit check and close T119 (ADR-0030) - ([cf174ea](https://github.com/adaouat/heraut/commit/cf174ea771e518d50f3e81a53143bdef823237b4)) by @bchatard

<!-- heraut-release: v0.42.0 -->
## [0.42.0](https://github.com/adaouat/heraut/compare/v0.41.0..v0.42.0) - 2026-06-25

### 🚀 Features

- *(app)* Remove the cocogitto generator and its package (ADR-0028) - ([bd36063](https://github.com/adaouat/heraut/commit/bd360631344926fda78b42667d4f23e7d37af017)) by @bchatard

- *(config)* Reject generator: cocogitto (ADR-0028) - ([a334055](https://github.com/adaouat/heraut/commit/a334055e2eddd3e8aaa0c5502acef4f4f062997c)) by @bchatard

- *(scaffold)* Remove cocogitto from the heraut init wizard (ADR-0028) - ([951a095](https://github.com/adaouat/heraut/commit/951a095007a2d2fff25b18c6ffe4d63ea3495286)) by @bchatard


### 📚 Documentation

- *(plans)* Add T117 implementation plan - ([8398e4b](https://github.com/adaouat/heraut/commit/8398e4bb9f993c30b269c20382ce5018d4dc3911)) by @bchatard

- *(roadmap)* Mark T117 complete - ([44161d2](https://github.com/adaouat/heraut/commit/44161d2753b3d190a5d0c102bd63124369301849)) by @bchatard

- Drop cocogitto from config schema and documentation (ADR-0028) - ([cc31e86](https://github.com/adaouat/heraut/commit/cc31e86ba8fb315b44095507dcf31be252ce6f6a)) by @bchatard

- Remove stale cog mention from README intro (ADR-0028) - ([d283ef3](https://github.com/adaouat/heraut/commit/d283ef3f9dba8e2ed01618ea9b527aa52538fe08)) by @bchatard

- Remove remaining stale cog references after cocogitto removal (ADR-0028) - ([b2aea3a](https://github.com/adaouat/heraut/commit/b2aea3a81d1735e6b569e5826ea93d136266ea42)) by @bchatard

<!-- heraut-release: v0.41.0 -->
## [0.41.0](https://github.com/adaouat/heraut/compare/v0.40.0..v0.41.0) - 2026-06-24

### 🚀 Features

- *(pkl)* Add heraut.Builtins Pkl package source - ([2948986](https://github.com/adaouat/heraut/commit/294898643b15baea8a415b49267295659ce27fba)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0029, T118 for a published heraut commit verify Pkl builtin - ([7f76817](https://github.com/adaouat/heraut/commit/7f76817b115c19d5ea100682492a34bf04ab21d4)) by @bchatard

- *(plans)* Add T118 implementation plan - ([6cd6305](https://github.com/adaouat/heraut/commit/6cd630590901028551a0309ea8bafcce83c540a4)) by @bchatard

- *(roadmap)* Mark T118 complete - ([bf4c02f](https://github.com/adaouat/heraut/commit/bf4c02f2be5e3d792ad1e19f1046a31fe31ef246)) by @bchatard


### 🧪 Testing

- *(pkl)* Add real-CLI smoke test for heraut.Builtins packaging - ([8ae855a](https://github.com/adaouat/heraut/commit/8ae855a10ee995086c8a5f4f4fc442e532c99adb)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Package and upload the heraut.Builtins Pkl artifact - ([487ca22](https://github.com/adaouat/heraut/commit/487ca227d004751c42709e72117101f3019edb19)) by @bchatard

<!-- heraut-release: v0.40.0 -->
## [0.40.0](https://github.com/adaouat/heraut/compare/v0.39.0..v0.40.0) - 2026-06-23

### 🚀 Features

- *(app)* Add VerifyCommit policy layer over conventionalcommit - ([61dad2c](https://github.com/adaouat/heraut/commit/61dad2ceff7a9ee6a6eab6ec743390b13d1b478e)) by @bchatard

- *(cmd)* Add heraut commit verify - ([c51366c](https://github.com/adaouat/heraut/commit/c51366c60eae23ff28d5bc50e348f928a3dd0015)) by @bchatard

- *(config)* Add optional commit_lint.types override - ([742190b](https://github.com/adaouat/heraut/commit/742190bc4c86d5ba4afa60a1953a6801221d86aa)) by @bchatard

- *(conventionalcommit)* Add Parse/IsMergeCommit/IsFixupCommit - ([20fe419](https://github.com/adaouat/heraut/commit/20fe4190d94341252f9cdb196815bc4503cb83fd)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Wrap VerifyCommit's Parse error, add squash!/empty-types tests - ([ac49708](https://github.com/adaouat/heraut/commit/ac49708476f55e390d458f8d458ae15873366392)) by @bchatard


### 🚜 Refactor

- *(versioning/semver)* Use conventionalcommit.Parse in DetermineBump - ([0eae90a](https://github.com/adaouat/heraut/commit/0eae90a79558dca5e080422cdf537ed5a7a8d49a)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0027/0028 for built-in commit checker and cocogitto removal - ([f5f7e20](https://github.com/adaouat/heraut/commit/f5f7e204fb33bc956d4683892a3b79612202adfa)) by @bchatard

- *(plans)* Add T116 implementation plan - ([6fca45c](https://github.com/adaouat/heraut/commit/6fca45cc488658faa45fbfc61f2c34fd4252bdfc)) by @bchatard

- *(roadmap)* Mark T116 complete - ([5d1f3aa](https://github.com/adaouat/heraut/commit/5d1f3aa128ca6961556523b7cd086d299dc92ac8)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(hk)* Switch commit-msg hook from cog to heraut commit verify - ([6fc1fb8](https://github.com/adaouat/heraut/commit/6fc1fb8521485b8743633dc8eb1f361ec13ba7a2)) by @bchatard

<!-- heraut-release: v0.39.0 -->
## [0.39.0](https://github.com/adaouat/heraut/compare/v0.38.0..v0.39.0) - 2026-06-22

### 🚀 Features

- *(generators/gitcliff)* Support Azure DevOps compare links (T115) - ([7e8fa41](https://github.com/adaouat/heraut/commit/7e8fa41e7133446f0e9868c83746c1f2a8a47caa)) by @bchatard


### 🐛 Bug Fixes

- *(config)* Consolidate changelog.remote.organization into project - ([5020f13](https://github.com/adaouat/heraut/commit/5020f13056a740a041d8e871ca5683b17fcc1cf3)) by @bchatard

- *(generators/gitcliff)* Percent-encode Azure DevOps URL path segments - ([6b33c21](https://github.com/adaouat/heraut/commit/6b33c2113cbe181bfce0bc469998cdd5e37972da)) by @bchatard


### 📚 Documentation

- *(roadmap)* Mark T115 complete - ([a90774f](https://github.com/adaouat/heraut/commit/a90774f1047c7c4f93f88bb38a9f679725210038)) by @bchatard

- *(roadmap)* Note the organization/project field consolidation on T114 - ([27adc69](https://github.com/adaouat/heraut/commit/27adc69539854496f14e23c48801c3634bb8a748)) by @bchatard

<!-- heraut-release: v0.38.0 -->
## [0.38.0](https://github.com/adaouat/heraut/compare/v0.37.1..v0.38.0) - 2026-06-22

### 🚀 Features

- *(config)* Add changelog.remote for explicit git-cliff metadata remotes - ([4c0ab0c](https://github.com/adaouat/heraut/commit/4c0ab0ca04e5522d5407f25e445803573c1aa7a8)) by @bchatard

- *(generators/gitcliff)* Wire changelog.remote into link resolution - ([107999a](https://github.com/adaouat/heraut/commit/107999a53de85f8271ccb9b1446f6a4bbc660f4f)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0026 for changelog.remote and file T114 - ([9ae08b7](https://github.com/adaouat/heraut/commit/9ae08b785cdb2cbe8fabb18af8fe0c8b0ab87cd0)) by @bchatard

- *(config)* Document changelog.remote in schema, sample, and spec - ([e304b91](https://github.com/adaouat/heraut/commit/e304b9170eeb7ffc4b68f27a9077731effbd5574)) by @bchatard

- *(roadmap)* Mark T114 complete, file T115 for compare-link support - ([90849af](https://github.com/adaouat/heraut/commit/90849afa12108b9bf736dbc1d9c73553785dfeda)) by @bchatard

<!-- heraut-release: v0.37.1 -->
## [0.37.1](https://github.com/adaouat/heraut/compare/v0.37.0..v0.37.1) - 2026-06-20

### 🐛 Bug Fixes

- Bump forge to v0.17.1 - ([e59eca2](https://github.com/adaouat/heraut/commit/e59eca2331b9efadf982e9b7772997d31f3e8841)) by @bchatard

<!-- heraut-release: v0.37.0 -->
## [0.37.0](https://github.com/adaouat/heraut/compare/v0.36.5..v0.37.0) - 2026-06-20

### 🚀 Features

- *(generators/gitcliff)* Auto-inject [remote.*] and GITHUB_REPO/GITLAB_REPO - ([82d8c5e](https://github.com/adaouat/heraut/commit/82d8c5e768432970c2d307c5d5acddd39ab5424a)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Drop manual GITHUB_REPOSITORY now that heraut auto-injects GITHUB_REPO - ([e8b1a88](https://github.com/adaouat/heraut/commit/e8b1a88ec9f78c5aa7483dc509dbeddc4e72acfa)) by @bchatard

<!-- heraut-release: v0.36.5 -->
## [0.36.5](https://github.com/adaouat/heraut/compare/v0.36.4..v0.36.5) - 2026-06-18

### 🐛 Bug Fixes

- *(pipeline)* Unify release URL resolution through ReleaseURLFromContext - ([5d4124d](https://github.com/adaouat/heraut/commit/5d4124d111f76b74cdd50f0deb1d774981448e9d)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T112 — ReleaseURLFromContext unification (complete) - ([fd32271](https://github.com/adaouat/heraut/commit/fd3227198c44c28a2e3f0ca2c87647cf534d14b2)) by @bchatard

<!-- heraut-release: v0.36.4 -->
## [0.36.4](https://github.com/adaouat/heraut/compare/v0.36.3..v0.36.4) - 2026-06-18

### 🐛 Bug Fixes

- *(platforms/gitlab)* Use CI_PROJECT_URL unconditionally, without GITLAB_CI gate - ([8af26a5](https://github.com/adaouat/heraut/commit/8af26a5968194e4d7826d1d082a0d7ad62c883db)) by @bchatard

<!-- heraut-release: v0.36.3 -->
## [0.36.3](https://github.com/adaouat/heraut/compare/v0.36.2..v0.36.3) - 2026-06-18

### 🐛 Bug Fixes

- *(platforms/gitlab)* Extract host from CI_PROJECT_URL when CI_SERVER_URL absent - ([e685447](https://github.com/adaouat/heraut/commit/e6854475747877ae3e8c9a3a525f5fd5dbb32a7c)) by @bchatard

<!-- heraut-release: v0.36.2 -->
## [0.36.2](https://github.com/adaouat/heraut/compare/v0.36.1..v0.36.2) - 2026-06-18

### 🐛 Bug Fixes

- *(pipeline)* Prefer ambient CI host for each matching platform in multi-platform notes - ([f33df86](https://github.com/adaouat/heraut/commit/f33df868d0971de8b65f850eed49c5a4fb674b7a)) by @bchatard


### 🧪 Testing

- *(pipeline)* Pin ambient CI env in integration multi-platform test - ([0fa28e4](https://github.com/adaouat/heraut/commit/0fa28e46d78ea12c8b1ded3e383c24305be43298)) by @bchatard

<!-- heraut-release: v0.36.1 -->
## [0.36.1](https://github.com/adaouat/heraut/compare/v0.36.0..v0.36.1) - 2026-06-18

### 🐛 Bug Fixes

- *(pipeline)* Populate changelog link context from platform when ambient CI is absent - ([1211503](https://github.com/adaouat/heraut/commit/12115031cf6d324968e70d1296f2535642903d28)) by @bchatard


### 📚 Documentation

- *(e2e)* Add e2e integration test design spec - ([04864c0](https://github.com/adaouat/heraut/commit/04864c083846f44f37df922ca2705b358458cf76)) by @bchatard


### 🧪 Testing

- *(platforms/gitlab)* Guard LinkContext tests against GITLAB_CI leakage - ([b0afd00](https://github.com/adaouat/heraut/commit/b0afd0026bd901f0985460769cbaa8640362ff98)) by @bchatard

<!-- heraut-release: v0.36.0 -->
## [0.36.0](https://github.com/adaouat/heraut/compare/v0.35.3..v0.36.0) - 2026-06-17

### 🚀 Features

- *(generators/gitcliff)* Forward platform token as GITHUB_TOKEN/GITLAB_TOKEN to git-cliff - ([bdfe96f](https://github.com/adaouat/heraut/commit/bdfe96f1d65e4f42bd043212c88abae6046f8bf1)) by @bchatard


### 🐛 Bug Fixes

- *(platforms)* Fall through to configured-token check when CI var is absent - ([55d7b76](https://github.com/adaouat/heraut/commit/55d7b76c5037f6bd29153599e1613add380b98af)) by @bchatard

<!-- heraut-release: v0.35.3 -->
## [0.35.3](https://github.com/adaouat/heraut/compare/v0.35.2..v0.35.3) - 2026-06-17

### 🐛 Bug Fixes

- *(platforms/github)* Use explicit repo path in auth probe instead of {owner}/{repo} - ([1c2244e](https://github.com/adaouat/heraut/commit/1c2244ec3e65751d5582d1ff24513e41db723a1b)) by @bchatard

- *(platforms/gitlab)* Use CI_SERVER_URL as base URL fallback in GitLab CI - ([b808bc7](https://github.com/adaouat/heraut/commit/b808bc72f2d66fd8512b0424b238d5bdc22b891a)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T111 — graceful handling when changelog has no new entries - ([4020511](https://github.com/adaouat/heraut/commit/4020511cfb1d39fab2702ae7bdcf161f2de19673)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(gitlab)* Use full name for repo option - ([597a714](https://github.com/adaouat/heraut/commit/597a7144cd5e00d10b708698a8c18bac61ac0cab)) by @bchatard

<!-- heraut-release: v0.35.2 -->
## [0.35.2](https://github.com/adaouat/heraut/compare/v0.35.1..v0.35.2) - 2026-06-17

### 🐛 Bug Fixes

- *(platforms/gitlab)* Skip token injection in CI autologin mode - ([26d30c9](https://github.com/adaouat/heraut/commit/26d30c92937e7dd2317cb9c4d675bb5f5e8280a8)) by @bchatard

<!-- heraut-release: v0.35.1 -->
## [0.35.1](https://github.com/adaouat/heraut/compare/v0.35.0..v0.35.1) - 2026-06-17

### 🐛 Bug Fixes

- *(platforms)* Write release notes to temp file to avoid ARG_MAX overflow - ([fc45bcb](https://github.com/adaouat/heraut/commit/fc45bcbf2dc5960d29a89763b500f1ae08654123)) by @bchatard

<!-- heraut-release: v0.35.0 -->
## [0.35.0](https://github.com/adaouat/heraut/compare/v0.34.0..v0.35.0) - 2026-06-16

### 🚀 Features

- *(scaffold)* Carry through per-platform overrides on heraut init update - ([b5cd66e](https://github.com/adaouat/heraut/commit/b5cd66e83b7a5c31f205e340af86d4bc377c0e39)) by @bchatard

- *(scaffold)* Carry through per-env changelog/release on heraut init update (T109) - ([0298873](https://github.com/adaouat/heraut/commit/0298873208a10b414e59276bd907acb7d01c26b8)) by @bchatard

<!-- heraut-release: v0.34.0 -->
## [0.34.0](https://github.com/adaouat/heraut/compare/v0.33.0..v0.34.0) - 2026-06-16

### 🚀 Features

- *(cmd)* Add --env auto to resolve environment from current branch - ([801d3fc](https://github.com/adaouat/heraut/commit/801d3fccfbbfec477522a303e34f24e32956560b)) by @bchatard


### 📚 Documentation

- *(roadmap)* T108 design spike — choose positional-match carry-through - ([3d99ea5](https://github.com/adaouat/heraut/commit/3d99ea5fa2a7eda5c97ffd3cc94f5860e1f8a46a)) by @bchatard

- *(roadmap)* Add T110 — `--env auto` branch-based env detection - ([16caa8a](https://github.com/adaouat/heraut/commit/16caa8a0950814327360505624d25ebca35b26fe)) by @bchatard

<!-- heraut-release: v0.33.0 -->
## [0.33.0](https://github.com/adaouat/heraut/compare/v0.32.0..v0.33.0) - 2026-06-15

### 🚀 Features

- *(deps)* Bump forge to v0.17.0 - ([8feead4](https://github.com/adaouat/heraut/commit/8feead4698d652b88d20287dcfc5b80a2a76ee91)) by @bchatard

- *(scaffold)* Preserve release.assets, tickets, remote_metadata on init update - ([c58327e](https://github.com/adaouat/heraut/commit/c58327efa35ab4305385923ffb2c0e4d00d0df74)) by @bchatard


### 🐛 Bug Fixes

- *(versioning/semver)* Anchor BREAKING CHANGE footer to line start (T106) - ([babd265](https://github.com/adaouat/heraut/commit/babd26541d22ed792e7de2e7df70a5a9d9129356)) by @bchatard

- *(versioning/semver)* Require BREAKING CHANGE footer to start its paragraph - ([b370bfa](https://github.com/adaouat/heraut/commit/b370bfa14e26bcb2685fa871a6f92cd0826014fd)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T106 — fix isBreaking footer-anchoring false positive - ([7181aba](https://github.com/adaouat/heraut/commit/7181aba8b78ededa05b61c1a16559f3c90de63b1)) by @bchatard

- *(roadmap)* Add T107/T108 — heraut init config round-trip - ([99e818e](https://github.com/adaouat/heraut/commit/99e818ec6d2bee0bebbc3d0397130aeaec39ab91)) by @bchatard

<!-- heraut-release: v0.32.0 -->
## [0.32.0](https://github.com/adaouat/heraut/compare/v0.31.0..v0.32.0) - 2026-06-14

### 🚀 Features

- *(app)* Check runtime --env checks the env's effective platforms - ([74ae0e1](https://github.com/adaouat/heraut/commit/74ae0e1f1f4d222ff4f1f8ef6c0e49f2f9063a64)) by @bchatard

- *(config)* Validate tag_pattern requires git-cliff generator - ([bcd9467](https://github.com/adaouat/heraut/commit/bcd9467dd5671b73d1660a09aae7d32f6bfb26b6)) by @bchatard

- *(scaffold)* Warn before dropping unsupported settings on init update - ([1a0f3f9](https://github.com/adaouat/heraut/commit/1a0f3f9d94778290479efaacc4b3b38cf26427b0)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Unify --version override validation across release/changelog - ([e269720](https://github.com/adaouat/heraut/commit/e2697206840e0567de991e48a3494497c5cbd9a3)) by @bchatard

- *(cmd)* Align check/version validation, no-config, and exit codes - ([d2406b6](https://github.com/adaouat/heraut/commit/d2406b61f23695cbf33846a195559e38fda19968)) by @bchatard

- *(cmd/release)* Inherit root platforms when env release omits platforms - ([1b5283e](https://github.com/adaouat/heraut/commit/1b5283eb7d850281d349dcea22175e9243a11ca3)) by @bchatard

- *(pipeline)* Push only the resolved tag, not all local tags - ([8e08976](https://github.com/adaouat/heraut/commit/8e08976003c721da462b556e52de6f36bbfa32fd)) by @bchatard

- *(platforms/gitlab)* Inject token_env into release-time glab calls - ([bd0bcb9](https://github.com/adaouat/heraut/commit/bd0bcb975bd84c68c9563bbbe325c324731a0a9a)) by @bchatard

- *(versioning/perenv)* Skip pre-release tags in semver-per-env BumpAuto - ([938b911](https://github.com/adaouat/heraut/commit/938b91181f07b8fc418a5d017268f61834df719a)) by @bchatard

- *(versioning/semver)* Anchor breaking-change bang to commit type prefix - ([f4a8e9e](https://github.com/adaouat/heraut/commit/f4a8e9e53c579f10f520f57d80f8dd1a9fd960fe)) by @bchatard

- *(versioning/semver)* Skip pre-release tags when resolving current version - ([3e4b71a](https://github.com/adaouat/heraut/commit/3e4b71a75718abe1995e2a20788effbe4a270200)) by @bchatard


### 🚜 Refactor

- *(config)* Extract shared EffectivePlatforms helper (T105) - ([f9ec386](https://github.com/adaouat/heraut/commit/f9ec386ac7e296c0a2803a0d87323f097aedb51c)) by @bchatard

- Hygiene pass — drop T-id comments, dedupe iota, unify case - ([8413f47](https://github.com/adaouat/heraut/commit/8413f4768a851b6c7942c421899f62bf30539582)) by @bchatard


### 📚 Documentation

- *(claude)* Rewrite CLAUDE.md to post-forge reality - ([6aa08e4](https://github.com/adaouat/heraut/commit/6aa08e459db06656f3dc1cd649f2f8356fdfabb3)) by @bchatard

- *(roadmap)* Add phase 17 — full-project review remediation - ([0cdca6a](https://github.com/adaouat/heraut/commit/0cdca6ae4133cdc9a0fda057da6f92318e2bd3ce)) by @bchatard

- *(roadmap)* Reconcile v1.0.0 checkpoints and refresh overview - ([98702f2](https://github.com/adaouat/heraut/commit/98702f244584a7891bcf958594c78fdc932d6c2b)) by @bchatard

- *(roadmap)* Add T105 — extract shared effective-platforms helper - ([319d73b](https://github.com/adaouat/heraut/commit/319d73b98c2406e0cb40aaebaba5aa8d1d7b48c8)) by @bchatard

- *(specs)* Sync platform tables and document whatsnew (T94) - ([b1ac326](https://github.com/adaouat/heraut/commit/b1ac326b2b5c809852c2d0364e80b81a2e060932)) by @bchatard

- *(specs)* Reflect T91's anchored breaking-change detection in spec 04 - ([25be6cd](https://github.com/adaouat/heraut/commit/25be6cd18cc144f13817842cb7e1bb1a0349dac1)) by @bchatard

- *(specs)* Fix remaining name/catalog/upload-asset drift - ([ba47155](https://github.com/adaouat/heraut/commit/ba47155b91038dd4d861732b0d203904cc8504d4)) by @bchatard

<!-- heraut-release: v0.31.0 -->
## [0.31.0](https://github.com/adaouat/heraut/compare/v0.30.2..v0.31.0) - 2026-06-12

### 🚀 Features

- *(app)* One heraut check runtime Platforms row per configured entry - ([6bdc4b4](https://github.com/adaouat/heraut/commit/6bdc4b44187766af1d426db10a848848602f075e)) by @bchatard

- *(config)* Require unique platform name, allow self-hosted base_url - ([2d6f2f6](https://github.com/adaouat/heraut/commit/2d6f2f6cb079595a26e2bd9d0da081a6e7a3fd4d)) by @bchatard

- *(platforms/github)* Support self-hosted instances via GH_HOST - ([c113508](https://github.com/adaouat/heraut/commit/c113508953c9a43d714ac57ce7fe24eb5d3d3d19)) by @bchatard

- *(platforms/gitlab)* Support self-hosted instances via GITLAB_HOST - ([3bfdb06](https://github.com/adaouat/heraut/commit/3bfdb0676abda29058987054f361ba0752e2a4e3)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0025, supersede ADR-0020 (multi-instance platforms) - ([b3ae621](https://github.com/adaouat/heraut/commit/b3ae6216d5b734a92c4fc4cc8bc69ae70d126717)) by @bchatard

- *(app)* Clarify Platforms section dispatch order in RuntimeCheck - ([e47b250](https://github.com/adaouat/heraut/commit/e47b250d7a14ae90b40bb83ee65c586c3201ebf2)) by @bchatard

- *(plans)* Add multi-instance platforms implementation plan - ([4f9eb70](https://github.com/adaouat/heraut/commit/4f9eb7055cec2156663327004a17ac630fd1c3f1)) by @bchatard

- Design spec for multi-instance same-platform releases - ([2b3e99b](https://github.com/adaouat/heraut/commit/2b3e99be5926448915e5f7d90f4131ee7841a861)) by @bchatard


### 🎨 Styling

- *(app)* Drop unneeded loop variable copy in check.go - ([60b3e9d](https://github.com/adaouat/heraut/commit/60b3e9dc9c919bb7f0b2fe008753bbe0b0c2fb3e)) by @bchatard

<!-- heraut-release: v0.30.2 -->
## [0.30.2](https://github.com/adaouat/heraut/compare/v0.30.1..v0.30.2) - 2026-06-12

### 🐛 Bug Fixes

- *(deps)* Bump forge to v0.16.0 - ([56d38f7](https://github.com/adaouat/heraut/commit/56d38f7d51bce67cf201de5d585feff5370303ba)) by @bchatard

<!-- heraut-release: v0.30.1 -->
## [0.30.1](https://github.com/adaouat/heraut/compare/v0.30.0..v0.30.1) - 2026-06-11

### 🎨 Styling

- Gofmt -s on calver parser_test - ([e5ec535](https://github.com/adaouat/heraut/commit/e5ec535375aa14ca9c872bf563cece3ce3ffe5e5)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Run the full hk linter set in CI (hadolint, actionlint, typos, …) - ([0906de5](https://github.com/adaouat/heraut/commit/0906de56c76fdaf2dc5e1700e2d4ccfd1b372e69)) by @bchatard

- Fix shellcheck findings in release.yml run blocks - ([c8cb125](https://github.com/adaouat/heraut/commit/c8cb1253ee4d1e715a99727187b4cd6e289058ea)) by @bchatard

<!-- heraut-release: v0.30.0 -->
## [0.30.0](https://github.com/adaouat/heraut/compare/v0.29.0..v0.30.0) - 2026-06-11

### 🚀 Features

- *(app)* Propagate tickets config onto content drivers - ([10410fa](https://github.com/adaouat/heraut/commit/10410fa7a6d9b2ab7709376d95b9b2370697abdf)) by @bchatard

- *(config)* Add tickets field for issue-tracker links - ([770c318](https://github.com/adaouat/heraut/commit/770c31816a7b13aafe690fff35b81d64d9331f05)) by @bchatard

- *(config)* Validate tickets (regex, {ticket} url, git-cliff only) - ([a159801](https://github.com/adaouat/heraut/commit/a15980141a30bd5e5e20cd0b4918093211621400)) by @bchatard

- *(config)* Add tickets to schema + sample + fixtures - ([0de6706](https://github.com/adaouat/heraut/commit/0de6706295a1d00cb1b9b2c1376640825cd4cbb4)) by @bchatard

- *(generators/gitcliff)* Inject ticket link_parsers into effective config - ([cc1925d](https://github.com/adaouat/heraut/commit/cc1925dfdf822934e8aabf0381326a20f6afaad7)) by @bchatard

- *(generators/gitcliff)* Render ticket links in changelog and release notes - ([98f83e1](https://github.com/adaouat/heraut/commit/98f83e14817ef671d209d9d0aeeab29ac1f489fe)) by @bchatard


### 📚 Documentation

- *(plans)* Add ticket-linking design spec - ([6dee113](https://github.com/adaouat/heraut/commit/6dee113ec25380379575f08f006a51707d73d31c)) by @bchatard

- *(plans)* Add ticket-linking implementation plan - ([d33f307](https://github.com/adaouat/heraut/commit/d33f307cb016e3e6f72b89e3882d996a523ed9d3)) by @bchatard

- *(roadmap)* Add Phase 15 — ticket linking (T79–T82) - ([dfc44c5](https://github.com/adaouat/heraut/commit/dfc44c54cea71fa718d170607ea66f86f3fe048a)) by @bchatard

- ADR-0024 ticket linking; document tickets; complete T79–T82 - ([485c07a](https://github.com/adaouat/heraut/commit/485c07af93d398cc78db68b238a320834e9d4391)) by @bchatard

<!-- heraut-release: v0.29.0 -->
## [0.29.0](https://github.com/adaouat/heraut/compare/v0.28.0..v0.29.0) - 2026-06-11

### 🚀 Features

- *(cmd)* Add --build to heraut release for build-id release flows - ([280b29d](https://github.com/adaouat/heraut/commit/280b29df0e307f41ff402180daa79376996a2e01)) by @bchatard


### 🐛 Bug Fixes

- *(generators/gitcliff)* Render New Contributors from any platform's remote - ([316ce84](https://github.com/adaouat/heraut/commit/316ce846e33400cabea6cbc6200a6d6d310f823d)) by @bchatard


### 📚 Documentation

- *(roadmap)* Mark T68 done (checkbox lag; work landed in ADR-0021) - ([7061e89](https://github.com/adaouat/heraut/commit/7061e89fa3c6ce8b419d6aae8b2bc1c4f6315f04)) by @bchatard

- *(roadmap)* Complete T57 (heraut release --build) - ([d86c09b](https://github.com/adaouat/heraut/commit/d86c09ba961e31c742bbfd8749b23e026487ae0a)) by @bchatard

- *(specs)* Document heraut release --build (T57) - ([3e8e37a](https://github.com/adaouat/heraut/commit/3e8e37a8ecd53a158f1ce8738ae26f6c8272c90d)) by @bchatard


### 🎨 Styling

- *(generators/gitcliff)* Drop redundant version heading from release notes - ([c977f61](https://github.com/adaouat/heraut/commit/c977f61c2386f848bedeb19a58b389aaf00c4297)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Keep CHANGELOG.md in Docker build context for the whatsnew embed - ([acac7b6](https://github.com/adaouat/heraut/commit/acac7b60e7022ccc844b8792012b2a11a6820f38)) by @bchatard

<!-- heraut-release: v0.28.0 -->
## [0.28.0](https://github.com/adaouat/heraut/compare/v0.27.0..v0.28.0) - 2026-06-10

### 🚀 Features

- *(whatsnew)* Embed CHANGELOG.md as the offline fallback - ([09fe57c](https://github.com/adaouat/heraut/commit/09fe57cd825096f7d42c738e2203a8bd51e6778e)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.15.0 - ([93cee93](https://github.com/adaouat/heraut/commit/93cee93d646ecb2e7e501c5f675055a5ca3e4a60)) by @bchatard

<!-- heraut-release: v0.27.0 -->
## [0.27.0](https://github.com/adaouat/heraut/compare/v0.26.0..v0.27.0) - 2026-06-10

### 🚀 Features

- *(cmd)* Add whatsnew command, adopt forge's shared hint wiring - ([9457530](https://github.com/adaouat/heraut/commit/94575309ed2de5f2f78a56a803feec796cfa69b9)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.13.0 - ([6a4f278](https://github.com/adaouat/heraut/commit/6a4f2782d1dd3410372d625a44e5ea6252e2aded)) by @bchatard

- *(deps)* Bump forge to v0.14.0 - ([b36f93a](https://github.com/adaouat/heraut/commit/b36f93add337fa6c7d99110dd257d4c66c79cea5)) by @bchatard

<!-- heraut-release: v0.26.0 -->
## [0.26.0](https://github.com/adaouat/heraut/compare/v0.25.1..v0.26.0) - 2026-06-10

### 🚀 Features

- *(app)* Propagate remote_metadata policy + report cliff degrade - ([a465871](https://github.com/adaouat/heraut/commit/a465871cbb4e7626297cdb82141f38467ea62305)) by @bchatard

- *(cmd)* Add --offline flag forcing remote_metadata: disabled - ([2dffbe0](https://github.com/adaouat/heraut/commit/2dffbe086b63c65faee0a337b12f20c0d8f580d6)) by @bchatard

- *(config)* Add remote_metadata policy field + validation - ([b9a467c](https://github.com/adaouat/heraut/commit/b9a467c4ccfa3437955a3d0d080ef34e3d30a747)) by @bchatard

- *(config)* Add remote_metadata to schema.json + sample + fixtures - ([7aa259f](https://github.com/adaouat/heraut/commit/7aa259f04d1b711bc6f802f110bcf0c5fda3b412)) by @bchatard

- *(generators/gitcliff)* Honor remote_metadata policy via --offline - ([e14c020](https://github.com/adaouat/heraut/commit/e14c020028999da0abf7a1b07104ad817c1c353f)) by @bchatard

- *(pipeline)* Surface remote-metadata degrade as a step sub-result - ([7c682e1](https://github.com/adaouat/heraut/commit/7c682e15015da32aeea5a11c16e3f03f942e1528)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0023 remote-metadata policy; complete roadmap T78 - ([fb22f0a](https://github.com/adaouat/heraut/commit/fb22f0a61983c46cd8d889538291e1f71e678089)) by @bchatard

- *(adr)* Record why the CLI override is boolean --offline (ADR-0023) - ([e93cb06](https://github.com/adaouat/heraut/commit/e93cb06291a66e7aa844da7cd406d382f5225b2c)) by @bchatard

- *(roadmap)* Add T78 — remote_metadata policy for git-cliff enrichment - ([9680617](https://github.com/adaouat/heraut/commit/9680617638b460bcadf76f93bb7812460f7f18f8)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Authenticate git-cliff GitHub API calls in release workflow - ([cc8f128](https://github.com/adaouat/heraut/commit/cc8f1282c3f848ad16916a4818d7488aef9cb96e)) by @bchatard

<!-- heraut-release: v0.25.1 -->
## [0.25.1](https://github.com/adaouat/heraut/compare/v0.25.0..v0.25.1) - 2026-06-10

### 🐛 Bug Fixes

- *(deps)* Run go mod tidy - ([bc8a7b9](https://github.com/adaouat/heraut/commit/bc8a7b9bf88bd836c545353503f21cb3792e0398)) by @bchatard


### 🚜 Refactor

- Align forge/log import alias to forgelog - ([14750f4](https://github.com/adaouat/heraut/commit/14750f4ee20b1708eee0320f67fd454446f9a87e)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.11.1 - ([82dd26c](https://github.com/adaouat/heraut/commit/82dd26c2ce1700f243a3a5afd185ce5da61a29e7)) by @bchatard

<!-- heraut-release: v0.25.0 -->
## [0.25.0](https://github.com/adaouat/heraut/compare/v0.24.0..v0.25.0) - 2026-06-09

### 🚀 Features

- *(generators/gitcliff)* Fat injection / thin branch-free templates - ([1c5301d](https://github.com/adaouat/heraut/commit/1c5301dcb8fa23d4f8cc890cff26aa96b8ff581a)) by @bchatard


### 🐛 Bug Fixes

- *(generators/cocogitto)* Repair embedded cog.toml for cog 7.0.0 + enrich - ([b8b659e](https://github.com/adaouat/heraut/commit/b8b659ee55e6637b41ae468657674bb9c22f39b2)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T76 — richer cocogitto default templates - ([f0396f8](https://github.com/adaouat/heraut/commit/f0396f81165f7c910e013710d0a0e700542365d1)) by @bchatard


### 🧪 Testing

- *(generators)* Real-CLI smoke tests for embedded default configs - ([960d24b](https://github.com/adaouat/heraut/commit/960d24b8d99d0abdcb5fbabebef8c32a3c4517d7)) by @bchatard

<!-- heraut-release: v0.24.0 -->
## [0.24.0](https://github.com/adaouat/heraut/compare/v0.23.1..v0.24.0) - 2026-06-09

### 🚀 Features

- *(config)* Add per-platform base_url field with self-hosted gate - ([35da050](https://github.com/adaouat/heraut/commit/35da0504a9b50c4b82d300f1c9c73b83d1dcc8a1)) by @bchatard

- *(generators/cocogitto)* Render per-platform commit links in templates - ([52290c4](https://github.com/adaouat/heraut/commit/52290c4da924bfc54bb592d0173648c94669c411)) by @bchatard

- *(generators/gitcliff)* Prefer heraut-injected link context in templates - ([928e917](https://github.com/adaouat/heraut/commit/928e91780c7ede55c09808984adaa9fcec4d2a41)) by @bchatard

- *(pipeline)* Regenerate release notes per platform when multi-target - ([3062929](https://github.com/adaouat/heraut/commit/3062929c8fa94402418298883282c861a8403d69)) by @bchatard

- *(port)* Carry per-platform LinkContext through Generator.Generate - ([78d25c0](https://github.com/adaouat/heraut/commit/78d25c079d356ff1a74af3ccccbed8bf0a446982)) by @bchatard

- *(port)* Expose per-platform LinkContext() on port.Platform - ([34aff60](https://github.com/adaouat/heraut/commit/34aff60cb1c2297e962364ad8f0ee842d7302421)) by @bchatard

- *(release)* Add operator-debugging diagnostics to the release pipeline - ([46ebbc7](https://github.com/adaouat/heraut/commit/46ebbc7ad8924fae1c2960e990cd19d0aea3df46)) by @bchatard

- *(ui)* Brand the heraut banner in heraldic gold - ([cc01486](https://github.com/adaouat/heraut/commit/cc01486781282e44442f612110ad70e8513af4d2)) by @bchatard


### 🐛 Bug Fixes

- *(generators/gitcliff)* GitHub PR links use /pull/ not /pulls/ - ([d5a6353](https://github.com/adaouat/heraut/commit/d5a6353bb2c297db9c8c0b6f14aec92046545afb)) by @bchatard


### 📚 Documentation

- *(adr)* Add 0020 per-platform base_url; complete T65 - ([c60a5fc](https://github.com/adaouat/heraut/commit/c60a5fc0ffe72b9bf982f3cba5ababd7f5c2ea51)) by @bchatard

- *(adr)* Record single-platform CI non-regression invariant for base_url - ([7a8f93e](https://github.com/adaouat/heraut/commit/7a8f93e699ee909013f52009753a4b9d8d93fc07)) by @bchatard

- *(adr)* Defer ReleaseURL base_url wiring to the host-targeting thread - ([6790cd0](https://github.com/adaouat/heraut/commit/6790cd09092d20bc949570c5c67be31e94b81a73)) by @bchatard

- *(adr)* Add 0021 per-platform release notes; complete T67 - ([9b50820](https://github.com/adaouat/heraut/commit/9b508208b034440f8d27946c85e209552c1caf05)) by @bchatard

- *(adr)* Resolve T68 context-injection shape with PoC findings - ([259cebf](https://github.com/adaouat/heraut/commit/259cebff49a865ab28c6676bb3942c05e5b4493f)) by @bchatard

- *(cmd)* Clarify --verbose help — echoes commands and emits diagnostics - ([1f32a53](https://github.com/adaouat/heraut/commit/1f32a5341149777bdaf065080d62d311a7f27260)) by @bchatard

- *(roadmap)* Add Phase 14 — multi-platform release correctness (T65-T73) - ([c30c695](https://github.com/adaouat/heraut/commit/c30c695ecb966523e5fe3a9759c32c478d9d1abc)) by @bchatard

- *(roadmap)* Add T75 — fat-injection / thin templates (deferred) - ([e378691](https://github.com/adaouat/heraut/commit/e3786911383df1a21ff3ab909e96b4a4c3fe4953)) by @bchatard

- *(roadmap)* Refine T75 — concrete prefix vars, fully-thin contract - ([28b4aa3](https://github.com/adaouat/heraut/commit/28b4aa32c545d5d5a066ff0c0ea60bd2db8a1405)) by @bchatard

- *(spec)* Document communique's multi-platform link-resolution exclusion - ([546836d](https://github.com/adaouat/heraut/commit/546836dd4e1ff81e715a4e2211a8cbc2c8db618e)) by @bchatard


### 🧪 Testing

- *(pipeline)* End-to-end multi-platform distinct-notes integration test - ([432a78f](https://github.com/adaouat/heraut/commit/432a78fa0971aba58b55b3cebd591be92939cd59)) by @bchatard


### 💼 Other

- *(deps)* Bump forge to v0.11.0 - ([aa7ddb6](https://github.com/adaouat/heraut/commit/aa7ddb6432b798f647c7c766ac469e587b323c8e)) by @bchatard

<!-- heraut-release: v0.23.1 -->
## [0.23.1](https://github.com/adaouat/heraut/compare/v0.23.0..v0.23.1) - 2026-06-07

### 🐛 Bug Fixes

- Readable --help usage block (bump forge to v0.9.0) - ([618e95d](https://github.com/adaouat/heraut/commit/618e95d2c640aa7dda213e409362c1b05a0458a0)) by @bchatard

<!-- heraut-release: v0.23.0 -->
## [0.23.0](https://github.com/adaouat/heraut/compare/v0.22.0..v0.23.0) - 2026-06-05

### 🚀 Features

- *(cmd)* Adopt forge cli.Run + theme (drop direct fang) - ([ea3eed8](https://github.com/adaouat/heraut/commit/ea3eed8d3ea36ab89f6b2be00df37836f561040c)) by @bchatard

- Brand huh prompts with the Heraldic theme - ([6801a3d](https://github.com/adaouat/heraut/commit/6801a3d5540d559001a0327b0888083fe1edf7c8)) by @bchatard

<!-- heraut-release: v0.22.0 -->
## [0.22.0](https://github.com/adaouat/heraut/compare/v0.21.1..v0.22.0) - 2026-06-05

### 🚀 Features

- *(cmd)* Apply the Heraldic fang theme (forge v0.7.0) - ([e2add7d](https://github.com/adaouat/heraut/commit/e2add7ddf62bc54d818eebc7e325dd3c350091aa)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Use global git identity, simplify cask commit - ([1bf1f44](https://github.com/adaouat/heraut/commit/1bf1f44dfd36f063d7170dc66841359bf42c99f7)) by @bchatard

- *(release)* Use forge's release-setup composite action - ([e9b6d74](https://github.com/adaouat/heraut/commit/e9b6d747f35e7c0e8ab29b8c989b868646f44814)) by @bchatard

<!-- heraut-release: v0.21.1 -->
## [0.21.1](https://github.com/adaouat/heraut/compare/v0.21.0..v0.21.1) - 2026-06-04

### 🚜 Refactor

- *(cmd)* Drop self-update, use forge updatecheck hint - ([b92ff7a](https://github.com/adaouat/heraut/commit/b92ff7ae4e817e642bf4b17b89c3e28ff98ba6d2)) by @bchatard

- *(config)* Use forge config primitives - ([53e89f5](https://github.com/adaouat/heraut/commit/53e89f52b4f6578daf2f1891e6452b407e6372f1)) by @bchatard

- *(config)* Emit forge's config error wording - ([17d46eb](https://github.com/adaouat/heraut/commit/17d46eb5526957fe86f1e7ee0f1bdb612efc8ea6)) by @bchatard

- *(exec)* Consume forge exec.Runner and exectest - ([e7fc732](https://github.com/adaouat/heraut/commit/e7fc7322e75e9cb8046e62ede621ac5c169a8dc6)) by @bchatard

- *(exitcode)* Delegate Wrap/Resolve to forge - ([9f835fa](https://github.com/adaouat/heraut/commit/9f835fab94e127c239712a9b11a987fbda75a3e3)) by @bchatard

- *(exitcode)* Re-export forge's shared exit codes - ([a5e9d5f](https://github.com/adaouat/heraut/commit/a5e9d5fa1fb60f184e6978ec955391585e282cc5)) by @bchatard

- *(ui)* Route status/header/detection through forge - ([2af13c8](https://github.com/adaouat/heraut/commit/2af13c88865789792306f6f102bffc92eaaeabd7)) by @bchatard

- *(ui)* Run checks and pipeline steps via forge.Spinner - ([42828e6](https://github.com/adaouat/heraut/commit/42828e6a94ff728b10347876bd1f70d09ad5ca1b)) by @bchatard


### 📚 Documentation

- *(readme)* Drop removed self-update references - ([75ae055](https://github.com/adaouat/heraut/commit/75ae055c07d79cdf90cad27279c33f96a043192f)) by @bchatard

- Mark self-update superseded across specs and ADR-0014 - ([eb811b3](https://github.com/adaouat/heraut/commit/eb811b38c107b6a4dcfa5b081607769088126a58)) by @bchatard

- Document heraut Homebrew cask install and ADR notes - ([5d5b008](https://github.com/adaouat/heraut/commit/5d5b008b1b82408647402f6d8280294d13c2b03b)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Call forge's shared lint/test reusable workflow - ([42397fe](https://github.com/adaouat/heraut/commit/42397fe70b3a8878318ea754f30d3c7a9be31e61)) by @bchatard

- Re-pin forge go-ci to v0.6.1 and set coverage-threshold - ([661119e](https://github.com/adaouat/heraut/commit/661119e6ed147a339fc966d934467c78e62d47c7)) by @bchatard

- Publish Homebrew cask to adaouat/homebrew-tap - ([697056e](https://github.com/adaouat/heraut/commit/697056e92238a6585d384fe237e28ce1f7f16e1c)) by @bchatard


### 💼 Other

- Bump Go toolchain lock to 1.26.4 - ([45233c8](https://github.com/adaouat/heraut/commit/45233c8f891ac9128125e3c8122620204b876bbe)) by @bchatard

- Bump go.mod directive to 1.26.4 - ([2dd5018](https://github.com/adaouat/heraut/commit/2dd5018a15cdc064a150487e9c5751107cd52a69)) by @bchatard

- Depend on published forge v0.6.2 (drop replace) - ([e5d3d09](https://github.com/adaouat/heraut/commit/e5d3d09394721f0e3feb279cc87b85f4913a833e)) by @bchatard

<!-- heraut-release: v0.21.0 -->
## [0.21.0](https://github.com/adaouat/heraut/compare/v0.20.1..v0.21.0) - 2026-06-02

### 🚀 Features

- *(cmd)* Add --no-push flag to heraut changelog - ([c807c1d](https://github.com/adaouat/heraut/commit/c807c1d5960bc289499f6f1784c901bb6920857b)) by @bchatard

<!-- heraut-release: v0.20.1 -->
## [0.20.1](https://github.com/adaouat/heraut/compare/v0.20.0..v0.20.1) - 2026-06-02

### 🐛 Bug Fixes

- *(selfupdate)* Only hint when latest is strictly newer than current - ([49557ce](https://github.com/adaouat/heraut/commit/49557ce6c81350aa39124c9a79f7211bcb4454ea)) by @bchatard

<!-- heraut-release: v0.20.0 -->
## [0.20.0](https://github.com/adaouat/heraut/compare/v0.19.0..v0.20.0) - 2026-06-02

### 🚀 Features

- *(app)* Enforce per-env branch guard (T60) - ([56c0445](https://github.com/adaouat/heraut/commit/56c0445fdf78522bac643aae128081e39247f634)) by @bchatard

- *(changelog)* Auto-derive tag_pattern to scope per-env changelogs (T61) - ([c8970a3](https://github.com/adaouat/heraut/commit/c8970a3e7f6fb6413c591560d3591e583587e10e)) by @bchatard

- *(changelog)* Strip env/build tokens from changelog headings (T62) - ([359d9fd](https://github.com/adaouat/heraut/commit/359d9fdd7482b521662d7066e617edab567e1d46)) by @bchatard

- *(config)* Per-env content-driver overrides deep-merge (T63, ADR-0019) - ([e0446f2](https://github.com/adaouat/heraut/commit/e0446f21b125ae560aaa4b5967a3a6d04151d91d)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T63 — per-env content-driver overrides deep-merge - ([3887510](https://github.com/adaouat/heraut/commit/38875102af09ce22ac09415ca5fe59f78fc69c7f)) by @bchatard

- Clarify that an omitted env branch imposes no restriction (T60) - ([e4d4bba](https://github.com/adaouat/heraut/commit/e4d4bba9d84e6eced5ecc5ab67276ab2657dd93d)) by @bchatard

<!-- heraut-release: v0.19.0 -->
## [0.19.0](https://github.com/adaouat/heraut/compare/v0.18.0..v0.19.0) - 2026-06-01

### 🚀 Features

- *(changelog)* {build} token and --build flag for CI build IDs - ([7f66a21](https://github.com/adaouat/heraut/commit/7f66a21f4576aed684579bd474b72d1d679b6491)) by @bchatard

- *(changelog)* Validate --build value up front (T55) - ([533fe56](https://github.com/adaouat/heraut/commit/533fe56babcd51fb01a0e00de7e9f4629ecc0cc9)) by @bchatard

- *(gitcliff)* Derive build-id postprocessor pattern from tag_format - ([1a81167](https://github.com/adaouat/heraut/commit/1a811677d0426095be1bd462f2c9923ab1df0c60)) by @bchatard

- *(tagfmt)* Actionable error when {build} format lacks a build ID (T59) - ([7283fe8](https://github.com/adaouat/heraut/commit/7283fe8f6e6a0d148413347d7cc9f0be4349bbad)) by @bchatard

- *(version)* Add --bare to version current (T58) - ([9926afb](https://github.com/adaouat/heraut/commit/9926afbcd2ab560acfe5d3461bbf1feb4c746dd4)) by @bchatard


### 🐛 Bug Fixes

- *(app)* Version current honours top-level tag_format (T54) - ([4354bdc](https://github.com/adaouat/heraut/commit/4354bdcdda8ea1f02905a8c8a2f35a30da156c9d)) by @bchatard

- *(cliff)* Reflect injected build-id postprocessor in effective config (T56) - ([bcb9f01](https://github.com/adaouat/heraut/commit/bcb9f018f0fe8fbadb41cfecc9e83a550911f2e2)) by @bchatard


### 📚 Documentation

- *(guides)* Mobile/CI multi-build tagging how-to - ([40dbec9](https://github.com/adaouat/heraut/commit/40dbec90db926fcd92385b2650aae052089a57a6)) by @bchatard

- *(roadmap)* Note T57 held pending production use of the changelog flow - ([e94d34a](https://github.com/adaouat/heraut/commit/e94d34a1650c60642a100737ef721ad0cad7e820)) by @bchatard

- Record build-id review findings as roadmap T53–T59 + spec caveats - ([4c6b9f7](https://github.com/adaouat/heraut/commit/4c6b9f78fa160f09cae803c69a8e5502236701f8)) by @bchatard


### 🧪 Testing

- *(app)* Cover build-id resolver and CurrentVersion paths - ([ab78fa4](https://github.com/adaouat/heraut/commit/ab78fa434e77897e3ffd2b9572db6a51de620492)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(osv-scan)* Point at the subdirectory action, not the repo root - ([6025dd1](https://github.com/adaouat/heraut/commit/6025dd1958092c5db27ae21376e1790e8ff3c8bf)) by @bchatard

<!-- heraut-release: v0.18.0 -->
## [0.18.0](https://github.com/adaouat/heraut/compare/v0.17.0..v0.18.0) - 2026-06-01

### 🚀 Features

- *(scaffold)* Token env var is now a select with known + custom option - ([938b607](https://github.com/adaouat/heraut/commit/938b6071d6f7d615f6fd756c9391265c7d6198ea)) by @bchatard


### 🐛 Bug Fixes

- *(scaffold)* Wrap token names in backticks to prevent italic rendering - ([6ed4d45](https://github.com/adaouat/heraut/commit/6ed4d458ab16a8d6a8e4ead329d382dc2b494a41)) by @bchatard

<!-- heraut-release: v0.17.0 -->
## [0.17.0](https://github.com/adaouat/heraut/compare/v0.16.0..v0.17.0) - 2026-06-01

### 🚀 Features

- *(scaffold)* Show CI/CD tip after GitLab platform selection in init wizard - ([58fdb4e](https://github.com/adaouat/heraut/commit/58fdb4e56809bd8b9514c052d4d3e103f2e7abee)) by @bchatard

- *(scaffold)* Pre-fill project/repo from git remote in init wizard - ([5a666e5](https://github.com/adaouat/heraut/commit/5a666e55d96e4ad676518aa758ccbba799cfaa83)) by @bchatard


### 📚 Documentation

- Update specs and roadmap for today's check and init enhancements - ([29e58e8](https://github.com/adaouat/heraut/commit/29e58e8cf0a841be410135dd9ce9d54c1c3a5128)) by @bchatard

<!-- heraut-release: v0.16.0 -->
## [0.16.0](https://github.com/adaouat/heraut/compare/v0.15.6..v0.16.0) - 2026-06-01

### 🚀 Features

- *(cmd/check)* Display config file path and resolution source - ([db4c5ff](https://github.com/adaouat/heraut/commit/db4c5ff79c632e66a86058c104efba4f00e095dc)) by @bchatard

- *(cmd/check)* Runtime check works without a config file - ([1796095](https://github.com/adaouat/heraut/commit/179609527441ed78305cf1bf72559f359b7109b4)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Fix Docker version tags for workflow_dispatch trigger - ([4e65a80](https://github.com/adaouat/heraut/commit/4e65a80cceda5514f431c3f0a7c11d514124640d)) by @bchatard

<!-- heraut-release: v0.15.6 -->
## [0.15.6](https://github.com/adaouat/heraut/compare/v0.15.5..v0.15.6) - 2026-05-31

### ⚙️ Miscellaneous Tasks

- *(ci)* Remove heraut from mise, install directly in CI - ([5fb1a5f](https://github.com/adaouat/heraut/commit/5fb1a5f52056f910ebf17b1d1629691999569a99)) by @bchatard

<!-- heraut-release: v0.15.5 -->
## [0.15.5](https://github.com/adaouat/heraut/compare/v0.15.4..v0.15.5) - 2026-05-31

### ⚙️ Miscellaneous Tasks

- *(release)* Set bot identity and disable update hint - ([b6ae4f5](https://github.com/adaouat/heraut/commit/b6ae4f5acf5935030e3bf5b4c84bed89a33f917d)) by @bchatard

<!-- heraut-release: v0.15.4 -->
## [0.15.4](https://github.com/adaouat/heraut/compare/v0.15.3..v0.15.4) - 2026-05-31

### 🐛 Bug Fixes

- *(ci)* Set GPG ownertrust and no-tty for non-interactive signing - ([317c462](https://github.com/adaouat/heraut/commit/317c462a7d135ad0adb0b5cc8f056dad23c1844b)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Use crazy-max/ghaction-import-gpg for key setup - ([45f7837](https://github.com/adaouat/heraut/commit/45f78371759a129a3287881a0cddc3de02174cfd)) by @bchatard

<!-- heraut-release: v0.15.3 -->
## [0.15.3](https://github.com/adaouat/heraut/compare/v0.15.2..v0.15.3) - 2026-05-30

### 🐛 Bug Fixes

- *(ci)* Import GPG key without base64 decode - ([919337b](https://github.com/adaouat/heraut/commit/919337b1fb5f3564f67c259c376d04e7658d53f0)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Configure GPG commit and tag signing - ([02e045d](https://github.com/adaouat/heraut/commit/02e045d424e37ad2066603f61d5cf6b4cc9ae634)) by @bchatard

<!-- heraut-release: v0.15.2 -->
## [0.15.2](https://github.com/adaouat/heraut/compare/v0.15.1..v0.15.2) - 2026-05-30

### ⚙️ Miscellaneous Tasks

- *(config)* Add release notes generator to heraut's own config - ([ad74c6c](https://github.com/adaouat/heraut/commit/ad74c6c7edf34fc29dffe10e4fe0caa0782c9905)) by @bchatard

<!-- heraut-release: v0.15.1 -->
## [0.15.1](https://github.com/adaouat/heraut/compare/v0.15.0..v0.15.1) - 2026-05-30

### 🐛 Bug Fixes

- *(platforms)* Atomic create+upload to avoid GitHub HTTP 422 - ([3058a83](https://github.com/adaouat/heraut/commit/3058a8362a57378480b00dd7e4b50df4d1f659a0)) by @bchatard

<!-- heraut-release: v0.15.0 -->
## [0.15.0](https://github.com/adaouat/heraut/compare/v0.14.0..v0.15.0) - 2026-05-30

### 🚀 Features

- *(release)* T51 — CI build-then-release pipeline - ([57a2af6](https://github.com/adaouat/heraut/commit/57a2af6bf6201040945b949f83e3c4dcbeed69f7)) by @bchatard


### 🐛 Bug Fixes

- *(ci)* Strip release block before version next in bootstrap step - ([f039ef1](https://github.com/adaouat/heraut/commit/f039ef1fd391385dfc2f4fb6d0ace72e1decfb8e)) by @bchatard


### 📚 Documentation

- *(adr)* ADR-0018 — self-bootstrapping CI release pipeline - ([5ec7576](https://github.com/adaouat/heraut/commit/5ec7576cc0d0dc9c7d519a07c4d346b3e7f24c60)) by @bchatard

- *(roadmap)* Add T51 — CI build-then-release pipeline - ([0adad5e](https://github.com/adaouat/heraut/commit/0adad5e3562fb96bdbfc90c89abb01e56fa5140f)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(mise)* Add heraut as managed tool, auto-pin after release - ([551d5ac](https://github.com/adaouat/heraut/commit/551d5acdecd0e1371b566ff943b436cc22ba29a9)) by @bchatard

<!-- heraut-release: v0.14.0 -->
## [0.14.0](https://github.com/adaouat/heraut/compare/v0.13.4..v0.14.0) - 2026-05-30

### 🚀 Features

- *(cmd)* Honour HERAUT_FILE in heraut init write destination - ([bd7f023](https://github.com/adaouat/heraut/commit/bd7f0230c479c682dad93aea7695fb4a71e1c001)) by @bchatard

- *(config)* Add HERAUT_FILE env var for config file path - ([026a3fa](https://github.com/adaouat/heraut/commit/026a3fa4b77c967e29e5fcef4957925aa5887ec2)) by @bchatard


### 🐛 Bug Fixes

- *(config)* Trim whitespace from HERAUT_FILE and isolate env var in tests - ([27fd50c](https://github.com/adaouat/heraut/commit/27fd50c20bd3e2e76a65896794c1a786c1ac3efc)) by @bchatard


### 📚 Documentation

- *(adr)* Update ADR-0005 to document HERAUT_FILE discovery step - ([16011a7](https://github.com/adaouat/heraut/commit/16011a77e107b770a0bd31a6786f5fc853313076)) by @bchatard

- *(claude)* Add config discovery and non-obvious constraints sections - ([3817029](https://github.com/adaouat/heraut/commit/3817029f970884713919ee478a27a46235e2d6e1)) by @bchatard

- *(specs)* Document pre-commit hook behaviour for changelog commit - ([52a82ea](https://github.com/adaouat/heraut/commit/52a82eac9da39d08c46a18ec913edc84aa729a27)) by @bchatard


### 🧪 Testing

- *(config)* Cover HERAUT_FILE empty string fallthrough - ([bd3cbad](https://github.com/adaouat/heraut/commit/bd3cbadbab0d35e8efc7837aaf9a0ead7d1f3a14)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(config)* Add gopls + Claude Code plugins, exclude CHANGELOG from typos - ([3f261bd](https://github.com/adaouat/heraut/commit/3f261bd052a3cf9d3970cc9ff9e94d8b9c545a7b)) by @bchatard

<!-- heraut-release: v0.13.4 -->
## [0.13.4](https://github.com/adaouat/heraut/compare/v0.13.3..v0.13.4) - 2026-05-29

### 🐛 Bug Fixes

- *(selfupdate)* Correct checksum filename to match goreleaser config - ([8645ed2](https://github.com/adaouat/heraut/commit/8645ed21eae821b6b6059e5cbef804a1d2c0b44f)) by @bchatard

<!-- heraut-release: v0.13.3 -->
## [0.13.3](https://github.com/adaouat/heraut/compare/v0.13.2..v0.13.3) - 2026-05-29

### 🐛 Bug Fixes

- *(pipeline)* Disable_changelog no longer suppresses --tag - ([2fa8b0e](https://github.com/adaouat/heraut/commit/2fa8b0ebd8f76d8db0fa0dcf8d148114af942d08)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add T50 — disable_changelog should not suppress --tag - ([20c00fa](https://github.com/adaouat/heraut/commit/20c00fac71ef77ffa6c96b48686bbd6d756bf171)) by @bchatard

- *(specs)* Document release without notes as an explicit valid pattern - ([e409edb](https://github.com/adaouat/heraut/commit/e409edb640a5217eb74496f51f1b97fdb0893f35)) by @bchatard

<!-- heraut-release: v0.13.2 -->
## [0.13.2](https://github.com/adaouat/heraut/compare/v0.13.1..v0.13.2) - 2026-05-29

### 🐛 Bug Fixes

- *(cmd)* Error when heraut release has no platforms configured - ([7f38edf](https://github.com/adaouat/heraut/commit/7f38edf06100b0a590aea03cd46d6554f8c4ab0b)) by @bchatard


### 📚 Documentation

- *(specs)* Document heraut changelog tag-only workflow - ([2acd646](https://github.com/adaouat/heraut/commit/2acd64630b81fc08cf4181379ac630790522fc2b)) by @bchatard

<!-- heraut-release: v0.13.1 -->
## [0.13.1](https://github.com/adaouat/heraut/compare/v0.13.0..v0.13.1) - 2026-05-29

### 🐛 Bug Fixes

- *(pipeline)* Use explicit remote in git push calls - ([ad7dfff](https://github.com/adaouat/heraut/commit/ad7dfff5b9a4d67285332d0bf5db509ed44b7526)) by @bchatard


### 🧪 Testing

- *(platforms/github)* Cover draft+prerelease combination - ([911d362](https://github.com/adaouat/heraut/commit/911d362dfbac2d2f88bfa46239db2c7a44b6f6f4)) by @bchatard

<!-- heraut-release: v0.13.0 -->
## [0.13.0](https://github.com/adaouat/heraut/compare/v0.12.10..v0.13.0) - 2026-05-29

### 🚀 Features

- *(check)* Config-aware required vs optional tool checks in runtime - ([92b5fd1](https://github.com/adaouat/heraut/commit/92b5fd1d85e77885127592166a64ca534a424f64)) by @bchatard

- *(check)* Grouped runtime TUI — Git / Platforms / Generators - ([bc01b6e](https://github.com/adaouat/heraut/commit/bc01b6e6cecf9d9e4087b18ce527a48ae0ff1f2f)) by @bchatard

- *(config)* Rename versioning.prefix → versioning.tag_prefix - ([0e40585](https://github.com/adaouat/heraut/commit/0e40585a8d1d78a9db5bd084b2f384ade59b18e6)) by @bchatard

- *(platforms)* Add API auth verification to platform Check() - ([607cfa7](https://github.com/adaouat/heraut/commit/607cfa7e446e222fb0d80e1558cd3c227e8898b5)) by @bchatard


### 🐛 Bug Fixes

- *(check)* Always show optional tools in runtime check output - ([2842632](https://github.com/adaouat/heraut/commit/2842632776bec09356fca5c968ff5e46cb8af525)) by @bchatard

- *(config,scaffold)* Default changelog.output to CHANGELOG.md when empty - ([60ea9c7](https://github.com/adaouat/heraut/commit/60ea9c7c0e1b91dbc2bd6e6b1d69d5bbc00ba83f)) by @bchatard

- *(selfupdate)* Suppress hint and clear cache after successful update - ([e47be4d](https://github.com/adaouat/heraut/commit/e47be4db03e7fef026cd8dca45b55cf521675f81)) by @bchatard


### 📚 Documentation

- *(roadmap)* Complete Checkpoint K — Phase 10 beta polish done - ([cbafaba](https://github.com/adaouat/heraut/commit/cbafabab4e12799f0deb13906469b384e7d40e08)) by @bchatard

<!-- heraut-release: v0.12.10 -->
## [0.12.10](https://github.com/adaouat/heraut/compare/v0.12.9..v0.12.10) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Implement draft→publish flow for immutable release attestation - ([4d52b5a](https://github.com/adaouat/heraut/commit/4d52b5a91e26a89a4bab4cd18594e1aa83bde960)) by @bchatard

<!-- heraut-release: v0.12.9 -->
## [0.12.9](https://github.com/adaouat/heraut/compare/v0.12.8..v0.12.9) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Fix binary attestation to use checksums.txt - ([439cae5](https://github.com/adaouat/heraut/commit/439cae5cf69446a2bf1f0bdb8680dddd310c719b)) by @bchatard

<!-- heraut-release: v0.12.8 -->
## [0.12.8](https://github.com/adaouat/heraut/compare/v0.12.7..v0.12.8) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Use subject-path glob for binary attestation - ([6e6e386](https://github.com/adaouat/heraut/commit/6e6e386d2f80b0131f5abc76916730bde2606e11)) by @bchatard

<!-- heraut-release: v0.12.7 -->
## [0.12.7](https://github.com/adaouat/heraut/compare/v0.12.6..v0.12.7) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Use subject-checksums only for binary attestation - ([2ab644a](https://github.com/adaouat/heraut/commit/2ab644a23d56539ec8dab97a0e5bc494f502d4ef)) by @bchatard

<!-- heraut-release: v0.12.6 -->
## [0.12.6](https://github.com/adaouat/heraut/compare/v0.12.5..v0.12.6) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Switch to actions/attest for binary and image attestations - ([16f63f8](https://github.com/adaouat/heraut/commit/16f63f8549ea3a6562364560a3c2f0efec007812)) by @bchatard

<!-- heraut-release: v0.12.5 -->
## [0.12.5](https://github.com/adaouat/heraut/compare/v0.12.4..v0.12.5) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Upload attestation bundle as release asset - ([be9f817](https://github.com/adaouat/heraut/commit/be9f817ee1899c110c77149bc4f83fb1b3ca1df0)) by @bchatard

<!-- heraut-release: v0.12.4 -->
## [0.12.4](https://github.com/adaouat/heraut/compare/v0.12.3..v0.12.4) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- Add artifact-metadata: write permission to docker jobs - ([decfcbc](https://github.com/adaouat/heraut/commit/decfcbccc2625b5533ee4bef199ae2dc933dd01d)) by @bchatard

<!-- heraut-release: v0.12.3 -->
## [0.12.3](https://github.com/adaouat/heraut/compare/v0.12.2..v0.12.3) - 2026-05-28

### 📚 Documentation

- *(roadmap)* Add Phase 10 — Beta Polish (T43–T49) - ([6de2674](https://github.com/adaouat/heraut/commit/6de267472726373d8a6bff0a01e22a6ad25dc562)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Add attestations: write permission to release and docker jobs - ([a265f96](https://github.com/adaouat/heraut/commit/a265f96278f9c34b3b7627d5a7f9d24cada0e2e0)) by @bchatard

- Build linux/amd64 and linux/arm64 Docker images in parallel - ([f51daeb](https://github.com/adaouat/heraut/commit/f51daeba215080bf2f1314b9f193cc2687a2c958)) by @bchatard

<!-- heraut-release: v0.12.2 -->
## [0.12.2](https://github.com/adaouat/heraut/compare/v0.12.1..v0.12.2) - 2026-05-28

### ⚙️ Miscellaneous Tasks

- *(docker)* Disable update check in bundled image - ([422b199](https://github.com/adaouat/heraut/commit/422b1995df8a023e368bba2da80fc7e5613515d9)) by @bchatard

- *(mise)* Upgrade goreleaser 2.15 → 2.16 - ([220f4ab](https://github.com/adaouat/heraut/commit/220f4abda2bfbb3b79ea9e57a7247ab96f8b38d6)) by @bchatard

- Add build provenance attestations to release and docker jobs - ([6896852](https://github.com/adaouat/heraut/commit/6896852d0c06f34119893c257276f52ce2a766d2)) by @bchatard

<!-- heraut-release: v0.12.1 -->
## [0.12.1](https://github.com/adaouat/heraut/compare/v0.12.0..v0.12.1) - 2026-05-28

### 🐛 Bug Fixes

- *(scaffold)* Write prefix: "" explicitly when wizard input is empty - ([fef31ed](https://github.com/adaouat/heraut/commit/fef31ed9ac02ae498c8f7d6244f60dac07e4717e)) by @bchatard

- *(versioning/semver)* Strip tag prefix from --version override if present - ([75d04a6](https://github.com/adaouat/heraut/commit/75d04a6d0671df9deeceb371d12a17bb192c5039)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Parallelise goreleaser and docker jobs in release workflow - ([15ac51f](https://github.com/adaouat/heraut/commit/15ac51ff14aba0ab44208fdeefa7b51d34019a62)) by @bchatard

- Fix docker build cache miss on tag-triggered releases - ([193b685](https://github.com/adaouat/heraut/commit/193b685621d9f17b92f855ab7a0440abdf21cb6c)) by @bchatard

- Bump mise tools and add actionlint + hadolint linters - ([29024ef](https://github.com/adaouat/heraut/commit/29024ef23be22816d9c229e027bf3cc29f2fe383)) by @bchatard

<!-- heraut-release: v0.12.0 -->
## [0.12.0](https://github.com/adaouat/heraut/compare/v0.11.2..v0.12.0) - 2026-05-28

### 🚀 Features

- *(pipeline)* Honour git config tag.gpgSign for signed tags (Option B) - ([a7dbbd7](https://github.com/adaouat/heraut/commit/a7dbbd79417507c23ee61f6fdd5d27c05955c7c8)) by @bchatard

<!-- heraut-release: v0.11.2 -->
## [0.11.2](https://github.com/adaouat/heraut/compare/v0.11.1..v0.11.2) - 2026-05-27

### ⚙️ Miscellaneous Tasks

- Fix git-cliff-action --unreleased → --latest for release notes - ([72e08e1](https://github.com/adaouat/heraut/commit/72e08e15586e498f6a1bf09414a63ad0d7850ca2)) by @bchatard

<!-- heraut-release: v0.11.1 -->
## [0.11.1](https://github.com/adaouat/heraut/compare/v0.11.0..v0.11.1) - 2026-05-27

### 🐛 Bug Fixes

- *(generators/gitcliff)* Correct git-cliff range flags per mode - ([061149c](https://github.com/adaouat/heraut/commit/061149ce599e186c6980a0e1796891e00f101759)) by @bchatard

<!-- heraut-release: v0.11.0 -->
## [0.11.0](https://github.com/adaouat/heraut/compare/v0.10.0..v0.11.0) - 2026-05-27

### 🚀 Features

- *(pipeline)* Wire StepFn progress reporter into release pipeline (T41) - ([7020d82](https://github.com/adaouat/heraut/commit/7020d82f5eac8078362b4c2b2346ae543b59ab41)) by @bchatard

- *(pipeline)* Wire StepFn progress reporter into changelog pipeline (T42) - ([0c607ac](https://github.com/adaouat/heraut/commit/0c607aceaba51c2da5299fc06d0a4c03f30374b9)) by @bchatard

- *(ui)* Add Progress step runner and StepFn type (T40) - ([b55e0b3](https://github.com/adaouat/heraut/commit/b55e0b316ca8b72343f28d2c559a792a2e0fcf22)) by @bchatard


### 🐛 Bug Fixes

- *(versioning/semver)* --version override works with bump: auto - ([1efacb2](https://github.com/adaouat/heraut/commit/1efacb2f9e25d6c3bab6fec1bbd5af6737041dbf)) by @bchatard


### 📚 Documentation

- *(cmd)* Clarify --version flag excludes tag prefix - ([4b64fef](https://github.com/adaouat/heraut/commit/4b64fef4d8e97abf1cc6e9687090c45efea61dc9)) by @bchatard

- *(roadmap)* Add Phase 9 — TUI Polish (T40/T41/T42) and ADR-0017 - ([b593ea5](https://github.com/adaouat/heraut/commit/b593ea5120cb6c248d97c8fa39013433772ba315)) by @bchatard

- *(roadmap)* CHECKPOINT J — TUI Polish complete - ([564893f](https://github.com/adaouat/heraut/commit/564893f8d75cf1dba77a2b35ec346dcd8e7c75aa)) by @bchatard

<!-- heraut-release: v0.10.0 -->
## [0.10.0](https://github.com/adaouat/heraut/compare/v0.9.1..v0.10.0) - 2026-05-27

### 🚀 Features

- *(cmd)* Preview config and confirm before writing on heraut init - ([5e680d3](https://github.com/adaouat/heraut/commit/5e680d36e7bfd6ac7c53bad29f5d80dd3ebfded9)) by @bchatard

- *(config)* Unified environments block (T37) - ([c8f175b](https://github.com/adaouat/heraut/commit/c8f175b8295fc0f58266b34900e6e5c1be8a0ecd)) by @bchatard


### 🐛 Bug Fixes

- *(pipeline)* Wrap gitCommitChangelog error with context - ([a6c3ec7](https://github.com/adaouat/heraut/commit/a6c3ec7c170f670c76c8f56de2882d345b50410c)) by @bchatard


### 🚜 Refactor

- *(cmd)* Rename HERAUT_NO_UPDATE_CHECK to HERAUT_CHECK_UPDATE=false - ([703bbf5](https://github.com/adaouat/heraut/commit/703bbf52844ce60b2dcf11616fa3a7d796c5f20d)) by @bchatard

- *(pipeline)* Extract shared git helpers to gitHelper struct - ([a62e346](https://github.com/adaouat/heraut/commit/a62e34696f302b19fd9f6a5e629d58ac27eca218)) by @bchatard

- *(platforms)* Extract resolveGlobs to shared platforms package - ([1444b8d](https://github.com/adaouat/heraut/commit/1444b8da4d60b16ae01f1f7beb7151e12fb73c53)) by @bchatard

- *(selfupdate)* Drop Gatekeeper quarantine removal; document at install - ([f1ccb34](https://github.com/adaouat/heraut/commit/f1ccb34343c77e1ce4a95e6ffbd289016339293c)) by @bchatard


### 📚 Documentation

- *(plans)* Add Azure DevOps platform effort evaluation - ([66f5651](https://github.com/adaouat/heraut/commit/66f5651b1cadd6d29b94fda8bb96cd5dade5d06d)) by @bchatard

- *(roadmap)* Add T39 — coverage sweep for cmd/release and cmd/changelog - ([e687b4d](https://github.com/adaouat/heraut/commit/e687b4d9ba05c08fc57b7fb3f99d9674ef09f40e)) by @bchatard

- Spec and task for unified environments block (T37) - ([ead2d17](https://github.com/adaouat/heraut/commit/ead2d17589fb6225008d72b207b72c8cb70cd0c1)) by @bchatard

- Update environments table description to reflect T37 unified block - ([8687fa4](https://github.com/adaouat/heraut/commit/8687fa4935abd0b8b0adab9dd68f81587c147098)) by @bchatard


### 🧪 Testing

- *(cmd)* Assert version next returns Runtime exit code when no new commits - ([86c624a](https://github.com/adaouat/heraut/commit/86c624aae3e5e88be79309ee17f452663c6cf617)) by @bchatard

- *(cmd)* T39 — coverage sweep for release, changelog, and check cliff - ([fe78dc4](https://github.com/adaouat/heraut/commit/fe78dc451f8572c07ddb4bb88a59c175cf2c8043)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(ci)* Bump mise 2026.5.6→2026.5.15 and glab 1.97.0→1.99.0 in Dockerfile - ([e552631](https://github.com/adaouat/heraut/commit/e552631a2c830f4f78635cfe0dcc67e6d46e115a)) by @bchatard

- Add Renovate config for automated dependency updates - ([f7cf294](https://github.com/adaouat/heraut/commit/f7cf294e99910698bafd734e168d4f303e8c04bf)) by @bchatard

- Pin all GitHub Actions to commit SHAs - ([0380ed4](https://github.com/adaouat/heraut/commit/0380ed4e1b4a2878a30b5b44baa70efc5c2b0983)) by @bchatard

- Add govulncheck to lint job and weekly OSV scan workflow - ([1b6ec0e](https://github.com/adaouat/heraut/commit/1b6ec0eb92e83454a68369f28e25c292aa9b94ad)) by @bchatard

<!-- heraut-release: v0.9.1 -->
## [0.9.1](https://github.com/adaouat/heraut/compare/v0.9.0..v0.9.1) - 2026-05-26

### 🐛 Bug Fixes

- *(platforms)* Token forwarding, auth check, glob dirs, gitlab upload command - ([18f16c8](https://github.com/adaouat/heraut/commit/18f16c82512c93e3110697c20b9af53ce3eb7c87)) by @bchatard

- *(platforms/gitlab)* Remove catalog field — GitLab publishes automatically - ([9bbfe00](https://github.com/adaouat/heraut/commit/9bbfe0049763faa44e44c60c4e8117096abac6d2)) by @bchatard

- *(scaffold)* Skip platform wizard when no release notes, default token env vars - ([fe4e643](https://github.com/adaouat/heraut/commit/fe4e643e0e9d9cc98db2d5c8e353dc92240fe811)) by @bchatard


### 📚 Documentation

- *(specs)* Spec changelog.env / release.notes.env, plan EnvOverride fate - ([1dfecaa](https://github.com/adaouat/heraut/commit/1dfecaaa9cb1aefd427e28fd61fa8569344fe9a7)) by @bchatard

- *(specs)* Drop changelog.env/notes.env in favour of disable_changelog/disable_notes - ([b1935c9](https://github.com/adaouat/heraut/commit/b1935c9bd7478a0a42ff48612e17e6adda5e9872)) by @bchatard

- Add annotated sample config and maintenance rule for schema/sample sync - ([6f1a159](https://github.com/adaouat/heraut/commit/6f1a1594b6a20acee6eb4bfc3796c71e72734eb2)) by @bchatard

- Document Docker image tag formats in README - ([e092a0a](https://github.com/adaouat/heraut/commit/e092a0aa320cebf0d9ffc87d414eba4a01aa3e2b)) by @bchatard

<!-- heraut-release: v0.9.0 -->
## [0.9.0](https://github.com/adaouat/heraut/compare/v0.8.0..v0.9.0) - 2026-05-26

### 🚀 Features

- *(pipeline)* Configurable git tag type — annotated (default) or lightweight - ([b3098d2](https://github.com/adaouat/heraut/commit/b3098d2ab58b608546cc9e5b96d8af55c01c7847)) by @bchatard

- *(ui/check)* Streaming spinners, section headers, resolved values, working tree - ([13f27b3](https://github.com/adaouat/heraut/commit/13f27b348ade47b021969a7eaf76f17886416224)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Use real runner for resolver in dry-run mode - ([d3bc60f](https://github.com/adaouat/heraut/commit/d3bc60f8ecf740634d3d2bea7bf766b5b71ff91a)) by @bchatard


### 📚 Documentation

- *(roadmap)* Add Phase 8 — Stable Release Preparation (T28/T33/T34/T35) - ([349b43b](https://github.com/adaouat/heraut/commit/349b43b686dee2e4729a60d725abe13a23599595)) by @bchatard

- Add mise install, fix dry-run spec for resolver reads - ([cc654af](https://github.com/adaouat/heraut/commit/cc654afeb19239ea41bc6b8b4061f4e81758b1f9)) by @bchatard


### 🧪 Testing

- *(coverage)* Coverage sweep T34 — raise CI gate to 80% - ([54e3428](https://github.com/adaouat/heraut/commit/54e3428096d3da9ad8e75e10893c642012802a83)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(config)* Bootstrap heraut's own .config/heraut.yml and initial CHANGELOG.md - ([c09669f](https://github.com/adaouat/heraut/commit/c09669f842432d1e3afe64b254ee794a98d06396)) by @bchatard

- Split CI into parallel lint/test/build jobs with coverage gate - ([6a0c831](https://github.com/adaouat/heraut/commit/6a0c831e7edf250dbf69a529ccf584ccb3cb0497)) by @bchatard

<!-- heraut-release: v0.8.0 -->
## [0.8.0](https://github.com/adaouat/heraut/compare/v0.7.1..v0.8.0) - 2026-05-25

### 🚀 Features

- *(adapter/exec)* Verbose output echo + stderr on failure (T29) - ([717a81e](https://github.com/adaouat/heraut/commit/717a81e27a2173fa8f2d320ef9d7f3dfabb430a1)) by @bchatard

- *(ci)* Bundled Docker image with all external CLIs (T31) - ([3b72987](https://github.com/adaouat/heraut/commit/3b729876afaffc30d7e737c2f2887eb8a2b32a21)) by @bchatard

- *(cmd)* Map errors to structured exit codes (T27) - ([4d7ff0e](https://github.com/adaouat/heraut/commit/4d7ff0e0487940cb2147a66d13f50dbcfab78b3c)) by @bchatard

- *(ui)* Success/Err/Warn/Info status-line helpers + check.go wiring (T32) - ([28e3f1a](https://github.com/adaouat/heraut/commit/28e3f1aa08578e34695911bf25807aa4596130c6)) by @bchatard

- *(versioning/perenv)* Rich Biome-style promotion error messages (T30) - ([0a0fd7f](https://github.com/adaouat/heraut/commit/0a0fd7f9ce1711b5525044a5051ac842ad4e578d)) by @bchatard


### 🐛 Bug Fixes

- *(versioning/perenv)* Fall back to top-level tag_format when env has none - ([f32be48](https://github.com/adaouat/heraut/commit/f32be48df5314b413b17967848bea2a4070c8b70)) by @bchatard

- *(versioning/semver)* Add actionable hint to no-commits error - ([842f3e9](https://github.com/adaouat/heraut/commit/842f3e9b12a0b2c5de9121f458e39e484f6a4f0a)) by @bchatard


### 🚜 Refactor

- *(cmd)* Migrate remaining status lines to ui helpers - ([16a3bbd](https://github.com/adaouat/heraut/commit/16a3bbd2c59bc341c383939ebe8e45a17d397100)) by @bchatard


### 📚 Documentation

- *(adr)* Add ADR-0015 unified logging (charm.land/log), Proposed - ([4eea422](https://github.com/adaouat/heraut/commit/4eea4227d50d26c598826b6858870192368b70f5)) by @bchatard

- *(roadmap)* Restore T30 heading dropped in T29 commit - ([917aa34](https://github.com/adaouat/heraut/commit/917aa343fd7b67223f753328ba16ab91bbcf595c)) by @bchatard

- *(roadmap)* Complete checkpoint H; fix ADR count references - ([a164542](https://github.com/adaouat/heraut/commit/a16454253a9bc162bfe5e590c18c544c0bd9b3fa)) by @bchatard


### 💼 Other

- Promote indirect deps to direct after go mod tidy - ([ab42ef9](https://github.com/adaouat/heraut/commit/ab42ef9c9f17653b40941ab92bf6d045d854d152)) by @bchatard

<!-- heraut-release: v0.7.1 -->
## [0.7.1](https://github.com/adaouat/heraut/compare/v0.7.0..v0.7.1) - 2026-05-25

### 📚 Documentation

- *(adr)* Reconcile ADRs with implementation (T23) - ([ef176f7](https://github.com/adaouat/heraut/commit/ef176f798fee26f1a240508a9013702a384979b0)) by @bchatard

- *(roadmap)* Add T31 bundled Docker image task - ([eaa9335](https://github.com/adaouat/heraut/commit/eaa9335ed625d017d12988b291e0d013dc274348)) by @bchatard

- *(specs)* Reconcile specs with implementation (T22) - ([83400ee](https://github.com/adaouat/heraut/commit/83400ee6192141bf485a0928d3e0883b5e831a55)) by @bchatard

- Add public README (T24) - ([0d6553a](https://github.com/adaouat/heraut/commit/0d6553ae8319858cfcb8e0d4a59b058edce38b0f)) by @bchatard

<!-- heraut-release: v0.7.0 -->
## [0.7.0](https://github.com/adaouat/heraut/compare/v0.6.0..v0.7.0) - 2026-05-25

### 🚀 Features

- *(scaffold)* Add heraut init wizard (T20) - ([6ca3ae0](https://github.com/adaouat/heraut/commit/6ca3ae07bd194e03f0979e121419631565b16763)) by @bchatard

- *(scaffold)* Prompt for sprint number when CalVer format uses SPRINT - ([11fb6c2](https://github.com/adaouat/heraut/commit/11fb6c2199989c7fb1dc37502d3108ca4b6ac4eb)) by @bchatard

- *(scaffold)* Versioned schema.json URL per heraut release (T26) - ([566381a](https://github.com/adaouat/heraut/commit/566381afd20c8d6fa64be1c86624330c14f2a269)) by @bchatard

- *(schema)* Add JSON Schema draft-07 for .heraut.yml (T25) - ([cad3f03](https://github.com/adaouat/heraut/commit/cad3f03a8466aa701835024ecdc7e9e141c733ab)) by @bchatard

- *(selfupdate)* Add heraut self-update command (T21) - ([01d1417](https://github.com/adaouat/heraut/commit/01d1417e0309a4efbc98fdc3bc9d09046ca23ca7)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Init writes to InitDest(), not ResolvePath() - ([25d11ed](https://github.com/adaouat/heraut/commit/25d11ed126b8f5e1850122030f26249018987c9e)) by @bchatard

- *(selfupdate)* Friendly error when no releases published yet - ([24acc89](https://github.com/adaouat/heraut/commit/24acc8985cd93f3ad0ada620510caf7e6ed6ae34)) by @bchatard


### 📚 Documentation

- *(roadmap)* Mark T20 complete - ([d388b65](https://github.com/adaouat/heraut/commit/d388b6527e7659924c2e9869c29dc5bd8006e220)) by @bchatard

- *(roadmap)* Mark CHECKPOINT G complete - ([8722908](https://github.com/adaouat/heraut/commit/8722908caf8048329b8a0ad7fb11d229af51cce2)) by @bchatard

<!-- heraut-release: v0.6.0 -->
## [0.6.0](https://github.com/adaouat/heraut/compare/v0.5.4..v0.6.0) - 2026-05-24

### 🚀 Features

- *(app)* Add BuildChangelogPipeline and wire all generators and platforms (T17) - ([28b8449](https://github.com/adaouat/heraut/commit/28b84498b0a41826256a7019b77c218c11e53735)) by @bchatard

- *(app)* Add PreflightCheck, RuntimeCheck, CheckCliff; add CheckCliff to gitcliff (T18) - ([0141811](https://github.com/adaouat/heraut/commit/014181184b2c0b1200176bfab9f0955166d0b872)) by @bchatard

- *(cmd)* Add heraut changelog subcommand with --commit, --tag, --version flags (T17) - ([c60d01a](https://github.com/adaouat/heraut/commit/c60d01a5945b73b07134f2601a1605127cd68b9a)) by @bchatard

- *(cmd)* Add heraut check subcommands (config, runtime, cliff) (T18) - ([be77515](https://github.com/adaouat/heraut/commit/be7751535e4bb15a628bf1d7a8975cba75067793)) by @bchatard

- *(cmd)* Add automatic preflight check to heraut release and changelog (T18) - ([88ec108](https://github.com/adaouat/heraut/commit/88ec108a82cae08d2c4a87c34c6483c3d7009719)) by @bchatard

- *(cmd)* Add heraut cliff changelog/release-notes; wire DisableNotes per-env (T19) - ([59067e4](https://github.com/adaouat/heraut/commit/59067e4dd21eeec72772fcbf3621bab594a32b56)) by @bchatard

- *(pipeline)* Add ChangelogPipeline for changelog-only flow (T17) - ([7166158](https://github.com/adaouat/heraut/commit/716615880dbcaa5952b6dad2c9f7a38a99bf7311)) by @bchatard

- *(pipeline)* Add DisableNotes to Config and honour it in release Run (T19) - ([77b1a32](https://github.com/adaouat/heraut/commit/77b1a32da8a1fd04ad9a302fd818174a2ea60651)) by @bchatard


### 🐛 Bug Fixes

- *(cmd)* Skip preflight and pipe.Check in dry-run; mark CHECKPOINT F complete - ([90e4f75](https://github.com/adaouat/heraut/commit/90e4f75acf4aba68b109fe30bfa379ae39a0455e)) by @bchatard


### 📚 Documentation

- *(roadmap)* Mark T17 complete with implementation notes - ([77517f1](https://github.com/adaouat/heraut/commit/77517f19cc3455349ae6de574d6470421617a9e1)) by @bchatard


### 💼 Other

- *(deps)* Promote yaml.v3 and go-toml/v2 to direct dependencies - ([90e32b8](https://github.com/adaouat/heraut/commit/90e32b8a0d2232541ecdaa6dea10cbec5dfdda81)) by @bchatard

<!-- heraut-release: v0.5.4 -->
## [0.5.4](https://github.com/adaouat/heraut/compare/v0.5.3..v0.5.4) - 2026-05-24

### ⚙️ Miscellaneous Tasks

- *(goreleaser)* Add Dockerfile.goreleaser for release image builds - ([5918db3](https://github.com/adaouat/heraut/commit/5918db3c40ba8e48174953943b30894480f8bf3a)) by @bchatard

<!-- heraut-release: v0.5.3 -->
## [0.5.3](https://github.com/adaouat/heraut/compare/v0.5.2..v0.5.3) - 2026-05-24

### ⚙️ Miscellaneous Tasks

- *(goreleaser)* Remove stray #magic___^_^___line from ldflags - ([659ff9a](https://github.com/adaouat/heraut/commit/659ff9a0bae962558e7ceaa213805ae78ccbedef)) by @bchatard

<!-- heraut-release: v0.5.2 -->
## [0.5.2](https://github.com/adaouat/heraut/compare/v0.5.1..v0.5.2) - 2026-05-24

### ⚙️ Miscellaneous Tasks

- *(release)* Add pull-requests: read permission for git-cliff PR enrichment - ([2556b0b](https://github.com/adaouat/heraut/commit/2556b0b8197ab96b23e60690028b4fb9371f971b)) by @bchatard

<!-- heraut-release: v0.5.1 -->
## [0.5.1](https://github.com/adaouat/heraut/compare/v0.5.0..v0.5.1) - 2026-05-24

### 🧪 Testing

- *(platforms/github)* Clear GITHUB_REPOSITORY in TestCheck_RepositoryMissing - ([0fa6a58](https://github.com/adaouat/heraut/commit/0fa6a589a784500513188ef24305060b4e200590)) by @bchatard


### ⚙️ Miscellaneous Tasks

- *(release)* Use orhun/git-cliff-action for release notes generation - ([2033c3f](https://github.com/adaouat/heraut/commit/2033c3f211934791120e6ac35381df12c680aefa)) by @bchatard

<!-- heraut-release: v0.5.0 -->
## [0.5.0](https://github.com/adaouat/heraut/compare/v0.4.0..v0.5.0) - 2026-05-24

### 🚀 Features

- *(generators/cocogitto)* Add cocogitto generator with contract tests (T15) - ([767f631](https://github.com/adaouat/heraut/commit/767f631635e4d5704cab9ef9d651050a15944e5e)) by @bchatard

- *(generators/communique)* Add communique generator with contract tests (T14) - ([e5642f8](https://github.com/adaouat/heraut/commit/e5642f8215e86f646710d2e596334aade5e04af3)) by @bchatard

- *(platforms/gitlab)* Add GitLab platform with contract tests (T16) - ([a46faff](https://github.com/adaouat/heraut/commit/a46faff21c7b928e2c0c4b4eb01029883abef48e)) by @bchatard

<!-- heraut-release: v0.4.0 -->
## [0.4.0](https://github.com/adaouat/heraut/compare/v0.3.0..v0.4.0) - 2026-05-24

### 🚀 Features

- *(cmd)* Add heraut version next/current/sprint-bump subcommands (T13) - ([000be52](https://github.com/adaouat/heraut/commit/000be5288d05d6707ca6df3699a941767bebda3d)) by @bchatard

- *(versioning/calver)* Add CalVer resolver with injectable clock (T11) - ([ab2c62f](https://github.com/adaouat/heraut/commit/ab2c62f32cf9fddd9b3a70cd5c2b58d11cf5ae89)) by @bchatard

- *(versioning/perenv)* Add generic per-env resolver with E001/E002/E003 guards (T12) - ([fe9fee5](https://github.com/adaouat/heraut/commit/fe9fee587f5bc27c70d5dfabae2cdc9fdad48084)) by @bchatard

<!-- heraut-release: v0.3.0 -->
## [0.3.0](https://github.com/adaouat/heraut/compare/v0.2.0..v0.3.0) - 2026-05-24

### 🚀 Features

- *(cmd)* Wire release pipeline end-to-end for semver + GitHub (T10) - ([392fd50](https://github.com/adaouat/heraut/commit/392fd50fc22fa0471dcef2656e6e2bb6d0434dac)) by @bchatard

- *(generators/gitcliff)* Add gitcliff generator with embedded TOML defaults (T08) - ([5a72bfb](https://github.com/adaouat/heraut/commit/5a72bfbf59e2a398ad04addfcfe68d798fa1d93a)) by @bchatard

- *(platforms/github)* Add GitHub platform with contract tests (T09) - ([419f039](https://github.com/adaouat/heraut/commit/419f03947d516e24359ba5fc1f79bf3a441bf00a)) by @bchatard

- *(versioning/semver)* Add SemVer resolver, bump logic, and Result type (T07) - ([0ff2c84](https://github.com/adaouat/heraut/commit/0ff2c84a6b39610242675e1ac09926f970a6e2b4)) by @bchatard

- *(versioning/tagfmt)* Add shared tag format package (T06) - ([5791836](https://github.com/adaouat/heraut/commit/5791836d2d393e41d2895a126142ddb653cea721)) by @bchatard

<!-- heraut-release: v0.2.0 -->
## [0.2.0](https://github.com/adaouat/heraut/compare/v0.1.0..v0.2.0) - 2026-05-24

### 🚀 Features

- *(config)* Add config structs, strict loader, and path resolution (T04) - ([c9ad804](https://github.com/adaouat/heraut/commit/c9ad804b83e315d42ff0eb58469b927620a8e251)) by @bchatard

- *(config)* Add semantic validator with cycle detection (T05) - ([e30036d](https://github.com/adaouat/heraut/commit/e30036d3cc114ef32c614998fdf4a32a381908d7)) by @bchatard

- *(port)* Add port interfaces, exec adapter, and testutil (T03) - ([b7d4714](https://github.com/adaouat/heraut/commit/b7d4714d45d6acea851d247cf36868d969aa6624)) by @bchatard

<!-- heraut-release: v0.1.0 -->
## [0.1.0](https://github.com/adaouat/heraut/compare/v0.0.0..v0.1.0) - 2026-05-24

### 🚀 Features

- *(cmd)* Bootstrap Go module and cobra+fang root command (T00) - ([e597bb6](https://github.com/adaouat/heraut/commit/e597bb63a0dfcba4702e3006c0437f3cd6d4c9c7)) by @bchatard

- *(ui)* Add ASCII art banner and catchphrase to --help and --version - ([52da342](https://github.com/adaouat/heraut/commit/52da342cbb88ee7027f0a7c0e6c511e2ff49264e)) by @bchatard


### 📚 Documentation

- Bootstrap CLAUDE.md, project rules, specs, ADRs, and roadmap - ([349a7c5](https://github.com/adaouat/heraut/commit/349a7c5647b62d19166370caa5f3429efc023e8f)) by @bchatard

- Align project structure with bifrost reference - ([8527f62](https://github.com/adaouat/heraut/commit/8527f62da1e4d6dc544ce7eed1d0674d9a5ddd16)) by @bchatard


### ⚙️ Miscellaneous Tasks

- Install Go toolchain and wire DX tasks - ([a905881](https://github.com/adaouat/heraut/commit/a905881e698ce15bd0eeb76f40899396d0dce8ef)) by @bchatard

- Add GitHub Actions CI pipeline (T01) - ([9706761](https://github.com/adaouat/heraut/commit/97067618a87c524d1b83c08e0faae18941db4a97)) by @bchatard

- Add GoReleaser build and Docker release pipeline (T02) - ([6ffeace](https://github.com/adaouat/heraut/commit/6ffeacefbded4a066fd38fe355a16749e441f537)) by @bchatard

<!-- heraut-release: v0.0.0 -->
## [0.0.0](https://github.com/adaouat/heraut/compare/0.0.0..v0.0.0) - 2026-05-23

### ⚙️ Miscellaneous Tasks

- Init project - ([6b27f19](https://github.com/adaouat/heraut/commit/6b27f19045550b628cf3b07f4c1be33d64788589)) by @bchatard

<!-- heraut-release: 0.0.0 -->
## [0.0.0] - 2026-05-22

### ⚙️ Miscellaneous Tasks

- Init project - ([7f15bce](https://github.com/adaouat/heraut/commit/7f15bce85a2c0ad2a1bfa7e08a0bf4afb58fb61a)) by @bchatard
<!-- heraut-footer -->

---
_Generated by [heraut](https://github.com/adaouat/heraut) v1.4.0 at 21:37 on 2026-12-16._
