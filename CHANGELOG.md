# Changelog

## [4.17.0](https://github.com/openai/openai-go/compare/v4.16.1...v4.17.0) (2026-12-29)


### Features

* **api:** add Live audio output gain controls ([#1462](https://github.com/openai/openai-go/issues/1462)) ([3300ba5](https://github.com/openai/openai-go/commit/3300ba5d054f6dab3fd856746756fb85c34a3e77))


### Bug Fixes

* distinguish API timeouts from authentication retries ([#1466](https://github.com/openai/openai-go/issues/1466)) ([36717a1](https://github.com/openai/openai-go/commit/36717a1b00d8a3d9f820e4ac1d96d2b90d6d6963))
* Harden redirect origin checks in the standard and Azure clients. Hostname comparisons ignore ASCII case and require IPv6 zone identifiers to match exactly. ([#1486](https://github.com/openai/openai-go/issues/1486)) ([71e293c](https://github.com/openai/openai-go/commit/71e293c5586d0795f7007dddbf339e4565099f08))
* return typed API errors for string messages ([#1471](https://github.com/openai/openai-go/issues/1471)) ([f4030bf](https://github.com/openai/openai-go/commit/f4030bfd287ada9c5c198f46992e99a8b162f75c))


### Documentation

* Document how to send the `OpenAI-Safety-Identifier` header when creating a Realtime client secret. ([#1464](https://github.com/openai/openai-go/pull/1464)) ([6a45fa4](https://github.com/openai/openai-go/commit/6a45fa427ca2556cdb2b895e206ce4505a9268ef))
* Correct `last_id` in the List Models response example to match the final model on the page. ([#1469](https://github.com/openai/openai-go/pull/1469)) ([fbb0962](https://github.com/openai/openai-go/commit/fbb09626fdf79628982a22f1c71f837703b34077))
* **api:** update model list pagination documentation ([#1472](https://github.com/openai/openai-go/issues/1472)) ([36dd009](https://github.com/openai/openai-go/commit/36dd009932145c08117fae82661ae777d6e5bd9f))

## [4.16.1](https://github.com/openai/openai-go/compare/v4.16.0...v4.16.1) (2026-12-23)


### Bug Fixes

* reject legacy model lists during pagination ([#1460](https://github.com/openai/openai-go/issues/1460)) ([0b7b222](https://github.com/openai/openai-go/commit/0b7b22284a16c3bb5f95aa1ba2038748bcfcfe7e))

## [4.16.0](https://github.com/openai/openai-go/compare/v4.15.0...v4.16.0) (2026-12-23)


### Features

* **api:** add model pagination and Live video usage ([#1456](https://github.com/openai/openai-go/issues/1456)) ([9a63287](https://github.com/openai/openai-go/commit/9a63287cc93247a50f764ee8ce0e95a5ca7e4284))
* **api:** add project access program settings ([#1457](https://github.com/openai/openai-go/issues/1457)) ([997744c](https://github.com/openai/openai-go/commit/997744c003ea3dfddd79048313e4e367b43fbbeb))


### Bug Fixes

* **api:** clarify reasoning parameter constraints ([#1449](https://github.com/openai/openai-go/issues/1449)) ([8a2c69a](https://github.com/openai/openai-go/commit/8a2c69ac838b5958dd2c7fee7132066230bf85ee))
* **api:** clarify saved prompt migration and embedding limits ([#1447](https://github.com/openai/openai-go/issues/1447)) ([a65d8d1](https://github.com/openai/openai-go/commit/a65d8d1eb493b9b8eab394f703226fed3d8feeec))
* **api:** prioritize no-retry defaults for webhook mutations ([#1450](https://github.com/openai/openai-go/issues/1450)) ([ead7a88](https://github.com/openai/openai-go/commit/ead7a8813279c5b5e207a04de3f0ff4707a6f171))
* preserve 429 errors when a retry would miss the deadline ([#1454](https://github.com/openai/openai-go/issues/1454)) ([8bb7c31](https://github.com/openai/openai-go/commit/8bb7c316fb80da416ac609b8dfe87b6dd9fc73d3))


### Chores

* **api:** refresh generated request fixtures ([#1453](https://github.com/openai/openai-go/issues/1453)) ([1e2671e](https://github.com/openai/openai-go/commit/1e2671e0ca6a29dc37e797eada06c219dc750b5a))


### Documentation

* **api:** clarify image URL data format ([#1452](https://github.com/openai/openai-go/issues/1452)) ([90c828e](https://github.com/openai/openai-go/commit/90c828ef7c0f82253d21ebea96bf5f8dc17b016f))
* **api:** clarify Live audio output immutability ([#1458](https://github.com/openai/openai-go/issues/1458)) ([428cd85](https://github.com/openai/openai-go/commit/428cd85ffb38101973cdfd479d8f0c92e11c2a2a))


### Build System

* **deps:** bump actions/setup-node from 7.1.0 to 7.2.0 ([#1401](https://github.com/openai/openai-go/issues/1401)) ([dfe7955](https://github.com/openai/openai-go/commit/dfe7955e5381266a638dada8c5bba8a64e54afe6))
* **deps:** bump github.com/coder/websocket in / ([#1397](https://github.com/openai/openai-go/issues/1397)) ([537296d](https://github.com/openai/openai-go/commit/537296d8d4ce09f6d072b125cb5bad38364a725a))
* **deps:** bump github.com/tidwall/sjson in / ([#1399](https://github.com/openai/openai-go/issues/1399)) ([92c3058](https://github.com/openai/openai-go/commit/92c30589bd5022703f8d820465cba88b30cc0fc7))
* **deps:** bump golang.org/x/vuln from 1.6.0 to 1.11.0 in /tools in the golang-x-tools group ([#1442](https://github.com/openai/openai-go/issues/1442)) ([89d1684](https://github.com/openai/openai-go/commit/89d16843554ccd7698e55d9534e557bf16aa2588))
* **deps:** bump googleapis/release-please-action from 5.0.0 to 5.0.2 ([#1446](https://github.com/openai/openai-go/issues/1446)) ([bbc5ca5](https://github.com/openai/openai-go/commit/bbc5ca57b0cfef42c2efec50ffa6e1df2dc2a329))
* **deps:** bump openai/codex-action from 1.14 to 1.15 ([#1445](https://github.com/openai/openai-go/issues/1445)) ([10e75ad](https://github.com/openai/openai-go/commit/10e75ad1dac22ec5aad4b0655a8a7649fbb01b11))
* **deps:** bump the codeql group with 2 updates ([#1444](https://github.com/openai/openai-go/issues/1444)) ([966bdcb](https://github.com/openai/openai-go/commit/966bdcba5d808798739eb8410f1ea703b4fbce8a))

## [4.15.0](https://github.com/openai/openai-go/compare/v4.14.0...v4.15.0) (2026-12-20)


### Features

* **api:** add usage, image edit, and agent webhook support ([#1439](https://github.com/openai/openai-go/issues/1439)) ([4c44a8a](https://github.com/openai/openai-go/commit/4c44a8a62c321c2cb0d2fa6ed4197197fb774b5e))


### Chores

* **api:** correct audio and image reference examples ([#1436](https://github.com/openai/openai-go/issues/1436)) ([5e0c426](https://github.com/openai/openai-go/commit/5e0c4261051bcb5eb1877f83d72b9edf8d99af26))

## [4.14.0](https://github.com/openai/openai-go/compare/v4.13.0...v4.14.0) (2026-12-18)


### Features

* **api:** add Live speech eagerness, audio delegation and WebRTC video ([#1434](https://github.com/openai/openai-go/issues/1434)) ([db11b11](https://github.com/openai/openai-go/commit/db11b1114297bc386d976e5caa3afbe017b1bc09))

## [4.13.0](https://github.com/openai/openai-go/compare/v4.12.0...v4.13.0) (2026-12-18)


### Features

* **api:** read organization and project API key expiry policies ([#1432](https://github.com/openai/openai-go/issues/1432)) ([346a04f](https://github.com/openai/openai-go/commit/346a04f4108f07b3539079c60bff7a8654f4f769))
* **api:** support audio in Responses tool results ([#1431](https://github.com/openai/openai-go/issues/1431)) ([3038e63](https://github.com/openai/openai-go/commit/3038e630a33ce0d62f00ac1789da7461fc033cee))


### Performance Improvements

* reduce SDK startup work, binary size and response allocations ([#1430](https://github.com/openai/openai-go/issues/1430)) ([a205e14](https://github.com/openai/openai-go/commit/a205e145c0f0f62394d36c764fd1e240e0c1f3ab))


### Documentation

* demonstrate pagination with the Files API ([#1428](https://github.com/openai/openai-go/issues/1428)) ([e13a53e](https://github.com/openai/openai-go/commit/e13a53e0fddbfcd82b7bf496f438db3c19d8f40c))

## [4.12.0](https://github.com/openai/openai-go/compare/v4.11.0...v4.12.0) (2026-12-16)


### Features

* **api:** support agent session outcome commands and events ([#1424](https://github.com/openai/openai-go/issues/1424)) ([230ece4](https://github.com/openai/openai-go/commit/230ece4d985dcc5215cd0b1615dfca7238eb9a29))
* **api:** support tool updates and preserve nulls on typed replay ([#1426](https://github.com/openai/openai-go/issues/1426)) ([bdfacce](https://github.com/openai/openai-go/commit/bdfacce92b2c14721541578bf126cbce8e720a61))


### Performance Improvements

* **apijson:** cache response metadata field paths ([#1421](https://github.com/openai/openai-go/issues/1421)) ([02cec3e](https://github.com/openai/openai-go/commit/02cec3eb61fae475788d9f8ead7e4e7740eebda4))
* **apijson:** decode numeric float arrays directly into the destination slice ([#1420](https://github.com/openai/openai-go/issues/1420)) ([d388c99](https://github.com/openai/openai-go/commit/d388c9943cd1684ecdfc3086d310545036177bc9))
* **apijson:** skip enum interface checks for primitives without methods ([#1419](https://github.com/openai/openai-go/issues/1419)) ([0304cdd](https://github.com/openai/openai-go/commit/0304cdd6dade1046c3444adc1d146966e3f7ed75))
* **ssestream:** reuse the Responses event decode destination per stream ([#1422](https://github.com/openai/openai-go/issues/1422)) ([0257a19](https://github.com/openai/openai-go/commit/0257a198102bf6de1277ed35fa8e5a1271d82640))


### Documentation

* explain how to record retry delays in metrics ([#1425](https://github.com/openai/openai-go/issues/1425)) ([ba744a6](https://github.com/openai/openai-go/commit/ba744a6139c88c8011c5d1b24d6f12263084219c))

## [4.11.0](https://github.com/openai/openai-go/compare/v4.10.0...v4.11.0) (2026-12-16)


### Features

* **api:** manage organization webhook endpoints ([#1418](https://github.com/openai/openai-go/issues/1418)) ([4c2b52c](https://github.com/openai/openai-go/commit/4c2b52ca82719fa3f92eaf674f343e1db28633a5))


### Chores

* **api:** clarify when a transcription update disables turn detection ([#1417](https://github.com/openai/openai-go/issues/1417)) ([47e6505](https://github.com/openai/openai-go/commit/47e65051de16dc95b0e405ee5bd92cc0483bd5ca))
* **api:** document the current Realtime transcription update event ([#1415](https://github.com/openai/openai-go/issues/1415)) ([6ef376b](https://github.com/openai/openai-go/commit/6ef376b0c388c802882bf796c7136d33a442c6a8))

## [4.10.0](https://github.com/openai/openai-go/compare/v4.9.0...v4.10.0) (2026-12-16)


### Features

* **api:** add agent session budget warnings ([#1414](https://github.com/openai/openai-go/issues/1414)) ([9286947](https://github.com/openai/openai-go/commit/928694781319ef1aca3abf7bcce201bba2563a1e))


### Bug Fixes

* **api:** mark deprecated model constants and update guidance ([#1413](https://github.com/openai/openai-go/issues/1413)) ([55467a9](https://github.com/openai/openai-go/commit/55467a9d1523cebbcaef1674942e625afcd2d449))
* **api:** reduce binary size when encoding request objects ([#1411](https://github.com/openai/openai-go/issues/1411)) ([b531937](https://github.com/openai/openai-go/commit/b531937e69c6bba75e96e0d2c86186fc477a051d))

## [4.9.0](https://github.com/openai/openai-go/compare/v4.8.0...v4.9.0) (2026-12-15)


### Features

* **api:** add gpt-6.3-astra-law to Responses models ([#1404](https://github.com/openai/openai-go/issues/1404)) ([91cfa36](https://github.com/openai/openai-go/commit/91cfa366ea5fe4025ec4a27678535e8e4ba18787))
* **api:** add persistent agent reasoning effort ([#1409](https://github.com/openai/openai-go/issues/1409)) ([36ddb88](https://github.com/openai/openai-go/commit/36ddb88f88c702d9cdd2a9adff4c349bc8251604))


### Bug Fixes

* **api:** clarify fine-tuning and watermarking behavior ([#1403](https://github.com/openai/openai-go/issues/1403)) ([fccb255](https://github.com/openai/openai-go/commit/fccb2556e5d2ad0c034831b7227809b5740354c9))


### Performance Improvements

* **param:** reduce Go binary size by sharing the JSON extra-field merge ([#1410](https://github.com/openai/openai-go/issues/1410)) ([bcf0945](https://github.com/openai/openai-go/commit/bcf09451608efc003aab6fe2d01129676f562c0e))


### Chores

* **api:** clarify when the API stores chat completions ([#1407](https://github.com/openai/openai-go/issues/1407)) ([304d8cc](https://github.com/openai/openai-go/commit/304d8cc669f3ff8e9c7067ecfb091c04d3ebcd7e))


### Documentation

* distinguish missing, null, and invalid response fields ([#1408](https://github.com/openai/openai-go/issues/1408)) ([ebf2224](https://github.com/openai/openai-go/commit/ebf2224d2ca6cb52a791152962a776d4e2e1e858))
* refresh Realtime and error handling examples ([#1406](https://github.com/openai/openai-go/issues/1406)) ([958fb99](https://github.com/openai/openai-go/commit/958fb99c0a22d74ade45f9e3034bfe6713df9ee7))

## [4.8.0](https://github.com/openai/openai-go/compare/v4.7.0...v4.8.0) (2026-12-14)


### Features

* **api:** add agent session items and video cache breakpoints ([#1393](https://github.com/openai/openai-go/issues/1393)) ([3db08ec](https://github.com/openai/openai-go/commit/3db08ec61d0fc51152073be7bc2a66eaca3cc818))


### Bug Fixes

* **api:** document two deprecated Responses model aliases ([#1402](https://github.com/openai/openai-go/issues/1402)) ([be7b8bd](https://github.com/openai/openai-go/commit/be7b8bd917e613ef6d61d1caea08d7e1d64fd78f))

## [4.7.0](https://github.com/openai/openai-go/compare/v4.6.0...v4.7.0) (2026-12-12)


### Features

* **api:** support agent session expiration ([#1392](https://github.com/openai/openai-go/issues/1392)) ([8f3ebc0](https://github.com/openai/openai-go/commit/8f3ebc0a6c20348e4b40764c78c1a6d86718f423))
* expose retry waits and call summaries in Go ([#1389](https://github.com/openai/openai-go/issues/1389)) ([d46d7a5](https://github.com/openai/openai-go/commit/d46d7a5e44fca77117fbc96bdc3734c8977c3ee7))


### Bug Fixes

* report authentication retries and caller cancellation causes accurately ([#1391](https://github.com/openai/openai-go/issues/1391)) ([79f143d](https://github.com/openai/openai-go/commit/79f143d2463bca841fe9183ef0ef31292fffd222))

## [4.6.0](https://github.com/openai/openai-go/compare/v4.5.0...v4.6.0) (2026-12-11)


### Features

* **api:** add GPT-6.3 Astra to Responses and Chat Completions ([161533e](https://github.com/openai/openai-go/commit/161533ea64f46909ee7b218169444983240f0e9d))
* **api:** add hosted and client-side video reads ([161533e](https://github.com/openai/openai-go/commit/161533ea64f46909ee7b218169444983240f0e9d))
* **api:** add persistent reasoning and clock tools to Responses ([161533e](https://github.com/openai/openai-go/commit/161533ea64f46909ee7b218169444983240f0e9d))
* **api:** add Responses audio inputs and WebSocket audio buffering ([161533e](https://github.com/openai/openai-go/commit/161533ea64f46909ee7b218169444983240f0e9d))
* **api:** add three Healthcare models for Responses ([161533e](https://github.com/openai/openai-go/commit/161533ea64f46909ee7b218169444983240f0e9d))

## [4.5.0](https://github.com/openai/openai-go/compare/v4.4.0...v4.5.0) (2026-12-11)


### Features

* add Embedding.Float32 for numeric vectors ([#1377](https://github.com/openai/openai-go/issues/1377)) ([ba22c3b](https://github.com/openai/openai-go/commit/ba22c3b84fa9dae7fe567100a18fb3f494ace69b))
* **api:** add organization and project text watermarking settings ([#1386](https://github.com/openai/openai-go/issues/1386)) ([495eaa2](https://github.com/openai/openai-go/commit/495eaa237e6e24ebee381ac67105d4920b2cdd5e))
* **api:** expose image model IDs in responses ([#1369](https://github.com/openai/openai-go/issues/1369)) ([4208538](https://github.com/openai/openai-go/commit/42085381fc2f1622945bf76c8111ac9cc20ff916))
* **responses:** add a function tool constructor with a description ([#1379](https://github.com/openai/openai-go/issues/1379)) ([1890f03](https://github.com/openai/openai-go/commit/1890f030d23591b37801e6a2992f8138ff415100))
* **responses:** decode structured output from the final answer ([#1382](https://github.com/openai/openai-go/issues/1382)) ([0a38cb0](https://github.com/openai/openai-go/commit/0a38cb077209d6d8122cb349acf8a7186ff1f58c))
* **responses:** expose output text parts with annotations ([#1378](https://github.com/openai/openai-go/issues/1378)) ([558bd42](https://github.com/openai/openai-go/commit/558bd427191fb0ab8b24a40773cd9d1ee58c21d3))


### Bug Fixes

* **azure:** omit model from deployment-scoped image requests ([#1383](https://github.com/openai/openai-go/issues/1383)) ([3ba5e58](https://github.com/openai/openai-go/commit/3ba5e58fcefdd530f834108616067fc37413d1f2))
* **examples:** preserve recursive references in Structured Outputs schemas ([#1373](https://github.com/openai/openai-go/issues/1373)) ([be7d55e](https://github.com/openai/openai-go/commit/be7d55e0b5b141a26f78f5ba607200e507b02b37))
* follow next cursors through empty pages ([#1381](https://github.com/openai/openai-go/issues/1381)) ([7c1d9fe](https://github.com/openai/openai-go/commit/7c1d9fee10d7022fd5f77c252e3d2e3c64388973))
* guard API error dumps when HTTP metadata is missing ([#1380](https://github.com/openai/openai-go/issues/1380)) ([63b8c15](https://github.com/openai/openai-go/commit/63b8c15e45e80e06ee5f9a2dfb06e6b8415dd3b2))
* honor per-attempt timeouts across retries ([#1385](https://github.com/openai/openai-go/issues/1385)) ([915613b](https://github.com/openai/openai-go/commit/915613b2c0816dfbdb50873c60b4cf0fe945a811))
* preserve bytes.Reader offsets across request retries ([#1384](https://github.com/openai/openai-go/issues/1384)) ([e193aa9](https://github.com/openai/openai-go/commit/e193aa91e3f6ee5e88e7d8caea1904c3f76d0d41))
* **ssestream:** ignore one leading UTF-8 BOM ([#1376](https://github.com/openai/openai-go/issues/1376)) ([b7aa1aa](https://github.com/openai/openai-go/commit/b7aa1aac6461f9dbec6b47fecea4a54ac207ab62))
* **ssestream:** synchronize decoder registration and lookup ([#1375](https://github.com/openai/openai-go/issues/1375)) ([ecb637d](https://github.com/openai/openai-go/commit/ecb637deeb075c440c817c8b246d22e4e40a2865))


### Documentation

* **bedrock:** explain how to choose the Mantle base URL ([#1372](https://github.com/openai/openai-go/issues/1372)) ([2921a21](https://github.com/openai/openai-go/commit/2921a213915e6dd4b4230185dc739d8faebb3f3d))
* explain omitempty in the Structured Outputs example ([#1370](https://github.com/openai/openai-go/issues/1370)) ([0818685](https://github.com/openai/openai-go/commit/08186856c6ff5abed33d10f75091be0da81d280e))
* fix middleware timing and union tags in README examples ([#1371](https://github.com/openai/openai-go/issues/1371)) ([826c4aa](https://github.com/openai/openai-go/commit/826c4aa840fe0721ee049ef94c0a24b820827bcc))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#1344](https://github.com/openai/openai-go/issues/1344)) ([fa2628e](https://github.com/openai/openai-go/commit/fa2628e7be9a58de514328d2863b4c9c4e5f968a))

## [4.4.0](https://github.com/openai/openai-go/compare/v4.3.0...v4.4.0) (2026-12-08)


### Features

* **api:** add custom endpoints and storage routing ([#1352](https://github.com/openai/openai-go/issues/1352)) ([6486bf1](https://github.com/openai/openai-go/commit/6486bf1d231e14c5260a6fa1abb98d6c90ada27c))
* **api:** add moderation controls for image edits ([#1359](https://github.com/openai/openai-go/issues/1359)) ([0a7ef81](https://github.com/openai/openai-go/commit/0a7ef81f712b788263e87fd7ec8643a38f11d2b4))


### Bug Fixes

* **api:** clarify compacted response output contents ([#1365](https://github.com/openai/openai-go/issues/1365)) ([23b8bdc](https://github.com/openai/openai-go/commit/23b8bdcc5aa5be27755172cc57d32338863ded72))
* **api:** clarify image context compression behavior ([#1367](https://github.com/openai/openai-go/issues/1367)) ([0224ac4](https://github.com/openai/openai-go/commit/0224ac459284b134cbc6548a750536c1ce06ed61))
* **api:** document owner invite restriction ([#1368](https://github.com/openai/openai-go/issues/1368)) ([340ad4e](https://github.com/openai/openai-go/commit/340ad4ed20960090ad281985580c4ce6f2d11df8))
* **api:** redact the signing secret in the API example ([#1363](https://github.com/openai/openai-go/issues/1363)) ([08012b1](https://github.com/openai/openai-go/commit/08012b1a6563a8b2f3df4bd831606e426cbf07b9))
* **api:** represent fixed schema values with const ([#1366](https://github.com/openai/openai-go/issues/1366)) ([6809ebc](https://github.com/openai/openai-go/commit/6809ebcccdf81538d736561ee41edf3d29722654))


### Build System

* **deps:** bump github.com/tidwall/gjson in / ([#1360](https://github.com/openai/openai-go/issues/1360)) ([8945802](https://github.com/openai/openai-go/commit/8945802240ce26b361cb5b9e0475ee2a644d24d4))
* **deps:** bump github.com/tidwall/sjson in / ([#1265](https://github.com/openai/openai-go/issues/1265)) ([62df6a8](https://github.com/openai/openai-go/commit/62df6a84f5ad90e495c4b97416daa08e1a74acd5))
* **deps:** bump the codeql group across 1 directory with 2 updates ([#1343](https://github.com/openai/openai-go/issues/1343)) ([97562a5](https://github.com/openai/openai-go/commit/97562a546f62f8c806e8a8cf99df78e1795ee3f2))

## [4.3.0](https://github.com/openai/openai-go/compare/v4.2.0...v4.3.0) (2026-12-05)


### Features

* **api:** add memory and history to beta agents ([#1354](https://github.com/openai/openai-go/issues/1354)) ([262c0ac](https://github.com/openai/openai-go/commit/262c0acd7dd98d0cd84c99cb4095993b26c36059))

## [4.2.0](https://github.com/openai/openai-go/compare/v4.1.0...v4.2.0) (2026-12-04)


### Features

* **api:** add organization profile and policy management ([#1353](https://github.com/openai/openai-go/issues/1353)) ([6f5f066](https://github.com/openai/openai-go/commit/6f5f066bab07d853ba7e1c1201f36e1f4a7d256f))
* **api:** add project key status and completion window data ([#1350](https://github.com/openai/openai-go/issues/1350)) ([04b6fa3](https://github.com/openai/openai-go/commit/04b6fa3cab81121a273bf1fdd18d31f9d6ff3768))

## [4.1.0](https://github.com/openai/openai-go/compare/v4.0.0...v4.1.0) (2026-12-03)


### Features

* **api:** support monthly spend limits on project API keys ([#1349](https://github.com/openai/openai-go/issues/1349)) ([6c12355](https://github.com/openai/openai-go/commit/6c1235532c14d2817cf0d95e86ce58d34859c0b4))


### Chores

* **api:** preserve Go v4 compatibility ([#1346](https://github.com/openai/openai-go/issues/1346)) ([3d28303](https://github.com/openai/openai-go/commit/3d283033acb13fc2c0a4d87eaaf5d083e44f9833))

## [4.0.0](https://github.com/openai/openai-go/compare/v3.111.0...v4.0.0) (2026-12-02)

OpenAI Go v4 introduces breaking changes to SDK types, authentication, and several APIs.

See the [v4 migration guide](https://github.com/openai/openai-go/blob/v4.0.0/docs/MIGRATION_4.0.0.md) for upgrade instructions and before/after examples.

### Upgrading

Install v4:

```sh
go get github.com/openai/openai-go/v4@v4.0.0
```

Update imports from `/v3` to `/v4`. The separate Vertex module continues using `/v3`.

### Breaking changes

- **Removed APIs:** Remove retired Assistants, Beta Threads, and Videos APIs and retired model constants.
- **Embeddings:** Support float arrays and base64-encoded strings.
- **Graders:** Use named entries in MultiGrader.
- **Live API:** Update delegation tool choices and Decisions types.
- **Responses:** Include retained input messages in compaction output.
- **Requests:** Correct serialization of optional booleans and required objects.
- **Headers:** Allow per-call options to override typed headers.
- **Authentication:** Require HTTPS for authenticated remote requests and isolate workload identity token caches.
- **Webhooks:** Require at least 24 bytes for legacy raw signing keys.
- **Azure:** Applications using Microsoft Entra ID must manage their Azure Identity dependency.

### Bug fixes

- Allow nullable Realtime noise reduction configuration. ([#1338](https://github.com/openai/openai-go/pull/1338))

## [3.111.0](https://github.com/openai/openai-go/compare/v3.110.0...v3.111.0) (2026-12-01)


### Features

* **api:** add health alert rules and notification retrieval ([#1334](https://github.com/openai/openai-go/issues/1334)) ([33d0584](https://github.com/openai/openai-go/commit/33d05843224daf809523cef046cdf432cca9beca))


### Build System

* **deps:** bump actions/create-github-app-token from 3.3.0 to 3.4.0 ([#1311](https://github.com/openai/openai-go/issues/1311)) ([c6e7645](https://github.com/openai/openai-go/commit/c6e76450f97be8707702951bb41ec060e3853c92))
* **deps:** bump actions/setup-go from 7.0.0 to 7.1.0 ([#1310](https://github.com/openai/openai-go/issues/1310)) ([bf6817a](https://github.com/openai/openai-go/commit/bf6817aaba05dacc4e82871571a56e4e96badec8))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#1263](https://github.com/openai/openai-go/issues/1263)) ([a33fe76](https://github.com/openai/openai-go/commit/a33fe769bdd65e0e1b1892f5c3f0b3308f561610))
* **deps:** bump github.com/tidwall/gjson in / ([#1291](https://github.com/openai/openai-go/issues/1291)) ([a660b12](https://github.com/openai/openai-go/commit/a660b12b5943110ffb20ec5e4c65cfee7a6a6b3a))
* **deps:** bump openai/codex-action from 1.13 to 1.14 ([#1308](https://github.com/openai/openai-go/issues/1308)) ([b1737bd](https://github.com/openai/openai-go/commit/b1737bd2d2de0fbf22ff7c958d07f0681e348265))
* **deps:** bump the codeql group with 2 updates ([#1309](https://github.com/openai/openai-go/issues/1309)) ([feaa493](https://github.com/openai/openai-go/commit/feaa493555b2f87c362375475c309bdf7b229cc2))

## [3.110.0](https://github.com/openai/openai-go/compare/v3.109.0...v3.110.0) (2026-12-01)


### Features

* **api:** document Live SIP audio codec preferences ([#1336](https://github.com/openai/openai-go/issues/1336)) ([f624315](https://github.com/openai/openai-go/commit/f624315b9ada49ce85f8dc5cf02e009e0b618e3e))
* **examples:** make examples runnable and add live program tests ([#1332](https://github.com/openai/openai-go/issues/1332)) ([c26b328](https://github.com/openai/openai-go/commit/c26b328cc7b61a9d1ec0f7c85bd1d1a9bb2d5b34))


### Bug Fixes

* **api:** clarify access-program token-counting docs ([#1321](https://github.com/openai/openai-go/issues/1321)) ([3afa787](https://github.com/openai/openai-go/commit/3afa787e4a0a59ace94607662cc93c58df03761c))


### Chores

* **api:** preserve Evals deprecation annotations ([#1333](https://github.com/openai/openai-go/issues/1333)) ([04aa4e2](https://github.com/openai/openai-go/commit/04aa4e2b040764279743d02385947d6e488b2e6e))


### Documentation

* use GPT-6.2 Sol in SDK examples ([#1322](https://github.com/openai/openai-go/issues/1322)) ([6aa2761](https://github.com/openai/openai-go/commit/6aa2761fa5d576e4cdd829f387d6a8282b9a36e3))

## [3.109.0](https://github.com/openai/openai-go/compare/v3.108.0...v3.109.0) (2026-11-30)


### Features

* **api:** add access programs to agent sessions ([#1315](https://github.com/openai/openai-go/issues/1315)) ([0fb0d6e](https://github.com/openai/openai-go/commit/0fb0d6e83e73844b0cf98a7cacaefe7f4d700a2a))
* **api:** add access programs to input token counts ([#1317](https://github.com/openai/openai-go/issues/1317)) ([daaffed](https://github.com/openai/openai-go/commit/daaffed6edebc38cb4e579bd77184d871636ed01))


### Bug Fixes

* **api:** mark saved prompt references as deprecated ([#1320](https://github.com/openai/openai-go/issues/1320)) ([08dd5dc](https://github.com/openai/openai-go/commit/08dd5dcb65585626d8763a28e4bbd15a0b0334fe))

## [3.108.0](https://github.com/openai/openai-go/compare/v3.107.0...v3.108.0) (2026-11-26)


### Features

* **api:** add conversation safety identifiers ([#1302](https://github.com/openai/openai-go/issues/1302)) ([2e115ac](https://github.com/openai/openai-go/commit/2e115ac210b95e346a7c671ab43641d19366946a))
* **api:** add response compaction safety metadata ([#1297](https://github.com/openai/openai-go/issues/1297)) ([31b04a5](https://github.com/openai/openai-go/commit/31b04a56681e10efb9a46d83bcd6430dfae557d2))


### Bug Fixes

* **api:** correct metadata documentation ([#1301](https://github.com/openai/openai-go/issues/1301)) ([ef3f526](https://github.com/openai/openai-go/commit/ef3f526362f26524899c2eb27f3f0aa31a4ea1ea))
* **api:** document metadata querying support ([#1300](https://github.com/openai/openai-go/issues/1300)) ([888de71](https://github.com/openai/openai-go/commit/888de71bc42d7e68bbedd8a5421c771fb51517dc))
* **api:** document the increased agent tool configuration limit ([#1306](https://github.com/openai/openai-go/issues/1306)) ([55f3f78](https://github.com/openai/openai-go/commit/55f3f788173738598a2e80b3438ff5ae5d5fb9cc))
* **api:** express fixed schema values with const ([#1305](https://github.com/openai/openai-go/issues/1305)) ([429a67b](https://github.com/openai/openai-go/commit/429a67baac9004b64aa67b0d586aa8612a5aafef))
* **api:** represent assistant event discriminators as constants ([#1303](https://github.com/openai/openai-go/issues/1303)) ([ad647f6](https://github.com/openai/openai-go/commit/ad647f631df317800b8076e94748eb6fc7eff250))
* **api:** use const for fixed OpenAPI schema values ([#1304](https://github.com/openai/openai-go/issues/1304)) ([93d82c8](https://github.com/openai/openai-go/commit/93d82c891ba9d4a86b0777e02cddbf8c727377e6))


### Chores

* **api:** correct metadata documentation ([#1298](https://github.com/openai/openai-go/issues/1298)) ([5955b06](https://github.com/openai/openai-go/commit/5955b0651da5d0369cb573beee14c575f24db34f))

## [3.107.0](https://github.com/openai/openai-go/compare/v3.106.0...v3.107.0) (2026-11-24)


### Features

* **api:** add healthcare model IDs for Responses ([#1294](https://github.com/openai/openai-go/issues/1294)) ([2bac9a9](https://github.com/openai/openai-go/commit/2bac9a921e5c3335cbac2d2e050d427f9e14d468))

## [3.106.0](https://github.com/openai/openai-go/compare/v3.105.0...v3.106.0) (2026-11-22)


### Features

* **api:** add agent session spending controls ([#1289](https://github.com/openai/openai-go/issues/1289)) ([29c2c82](https://github.com/openai/openai-go/commit/29c2c82c3282b75818bd0e1c3d449b38921ec238))
* **api:** add spend limit notification settings ([#1287](https://github.com/openai/openai-go/issues/1287)) ([34bdddb](https://github.com/openai/openai-go/commit/34bdddb850628926a698740290cabb0839f4a8a9))

## [3.105.0](https://github.com/openai/openai-go/compare/v3.104.0...v3.105.0) (2026-11-19)


### Features

* **api:** support Live WebRTC standby ([#1284](https://github.com/openai/openai-go/issues/1284)) ([fcbeddb](https://github.com/openai/openai-go/commit/fcbeddb47021389b70e141442104e3995225edce))

## [3.104.0](https://github.com/openai/openai-go/compare/v3.103.0...v3.104.0) (2026-11-19)


### Features

* **api:** add gpt-live-1.1 to Live model choices ([#1282](https://github.com/openai/openai-go/issues/1282)) ([c548658](https://github.com/openai/openai-go/commit/c54865857ce1dcc4a491e1d0f610850003c674db))

## [3.103.0](https://github.com/openai/openai-go/compare/v3.102.0...v3.103.0) (2026-11-18)


### Features

* **api:** add the CSAM moderation response model constant ([#1280](https://github.com/openai/openai-go/issues/1280)) ([e59ebe1](https://github.com/openai/openai-go/commit/e59ebe105ed1af04b1f3c63ae9d51fc1356a62b3))
* **api:** configure Live MCP tools and read approval filters ([#1271](https://github.com/openai/openai-go/issues/1271)) ([30e06c7](https://github.com/openai/openai-go/commit/30e06c74cd98e828c895bb1731f0b85180da677d))
* **api:** hide Managed Agents session budget controls and events ([#1279](https://github.com/openai/openai-go/issues/1279)) ([8f7a60e](https://github.com/openai/openai-go/commit/8f7a60ee8747dd0c61dd11ec75fe2b017b5f367c))


### Build System

* **deps:** bump cloud.google.com/go/auth from 0.24.2 to 0.24.3 in /v3/vertex ([#1266](https://github.com/openai/openai-go/issues/1266)) ([3abf262](https://github.com/openai/openai-go/commit/3abf262631a843e9e40d2355cbc35b067541bff7))
* **deps:** bump github.com/aws/aws-sdk-go-v2 in / ([#1262](https://github.com/openai/openai-go/issues/1262)) ([398b72a](https://github.com/openai/openai-go/commit/398b72a813ab7548f83eddfbc248669ab3772681))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore in / ([#1261](https://github.com/openai/openai-go/issues/1261)) ([8ea5b78](https://github.com/openai/openai-go/commit/8ea5b786706094721493c546f8a4e66d2030de00))
* **deps:** bump github.com/tidwall/gjson in / ([#1264](https://github.com/openai/openai-go/issues/1264)) ([b801adb](https://github.com/openai/openai-go/commit/b801adb39903b20839357965b1fd004a05144e64))
* **deps:** bump the codeql group with 2 updates ([#1268](https://github.com/openai/openai-go/issues/1268)) ([f585c9a](https://github.com/openai/openai-go/commit/f585c9a38301a9fbb0e453b76f436f73c3acc280))

## [3.102.0](https://github.com/openai/openai-go/compare/v3.101.0...v3.102.0) (2026-11-17)


### Features

* **api:** type Managed Agents budget events ([#1274](https://github.com/openai/openai-go/issues/1274)) ([7d320e4](https://github.com/openai/openai-go/commit/7d320e4dc592b2b93929aa3ca964a1828a7a16c1))

## [3.101.0](https://github.com/openai/openai-go/compare/v3.100.0...v3.101.0) (2026-11-17)


### Features

* **api:** add 2-hour and 8-hour Responses background windows ([1a6de5e](https://github.com/openai/openai-go/commit/1a6de5e3f5f86c2626b5195b47b41b37b6675dc8))
* **api:** add the GPT-6.2 Astra Law Responses model identifier ([1a6de5e](https://github.com/openai/openai-go/commit/1a6de5e3f5f86c2626b5195b47b41b37b6675dc8))
* **api:** add the GPT-6.2 Astra model identifier ([1a6de5e](https://github.com/openai/openai-go/commit/1a6de5e3f5f86c2626b5195b47b41b37b6675dc8))
* **api:** add the GPT-6.2 Sol model identifier ([1a6de5e](https://github.com/openai/openai-go/commit/1a6de5e3f5f86c2626b5195b47b41b37b6675dc8))

## [3.100.0](https://github.com/openai/openai-go/compare/v3.99.0...v3.100.0) (2026-11-16)


### Features

* **api:** add MCP approvals and Live transport events ([#1255](https://github.com/openai/openai-go/issues/1255)) ([4281497](https://github.com/openai/openai-go/commit/428149726d74749b6b42b5e571ca8e146e3527cd))
* **api:** add schedule pause reasons ([#1269](https://github.com/openai/openai-go/issues/1269)) ([6c47107](https://github.com/openai/openai-go/commit/6c47107b759522a70819b8dcd8237d72ea877289))
* **api:** deliver beta Agents session errors as stream events ([#1270](https://github.com/openai/openai-go/issues/1270)) ([a97b182](https://github.com/openai/openai-go/commit/a97b1826f1d6157554740364129a10fc73ee398a))


### Bug Fixes

* **api:** represent fixed schema values with const ([#1257](https://github.com/openai/openai-go/issues/1257)) ([d5d7034](https://github.com/openai/openai-go/commit/d5d7034713929d8dbb59ea770a062129371d449d))

## [3.99.0](https://github.com/openai/openai-go/compare/v3.98.0...v3.99.0) (2026-11-12)


### Features

* **api:** decode reasoning input transformations on responses ([#1251](https://github.com/openai/openai-go/issues/1251)) ([fdf7743](https://github.com/openai/openai-go/commit/fdf774366001768f31d7385daa1078937dd27f63))


### Bug Fixes

* **examples:** handle structured output completion and final answers ([#1249](https://github.com/openai/openai-go/issues/1249)) ([d28b18e](https://github.com/openai/openai-go/commit/d28b18e262f369106de4f9dce38b2252e7d8ecd1))


### Documentation

* simplify review handoff instructions ([#1244](https://github.com/openai/openai-go/issues/1244)) ([509b662](https://github.com/openai/openai-go/commit/509b6628f7ed50f8b9b6e63616f234ae2eaa724c))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2 in / ([#1228](https://github.com/openai/openai-go/issues/1228)) ([680961e](https://github.com/openai/openai-go/commit/680961e04fd9cccbf9b3569289cacea9194c67ba))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#1229](https://github.com/openai/openai-go/issues/1229)) ([3d2f45c](https://github.com/openai/openai-go/commit/3d2f45caf3d1c1d4acc631537d0dce70e95dfb26))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azidentity in / ([#1155](https://github.com/openai/openai-go/issues/1155)) ([ad7d72c](https://github.com/openai/openai-go/commit/ad7d72caef326705d8093dd9f51b1e742df3621f))

## [3.98.0](https://github.com/openai/openai-go/compare/v3.97.0...v3.98.0) (2026-11-09)


### Features

* **agents:** Configure session prompt-cache TTL (`30m` or `12h`) and inspect the selected TTL on sessions and turns.
* **agents:** Support asynchronous function tools.
* **agents:** Configure event-stream obfuscation and expose padding on 33 event types. For existing session streams, use `option.WithQuery("include_obfuscation", "false")` to disable it.
* **agents:** Recognize the `max_output_tokens` turn error code.
* **responses:** Configure image context compression for create, compact, and WebSocket requests; report the effective policy in responses.
* **responses:** Add `gpt-6-rosalind` to beta Responses model constants.
* **images:** Support SVG image edits with author-model and reasoning-effort options.
* **realtime:** Configure input noise-reduction strength for Realtime, transcription, and translation sessions.
* **admin:** Support organization external keys backed by Oracle Cloud Infrastructure Vault.

### Bug fixes

* **request unions:** Return pointers to stored optional values, so mutations affect the serialized request, including explicit zero values. Omitted and null values still return `nil`.

### Documentation

* Clarify image-edit markup compatibility, image token-usage descriptions, and supported image formats for content-provenance checks.

## [3.97.0](https://github.com/openai/openai-go/compare/v3.96.0...v3.97.0) (2026-11-08)


### Features

* **api:** add agent scheduling APIs ([#1225](https://github.com/openai/openai-go/issues/1225)) ([80eee78](https://github.com/openai/openai-go/commit/80eee787aa06bacf51f3269af3ee77e1ec9ca7a0))


### Documentation

* consolidate AGENTS.md guidance ([#1223](https://github.com/openai/openai-go/issues/1223)) ([1996c65](https://github.com/openai/openai-go/commit/1996c655a3e95e976b4c3a75e93ad27b7c19d56a))

## [3.96.0](https://github.com/openai/openai-go/compare/v3.95.0...v3.96.0) (2026-11-05)


### Features

* **api:** add a model option for Responses ([#1220](https://github.com/openai/openai-go/issues/1220)) ([94977c6](https://github.com/openai/openai-go/commit/94977c6163b613787fb7ee38ec086a727e002e86))

## [3.95.0](https://github.com/openai/openai-go/compare/v3.94.0...v3.95.0) (2026-11-05)


### Features

* **api:** add Australia, India, and Japan residency options ([#1218](https://github.com/openai/openai-go/issues/1218)) ([6d16502](https://github.com/openai/openai-go/commit/6d16502078401697dc2e830bea0a893071320706))
* **api:** add GPT-6 Rosalind to the model catalog ([#1216](https://github.com/openai/openai-go/issues/1216)) ([a47bab2](https://github.com/openai/openai-go/commit/a47bab2d14b3f540ec75bf0058fb047cf2619e8d))
* **api:** add image complexity and GIF and SVG output controls ([#1219](https://github.com/openai/openai-go/issues/1219)) ([6e7ade4](https://github.com/openai/openai-go/commit/6e7ade4c8ef4d07df93504b1bf16d435a4b389ea))

## [3.94.0](https://github.com/openai/openai-go/compare/v3.93.0...v3.94.0) (2026-11-04)


### Features

* **api:** add project service tier settings ([#1212](https://github.com/openai/openai-go/issues/1212)) ([90fa868](https://github.com/openai/openai-go/commit/90fa868bcc4e769e0fb242222b3fa088e800b224))
* **api:** add Responses cache-write usage details ([#1213](https://github.com/openai/openai-go/issues/1213)) ([d3c5a9a](https://github.com/openai/openai-go/commit/d3c5a9a1669c3999fc99ea568d1c33d5abb7dc6c))


### Documentation

* clarify generated-file ownership ([#1214](https://github.com/openai/openai-go/issues/1214)) ([709822f](https://github.com/openai/openai-go/commit/709822fc83b994e9cddf7d48cec2d36280feea38))


### Build System

* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore in / ([#1096](https://github.com/openai/openai-go/issues/1096)) ([74ab0b2](https://github.com/openai/openai-go/commit/74ab0b2f65999a5d3b62199b4e39e519543cc328))

## [3.93.0](https://github.com/openai/openai-go/compare/v3.92.0...v3.93.0) (2026-11-03)


### Features

* **api:** add workload identity providers and federation rules ([#1209](https://github.com/openai/openai-go/issues/1209)) ([6f36b01](https://github.com/openai/openai-go/commit/6f36b01a1f95584ba01debeaa7868d9b972fa338))

## [3.92.0](https://github.com/openai/openai-go/compare/v3.91.1...v3.92.0) (2026-11-03)


### Features

* **api:** expand Live Responses delegation tools ([#1208](https://github.com/openai/openai-go/issues/1208)) ([b587c9d](https://github.com/openai/openai-go/commit/b587c9d74994245db466f20c8d5011bb61b662d7))
* **realtime:** support typed existing-item references ([#1202](https://github.com/openai/openai-go/issues/1202)) ([355b804](https://github.com/openai/openai-go/commit/355b8040e4886d9a3124e9b1145343d23c3558e7))
* **responses:** add opt-in WebSocket final response reconstruction ([#1197](https://github.com/openai/openai-go/issues/1197)) ([cdd7106](https://github.com/openai/openai-go/commit/cdd7106aba2c2b773a38ebe20f6478b50c2d219f))
* **responses:** collect MCP argument progress ([#1198](https://github.com/openai/openai-go/issues/1198)) ([e54229a](https://github.com/openai/openai-go/commit/e54229af78b2cfa71a0f3de3b025c5d9b1503e1e))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2 in / ([#1204](https://github.com/openai/openai-go/issues/1204)) ([5a39fe8](https://github.com/openai/openai-go/commit/5a39fe8886edd8c00b1aff99eed7889c93e72358))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#1205](https://github.com/openai/openai-go/issues/1205)) ([80ff174](https://github.com/openai/openai-go/commit/80ff174acd1a50b69042c75befc50e3d5ed3bdee))
* **deps:** bump github.com/tidwall/gjson in / ([#1053](https://github.com/openai/openai-go/issues/1053)) ([ee3b8fd](https://github.com/openai/openai-go/commit/ee3b8fdd1e4b968a1cc55db7e7b700d06a8ae1bd))
* **deps:** bump the codeql group with 2 updates ([#1207](https://github.com/openai/openai-go/issues/1207)) ([82b0e09](https://github.com/openai/openai-go/commit/82b0e0925500fdf933b07f0cea6171f0ff79ab63))

## [3.91.1](https://github.com/openai/openai-go/compare/v3.91.0...v3.91.1) (2026-11-01)


### Documentation

* add a Live WebSocket guide ([#1193](https://github.com/openai/openai-go/issues/1193)) ([326baf5](https://github.com/openai/openai-go/commit/326baf59ab934cd9fe1391f57e9b3757e1299ac9))

## [3.91.0](https://github.com/openai/openai-go/compare/v3.90.0...v3.91.0) (2026-10-31)


### Features

* **api:** add agent context compaction settings ([#1185](https://github.com/openai/openai-go/issues/1185)) ([62622e8](https://github.com/openai/openai-go/commit/62622e89022c50e2727055e619d718cdf3c1edaa))
* **api:** add agent session review and tool settings ([#1192](https://github.com/openai/openai-go/issues/1192)) ([aaaead8](https://github.com/openai/openai-go/commit/aaaead871f1506ef48b04c82ccd087406b2505ce))
* **api:** add experimental agent time awareness ([#1187](https://github.com/openai/openai-go/issues/1187)) ([8425357](https://github.com/openai/openai-go/commit/8425357977f434e6106621fefa27217c68ddca99))
* **api:** add image edit markup overlays ([#1186](https://github.com/openai/openai-go/issues/1186)) ([ec997d4](https://github.com/openai/openai-go/commit/ec997d432ce984059935c76ac8780ee72717e2b5))
* **api:** add SIP DTMF commands and delivery events ([#1183](https://github.com/openai/openai-go/issues/1183)) ([59bfd63](https://github.com/openai/openai-go/commit/59bfd63a94997c116f69a77e83a250d2d3afc565))
* **api:** preserve Live Decision item fields ([#1189](https://github.com/openai/openai-go/issues/1189)) ([9c45f99](https://github.com/openai/openai-go/commit/9c45f995a60f1d47fff524c49f64ecfcc97ea87a))
* **api:** support text formats on Responses configuration updates ([#1188](https://github.com/openai/openai-go/issues/1188)) ([381e5e4](https://github.com/openai/openai-go/commit/381e5e442f6a6dd4624fac82ac93ddb614d8c1fe))
* **api:** support typed Responses WebSocket warmup ([#1191](https://github.com/openai/openai-go/issues/1191)) ([f9ea3da](https://github.com/openai/openai-go/commit/f9ea3dab7698247f9bc7ae985ef295d6e932b7ea))


### Bug Fixes

* preserve refusal deltas in Responses WebSocket snapshots ([#1190](https://github.com/openai/openai-go/issues/1190)) ([361a993](https://github.com/openai/openai-go/commit/361a99371e066a91d1be578a07a615b4eca08d40))

## [3.90.0](https://github.com/openai/openai-go/compare/v3.89.0...v3.90.0) (2026-10-28)


### Features

* **api:** add image and web search usage to responses ([#1179](https://github.com/openai/openai-go/issues/1179)) ([59cb4a5](https://github.com/openai/openai-go/commit/59cb4a5c12e4bcb31c13571406e65ff33c304239))
* **api:** add organization external key management ([#1180](https://github.com/openai/openai-go/issues/1180)) ([bcf55b4](https://github.com/openai/openai-go/commit/bcf55b48b7eb99db59a7aa90c80080033e131475))
* **api:** filter agent sessions by metadata ([#1178](https://github.com/openai/openai-go/issues/1178)) ([0819c8b](https://github.com/openai/openai-go/commit/0819c8bc538bebc6829798a7d09aae5d79c572d3))


### Bug Fixes

* **examples:** check each WebSocket response before continuing ([#1161](https://github.com/openai/openai-go/issues/1161)) ([2638013](https://github.com/openai/openai-go/commit/26380134f82098ed5066e4a1f4162a680f913595))


### Chores

* **api:** document upcoming model shutdowns ([#1177](https://github.com/openai/openai-go/issues/1177)) ([af9a64a](https://github.com/openai/openai-go/commit/af9a64a871c214afd477d0e536f91031d960fcea))
* **api:** update image-model documentation ([#1175](https://github.com/openai/openai-go/issues/1175)) ([071de86](https://github.com/openai/openai-go/commit/071de8692d9ab4e362d20a15bce9d5d363fa28b8))
* enforce generated-file ownership ([#1169](https://github.com/openai/openai-go/issues/1169)) ([8bfabbe](https://github.com/openai/openai-go/commit/8bfabbe62b3d81493f77e5a828731b68bc5a6367))

## [3.89.0](https://github.com/openai/openai-go/compare/v3.88.0...v3.89.0) (2026-10-27)


### Features

* **api:** add prompt cache breakpoint TTL options ([#1162](https://github.com/openai/openai-go/issues/1162)) ([51a5817](https://github.com/openai/openai-go/commit/51a58179206a7aacda919e11a39d576c1ff2bb5b))


### Bug Fixes

* **api:** isolate decoded null collections ([#1159](https://github.com/openai/openai-go/issues/1159)) ([898671b](https://github.com/openai/openai-go/commit/898671b24c57cffc4bdc27387a2050eccf8e67a8))
* **api:** preserve existing response and decision input behavior ([#1158](https://github.com/openai/openai-go/issues/1158)) ([0bd7238](https://github.com/openai/openai-go/commit/0bd72386202637e532ab25bddd88c221d9e09447))


### Chores

* **api:** alphabetize the shared type index ([#1163](https://github.com/openai/openai-go/issues/1163)) ([d32fa05](https://github.com/openai/openai-go/commit/d32fa05522b0459b237392efdbef17de5b898a26))
* enforce strict generated-file ownership ([#1165](https://github.com/openai/openai-go/issues/1165)) ([2bd28ff](https://github.com/openai/openai-go/commit/2bd28ffdb83b6a864be82340cebb5c42e4829da5))
* set custom-code budget to zero ([#1164](https://github.com/openai/openai-go/issues/1164)) ([9d77839](https://github.com/openai/openai-go/commit/9d778394b406ae0da61efdc36d310060570d7e17))


### Build System

* **deps:** bump actions/create-github-app-token from 3.2.0 to 3.3.0 ([#1139](https://github.com/openai/openai-go/issues/1139)) ([67bcaaf](https://github.com/openai/openai-go/commit/67bcaafa45abcb3191036b28fdec3c069d6fae19))
* **deps:** bump actions/download-artifact from 8.0.1 to 8.0.2 ([#1101](https://github.com/openai/openai-go/issues/1101)) ([b2b294f](https://github.com/openai/openai-go/commit/b2b294f60a18d2c0db487d63dd4436faead96d68))
* **deps:** bump actions/setup-node from 7.0.0 to 7.1.0 ([#1102](https://github.com/openai/openai-go/issues/1102)) ([c3a3c9a](https://github.com/openai/openai-go/commit/c3a3c9af1d7c5b873d51b7566d30457d475a00cb))
* **deps:** bump actions/upload-artifact from 7.0.1 to 7.0.2 ([#1100](https://github.com/openai/openai-go/issues/1100)) ([17caf9b](https://github.com/openai/openai-go/commit/17caf9b205a88ef776fb2bf665226a1bdf9c674a))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#1098](https://github.com/openai/openai-go/issues/1098)) ([e8374d1](https://github.com/openai/openai-go/commit/e8374d15a84e0226d8b09bacb8aaf8f462f18dd8))
* **deps:** bump the codeql group across 1 directory with 2 updates ([#1099](https://github.com/openai/openai-go/issues/1099)) ([a97ac6d](https://github.com/openai/openai-go/commit/a97ac6da31ee0ab4f0e34401acbc5c95dc94a1db))

## [3.88.0](https://github.com/openai/openai-go/compare/v3.87.0...v3.88.0) (2026-10-26)


### Features

* **api:** add gpt-6.1-terra model identifier ([#1157](https://github.com/openai/openai-go/issues/1157)) ([b5e1cc9](https://github.com/openai/openai-go/commit/b5e1cc96c39635df1e227f78fc96bee6870a2f91))

## [3.87.0](https://github.com/openai/openai-go/compare/v3.86.0...v3.87.0) (2026-10-23)


### Features

* **api:** add delegation controls and prompt cache lifetimes ([#1150](https://github.com/openai/openai-go/issues/1150)) ([cd6966a](https://github.com/openai/openai-go/commit/cd6966a97b40d526b221692cbb75e5a01bb9035d))

## [3.86.0](https://github.com/openai/openai-go/compare/v3.85.1...v3.86.0) (2026-10-23)


### Features

* **api: Breaking change in a minor release.** Decisions and Live question `Instructions` fields now use typed unions to support a string or a list of text, image, or JSON parts. Existing Go code that assigns a string directly, such as `Instructions: "check"`, no longer compiles; wrap it in the field’s union type, for example `Instructions: openai.DecisionNewParamsQuestionPredicateInstructionsUnion{OfString: openai.String("check")}`. For Live responses, check `question.Instructions.JSON.OfString.Valid()` before reading `question.Instructions.OfString`, and handle `question.Instructions.OfArrayOfDecisionQuestionInputPartUnion` for the list case. Decisions request inputs also support additional message roles and tool-history items; update code that assumes it knows every input type. String instructions remain supported through the union, and the existing `DecisionInputMessageParam` user-message input form still works. ([#1147](https://github.com/openai/openai-go/issues/1147)) ([bc63762](https://github.com/openai/openai-go/commit/bc637624ce75c29e552db07442edb78fa566011e))


### Chores

* align generated SDK maintenance tooling ([#1146](https://github.com/openai/openai-go/issues/1146)) ([bcb69a7](https://github.com/openai/openai-go/commit/bcb69a7bf7fdd8f076c8742641fe7d9f02e9ab72))

## [3.85.1](https://github.com/openai/openai-go/compare/v3.85.0...v3.85.1) (2026-10-22)


### Bug Fixes

* **api:** respect each WebSocket authentication attempt timeout ([#1142](https://github.com/openai/openai-go/issues/1142)) ([e7c9fe9](https://github.com/openai/openai-go/commit/e7c9fe9595780b45298225e3a85462edbbdaab22))


### Chores

* **api:** clarify service-account API key deletion ([#1144](https://github.com/openai/openai-go/issues/1144)) ([58b1902](https://github.com/openai/openai-go/commit/58b190261dec4832b73113b656229344255119bf))

## [3.85.0](https://github.com/openai/openai-go/compare/v3.84.1...v3.85.0) (2026-10-21)


### Features

* add Vertex AI support for the Responses API ([#1138](https://github.com/openai/openai-go/issues/1138)) ([7f77340](https://github.com/openai/openai-go/commit/7f7734023a39856d71e11e0322a072ae85044078))

## [3.84.1](https://github.com/openai/openai-go/compare/v3.84.0...v3.84.1) (2026-10-21)


### Bug Fixes

* **auth:** avoid a race in X.509 HTTP/2 transport revalidation ([#1128](https://github.com/openai/openai-go/issues/1128)) ([61e5e17](https://github.com/openai/openai-go/commit/61e5e171f8b9838bade695bbf262c41e28e808f5))
* **responses:** release failed WebSocket restoration on unwind ([#1120](https://github.com/openai/openai-go/issues/1120)) ([bd4c06f](https://github.com/openai/openai-go/commit/bd4c06ffaefa6967e3dd9b1dac0deeef77131e21))


### Chores

* **api:** clarify cache-write token totals ([#1134](https://github.com/openai/openai-go/issues/1134)) ([75abc91](https://github.com/openai/openai-go/commit/75abc91b3bc466a5934f28f1969f5e9bf66c6845))
* **api:** maintain voice consent compatibility ([#1136](https://github.com/openai/openai-go/issues/1136)) ([bffdaf6](https://github.com/openai/openai-go/commit/bffdaf67ccb8accbba244a07ab5de01e3ff4a03d))

## [3.84.0](https://github.com/openai/openai-go/compare/v3.83.0...v3.84.0) (2026-10-21)


### Features

* **api:** add custom voice consent management ([#1133](https://github.com/openai/openai-go/issues/1133)) ([d012874](https://github.com/openai/openai-go/commit/d012874ef5cfbe3d6fcbeca58c3b97a9df814b48))


### Bug Fixes

* **api:** preserve decoded request body fields ([#1131](https://github.com/openai/openai-go/issues/1131)) ([80fc344](https://github.com/openai/openai-go/commit/80fc3440b34fba495ffc5a0778308689171bac30))
* **auth:** honor shared issuer retry delay before takeover ([#1130](https://github.com/openai/openai-go/issues/1130)) ([194d75f](https://github.com/openai/openai-go/commit/194d75f497de01db61b6165bc4e77594fa9f9b8e))
* **auth:** retry invalidated bearer followers immediately ([#1132](https://github.com/openai/openai-go/issues/1132)) ([dd6cda6](https://github.com/openai/openai-go/commit/dd6cda617fd51316a58b3967e9bb8f111d92547e))
* **responses:** preserve network policy parameter alias ([#1126](https://github.com/openai/openai-go/issues/1126)) ([6eebb4d](https://github.com/openai/openai-go/commit/6eebb4dbfb916aec67361cfa77a3577ba044562d))

## [3.83.0](https://github.com/openai/openai-go/compare/v3.82.0...v3.83.0) (2026-10-20)


### Features

* **api:** add 30-minute cache-write usage counts ([#1103](https://github.com/openai/openai-go/issues/1103)) ([132dcbe](https://github.com/openai/openai-go/commit/132dcbe34f72db141db294291313ba172fc33588))
* **api:** add compaction trigger IDs ([#1115](https://github.com/openai/openai-go/issues/1115)) ([252236f](https://github.com/openai/openai-go/commit/252236fb06bc38778de9acdad79ef0a54e9f1de5))
* **api:** add raw WebSocket helpers and clarify key updates ([#1119](https://github.com/openai/openai-go/issues/1119)) ([0427f24](https://github.com/openai/openai-go/commit/0427f24e5b03928754f6eaa6beab24119cd65c55))


### Bug Fixes

* decode base64 embedding vectors ([#1123](https://github.com/openai/openai-go/issues/1123)) ([55a8cc5](https://github.com/openai/openai-go/commit/55a8cc5c532f8477ab7dd06b4ea6cfd0253faae1))
* preserve issuer retry and agent event contracts ([#1124](https://github.com/openai/openai-go/issues/1124)) ([e1539de](https://github.com/openai/openai-go/commit/e1539de10b87085fd0cf0b5cc770e6063a8ee134))
* **realtime:** return terminal receive errors before transport cleanup ([#1113](https://github.com/openai/openai-go/issues/1113)) ([ab4977a](https://github.com/openai/openai-go/commit/ab4977a0c2a3ab8f1918dcd8f6cd50ad0a7e60bb))
* recognize null collection sentinels passed through interfaces ([#1112](https://github.com/openai/openai-go/issues/1112)) ([9121982](https://github.com/openai/openai-go/commit/912198274e8f581e404156788c7b814f77dde920))
* release Translation send admission if encoding panics ([#1116](https://github.com/openai/openai-go/issues/1116)) ([9f7592c](https://github.com/openai/openai-go/commit/9f7592c85099945585ca34650decb033357fa16a))


### Chores

* restore generated budget checker comment ([#1110](https://github.com/openai/openai-go/issues/1110)) ([29e58b9](https://github.com/openai/openai-go/commit/29e58b96ad6762f8ea5e798bdb485e543543b90c))


### Documentation

* plan zero mixed Castiron customizations ([#1106](https://github.com/openai/openai-go/issues/1106)) ([85be4f5](https://github.com/openai/openai-go/commit/85be4f59921fc04b44beb2c767ccfde5fad89bde))
* track transition progress and shared-auth compatibility ([#1111](https://github.com/openai/openai-go/issues/1111)) ([997ec91](https://github.com/openai/openai-go/commit/997ec9134e48b89ac66d503f195eff28730e295f))


### Refactors

* keep vector store batch helpers handwritten ([#1107](https://github.com/openai/openai-go/issues/1107)) ([b5e9da2](https://github.com/openai/openai-go/commit/b5e9da2a994a8e2007863d906bf3d2642a4f4a37))
* move handwritten response and video helpers out of generated files ([#1105](https://github.com/openai/openai-go/issues/1105)) ([d1a720d](https://github.com/openai/openai-go/commit/d1a720d84da12a6855a42e9e9ae9cf5f034a541f))
* move vector store file wrappers into handwritten helpers ([#1104](https://github.com/openai/openai-go/issues/1104)) ([4520c2d](https://github.com/openai/openai-go/commit/4520c2dac8cbb2b0a6f94d559d34b10bb83019fa))

## [3.82.0](https://github.com/openai/openai-go/compare/v3.81.0...v3.82.0) (2026-10-18)


### Features

* **api:** add opt-in Realtime WebSocket recovery ([#1095](https://github.com/openai/openai-go/issues/1095)) ([83e189e](https://github.com/openai/openai-go/commit/83e189ecc43946163bb528f3efff526333cafefc))
* **websocket:** add opt-in bounded session recovery ([#1092](https://github.com/openai/openai-go/issues/1092)) ([6bc55d1](https://github.com/openai/openai-go/commit/6bc55d187ebbe6ece508b4cdb9f9fcaa21807c24))


### Chores

* **api:** use neutral moderation examples ([#1093](https://github.com/openai/openai-go/issues/1093)) ([996bcd0](https://github.com/openai/openai-go/commit/996bcd009e53c403f76229f08b3021e66223825b))

## [3.81.0](https://github.com/openai/openai-go/compare/v3.80.0...v3.81.0) (2026-10-17)


### Features

* **api:** add typed Live sideband events and beta connections ([#1088](https://github.com/openai/openai-go/issues/1088)) ([ae2075c](https://github.com/openai/openai-go/commit/ae2075ca3ccefc53f0e6821fbb34ff4f9bf70431))
* **api:** add ultrafast service tier for Agents ([#1090](https://github.com/openai/openai-go/issues/1090)) ([e436eec](https://github.com/openai/openai-go/commit/e436eec03fe3e33b5e9caa5a4e972fc3e06606fc))

## [3.80.0](https://github.com/openai/openai-go/compare/v3.79.0...v3.80.0) (2026-10-17)


### Features

* **api:** add Decisions delegation, triggers, and Live events ([#1085](https://github.com/openai/openai-go/issues/1085)) ([b2b5266](https://github.com/openai/openai-go/commit/b2b5266df322b9b04e1f94696c80e0346cbf7586))
* **api:** add Decisions prompt caching options ([#1080](https://github.com/openai/openai-go/issues/1080)) ([f64d1d0](https://github.com/openai/openai-go/commit/f64d1d05b1df7c20d45e972e27d6a3d1787dd215))
* **api:** add degraded external storage status ([#1087](https://github.com/openai/openai-go/issues/1087)) ([56aa836](https://github.com/openai/openai-go/commit/56aa83638fa54c1c080ea849d69ea4f0533c3251))
* **api:** add Realtime and Translation WebSocket connections ([#1086](https://github.com/openai/openai-go/issues/1086)) ([a797c6b](https://github.com/openai/openai-go/commit/a797c6b157a16aeda5b469b5bf74c9dbcbb7172a))


### Chores

* **api:** add Assistants model shutdown notices ([#1084](https://github.com/openai/openai-go/issues/1084)) ([d417996](https://github.com/openai/openai-go/commit/d417996c970cd28e7e2cdc3ae11438c4425160c7))
* **api:** add shutdown notices for GPT-4 model aliases ([#1082](https://github.com/openai/openai-go/issues/1082)) ([cbaf599](https://github.com/openai/openai-go/commit/cbaf5991a056186314e104f90d73fe0ed034f85b))
* **api:** clarify the Live startup history token limit ([#1071](https://github.com/openai/openai-go/issues/1071)) ([b50536c](https://github.com/openai/openai-go/commit/b50536cfe66964cd0a168235e184799504509b68))

## [3.79.0](https://github.com/openai/openai-go/compare/v3.78.0...v3.79.0) (2026-10-16)


### Features

* **api:** add Live audio fixture playback event constants ([#1068](https://github.com/openai/openai-go/issues/1068)) ([35c6598](https://github.com/openai/openai-go/commit/35c659814a66f7ae7a6cc99ed4ca30c8687f7ca7))
* **api:** add prompt-based voice creation ([#1078](https://github.com/openai/openai-go/issues/1078)) ([5276983](https://github.com/openai/openai-go/commit/52769832c19273db16e2185479be11278a157dff))
* **api:** add regional processing residency options ([#1065](https://github.com/openai/openai-go/issues/1065)) ([09aad65](https://github.com/openai/openai-go/commit/09aad65f35995809048a5f150dee40446922e34b))
* **api:** add response error diagnostics and model notices ([#1069](https://github.com/openai/openai-go/issues/1069)) ([036df07](https://github.com/openai/openai-go/commit/036df078239cbc51259a7f4e4015e340d4790fb3))
* **api:** add safety identifiers to image requests and responses ([#1079](https://github.com/openai/openai-go/issues/1079)) ([35b78d9](https://github.com/openai/openai-go/commit/35b78d9bcaf4358887b38dd877e015407efbe6fd))
* **api:** expose image tool error and moderation details ([#1061](https://github.com/openai/openai-go/issues/1061)) ([32b409c](https://github.com/openai/openai-go/commit/32b409cf04fe993a03e9d83ae71a61634b8fa49d))
* **api:** support project API key scope updates ([#1066](https://github.com/openai/openai-go/issues/1066)) ([b5aa5a0](https://github.com/openai/openai-go/commit/b5aa5a0c36d7741d47d0e03616e7a53b1107cb54))
* configure vector batch uploads and cancel on failure ([#1034](https://github.com/openai/openai-go/issues/1034)) ([23625e1](https://github.com/openai/openai-go/commit/23625e1fed621c98bbcf54a187046a395254b7d8))
* **live:** group transcript deltas without owning the connection ([#1077](https://github.com/openai/openai-go/issues/1077)) ([b56ecc0](https://github.com/openai/openai-go/commit/b56ecc0c84a4fd3b2b7f1b0d518889084245d871))


### Bug Fixes

* **api:** isolate request options when adding typed headers ([#1057](https://github.com/openai/openai-go/issues/1057)) ([2809c85](https://github.com/openai/openai-go/commit/2809c85d2a9f837f9be9571b151a1aff354ed7a2))
* **streaming:** cache pending action handler checks ([#1064](https://github.com/openai/openai-go/issues/1064)) ([7f17b88](https://github.com/openai/openai-go/commit/7f17b88cf779caaad941cfb441b830da6aa8f875))
* **uploads:** avoid repeated destination ancestor scans ([#1070](https://github.com/openai/openai-go/issues/1070)) ([427af28](https://github.com/openai/openai-go/commit/427af28a8426b0b72ed92ec28d52681bbe5cfcfa))
* **uploads:** omit directories from inferred filenames ([#1063](https://github.com/openai/openai-go/issues/1063)) ([309877c](https://github.com/openai/openai-go/commit/309877cf0e31969c0b83630d25d906a0bdf93b1d))


### Chores

* **api:** clarify Decisions request and response fields ([#1062](https://github.com/openai/openai-go/issues/1062)) ([0d881ea](https://github.com/openai/openai-go/commit/0d881eaba87b012b203c903dbd8928f9f8153e3a))
* **api:** document Realtime response error messages ([#1067](https://github.com/openai/openai-go/issues/1067)) ([5da8f6d](https://github.com/openai/openai-go/commit/5da8f6d96b829a20e207f9b6099515a99f7f17df))


### Documentation

* **webhooks:** explain durable delivery deduplication ([#1060](https://github.com/openai/openai-go/issues/1060)) ([0ac4189](https://github.com/openai/openai-go/commit/0ac4189b011b9095c8ba29448504cb519ba0ee28))


### Refactors

* use generated WebSocket request bindings ([#1076](https://github.com/openai/openai-go/issues/1076)) ([d0e67ec](https://github.com/openai/openai-go/commit/d0e67ec297429c72e79ae3e871fdd02a66b337c3))


### Build System

* **deps:** bump AWS SDK config to v1.33.6 ([#1059](https://github.com/openai/openai-go/issues/1059)) ([de698b0](https://github.com/openai/openai-go/commit/de698b0a5d08cedb27d814d73a0e43cdb2702654))

## [3.78.0](https://github.com/openai/openai-go/compare/v3.77.0...v3.78.0) (2026-10-13)


### Features

* **api:** support updating project API key expiry ([#1051](https://github.com/openai/openai-go/issues/1051)) ([783537a](https://github.com/openai/openai-go/commit/783537ab2c9cb9481483cecdbac05eed5b6a9b12))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2 in / ([#1026](https://github.com/openai/openai-go/issues/1026)) ([8dfc8f1](https://github.com/openai/openai-go/commit/8dfc8f1abe9fdfe3f815f1eac11338790bb5c6d1))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#983](https://github.com/openai/openai-go/issues/983)) ([8e06cf4](https://github.com/openai/openai-go/commit/8e06cf4a7294093952419bc9968a950357edbeab))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore in / ([#1052](https://github.com/openai/openai-go/issues/1052)) ([5f94bd8](https://github.com/openai/openai-go/commit/5f94bd8596b00fc5b6040e45075e0705d4d4a9ec))
* **deps:** bump openai/codex-action from 1.12 to 1.13 ([#1055](https://github.com/openai/openai-go/issues/1055)) ([d62dfab](https://github.com/openai/openai-go/commit/d62dfababf8120c9ed84ebf75a77fcbc724bdfc0))
* **deps:** bump the codeql group across 1 directory with 2 updates ([#984](https://github.com/openai/openai-go/issues/984)) ([432746c](https://github.com/openai/openai-go/commit/432746c956c3aed7b1b54b55bcfd99d8ab446df3))

## [3.77.0](https://github.com/openai/openai-go/compare/v3.76.0...v3.77.0) (2026-10-12)


### Features

* **api:** add organization Decisions usage reporting ([#1050](https://github.com/openai/openai-go/issues/1050)) ([d4ada1a](https://github.com/openai/openai-go/commit/d4ada1a1a3df6d89e8d99b82282266cd8d293bc7))
* **api:** add shida to named Live voices ([#1048](https://github.com/openai/openai-go/issues/1048)) ([2922f3e](https://github.com/openai/openai-go/commit/2922f3e8a846d561d85e4aabb90f017c2de10851))
* **api:** share OCI external-storage response types ([#1049](https://github.com/openai/openai-go/issues/1049)) ([a60d6c9](https://github.com/openai/openai-go/commit/a60d6c927c43bd09879b262b0903eb0d4c1ddd4f))


### Chores

* **api:** retain existing vault update support ([#1046](https://github.com/openai/openai-go/issues/1046)) ([995b15b](https://github.com/openai/openai-go/commit/995b15be7b35005587c61f6d9f60c215cc5105ef))

## [3.76.0](https://github.com/openai/openai-go/compare/v3.75.0...v3.76.0) (2026-10-09)


### Features

* **api:** add agent environment webhook events and vault updates ([#1045](https://github.com/openai/openai-go/issues/1045)) ([5e8959e](https://github.com/openai/openai-go/commit/5e8959e5e956c9a0f40a6bd805cff23db6b0c4af))


### Build System

* **deps:** bump actions/cache from 5.1.0 to 6.1.0 ([#1027](https://github.com/openai/openai-go/issues/1027)) ([59deac5](https://github.com/openai/openai-go/commit/59deac56fbf39695a29367e73f302646fdd2aa80))

## [3.75.0](https://github.com/openai/openai-go/compare/v3.74.0...v3.75.0) (2026-10-09)


### Features

* **go:** require Go 1.26 and update HTTP/2 dependencies ([#1042](https://github.com/openai/openai-go/issues/1042)) ([9e036c6](https://github.com/openai/openai-go/commit/9e036c682db4acaca9ba6efb81b8e25128c19249))

## [3.74.0](https://github.com/openai/openai-go/compare/v3.73.0...v3.74.0) (2026-10-08)


### Features

* **agents:** handle local tools during session creation streams ([#1030](https://github.com/openai/openai-go/issues/1030)) ([7e4e1b1](https://github.com/openai/openai-go/commit/7e4e1b19121941c2ea7298ce64011caf2ec11e2b))


### Bug Fixes

* **api:** correct custom voice creation parameters ([#1040](https://github.com/openai/openai-go/issues/1040)) ([6dbe457](https://github.com/openai/openai-go/commit/6dbe4579c1555e109cb00f83ea6e06cc192be990))

## [3.73.0](https://github.com/openai/openai-go/compare/v3.72.0...v3.73.0) (2026-10-06)


### Features

* **api:** add standalone Decisions support ([#1036](https://github.com/openai/openai-go/issues/1036)) ([e57ff4a](https://github.com/openai/openai-go/commit/e57ff4aeb3a7260205ec4adba1812ba66d075f15))

## [3.72.0](https://github.com/openai/openai-go/compare/v3.71.2...v3.72.0) (2026-10-06)


### Features

* **agents:** observe local tool failures ([#1028](https://github.com/openai/openai-go/issues/1028)) ([25cd67f](https://github.com/openai/openai-go/commit/25cd67f54499e37bd303ee2b8144fe322f2e5374))
* **api:** add agent turn items and usage source grouping ([#1035](https://github.com/openai/openai-go/issues/1035)) ([473e093](https://github.com/openai/openai-go/commit/473e09306cbee3c7268f06dfff99dd1ceeb09b68))

## [3.71.2](https://github.com/openai/openai-go/compare/v3.71.1...v3.71.2) (2026-10-05)


### Bug Fixes

* bound aggregate sparse tool-call growth per chunk ([#1014](https://github.com/openai/openai-go/issues/1014)) ([8b04b3c](https://github.com/openai/openai-go/commit/8b04b3cb2c861370f549df55cf9499ccdb108a4d))
* escape multipart scalar field names consistently ([#1029](https://github.com/openai/openai-go/issues/1029)) ([a3d6415](https://github.com/openai/openai-go/commit/a3d641518728a7e09a0fdb2559035662f7b9476a))

## [3.71.1](https://github.com/openai/openai-go/compare/v3.71.0...v3.71.1) (2026-10-02)


### Bug Fixes

* **client:** close unowned successful response bodies ([#1019](https://github.com/openai/openai-go/issues/1019)) ([122396e](https://github.com/openai/openai-go/commit/122396e1bce50b7b737c5a54fba3cdd37408def6))
* **client:** restore configured HTTP endpoint compatibility ([#1022](https://github.com/openai/openai-go/issues/1022)) ([facbcce](https://github.com/openai/openai-go/commit/facbcce685ae7a3cf26ecba33d61458fb613c0c5))

## [3.71.0](https://github.com/openai/openai-go/compare/v3.70.0...v3.71.0) (2026-10-02)


### Features

* **api:** add custom voices and agent session webhook events ([#1016](https://github.com/openai/openai-go/issues/1016)) ([0d0331b](https://github.com/openai/openai-go/commit/0d0331b0f49318db9a7c93ffac886d256f33d290))
* **api:** use safe API error diagnostics by default ([#1013](https://github.com/openai/openai-go/issues/1013)) ([ef62324](https://github.com/openai/openai-go/commit/ef6232449f21ebe99229c5a3c39564b9af9c71ab))

## [3.70.0](https://github.com/openai/openai-go/compare/v3.69.0...v3.70.0) (2026-10-01)


### Features

* **agents:** Prepare files and download turn artifacts ([#1010](https://github.com/openai/openai-go/issues/1010)) ([f7a562d](https://github.com/openai/openai-go/commit/f7a562d546b88b11f6ece214a21e144bffb5db66))


### Bug Fixes

* **auth:** isolate cloud metadata token requests ([#1006](https://github.com/openai/openai-go/issues/1006)) ([f4cb102](https://github.com/openai/openai-go/commit/f4cb1021b8e3d08a6044ef72a80e9e4fd98c8efc))

## [3.69.0](https://github.com/openai/openai-go/compare/v3.68.0...v3.69.0) (2026-10-01)


### Features

* collect final output from beta Agents streams ([#1002](https://github.com/openai/openai-go/issues/1002)) ([a29869f](https://github.com/openai/openai-go/commit/a29869f5128192c1215cfa7485e817966e84db49))
* **agents:** [1/n] Bind output schemas to typed results ([#1008](https://github.com/openai/openai-go/issues/1008)) ([0c0abaf](https://github.com/openai/openai-go/commit/0c0abaf8954b554ee6ebaf1c219909d49a632e91))
* **api:** add translation and session trace APIs ([#995](https://github.com/openai/openai-go/issues/995)) ([5312099](https://github.com/openai/openai-go/commit/5312099ee06b17e5e9acbf05a8ef577e85ae02b3))
* **api:** require secure credential transport ([#1011](https://github.com/openai/openai-go/issues/1011)) ([8f74dea](https://github.com/openai/openai-go/commit/8f74dea358e0a0c71f6f458ac8b5d9f934a751c5))


### Bug Fixes

* **api:** allow original image detail in Chat Completions ([#1003](https://github.com/openai/openai-go/issues/1003)) ([e4dc9a0](https://github.com/openai/openai-go/commit/e4dc9a04257d526444b4cd6618af0e9c969761c5))
* **azure:** isolate inherited headers when switching providers ([#1001](https://github.com/openai/openai-go/issues/1001)) ([98700dd](https://github.com/openai/openai-go/commit/98700dd34381227befaee04978ace1970a961d95))
* **azure:** validate configured origin before authentication ([#1000](https://github.com/openai/openai-go/issues/1000)) ([656aeb8](https://github.com/openai/openai-go/commit/656aeb853df8cb800cc879af806b5f6f39d22d54))


### Chores

* **api:** correct the eval run cancellation endpoint reference ([#999](https://github.com/openai/openai-go/issues/999)) ([431121b](https://github.com/openai/openai-go/commit/431121bdda379a717f5ce07aeeb582759792868b))
* **api:** retain WebRTC Live session transport types ([#998](https://github.com/openai/openai-go/issues/998)) ([91e28d4](https://github.com/openai/openai-go/commit/91e28d4471dc2e4410620c1841fa1709bf178ac3))

## [3.68.0](https://github.com/openai/openai-go/compare/v3.67.0...v3.68.0) (2026-09-29)


### Features

* **api:** add computer use to beta agents ([#989](https://github.com/openai/openai-go/issues/989)) ([a435999](https://github.com/openai/openai-go/commit/a435999ed592bd694f00120a67d2b1f135f08c31))

## [3.67.0](https://github.com/openai/openai-go/compare/v3.66.0...v3.67.0) (2026-09-29)


### Features

* **api:** add Agents credential and session options ([#980](https://github.com/openai/openai-go/issues/980)) ([a5955cc](https://github.com/openai/openai-go/commit/a5955cce3c581a21aa2f614219e930e47d89ef41))
* **api:** add Cyber access programs to Responses ([#973](https://github.com/openai/openai-go/issues/973)) ([399b02e](https://github.com/openai/openai-go/commit/399b02ea58aa106a36184df72c275e60baf3f15e))
* **api:** add GPT-6.1 Sol model identifier ([#988](https://github.com/openai/openai-go/issues/988)) ([eb3c1db](https://github.com/openai/openai-go/commit/eb3c1db317a9f14170f5e8ab4ad7543a79fb6255))
* **responses:** add opt-in WebSocket text and tool-input snapshots ([#982](https://github.com/openai/openai-go/issues/982)) ([d7fd0c6](https://github.com/openai/openai-go/commit/d7fd0c65cc247957d5b247ad42283fc8e4061868))
* **responses:** preserve provisional WebSocket accumulation details ([#986](https://github.com/openai/openai-go/issues/986)) ([e89227a](https://github.com/openai/openai-go/commit/e89227a85fe39214b16825c19fe59549c4b85928))


### Bug Fixes

* honor Retry-After delays in line with the Python SDK ([#987](https://github.com/openai/openai-go/issues/987)) ([ba6afb0](https://github.com/openai/openai-go/commit/ba6afb0a45d3334b72ebeca8fbec7b5a1ddcc6ca))
* **websocket:** preserve safe close status across receivers and delivery errors ([#985](https://github.com/openai/openai-go/issues/985)) ([7c7af27](https://github.com/openai/openai-go/commit/7c7af27aa8e059af1f9dd09639920faf279ba412))


### Chores

* **api:** clarify approximate web search location defaults ([#971](https://github.com/openai/openai-go/issues/971)) ([a9b3b22](https://github.com/openai/openai-go/commit/a9b3b22db75831952dc376a64b7b65abef26a2fe))
* **api:** clarify documented API error responses ([#979](https://github.com/openai/openai-go/issues/979)) ([fefe204](https://github.com/openai/openai-go/commit/fefe2046c9c96b1d6130c5993c1ddd5f88fa665d))
* **api:** clarify Realtime modality array definitions ([#972](https://github.com/openai/openai-go/issues/972)) ([edc44ef](https://github.com/openai/openai-go/commit/edc44ef10dba95878a0ad4f4d9f2afea13e865ca))
* **api:** correct fine-tuning bounds and Realtime response reference ([#968](https://github.com/openai/openai-go/issues/968)) ([69a8c4c](https://github.com/openai/openai-go/commit/69a8c4cfdab27294514a0a4103ee4032c1c16dd3))
* **api:** document batch error responses ([#976](https://github.com/openai/openai-go/issues/976)) ([1ec6bf1](https://github.com/openai/openai-go/commit/1ec6bf177a521f16ae1595b3430130158ff037b8))
* **api:** document files and uploads error responses ([#975](https://github.com/openai/openai-go/issues/975)) ([f3489bf](https://github.com/openai/openai-go/commit/f3489bf4030cdbfc9356008a139d9476991db798))
* **api:** document fine-tuning and model errors ([#978](https://github.com/openai/openai-go/issues/978)) ([360fee6](https://github.com/openai/openai-go/commit/360fee616dda2b50801f6e2e5021328b82efe608))
* **api:** document Responses not-found errors ([#974](https://github.com/openai/openai-go/issues/974)) ([f7a713e](https://github.com/openai/openai-go/commit/f7a713ea1a73380027858dc0340c134ad5aaf99f))
* **api:** document stored chat completion errors ([#977](https://github.com/openai/openai-go/issues/977)) ([db51851](https://github.com/openai/openai-go/commit/db51851cd7100a134d9f4d9252d71f3887e4200d))


### Documentation

* clarify collaborator-only pull request policy ([#966](https://github.com/openai/openai-go/issues/966)) ([36662ee](https://github.com/openai/openai-go/commit/36662ee6cb4f62d8266d2d1b72ece07c08793edd))

## [3.66.0](https://github.com/openai/openai-go/compare/v3.65.0...v3.66.0) (2026-09-23)


### Features

* **api:** Add GCP external storage support ([#964](https://github.com/openai/openai-go/issues/964)) ([511d3c2](https://github.com/openai/openai-go/commit/511d3c254eb056d7ab542a1a5a3c674794281bd2))
* **api:** add GPT-Rosalind research model ([#962](https://github.com/openai/openai-go/issues/962)) ([7666824](https://github.com/openai/openai-go/commit/7666824c551a7c3ea91e9038c865e5f95d9298c1))


### Chores

* **api:** clarify Chat Completions seed range ([#965](https://github.com/openai/openai-go/issues/965)) ([67bd2a5](https://github.com/openai/openai-go/commit/67bd2a559610426f5b2f92e62de938e11d5e8c0f))

## [3.65.0](https://github.com/openai/openai-go/compare/v3.64.3...v3.65.0) (2026-09-22)


### Features

* **api:** add GPT-6 Sol and Luna model identifiers ([#960](https://github.com/openai/openai-go/issues/960)) ([6ac30dc](https://github.com/openai/openai-go/commit/6ac30dcba3ba94faad3226e32f1b441139128d39))

## [3.64.3](https://github.com/openai/openai-go/compare/v3.64.2...v3.64.3) (2026-09-22)


### Bug Fixes

* **api:** preserve legacy model choices ([#959](https://github.com/openai/openai-go/issues/959)) ([aab38a8](https://github.com/openai/openai-go/commit/aab38a8d8e769672ecb0cb9c7316fa739c102e68))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#870](https://github.com/openai/openai-go/issues/870)) ([d553e47](https://github.com/openai/openai-go/commit/d553e47f81580b41a8b83520dd9887204b70cdef))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azidentity in / ([#903](https://github.com/openai/openai-go/issues/903)) ([f458a3b](https://github.com/openai/openai-go/commit/f458a3b0589734d215119f46735868c12a272409))
* **deps:** bump github.com/ebitengine/oto/v3 in /examples ([#954](https://github.com/openai/openai-go/issues/954)) ([dacfec5](https://github.com/openai/openai-go/commit/dacfec5984e4eb48084bffb87f9e8d2c1dc7a3dc))
* **deps:** bump the codeql group with 2 updates ([#955](https://github.com/openai/openai-go/issues/955)) ([3d95836](https://github.com/openai/openai-go/commit/3d958367b26e53e7af3c0838edf3d5fda541ef51))

## [3.64.2](https://github.com/openai/openai-go/compare/v3.64.1...v3.64.2) (2026-09-21)


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2 in / ([#869](https://github.com/openai/openai-go/issues/869)) ([0c41290](https://github.com/openai/openai-go/commit/0c4129020548bf762bffabce0bfe21b64b81390b))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore in / ([#902](https://github.com/openai/openai-go/issues/902)) ([0e818e6](https://github.com/openai/openai-go/commit/0e818e6c1407ca5cb5b318885dc0379c24b6269b))

## [3.64.1](https://github.com/openai/openai-go/compare/v3.64.0...v3.64.1) (2026-09-21)


### Bug Fixes

* **param:** emit extra fields in sorted key order ([#901](https://github.com/openai/openai-go/issues/901)) ([923e128](https://github.com/openai/openai-go/commit/923e128f47c407f1e15e8aa58692f261eff991b9))


### Documentation

* add streaming tool calling example ([#706](https://github.com/openai/openai-go/issues/706)) ([abd798a](https://github.com/openai/openai-go/commit/abd798a43c7cd375947328c88d17c8c31da50997)), closes [#402](https://github.com/openai/openai-go/issues/402)

## [3.64.0](https://github.com/openai/openai-go/compare/v3.63.1...v3.64.0) (2026-09-20)


### Features

* **api:** add environment-variable vault credentials ([#935](https://github.com/openai/openai-go/issues/935)) ([825408c](https://github.com/openai/openai-go/commit/825408c645f2a22407e9016ec733996fc9676b24))
* **api:** add external storage configuration management ([#939](https://github.com/openai/openai-go/issues/939)) ([72cdb7d](https://github.com/openai/openai-go/commit/72cdb7def6f96db1403bac1880d6a656c37fea6b))
* **api:** add safety case retrieval ([#940](https://github.com/openai/openai-go/issues/940)) ([1fcb8bb](https://github.com/openai/openai-go/commit/1fcb8bbdfa352cc729ddefff4fed4f8bb7ceb19b))
* **api:** add safety warning and deactivation webhook events ([#938](https://github.com/openai/openai-go/issues/938)) ([f7ef9d0](https://github.com/openai/openai-go/commit/f7ef9d030c5db0cd9419352d738834370b9620fe))
* **api:** add session environment reset events ([#942](https://github.com/openai/openai-go/issues/942)) ([bb3efb9](https://github.com/openai/openai-go/commit/bb3efb92a16862ce83207a15d375f114cb457a8e))
* **api:** add SIP media security to incoming call events ([#937](https://github.com/openai/openai-go/issues/937)) ([c5573ed](https://github.com/openai/openai-go/commit/c5573ed7af6a1eb612ecce316a2b5975f250fa22))


### Bug Fixes

* **azure:** preserve gateway paths and endpoint overrides ([#943](https://github.com/openai/openai-go/issues/943)) ([4e94d30](https://github.com/openai/openai-go/commit/4e94d307146957890db2f6cbe9059f51650934f5))


### Chores

* **api:** document response management resources ([#941](https://github.com/openai/openai-go/issues/941)) ([0253af9](https://github.com/openai/openai-go/commit/0253af9d2f129a11df2d4921be519f20f6209b02))


### Build System

* **deps:** bump github.com/ebitengine/oto/v3 in /examples ([#918](https://github.com/openai/openai-go/issues/918)) ([560b830](https://github.com/openai/openai-go/commit/560b8308df783b7795a290e3b6b539a225b140e1))
* **deps:** bump openai/codex-action from 1.11 to 1.12 ([#872](https://github.com/openai/openai-go/issues/872)) ([74e6122](https://github.com/openai/openai-go/commit/74e6122912675bc5e426bd0e11f3c1e5d783ad9c))
* **deps:** bump the codeql group across 1 directory with 2 updates ([#871](https://github.com/openai/openai-go/issues/871)) ([1b8610f](https://github.com/openai/openai-go/commit/1b8610fe1cb1875872cc9478773271c22580e677))

## [3.63.1](https://github.com/openai/openai-go/compare/v3.63.0...v3.63.1) (2026-09-18)


### Chores

* **api:** clarify agent session cancellation and deletion ([#931](https://github.com/openai/openai-go/issues/931)) ([ce4292c](https://github.com/openai/openai-go/commit/ce4292cf0afa8005c63b3852503e80207e98de43))

## [3.63.0](https://github.com/openai/openai-go/compare/v3.62.0...v3.63.0) (2026-09-18)


### Features

* **api:** add webhook endpoint management ([#928](https://github.com/openai/openai-go/issues/928)) ([16ccefe](https://github.com/openai/openai-go/commit/16ccefe23d8b52ce6521b2fe287a516cd7cb201a))


### Chores

* **api:** deprecate MCP connector_id ([#930](https://github.com/openai/openai-go/issues/930)) ([cef21f6](https://github.com/openai/openai-go/commit/cef21f6c95bef90e3b9c6c24763b1d4c74942df7))

## [3.62.0](https://github.com/openai/openai-go/compare/v3.61.0...v3.62.0) (2026-09-17)


### Features

* **api:** add agent session model settings ([#921](https://github.com/openai/openai-go/issues/921)) ([90fd9b1](https://github.com/openai/openai-go/commit/90fd9b1422c94cfed420b38835f2d78b9aab1d4d))
* **api:** add audio-mini model choices ([#924](https://github.com/openai/openai-go/issues/924)) ([6124cd0](https://github.com/openai/openai-go/commit/6124cd09d3f7a5872823689c6908ab9c9ae77574))
* **api:** add compaction progress events ([#919](https://github.com/openai/openai-go/issues/919)) ([13ab937](https://github.com/openai/openai-go/commit/13ab9372e62c3f694b874a1827a60c412de15fce))
* **api:** add managed Responses WebSocket connections ([#927](https://github.com/openai/openai-go/issues/927)) ([b924edd](https://github.com/openai/openai-go/commit/b924eddce40bf401ff33ae29738eb34332c0581d))
* **api:** add prompt-cache prewarming ([#925](https://github.com/openai/openai-go/issues/925)) ([99bbbd0](https://github.com/openai/openai-go/commit/99bbbd0fde7177e535f0788d1d4d30d0791ef5f2))


### Bug Fixes

* **ci:** retry Go documentation indexing after releases ([#909](https://github.com/openai/openai-go/issues/909)) ([ca920ba](https://github.com/openai/openai-go/commit/ca920ba89517ba9441d6a61676e59352d62311bd))


### Chores

* **api:** clarify incoming SIP call ID usage ([#923](https://github.com/openai/openai-go/issues/923)) ([3064e59](https://github.com/openai/openai-go/commit/3064e59784617895e01bdbb9c1e9be7b17812b8c))
* **api:** update image request examples ([#926](https://github.com/openai/openai-go/issues/926)) ([bc0a139](https://github.com/openai/openai-go/commit/bc0a13981816d60236798804ec950d1b16c9165a))


### Documentation

* Preserve literal struct tags in Markdown ([#922](https://github.com/openai/openai-go/issues/922)) ([0b0efb3](https://github.com/openai/openai-go/commit/0b0efb348925dd20fb59569e61eefc6a101da636))

## [3.61.0](https://github.com/openai/openai-go/compare/v3.60.0...v3.61.0) (2026-09-10)


### Features

* **api:** add Agents API ([#915](https://github.com/openai/openai-go/issues/915)) ([1cca8b7](https://github.com/openai/openai-go/commit/1cca8b771e0abe6f1e496fcf418ed94d20f22801))

## [3.60.0](https://github.com/openai/openai-go/compare/v3.59.0...v3.60.0) (2026-09-10)


### Features

* **api:** Add Live API ([59af83b](https://github.com/openai/openai-go/commit/59af83bf037b7a8fc6b75fc259a1cd6367185921))

## [3.59.0](https://github.com/openai/openai-go/compare/v3.58.0...v3.59.0) (2026-09-09)


### Features

* **api:** Add project API key expiration support ([#906](https://github.com/openai/openai-go/issues/906)) ([c126b9c](https://github.com/openai/openai-go/commit/c126b9c3df74822b09d2875793acbd9d0ad17f0e))

## [3.58.0](https://github.com/openai/openai-go/compare/v3.57.0...v3.58.0) (2026-09-08)


### Features

* **api:** add GPT Image 2.5 models and image options ([#904](https://github.com/openai/openai-go/issues/904)) ([92a91b7](https://github.com/openai/openai-go/commit/92a91b78e0d159a4874296cb79be07e4a0c4682d))

## [3.57.0](https://github.com/openai/openai-go/compare/v3.56.0...v3.57.0) (2026-09-05)


### Features

* **api:** add incomplete web search call status constants ([#877](https://github.com/openai/openai-go/issues/877)) ([66688d6](https://github.com/openai/openai-go/commit/66688d6990b364431e7698d9466180bd9db3dc93))
* **api:** Add prompt cache diagnostics ([#888](https://github.com/openai/openai-go/issues/888)) ([6a8a6a2](https://github.com/openai/openai-go/commit/6a8a6a2fb2a99697e66a5ae6382c0c0630e4c8f2))
* **api:** add service-account API key expiration fields ([#895](https://github.com/openai/openai-go/issues/895)) ([65785ca](https://github.com/openai/openai-go/commit/65785ca59ffea26f592920b5aae7bbe302cf30cc))
* **api:** correct function argument completion event fields (openapi-545) ([#889](https://github.com/openai/openai-go/issues/889)) ([b26f72f](https://github.com/openai/openai-go/commit/b26f72f31964ec3533705db479afe58a2a09c765))


### Chores

* **api:** document throttling and model overload responses — SDK-235 ([#896](https://github.com/openai/openai-go/issues/896)) ([52e95a9](https://github.com/openai/openai-go/commit/52e95a974582ebd8d3b23f349e1bcdbbb899c0ac))
* migrate to forked steady ([#882](https://github.com/openai/openai-go/issues/882)) ([a605079](https://github.com/openai/openai-go/commit/a605079515d949150831907a9d62c4823ab29294))


### Documentation

* establish canonical security model ([#875](https://github.com/openai/openai-go/issues/875)) ([30b5e81](https://github.com/openai/openai-go/commit/30b5e813e5768ac8e9ad102c9f1f1f1a009a8e57))

## [3.56.0](https://github.com/openai/openai-go/compare/v3.55.0...v3.56.0) (2026-09-03)


### Features

* **api:** add gpt-6-astra and related features ([#880](https://github.com/openai/openai-go/issues/880)) ([94a240c](https://github.com/openai/openai-go/commit/94a240c1d3f0c70a80436d4a29ec6c1de83b943f))

## [3.55.0](https://github.com/openai/openai-go/compare/v3.54.0...v3.55.0) (2026-09-02)


### Features

* **api:** add compute_units to Responses and Chat Completions usage ([#866](https://github.com/openai/openai-go/issues/866)) ([4d06294](https://github.com/openai/openai-go/commit/4d062949c62507e56514af8c7beb186dc09ac075))
* **api:** update usage APIs and documentation ([#876](https://github.com/openai/openai-go/issues/876)) ([d8a7e6c](https://github.com/openai/openai-go/commit/d8a7e6c70d1bf67e744ea8e4fb617b622372ca0e))


### Bug Fixes

* isolate provider dependencies from root consumers ([#874](https://github.com/openai/openai-go/issues/874)) ([8de3444](https://github.com/openai/openai-go/commit/8de344439ca10236fc958a468bfbd5807737a15f))

## [3.54.0](https://github.com/openai/openai-go/compare/v3.53.0...v3.54.0) (2026-08-27)


### Features

* **api:** make function call output call IDs optional ([#864](https://github.com/openai/openai-go/issues/864)) ([7095c46](https://github.com/openai/openai-go/commit/7095c4615c3033d78c460e7bac646ba8062e0e16))


### Bug Fixes

* **auth:** harden X.509 workload identity contract ([#863](https://github.com/openai/openai-go/issues/863)) ([adefcb3](https://github.com/openai/openai-go/commit/adefcb377ad07600d995d964c80f15d13fefd468))

## [3.53.0](https://github.com/openai/openai-go/compare/v3.52.0...v3.53.0) (2026-08-25)


### Features

* **api:** Add obfuscation field to ChatCompletionChunk ([#813](https://github.com/openai/openai-go/issues/813)) ([4b08348](https://github.com/openai/openai-go/commit/4b08348ed0d61dc0d1f2a7b75f9808e7a51ab9db))
* **api:** add project residency and usage quantity units ([#853](https://github.com/openai/openai-go/issues/853)) ([2fd626c](https://github.com/openai/openai-go/commit/2fd626c905da2fee3d9ce0d1afb30f6d92fe6099))
* **api:** add Realtime call creation and recursive filters ([#860](https://github.com/openai/openai-go/issues/860)) ([c396b57](https://github.com/openai/openai-go/commit/c396b579f36ab8e154b9f08390a70e6fcfe15217))
* **auth:** add caller-attested X.509 transport capability ([#855](https://github.com/openai/openai-go/issues/855)) ([64b2ef2](https://github.com/openai/openai-go/commit/64b2ef2c2b1c0799b382b4f9d9e3bb79cedbcd4a))
* **auth:** complete X.509 token lifecycle and setup guidance ([#858](https://github.com/openai/openai-go/issues/858)) ([3e3a4e0](https://github.com/openai/openai-go/commit/3e3a4e0a73ff392bb8c4c15523b0a22e12f07b0e))
* **auth:** implement pinned X.509 token exchange ([#856](https://github.com/openai/openai-go/issues/856)) ([a84eb49](https://github.com/openai/openai-go/commit/a84eb49d65391ab4618b5c653c73332a591981f5))
* **option:** add attested X.509 workload identity authentication ([#857](https://github.com/openai/openai-go/issues/857)) ([b509c12](https://github.com/openai/openai-go/commit/b509c12cc12a22886f304bf62374c3667020bed2))
* support named data-residency endpoints ([#805](https://github.com/openai/openai-go/issues/805)) ([6e72880](https://github.com/openai/openai-go/commit/6e7288096828717805cfccbea3b15f054326ff8e))


### Bug Fixes

* **apijson:** preserve unknown union array variants ([#768](https://github.com/openai/openai-go/issues/768)) ([0ab7ee6](https://github.com/openai/openai-go/commit/0ab7ee6680fe3887e9eea545706600a8a890549b))
* **apijson:** reject non-object root payloads ([#769](https://github.com/openai/openai-go/issues/769)) ([2959fbd](https://github.com/openai/openai-go/commit/2959fbd636ee8dacbbb65416ec2f18bea55e136e))
* **azure:** isolate provider authentication defaults ([#835](https://github.com/openai/openai-go/issues/835)) ([4e5a07a](https://github.com/openai/openai-go/commit/4e5a07a6a205761650d73593fe75cd79ea7a25ec))
* **azure:** require secure credential transport ([#821](https://github.com/openai/openai-go/issues/821)) ([1dcf764](https://github.com/openai/openai-go/commit/1dcf7643c7661de54b00d189aa421b26db36bc8f))
* **azure:** validate deployment routing bodies ([#826](https://github.com/openai/openai-go/issues/826)) ([54189a0](https://github.com/openai/openai-go/commit/54189a0b76d51f440bfb842547617beea3dec21d))
* bound retry and polling delays ([#828](https://github.com/openai/openai-go/issues/828)) ([6d39b8b](https://github.com/openai/openai-go/commit/6d39b8b554a21202dac16dd5bbdc158ecbb09b06))
* don't drop tool_calls when content is empty but present ([#757](https://github.com/openai/openai-go/issues/757)) ([4a73240](https://github.com/openai/openai-go/commit/4a73240556735716521d97c24df0512d2028d715)), closes [#756](https://github.com/openai/openai-go/issues/756)
* enforce configured request origins ([#823](https://github.com/openai/openai-go/issues/823)) ([a71b2d1](https://github.com/openai/openai-go/commit/a71b2d17ed0c5b5e9f1ba1817f9b86a1ac7f2b5f))
* harden multipart file metadata encoding ([#825](https://github.com/openai/openai-go/issues/825)) ([a4632e5](https://github.com/openai/openai-go/commit/a4632e570c087bc5b12e3412982fc6d1cc36ac69))
* harden workload identity transport and request lifecycles ([#861](https://github.com/openai/openai-go/issues/861)) ([4ce8802](https://github.com/openai/openai-go/commit/4ce8802217a8bdf0ee9959eb292e3004e888fce7))
* harden X.509 refresh races and empty-body replay ([#859](https://github.com/openai/openai-go/issues/859)) ([f95adf1](https://github.com/openai/openai-go/commit/f95adf17f6894eaf8d4e3a630cfba703615a4dd6))
* ignore empty tool call deltas in accumulator ([#688](https://github.com/openai/openai-go/issues/688)) ([c2c8590](https://github.com/openai/openai-go/commit/c2c85905588a6f9cea14964cdf70105f9e5ab691))
* make chat stream accumulation linear ([#819](https://github.com/openai/openai-go/issues/819)) ([0b7382a](https://github.com/openai/openai-go/commit/0b7382a4c1bc2b917b5939eb88005dbd654a472e))
* make debug logging metadata-only ([#815](https://github.com/openai/openai-go/issues/815)) ([2e0743f](https://github.com/openai/openai-go/commit/2e0743fd569b477247379ff51d80028de3dc450f))
* normalize registered stream decoder content types ([#790](https://github.com/openai/openai-go/issues/790)) ([a689437](https://github.com/openai/openai-go/commit/a689437a709ca07555386f273d2e048170f0dcc3))
* preserve request options across pagination ([#820](https://github.com/openai/openai-go/issues/820)) ([ee97c12](https://github.com/openai/openai-go/commit/ee97c12e413e3a1299196e63fee01a85bc7310ac))
* **responses:** decode shell output delta stream events ([#803](https://github.com/openai/openai-go/issues/803)) ([bb12b7a](https://github.com/openai/openai-go/commit/bb12b7a7d292ea6f4e2c8a662a2d0c3e1aeef8e9))
* **sdk:** lock and verify the Steady mock server ([#811](https://github.com/openai/openai-go/issues/811)) ([37c0f0a](https://github.com/openai/openai-go/commit/37c0f0ab07fbe5f5b2775c12ca3500acd0caad8c))
* **ssestream:** finalize stream resources promptly ([#839](https://github.com/openai/openai-go/issues/839)) ([71a7aef](https://github.com/openai/openai-go/commit/71a7aefbe265cbff6088e617fef741e8dfbb1061))
* track stream accumulator events for every choice ([#806](https://github.com/openai/openai-go/issues/806)) ([8fa5f45](https://github.com/openai/openai-go/commit/8fa5f4504641b33280c3a9cefda82e4cbb668c35))
* validate stream accumulator indices ([#822](https://github.com/openai/openai-go/issues/822)) ([02959ba](https://github.com/openai/openai-go/commit/02959ba995fbe8c98dad306541ca3ea9ece14284))
* **webhooks:** honor request-scoped verification options ([#814](https://github.com/openai/openai-go/issues/814)) ([da53088](https://github.com/openai/openai-go/commit/da53088d2320ecf44d8eb75d0ccbdeb5e8c12210))
* **webhooks:** validate prefixed signing secrets ([#824](https://github.com/openai/openai-go/issues/824)) ([c88e19a](https://github.com/openai/openai-go/commit/c88e19a1c266ef8fbc140969c862c1eb635142d8))


### Chores

* **api:** Add file header comments to source files ([#809](https://github.com/openai/openai-go/issues/809)) ([557cc1c](https://github.com/openai/openai-go/commit/557cc1ceed473541eadab147c9dbc468df90caab))
* **api:** Clarify image background transparency docs ([#831](https://github.com/openai/openai-go/issues/831)) ([6dfcd9b](https://github.com/openai/openai-go/commit/6dfcd9b01bc201830df3aff3820a1664ea05e21b))
* **api:** Document allowed image generation model values ([#816](https://github.com/openai/openai-go/issues/816)) ([c70532e](https://github.com/openai/openai-go/commit/c70532ec68987507eaacb5257270ae24aea5608d))
* **api:** update generation metadata ([#842](https://github.com/openai/openai-go/issues/842)) ([ceb67ae](https://github.com/openai/openai-go/commit/ceb67ae80c8bcfe26759ee6fb764d6e265e4304c))
* set a 2,000-line custom-code budget ([#840](https://github.com/openai/openai-go/issues/840)) ([31ce143](https://github.com/openai/openai-go/commit/31ce1430b9848d7c3716b081a72faf2900154186))
* **shared:** restore generated alias placement ([#830](https://github.com/openai/openai-go/issues/830)) ([7d0e09e](https://github.com/openai/openai-go/commit/7d0e09e4bec1d20a888fc9a877ff214e608792cd))


### Documentation

* add Markdown-only Go SDK review skill ([#795](https://github.com/openai/openai-go/issues/795)) ([3e82f23](https://github.com/openai/openai-go/commit/3e82f23220a804fbc5b55bd517cb7cd94c6eb8b5))
* add recurring improvement skill ([#818](https://github.com/openai/openai-go/issues/818)) ([cb08fd8](https://github.com/openai/openai-go/commit/cb08fd888dd45446cf037b1ac2caf7e7f6f765bf))
* clean up changelog release notes ([#696](https://github.com/openai/openai-go/issues/696)) ([5ba3879](https://github.com/openai/openai-go/commit/5ba3879a9277f3d833d143ab9b559a9dbb2f590b))
* improve webhook request handling examples ([#817](https://github.com/openai/openai-go/issues/817)) ([c152406](https://github.com/openai/openai-go/commit/c15240667e236baf12eed21e81922c3b655f8c8e))
* migrate structured outputs example to Responses API ([#804](https://github.com/openai/openai-go/issues/804)) ([dd30934](https://github.com/openai/openai-go/commit/dd309349035acf67d81ce9b2b11309e29a6a99f0)), closes [#482](https://github.com/openai/openai-go/issues/482)
* strengthen Go SDK security contribution guidance ([#797](https://github.com/openai/openai-go/issues/797)) ([b4ca1a7](https://github.com/openai/openai-go/commit/b4ca1a75215e59c13542eed462af9ad0549e58c0))


### Refactors

* **chat:** isolate message conversion ([#836](https://github.com/openai/openai-go/issues/836)) ([3175b15](https://github.com/openai/openai-go/commit/3175b151b474b7a14be16688f2a470252e1e0d27))
* **chat:** reuse generated assistant constructor ([#834](https://github.com/openai/openai-go/issues/834)) ([7a8f196](https://github.com/openai/openai-go/commit/7a8f19666cf536dc9aa7a17b75fb3be32cb41a2d))
* **responses:** isolate output text aggregation ([#838](https://github.com/openai/openai-go/issues/838)) ([d38d045](https://github.com/openai/openai-go/commit/d38d04517a2c47a70cb58c740270fb7e0ce3043d))
* **vector-stores:** isolate batch orchestration ([#833](https://github.com/openai/openai-go/issues/833)) ([a2fa6c1](https://github.com/openai/openai-go/commit/a2fa6c18bfddac98262f0c4db7c2ff073b54c882))
* **vector-stores:** isolate file orchestration ([#832](https://github.com/openai/openai-go/issues/832)) ([803983f](https://github.com/openai/openai-go/commit/803983f0ab5606e50f036d98ebec48bcf959c1f9))
* **webhooks:** isolate verification helpers ([#837](https://github.com/openai/openai-go/issues/837)) ([401eaf3](https://github.com/openai/openai-go/commit/401eaf328ba7a9ad48a0c8a32820b58b54e0a3ef))


### Build System

* **deps:** bump actions/checkout from 6.0.2 to 7.0.1 ([#848](https://github.com/openai/openai-go/issues/848)) ([fbddc21](https://github.com/openai/openai-go/commit/fbddc21d13c33e55222dbc5a34df4996136b6a0e))
* **deps:** bump actions/github-script from 7.1.0 to 9.0.0 ([#849](https://github.com/openai/openai-go/issues/849)) ([9d7c09e](https://github.com/openai/openai-go/commit/9d7c09e7cb761486cfba37bd11e18f17860d9ae6))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#850](https://github.com/openai/openai-go/issues/850)) ([a5fedc0](https://github.com/openai/openai-go/commit/a5fedc01b16f88a082aad74c49326f63d374ad48))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore in / ([#845](https://github.com/openai/openai-go/issues/845)) ([f0079ac](https://github.com/openai/openai-go/commit/f0079ac64a790f49b9c8bcec5cc062e19dc3e6b0))
* **deps:** bump github.com/ebitengine/oto/v3 in /examples ([#851](https://github.com/openai/openai-go/issues/851)) ([65e8a8f](https://github.com/openai/openai-go/commit/65e8a8f024c019b6bf156b65753651458ab9805c))
* **deps:** bump the codeql group with 2 updates ([#847](https://github.com/openai/openai-go/issues/847)) ([29b2a11](https://github.com/openai/openai-go/commit/29b2a1123ade1d9d587501c58911341fd212bb0d))

## [3.52.0](https://github.com/openai/openai-go/compare/v3.51.0...v3.52.0) (2026-08-17)


### Features

* add Bedrock Runtime endpoint support (SDK-290) ([#793](https://github.com/openai/openai-go/issues/793)) ([8e8444e](https://github.com/openai/openai-go/commit/8e8444ecf7918b3370356fa0d8478788e2c8196d))

## [3.51.0](https://github.com/openai/openai-go/compare/v3.50.0...v3.51.0) (2026-08-14)


### Features

* **api:** Add model constants for Daybreak and gpt-5.6-cyber ([df00e97](https://github.com/openai/openai-go/commit/df00e9760b4584dc0986b7383ecb843a9cf67789))
* **api:** add WebSocket stream IDs ([#776](https://github.com/openai/openai-go/issues/776)) ([0b6316e](https://github.com/openai/openai-go/commit/0b6316e74982b8403aac3854405ed90153dfb2e0))
* **api:** add workload identity access token issued event ([#766](https://github.com/openai/openai-go/issues/766)) ([c61af30](https://github.com/openai/openai-go/commit/c61af303735128ab487ec1486cdf4983047bcbc0))
* **api:** deprecate Sora video APIs ([#775](https://github.com/openai/openai-go/issues/775)) ([602c5e4](https://github.com/openai/openai-go/commit/602c5e48c7c51827cd656b4f613f3680bd858a7c))
* **api:** Ultrafast tier, structured MCP and websocket errors, separate websocket events ([#789](https://github.com/openai/openai-go/issues/789)) ([f8b63fd](https://github.com/openai/openai-go/commit/f8b63fd68a81b586a8227e1032d173b039bd888e))


### Bug Fixes

* **api:** Add model constants for Daybreak and gpt-5.6-cyber ([#763](https://github.com/openai/openai-go/issues/763)) ([df00e97](https://github.com/openai/openai-go/commit/df00e9760b4584dc0986b7383ecb843a9cf67789))
* **api:** clarify audio upload metadata requirements ([#764](https://github.com/openai/openai-go/issues/764)) ([e75e3aa](https://github.com/openai/openai-go/commit/e75e3aaf598f6257445984cfedaf3dd40d790a29))
* handle ignored errors in generated and runtime Go code ([#778](https://github.com/openai/openai-go/issues/778)) ([ba5f249](https://github.com/openai/openai-go/commit/ba5f249454f32f1ba16a184c2290e64b32cd1bee))
* recover approved Go correctness analyzers after stacked merges ([#782](https://github.com/openai/openai-go/issues/782)) ([a98cf53](https://github.com/openai/openai-go/commit/a98cf53f7a98a977ab90750f3365c65b276df38d))


### Chores

* **api:** No public API change; update file header comments ([#755](https://github.com/openai/openai-go/issues/755)) ([d0a42cc](https://github.com/openai/openai-go/commit/d0a42cc753ffb56b7f268ecc2b9975ca58203215))
* enforce Go lint suppression hygiene ([#771](https://github.com/openai/openai-go/issues/771)) ([7a3bb22](https://github.com/openai/openai-go/commit/7a3bb22e4b29b489efaecc9e539c44be8fa52d2d))
* enforce gofmt across the repository ([#770](https://github.com/openai/openai-go/issues/770)) ([41b2f1f](https://github.com/openai/openai-go/commit/41b2f1f4d7b30399d143e6cb456b6c94ce7f51e2)), closes [#771](https://github.com/openai/openai-go/issues/771)
* remove Stainless attribution and infrastructure ([#765](https://github.com/openai/openai-go/issues/765)) ([9b3d395](https://github.com/openai/openai-go/commit/9b3d395105c3272d0d703f8e1e3e37776f7b42a5))


### Documentation

* **api:** describe response stream event unions ([#783](https://github.com/openai/openai-go/issues/783)) ([4cc4021](https://github.com/openai/openai-go/commit/4cc4021ca46415326b78377b07f221e11f979b4d))
* define Go code quality policy ([#767](https://github.com/openai/openai-go/issues/767)) ([4119aa3](https://github.com/openai/openai-go/commit/4119aa3b19feb7c20757d78d4fd6ed0c09233a9b))
* define Go ignored-error handling policy ([#777](https://github.com/openai/openai-go/issues/777)) ([1941f81](https://github.com/openai/openai-go/commit/1941f81fa2b3353feec2d39c5dd7fd2b85e58780))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#759](https://github.com/openai/openai-go/issues/759)) ([e8dfbe0](https://github.com/openai/openai-go/commit/e8dfbe097d282f0c0aee74f6aed00a6b4decb7c0))
* **deps:** bump the codeql group with 2 updates ([#760](https://github.com/openai/openai-go/issues/760)) ([9bbfebf](https://github.com/openai/openai-go/commit/9bbfebf71e721d0575ccbd56d0aaeacc4a4cef10))
* **deps:** enforce an eight-day dependency cooldown ([#762](https://github.com/openai/openai-go/issues/762)) ([744e64f](https://github.com/openai/openai-go/commit/744e64ff17ba988371534849e22555255d90bb56))

## [3.50.0](https://github.com/openai/openai-go/compare/v3.49.0...v3.50.0) (2026-08-03)


### Features

* **api:** promote Go SDK changes ([#748](https://github.com/openai/openai-go/issues/748)) ([9e4b4d5](https://github.com/openai/openai-go/commit/9e4b4d5a5ccadc94ea8b8a54148e7a0e52797e94))


### Build System

* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#745](https://github.com/openai/openai-go/issues/745)) ([af89b42](https://github.com/openai/openai-go/commit/af89b4276381d98193419f46429f79d74b490ec9))
* **deps:** bump the codeql group with 2 updates ([#746](https://github.com/openai/openai-go/issues/746)) ([41c8a70](https://github.com/openai/openai-go/commit/41c8a70fef4c2f7067a7eb6bc095c94d1782a2fe))

## 3.49.0 (2026-07-31)

Full Changelog: [v3.48.0...v3.49.0](https://github.com/openai/openai-go/compare/v3.48.0...v3.49.0)

### Features

* **api:** content provenance checks ([5a46c55](https://github.com/openai/openai-go/commit/5a46c55e1714343afcf8b99c69c80fb67801e2a8))


### Documentation

* demonstrate mutual TLS with custom HTTP client ([#741](https://github.com/openai/openai-go/issues/741)) ([e862c49](https://github.com/openai/openai-go/commit/e862c4964615058d518d53a15277c1a2d5945f02))

## 3.48.0 (2026-07-30)

Full Changelog: [v3.47.0...v3.48.0](https://github.com/openai/openai-go/compare/v3.47.0...v3.48.0)

### Features

* **api:** fast tier ([cffac28](https://github.com/openai/openai-go/commit/cffac28fd20783bb48a5e69e102e6f327f2adb83))

## 3.47.0 (2026-07-28)

Full Changelog: [v3.46.0...v3.47.0](https://github.com/openai/openai-go/compare/v3.46.0...v3.47.0)

### Features

* **api:** transcription model updates ([1707706](https://github.com/openai/openai-go/commit/1707706e0ac9d8c91d781e218ee3e6c9ac4fc41d))


### Bug Fixes

* windows platform header normalization ([#674](https://github.com/openai/openai-go/issues/674)) ([706d3a8](https://github.com/openai/openai-go/commit/706d3a8c5c76a211a8cf3db6322eb47ef3713d6f))


### Build System

* **deps:** bump actions/download-artifact from 7.0.0 to 8.0.1 ([#739](https://github.com/openai/openai-go/issues/739)) ([2c2a363](https://github.com/openai/openai-go/commit/2c2a3637f2c50a01a7b2558c41c68913ca693e81))
* **deps:** bump actions/setup-go from 6.4.0 to 7.0.0 ([#737](https://github.com/openai/openai-go/issues/737)) ([1fcc7ce](https://github.com/openai/openai-go/commit/1fcc7cef36599d8a0d8f3858fa6c4fe6d27bf241))
* **deps:** bump actions/setup-node from 6.3.0 to 7.0.0 ([#734](https://github.com/openai/openai-go/issues/734)) ([15562ec](https://github.com/openai/openai-go/commit/15562ec9fc84b9e26b6e3cad42f7284405b5b36e))
* **deps:** bump actions/upload-artifact from 6.0.0 to 7.0.1 ([#738](https://github.com/openai/openai-go/issues/738)) ([16fcc6a](https://github.com/openai/openai-go/commit/16fcc6a835f0791764841f5a6fc3f0d00b6c1e4d))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config in / ([#733](https://github.com/openai/openai-go/issues/733)) ([279abc1](https://github.com/openai/openai-go/commit/279abc1d002c6a87a07470aeae1c3da1e35cfb41))
* **deps:** bump github/codeql-action from 4.37.2 to 4.37.3 ([#736](https://github.com/openai/openai-go/issues/736)) ([6032a46](https://github.com/openai/openai-go/commit/6032a4681950b0bc426e5528b5ca4d2a2590b815))

## 3.46.0 (2026-07-23)

Full Changelog: [v3.45.0...v3.46.0](https://github.com/openai/openai-go/compare/v3.45.0...v3.46.0)

### Features

* **api:** add support for `spend_limit` admin apis ([8de8d9b](https://github.com/openai/openai-go/commit/8de8d9b41f2ad94562b42643a06c85a6c7e3a8f4))


### Bug Fixes

* **api:** safely format project spend limit paths ([ac981e4](https://github.com/openai/openai-go/commit/ac981e4c1feb83e1be1e7e26055819ccc3eda820))

## 3.45.0 (2026-07-22)

Full Changelog: [v3.44.0...v3.45.0](https://github.com/openai/openai-go/compare/v3.44.0...v3.45.0)

### Go version requirement

openai-go v3.45.0 requires Go 1.25 or newer. This release upgrades
`golang.org/x/net` to v0.57.0 to address security findings and aligns the SDK
with supported Go toolchains. v3.44.0 is the final release that builds with Go
1.22–1.24; older SDK releases do not receive guaranteed security backports. No
exported SDK API or `/v3` import path changes are included.

### Features

* **api:** accept `None` for prompt_cache_key/safety_identifier ([711460e](https://github.com/openai/openai-go/commit/711460ea11963cd250be5e420269b25488b02ef9))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([6669f50](https://github.com/openai/openai-go/commit/6669f5011fc02c2160024d26ab6f9240560a778d))

## 3.44.0 (2026-07-17)

Full Changelog: [v3.43.0...v3.44.0](https://github.com/openai/openai-go/compare/v3.43.0...v3.44.0)

### Features

* **api:** /organization/projects/{project_id}/service_accounts/{service_account_id}/api_keys" endpoint ([28d2a6a](https://github.com/openai/openai-go/commit/28d2a6ab978f78d10b29087e70539ed230340274))
* **api:** manual updates ([a531d4a](https://github.com/openai/openai-go/commit/a531d4a994c75177a7ed3edaf0c909db188147ce))
* **api:** manual updates ([8073e1e](https://github.com/openai/openai-go/commit/8073e1e1a20907ae89433008157c238bccd4eca9))


### Bug Fixes

* **api:** format service account API key path ([999e165](https://github.com/openai/openai-go/commit/999e16536e7dc5ea4040d13b94c413cfc9df98ec))
* format service account API key path ([9fb19bb](https://github.com/openai/openai-go/commit/9fb19bbb13c067a12c14153f8ba5e57b233cd927))

## 3.43.0 (2026-07-14)

Full Changelog: [v3.42.0...v3.43.0](https://github.com/openai/openai-go/compare/v3.42.0...v3.43.0)

### Features

* **api:** add owner_project_access to APIKeyListParams ([df2e35d](https://github.com/openai/openai-go/commit/df2e35dc39e43e8da55f1006084d27a1041005fc))


### Bug Fixes

* **example:** set the 'include usage' field to true under stream options to get accurate usage information ([#125](https://github.com/openai/openai-go/issues/125)) ([c38b6c3](https://github.com/openai/openai-go/commit/c38b6c36c911d47b369518b7222363befa9c1e25))
* **ssestream:** skip SSE blocks without data ([#621](https://github.com/openai/openai-go/issues/621)) ([114224d](https://github.com/openai/openai-go/commit/114224dd71cf6695a01de8353352145832662e84))


### Documentation

* fix Azure API version link typo ([#630](https://github.com/openai/openai-go/issues/630)) ([4d7f649](https://github.com/openai/openai-go/commit/4d7f6493d248af66e42bfbb2bfb6c3bd4ca04b9c))
* fix function call comment wording in example ([#639](https://github.com/openai/openai-go/issues/639)) ([050ab8a](https://github.com/openai/openai-go/commit/050ab8af70b562ff4c81a16476bf393534849d92))
* links in README.md ([#308](https://github.com/openai/openai-go/issues/308)) ([35501ce](https://github.com/openai/openai-go/commit/35501ce5ec0449128bd84d57b24841ef541c3122))

## 3.42.0 (2026-07-09)

Full Changelog: [v3.41.1...v3.42.0](https://github.com/openai/openai-go/compare/v3.41.1...v3.42.0)

### Features

* **api:** gpt-5.6-sol updates ([8c062a6](https://github.com/openai/openai-go/commit/8c062a6e8fa8ae91daf96f97e301447d04ecd371))


### Bug Fixes

* **api:** restore programmatic response types ([2384620](https://github.com/openai/openai-go/commit/2384620bab9bede6a6b57cc2689bf86084d1e8f3))
* **api:** restore response union metadata ([7b2e975](https://github.com/openai/openai-go/commit/7b2e9755e6532a33d14085411a9f57d7709ada59))

## 3.41.1 (2026-07-06)

Full Changelog: [v3.41.0...v3.41.1](https://github.com/openai/openai-go/compare/v3.41.0...v3.41.1)

### Documentation

* fix Azure API versioning link ([#649](https://github.com/openai/openai-go/issues/649)) ([a8bd01a](https://github.com/openai/openai-go/commit/a8bd01aa80ba28bb3b5944cdac24a1aadc18fdbe))

## 3.41.0 (2026-06-17)

Full Changelog: [v3.40.0...v3.41.0](https://github.com/openai/openai-go/compare/v3.40.0...v3.41.0)

### Features

* **api:** update OpenAPI spec or Stainless config ([868891f](https://github.com/openai/openai-go/commit/868891f7fd02f5f92fa86a8b7a0fcd7a8c950bb1))

## 3.40.0 (2026-06-16)

Full Changelog: [v3.39.0...v3.40.0](https://github.com/openai/openai-go/compare/v3.39.0...v3.40.0)

### Features

* **api:** admin spend_alerts ([26992e5](https://github.com/openai/openai-go/commit/26992e5e1d4553d51cc63dddb0c0817a6940448c))
* **api:** manual updates ([28f7e09](https://github.com/openai/openai-go/commit/28f7e092c03b7458c69c0dd467fbcfcfb7a31864))
* **api:** update OpenAPI spec or Stainless config ([57c307e](https://github.com/openai/openai-go/commit/57c307e3893744bfc186d23cbb5c0d1f2e9d798a))

## 3.39.0 (2026-06-03)

Full Changelog: [v3.38.0...v3.39.0](https://github.com/openai/openai-go/compare/v3.38.0...v3.39.0)

### Features

* **api:** responses.moderation and chat_completions.moderation ([7a2dac0](https://github.com/openai/openai-go/commit/7a2dac0ddf6b92dfcaa45b190dbe7f51368e199c))

## 3.38.0 (2026-06-01)

Full Changelog: [v3.37.0...v3.38.0](https://github.com/openai/openai-go/compare/v3.37.0...v3.38.0)

### Features

* **api:** manual updates ([d7dac81](https://github.com/openai/openai-go/commit/d7dac8192c292d882cb765d3379e10427930979e))
* **api:** workload identity in audit logs, additional_tools item in responses, fix ActionSearch.query to be optional. ([4c3981c](https://github.com/openai/openai-go/commit/4c3981cfabc98ec1d67c2baf7c6a891ef6640f96))

## 3.37.0 (2026-05-21)

Full Changelog: [v3.36.0...v3.37.0](https://github.com/openai/openai-go/compare/v3.36.0...v3.37.0)

### Features

* **api:** api update ([7f7416e](https://github.com/openai/openai-go/commit/7f7416ea4f6953a2861189dee6391515c3b995a9))
* **api:** manual updates ([d646562](https://github.com/openai/openai-go/commit/d6465620413df87d971e7e37ae74bef4c70076b1))
* **api:** update OpenAPI spec or Stainless config ([b34b78a](https://github.com/openai/openai-go/commit/b34b78a83433003a6168fffd175cc963ad719495))
* **client:** optimize json encoder for internal types ([93adc6e](https://github.com/openai/openai-go/commit/93adc6e6247e8ce830152c3df0980a3154aa098a))


### Bug Fixes

* **go:** format generated admin paths ([1dd8f5e](https://github.com/openai/openai-go/commit/1dd8f5ec0adeeefef6a56068b5532ba5e3b3290e))
* **go:** format generated project permission paths ([b751c37](https://github.com/openai/openai-go/commit/b751c37ce2d6348545d75451dfc253dd7dda0f4f))


### Chores

* **api:** docs updates ([08bc80e](https://github.com/openai/openai-go/commit/08bc80ea58a19ba0725942c1f3afbcfb043851a0))

## 3.36.0 (2026-05-13)

Full Changelog: [v3.35.0...v3.36.0](https://github.com/openai/openai-go/compare/v3.35.0...v3.36.0)

### Features

* **api:** add service_tier parameter to response compact method ([bacd2c0](https://github.com/openai/openai-go/commit/bacd2c0bcf980e8d424d67446fb4d9c4ea897d24))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([95a0250](https://github.com/openai/openai-go/commit/95a0250a9c770674f8deacb3a3fc1175e6808967))

## 3.35.0 (2026-05-07)

Full Changelog: [v3.34.0...v3.35.0](https://github.com/openai/openai-go/compare/v3.34.0...v3.35.0)

### Features

* **api:** add quantity field to admin organization usage costs results ([899b6de](https://github.com/openai/openai-go/commit/899b6dec70bd180a98497150b892285261882625))
* **api:** launch realtime translate + update image 2 ([1fbf3a6](https://github.com/openai/openai-go/commit/1fbf3a68e418f84993db1c291255c467e47dbe37))
* **api:** manual updates ([cd9047f](https://github.com/openai/openai-go/commit/cd9047f7416cedba79c7479d96acce3f59ac2c86))
* **api:** realtime 2 ([5b51410](https://github.com/openai/openai-go/commit/5b514101d40d0b9f36194bab0c7e49a7f6098c03))


### Bug Fixes

* **api:** fix imagegen `size` enum regression ([995778e](https://github.com/openai/openai-go/commit/995778eac4b36433a7d116f9a09999f34e78b91f))
* **types:** add format tags for URI and timestamp fields across models ([a6c2198](https://github.com/openai/openai-go/commit/a6c219806da98fa140b837a1063d3ee7f5f51e8d))


### Chores

* **internal:** regenerate SDK with no functional changes ([71c80ef](https://github.com/openai/openai-go/commit/71c80ef9e4407d6714f9d0013bc9579dfab1a223))
* redact api-key headers in debug logs ([ff51a02](https://github.com/openai/openai-go/commit/ff51a02d264f06535bac6000865b8ad27e4e8a72))


### Documentation

* **api:** document web_search_call.results output data option ([6c2d8ef](https://github.com/openai/openai-go/commit/6c2d8eff506aae6b4fea17fdca94748bd4b2cd3e))

## 3.34.0 (2026-05-01)

Full Changelog: [v3.33.0...v3.34.0](https://github.com/openai/openai-go/compare/v3.33.0...v3.34.0)

### Features

* **api:** add group_type, external_key_id, user fields to admin organization models ([460f400](https://github.com/openai/openai-go/commit/460f400cc195d603631a13d6ce867d7bf9ca7fb3))
* **api:** add support for Admin API Keys per endpoint ([51a0561](https://github.com/openai/openai-go/commit/51a0561845cb7f567e28074cddbe8bf1936f553a))
* **api:** admin API updates ([a0ad21e](https://github.com/openai/openai-go/commit/a0ad21e5584562bc7c9c951a6872479bd1aa7773))
* **api:** manual updates ([b60b3bc](https://github.com/openai/openai-go/commit/b60b3bcbc0bb9f11cd74d1b1cfba116ab1893465))
* **api:** manual updates ([f4e0c1a](https://github.com/openai/openai-go/commit/f4e0c1a9f98d838d494b71b4d32e6f7fc5ffab2d))


### Bug Fixes

* **auth:** prefer admin keys for admin requests ([d128349](https://github.com/openai/openai-go/commit/d1283491698c89bf53acc945db02c5094741021d))
* **types:** add format annotations to ChatKit timestamp and URL fields ([0b7d7d0](https://github.com/openai/openai-go/commit/0b7d7d036b4588877bb3f2fc1d46a56f23150468))
* **types:** add format annotations to timestamp and URL fields across resources ([0ff11a7](https://github.com/openai/openai-go/commit/0ff11a7f0c9eff426e1e408b0b70bc101e01fca8))
* **types:** change timestamp fields to float64 in Response ([d714e3c](https://github.com/openai/openai-go/commit/d714e3c84592cd2630b45e8f634ede88b19a4bb5))

## 3.33.0 (2026-04-28)

Full Changelog: [v3.32.0...v3.33.0](https://github.com/openai/openai-go/compare/v3.32.0...v3.33.0)

### Features

* **go:** add default http client with timeout ([25dd39a](https://github.com/openai/openai-go/commit/25dd39aec0ca97f51be1fd32accd5b10ff441365))
* support setting headers via env ([b4eaa78](https://github.com/openai/openai-go/commit/b4eaa78969c6c908ab81ec4e6c15fa9803e7de17))


### Bug Fixes

* **types:** change PromptCacheRetention enum in-memory to in_memory ([15e7432](https://github.com/openai/openai-go/commit/15e7432bd0a3fd4891be46f5d124ebc44301b611))


### Chores

* **internal:** more robust bootstrap script ([eb0cbcf](https://github.com/openai/openai-go/commit/eb0cbcf152867ad154c827dcf2c3c91adb773af9))
* **tests:** bump steady to v0.22.1 ([ef28f59](https://github.com/openai/openai-go/commit/ef28f59c84a30ffd0d2342bc8d09bea5803c89a6))


### Documentation

* **api:** add rate limit and vector store guidance to file upload ([6c8c7fa](https://github.com/openai/openai-go/commit/6c8c7faa70bd73a673744107c3487ec2a7362dca))
* **api:** update rate limit documentation in file upload method ([54fde2c](https://github.com/openai/openai-go/commit/54fde2c59e0f3b05741a93ec38cbe96495977848))

## 3.32.0 (2026-04-16)

Full Changelog: [v3.31.0...v3.32.0](https://github.com/openai/openai-go/compare/v3.31.0...v3.32.0)

### Features

* **api:** Add detail to InputFileContent ([b8e782f](https://github.com/openai/openai-go/commit/b8e782f8cf858ca4967553d221b7846471bc9ac7))
* **api:** add OAuthErrorCode type ([d54fff1](https://github.com/openai/openai-go/commit/d54fff1c958456d0441133015c5a34be30bfcec0))
* **api:** add prompt_cache_retention parameter to response compact ([e2da10d](https://github.com/openai/openai-go/commit/e2da10ddc8a28d1ea2bd47c907ba9149af700b9d))


### Bug Fixes

* fix for union type names ([0bc8ad5](https://github.com/openai/openai-go/commit/0bc8ad5e3372b432deee5286f392929ffc262c90))


### Documentation

* improve examples ([c3c36ad](https://github.com/openai/openai-go/commit/c3c36addfcb65a7b76f9d7d8ddabcf4c0d60511e))

## 3.31.0 (2026-04-08)

Full Changelog: [v3.30.0...v3.31.0](https://github.com/openai/openai-go/compare/v3.30.0...v3.31.0)

### Features

* **api:** add phase field to conversation messages ([563d747](https://github.com/openai/openai-go/commit/563d747fff0370d16e5cffff5a11e8e02e17bb8b))
* **api:** add web_search_call.results to ResponseIncludable ([6ef5b20](https://github.com/openai/openai-go/commit/6ef5b20a234ebdc85bd580539989a3933f06b5df))
* **client:** add support for short-lived tokens ([#799](https://github.com/openai/openai-go/issues/799)) ([038871e](https://github.com/openai/openai-go/commit/038871ef135200279e45bd8920b0d142c58e51c0))
* **internal:** support comma format in multipart form encoding ([905b473](https://github.com/openai/openai-go/commit/905b473d7bfb14ffd1db7c7b48efc1fdb84d1750))


### Bug Fixes

* fix issue with unmarshaling in some cases ([a017bc6](https://github.com/openai/openai-go/commit/a017bc6b810fcb01558736cd742f180dce342e49))
* prevent duplicate ? in query params ([cbb2c75](https://github.com/openai/openai-go/commit/cbb2c754223558d6fd19f34642a0aa89adba42e7))
* **types:** remove web_search_call.results from ResponseIncludable ([180597f](https://github.com/openai/openai-go/commit/180597fddba09d631a2fdc786116b3ad4f2e5418))


### Chores

* **ci:** support opting out of skipping builds on metadata-only commits ([12e3a5a](https://github.com/openai/openai-go/commit/12e3a5afdbacd2fad57640ba5486226898d6df71))
* remove unnecessary error check for url parsing ([cfe9c41](https://github.com/openai/openai-go/commit/cfe9c411d11b6f097d6e0563767bf231abb9975a))
* **tests:** bump steady to v0.20.1 ([8e4ef11](https://github.com/openai/openai-go/commit/8e4ef117bdec78698d72a00b0a14d12cf0482561))
* **tests:** bump steady to v0.20.2 ([ad31f81](https://github.com/openai/openai-go/commit/ad31f81e22e4f2cc931e11625755f92978a18be9))
* update docs for api:"required" ([2d16ebc](https://github.com/openai/openai-go/commit/2d16ebc57c3eca70c5bcb421ee8592549722e7f4))


### Documentation

* **api:** add multi-file ingestion guidance to vectorstorefile/filebatch params ([dbba33f](https://github.com/openai/openai-go/commit/dbba33f751ffa7e7a36678c4305a3e7630a4494f))

## 3.30.0 (2026-03-25)

Full Changelog: [v3.29.0...v3.30.0](https://github.com/openai/openai-go/compare/v3.29.0...v3.30.0)

### Features

* **api:** add keys field to computer action types ([7abb3c4](https://github.com/openai/openai-go/commit/7abb3c4b4d1fb3d2757dd70c5a201de4190f298a))


### Bug Fixes

* **api:** align SDK response types with expanded item schemas ([324c584](https://github.com/openai/openai-go/commit/324c584ec31315ec18c169918e524741e74d395a))
* **types:** generate shared enum types that are not referenced by other schemas ([e2f2920](https://github.com/openai/openai-go/commit/e2f2920f510348ea8b7e26e6b2460f802d34998c))
* **types:** make Type required, correct enum in ResponseInputMessageItem ([8c2c7a5](https://github.com/openai/openai-go/commit/8c2c7a59329e95da117ffdde7b36f43e1fbdbacb))


### Chores

* **ci:** skip lint on metadata-only changes ([40cf884](https://github.com/openai/openai-go/commit/40cf884295e1631dc637f6e3e1316e8665e5e694))
* **client:** fix multipart serialisation of Default() fields ([06c04ae](https://github.com/openai/openai-go/commit/06c04aeca47e7348de94573eefbfaf2e110c4573))
* **internal:** support default value struct tag ([f1afb2a](https://github.com/openai/openai-go/commit/f1afb2ab20307c50da7ec421ac5cd3e5a9c33fe3))
* **internal:** update gitignore ([bde0a0d](https://github.com/openai/openai-go/commit/bde0a0d3e4a8b63e2ce28fae207f9546abac0722))
* **tests:** bump steady to v0.19.4 ([a0561c3](https://github.com/openai/openai-go/commit/a0561c3014b5d5fbeee9d7de58dad3f9be9e2d9f))
* **tests:** bump steady to v0.19.5 ([56c5c36](https://github.com/openai/openai-go/commit/56c5c3631cb1dec68b8cb68c1e03d62e69fe3a70))
* **tests:** bump steady to v0.19.6 ([44ebe37](https://github.com/openai/openai-go/commit/44ebe3744e70460f2cacd94ccf21957e30d697a1))
* **tests:** bump steady to v0.19.7 ([1b04072](https://github.com/openai/openai-go/commit/1b04072ef94542b2a0007e4088ef09d4f5387dcf))


### Refactors

* **tests:** switch from prism to steady ([2185358](https://github.com/openai/openai-go/commit/21853589203e202637f9ebc7f7be5d4c73f2a471))

## 3.29.0 (2026-03-17)

Full Changelog: [v3.28.0...v3.29.0](https://github.com/openai/openai-go/compare/v3.28.0...v3.29.0)

### Features

* **api:** 5.4 nano and mini model slugs ([c4ebb48](https://github.com/openai/openai-go/commit/c4ebb48b3314d41ae1ca8006ccf7d5b9facad61e))
* **api:** add in and nin values to comparison filter type ([d060d44](https://github.com/openai/openai-go/commit/d060d4473d6ca87e0427eea709f87d5edd0e7c78))


### Chores

* **internal:** tweak CI branches ([6379626](https://github.com/openai/openai-go/commit/63796269b563770b6cbb24144edade0e57051e50))

## 3.28.0 (2026-03-14)

Full Changelog: [v3.27.0...v3.28.0](https://github.com/openai/openai-go/compare/v3.27.0...v3.28.0)

### Features

* **api:** add /v1/videos endpoint option to batch ([7b2d67e](https://github.com/openai/openai-go/commit/7b2d67e3d65737572d89536d16ed81a3ce39688f))
* **api:** add defer_loading field to function tools ([6d4b683](https://github.com/openai/openai-go/commit/6d4b6833e5b0b29a9b1d0c99062a231290e8b93f))
* **api:** custom voices ([d00b782](https://github.com/openai/openai-go/commit/d00b782c32db4c953b8e39edc5a77504693c70f3))

### ⚠ BREAKING CHANGES

* **api:** The `voice` parameter type has changed from a `string` to a `string | {id: string}`. This is a breaking change for Go.

## 3.27.0 (2026-03-13)

Full Changelog: [v3.26.0...v3.27.0](https://github.com/openai/openai-go/compare/v3.26.0...v3.27.0)

### Features

* **api:** add video character/edit/extend, remove Azure/webhook/polling/accumulator ([20da043](https://github.com/openai/openai-go/commit/20da043643286aa444450f4bf4ab6f68c5401455))
* **api:** add video edits/extensions/character, remove Azure/webhook/polling helpers ([fa9413f](https://github.com/openai/openai-go/commit/fa9413f9b7c00ec36b124c4b3714daf2b2cd978d))
* **api:** api update ([c88c6c9](https://github.com/openai/openai-go/commit/c88c6c9732f7b7a8cd739b8006a56d564ab59183))
* **api:** sora api improvements: character api, video extensions/edits, higher resolution exports. ([93f6779](https://github.com/openai/openai-go/commit/93f6779c0c2a1beb7f68b570c61aae8fda52fd1f))


### Chores

* **internal:** codegen related update ([d531232](https://github.com/openai/openai-go/commit/d5312325255bcac5934636d320653c338bb9622e))
* **internal:** codegen related update ([1748c11](https://github.com/openai/openai-go/commit/1748c114b2d642b38fdacfef7823cbd4130c29c5))
* **internal:** codegen related update ([531ece1](https://github.com/openai/openai-go/commit/531ece1703028189ba6081a168f3a979481dcf0c))
* **internal:** codegen related update ([ce9f435](https://github.com/openai/openai-go/commit/ce9f4357c22b533fff0d3385058dbadc033928e8))

## 3.26.0 (2026-03-05)

Full Changelog: [v3.25.0...v3.26.0](https://github.com/openai/openai-go/compare/v3.25.0...v3.26.0)

### Features

* **api:** The GA computer tool now uses the ComputerTool type. The `computer_use_preview` tool has moved to ComputerUsePreviewTool ([347418b](https://github.com/openai/openai-go/commit/347418be8d4fa33881d9ac30f6c7132f2f545f2b))

## 3.25.0 (2026-03-05)

Full Changelog: [v3.24.0...v3.25.0](https://github.com/openai/openai-go/compare/v3.24.0...v3.25.0)

### Features

* **api:** gpt-5.4, tool search tool, and new computer tool ([101826d](https://github.com/openai/openai-go/commit/101826dd757a0213aecb4eaa6332866657b9aa83))
* **api:** remove Phase from input/output messages, PromptCacheKey from responses ([961b8ca](https://github.com/openai/openai-go/commit/961b8ca27923beca8aa08d4a8e3382c2da9d61db))


### Bug Fixes

* **api:** internal schema fixes ([fe5f7cd](https://github.com/openai/openai-go/commit/fe5f7cdb34d11dd18caa503716cae1512b245053))
* **api:** manual updates ([70b02c8](https://github.com/openai/openai-go/commit/70b02c8f63c98a17813dc6cb7f7707fb2bba81c5))
* **api:** readd phase ([548aff8](https://github.com/openai/openai-go/commit/548aff8ad8b96518f5549ec3bc98da71e9b7f540))


### Chores

* **internal:** codegen related update ([ab733b9](https://github.com/openai/openai-go/commit/ab733b91db39e99e292696530340333c065e04b9))
* **internal:** codegen related update ([23d1831](https://github.com/openai/openai-go/commit/23d1831cb5ca6f61ca8575737cec17e2f347818b))
* **internal:** reduce warnings ([2963312](https://github.com/openai/openai-go/commit/2963312c075fa9a30abad32b1e90813229b22129))

## 3.24.0 (2026-02-24)

Full Changelog: [v3.23.0...v3.24.0](https://github.com/openai/openai-go/compare/v3.23.0...v3.24.0)

### Features

* **api:** add phase ([72366d8](https://github.com/openai/openai-go/commit/72366d895c78b5188a590ee7f9b572b567447b32))


### Bug Fixes

* **api:** fix phase enum ([5712ebf](https://github.com/openai/openai-go/commit/5712ebf1f30e63d148a72c451f1df48620b14a2d))
* **api:** phase docs ([b67dd66](https://github.com/openai/openai-go/commit/b67dd6680110c013c1660c37dde5467e2cd50030))


### Chores

* **internal:** move custom custom `json` tags to `api` ([0735303](https://github.com/openai/openai-go/commit/0735303849ece03c57adbb0f899d7f3a0b60bc50))
* **internal:** refactor sse event parsing ([45dc6bb](https://github.com/openai/openai-go/commit/45dc6bb18120330de4470739a07b13f08d7f7666))

## 3.23.0 (2026-02-24)

Full Changelog: [v3.22.1...v3.23.0](https://github.com/openai/openai-go/compare/v3.22.1...v3.23.0)

### Features

* **api:** add gpt-realtime-1.5 and gpt-audio-1.5 models to realtime session ([9076e2f](https://github.com/openai/openai-go/commit/9076e2f2fab882d5a8ba9992096e5997902c5589))

## 3.22.1 (2026-02-23)

Full Changelog: [v3.22.0...v3.22.1](https://github.com/openai/openai-go/compare/v3.22.0...v3.22.1)

### Bug Fixes

* allow canceling a request while it is waiting to retry ([54672cf](https://github.com/openai/openai-go/commit/54672cf6b2c21a0e2ac0d2a7d7bed8680eee3e44))


### Chores

* update mock server docs ([3ac84dd](https://github.com/openai/openai-go/commit/3ac84dd90e21d9374c0141d86c07d21e0914c6b0))


### Documentation

* **api:** add batch size limit to vector store file batch parameters ([f751c40](https://github.com/openai/openai-go/commit/f751c40c522d6fba5c4eb244fd25f28c2317ca33))
* **api:** clarify safety_identifier max length in chat completions and responses ([8257f9b](https://github.com/openai/openai-go/commit/8257f9b0e4d63038f2b088a42399e3a80e9c9bb6))
* **api:** enhance method docstrings across audio/chat/completion/skill/upload/video APIs ([38b8f63](https://github.com/openai/openai-go/commit/38b8f63a16f9a50bb176561f7842baf976e88316))

## 3.22.0 (2026-02-13)

Full Changelog: [v3.21.0...v3.22.0](https://github.com/openai/openai-go/compare/v3.21.0...v3.22.0)

### Features

* **api:** container network_policy and skills ([8e5ea23](https://github.com/openai/openai-go/commit/8e5ea2344580eefa186040cae3583dacf459e0b9))


### Bug Fixes

* **encoder:** correctly serialize NullStruct ([a6cb49e](https://github.com/openai/openai-go/commit/a6cb49ef3743b1c0b58d24f8dbc5e16e1a5f5852))


### Documentation

* update comment ([bc316d7](https://github.com/openai/openai-go/commit/bc316d7b10fa928289e0560123b0de16099edfb7))

## 3.21.0 (2026-02-10)

Full Changelog: [v3.20.0...v3.21.0](https://github.com/openai/openai-go/compare/v3.20.0...v3.21.0)

### Features

* **api:** support for images in batch api ([e23aeb1](https://github.com/openai/openai-go/commit/e23aeb1b13bfd089cc73d3097c9635b687446f82))

## 3.20.0 (2026-02-10)

Full Changelog: [v3.19.0...v3.20.0](https://github.com/openai/openai-go/compare/v3.19.0...v3.20.0)

### Features

* **api:** skills and hosted shell ([9e191de](https://github.com/openai/openai-go/commit/9e191de75f67a6a693c8b25ac9ab1b9288673993))

## 3.19.0 (2026-02-09)

Full Changelog: [v3.18.0...v3.19.0](https://github.com/openai/openai-go/compare/v3.18.0...v3.19.0)

### Features

* **api:** responses context_management ([199f230](https://github.com/openai/openai-go/commit/199f23025ab098f2ac0ac9a99dee37235613c287))

## 3.18.0 (2026-02-05)

Full Changelog: [v3.17.0...v3.18.0](https://github.com/openai/openai-go/compare/v3.17.0...v3.18.0)

### Features

* **api:** add shell_call_output status field ([67a75d7](https://github.com/openai/openai-go/commit/67a75d755e815f6d6fdf4ac48314472a94c8613f))
* **api:** image generation actions for responses; ResponseFunctionCallArgumentsDoneEvent.name ([2c57016](https://github.com/openai/openai-go/commit/2c57016b7c7f45072c59f193e567a55ecbda21fd))


### Bug Fixes

* **client:** undo change to web search Find action ([e340256](https://github.com/openai/openai-go/commit/e340256509214ee386de32b993f5ec4ebba43d38))
* **client:** update type for `find_in_page` action ([4b5d499](https://github.com/openai/openai-go/commit/4b5d4993e82ada68276bb5560bb2cd8b457aa3da))


### Chores

* **client:** improve example values ([c86a65c](https://github.com/openai/openai-go/commit/c86a65cefd55eb18568f4b7d2660c82dc90af4ad))


### Documentation

* split `api.md` by standalone resources ([aeed37b](https://github.com/openai/openai-go/commit/aeed37b814d37ad3d59111b7665d48bf220cbf9e))

## 3.17.0 (2026-01-27)

Full Changelog: [v3.16.0...v3.17.0](https://github.com/openai/openai-go/compare/v3.16.0...v3.17.0)

### Features

* **api:** api update ([a456c60](https://github.com/openai/openai-go/commit/a456c60498b33b7da048cc64bdff76c49a904117))
* **api:** api updates ([21fd4a9](https://github.com/openai/openai-go/commit/21fd4a9534d5ef531c6a9bc497b90c14b68ebda3))
* **client:** add a convenient param.SetJSON helper ([1b35ece](https://github.com/openai/openai-go/commit/1b35ece947934982609557e6acacfd3526289de1))
* **client:** add a StreamError type to access raw events from sse streams ([fd14b30](https://github.com/openai/openai-go/commit/fd14b30e3cc2d14438a100be12627692e8ea045a))


### Bug Fixes

* **api:** mark assistants as deprecated ([9a8c9af](https://github.com/openai/openai-go/commit/9a8c9af8cf988069e543487c09a0897806408d67))
* **client:** retain streaming when user sets request body ([3a7a22e](https://github.com/openai/openai-go/commit/3a7a22ec90c5ff44203321bbff94f9541a80601f))
* **docs:** add missing pointer prefix to api.md return types ([dd641d9](https://github.com/openai/openai-go/commit/dd641d924ead979b4369b952f99387880879938d))


### Chores

* **internal:** codegen related update ([74d3989](https://github.com/openai/openai-go/commit/74d3989139a94407020f7bf43c8351c4dffe412c))
* **internal:** update `actions/checkout` version ([2db54a5](https://github.com/openai/openai-go/commit/2db54a5d05e3240c415cb91320ede5704331828a))

## 3.16.0 (2026-01-09)

Full Changelog: [v3.15.0...v3.16.0](https://github.com/openai/openai-go/compare/v3.15.0...v3.16.0)

### Features

* **api:** add new Response completed_at prop ([bff6331](https://github.com/openai/openai-go/commit/bff6331c1b428de935966f59f2465e77df08f075))


### Bug Fixes

* **client:** use the correct order of params for vector store file and batch polling ([ef32641](https://github.com/openai/openai-go/commit/ef32641b81da84c7d0524c372ee8b45cda71fe2c))


### Chores

* **internal:** codegen related update ([1e529a4](https://github.com/openai/openai-go/commit/1e529a4b48c55a6bb611f5dcaf0ad1bfbd6f729d))
* **internal:** use different example values for some enums ([a2836ee](https://github.com/openai/openai-go/commit/a2836eef250be42d9e0f135c36823219129cad1e))


### Documentation

* update URL version ([dc00e14](https://github.com/openai/openai-go/commit/dc00e14cae07daaefabeb5371daa12f90bb82dc8))

## 3.15.0 (2025-12-19)

Full Changelog: [v3.14.0...v3.15.0](https://github.com/openai/openai-go/compare/v3.14.0...v3.15.0)

### Bug Fixes

* rebuild ([8205ae7](https://github.com/openai/openai-go/commit/8205ae7c00de1bd4a543381ba61b34f9b5676eda))


### Chores

* add float64 to valid types for RegisterFieldValidator ([e67d89d](https://github.com/openai/openai-go/commit/e67d89d39bc14af7309df702592ae152d1dfd60b))

## 3.14.0 (2025-12-16)

Full Changelog: [v3.13.0...v3.14.0](https://github.com/openai/openai-go/compare/v3.13.0...v3.14.0)

### Features

* **api:** gpt-image-1.5 ([6102f02](https://github.com/openai/openai-go/commit/6102f029e7ccbffe1dcf4d53b38f7da49dfbdbaa))

## 3.13.0 (2025-12-15)

Full Changelog: [v3.12.0...v3.13.0](https://github.com/openai/openai-go/compare/v3.12.0...v3.13.0)

### Features

* **api:** api update ([20b5112](https://github.com/openai/openai-go/commit/20b51126dc55b5fa357ae848593873d46514d820))
* **api:** fix grader input list, add dated slugs for sora-2 ([e8f0b76](https://github.com/openai/openai-go/commit/e8f0b76c55abdcca2920372f74e08621d8a530b9))


### Bug Fixes

* **azure:** correct Azure OpenAI API URL construction and auth ([3ba3736](https://github.com/openai/openai-go/commit/3ba3736c4b1a6138c05df5ccb64944a3dca6ea74))

## 3.12.0 (2025-12-11)

Full Changelog: [v3.11.0...v3.12.0](https://github.com/openai/openai-go/compare/v3.11.0...v3.12.0)

### Features

* **api:** gpt 5.2 ([56b5d41](https://github.com/openai/openai-go/commit/56b5d410cb7ee90d2c7ddd4fb8650bf1dd818855))
* **encoder:** support bracket encoding form-data object members ([a2cbacf](https://github.com/openai/openai-go/commit/a2cbacff1f0189e81ec4091a33f1ec350bbabd09))

## 3.11.0 (2025-12-10)

Full Changelog: [v3.10.0...v3.11.0](https://github.com/openai/openai-go/compare/v3.10.0...v3.11.0)

### Features

* **api:** make model required for the responses/compact endpoint ([05f8f4d](https://github.com/openai/openai-go/commit/05f8f4de214bfdb5ad8946e7c5252b14a41e3122))


### Bug Fixes

* **mcp:** correct code tool API endpoint ([03d08f9](https://github.com/openai/openai-go/commit/03d08f934e5ee8294af09eb7278c1c7c4233e1f7))
* rename param to avoid collision ([17d276d](https://github.com/openai/openai-go/commit/17d276d797f505a0254b112c3f7926490d1d789e))


### Chores

* elide duplicate aliases ([2bf988e](https://github.com/openai/openai-go/commit/2bf988eee937ced3ec3f53bd7773b6eab07bbdbf))
* **internal:** codegen related update ([9b1a3e9](https://github.com/openai/openai-go/commit/9b1a3e99d31006ad9db6dd8e9dc2902a9b57cf02))

## 3.10.0 (2025-12-04)

Full Changelog: [v3.9.0...v3.10.0](https://github.com/openai/openai-go/compare/v3.9.0...v3.10.0)

### Features

* **api:** gpt-5.1-codex-max and responses/compact ([1e1ca2a](https://github.com/openai/openai-go/commit/1e1ca2a6369c79a79bb54df3ee40b2d5604a21c5))

## 3.9.0 (2025-12-01)

Full Changelog: [v3.8.1...v3.9.0](https://github.com/openai/openai-go/compare/v3.8.1...v3.9.0)

### Features

* **api:** gpt 5.1 ([470f91f](https://github.com/openai/openai-go/commit/470f91faac304e518019be9f7b12e6270af63bbd))


### Bug Fixes

* **api:** align types of input items / output items for typescript ([5b89d3b](https://github.com/openai/openai-go/commit/5b89d3ba03968ee9f5b49e7e065495c3c5c77710))
* **client:** correctly specify Accept header with */* instead of empty ([fbadb4e](https://github.com/openai/openai-go/commit/fbadb4e8b1a81c99a7b3936da483ee9542de2c23))


### Chores

* bump gjson version ([305831f](https://github.com/openai/openai-go/commit/305831feb6c39d1f9f6e85c2e9f94f6c7f0dcd45))
* fix empty interfaces ([2aaa980](https://github.com/openai/openai-go/commit/2aaa980c2f0cac814065e4e5e294b151500c2e3f))

## 3.8.1 (2025-11-04)

Full Changelog: [v3.8.0...v3.8.1](https://github.com/openai/openai-go/compare/v3.8.0...v3.8.1)

### Bug Fixes

* **api:** fix nullability of logprobs ([b5aeb99](https://github.com/openai/openai-go/commit/b5aeb999e5088db4f9d1232a202a568a4a283019))

## 3.8.0 (2025-11-03)

Full Changelog: [v3.7.0...v3.8.0](https://github.com/openai/openai-go/compare/v3.7.0...v3.8.0)

### Features

* **api:** Realtime API token_limits, Hybrid searching ranking options ([9495f4a](https://github.com/openai/openai-go/commit/9495f4aa72bd5784fe3291637349ae1b706d8f8c))


### Chores

* **internal:** grammar fix (it's -&gt; its) ([879772d](https://github.com/openai/openai-go/commit/879772dc881a3d4fecf1425afc94a4bc141e9fb8))

## 3.7.0 (2025-10-28)

Full Changelog: [v3.6.1...v3.7.0](https://github.com/openai/openai-go/compare/v3.6.1...v3.7.0)

### Features

* **api:** remove InputAudio from ResponseInputContent ([cf50c53](https://github.com/openai/openai-go/commit/cf50c53f779784e1ee73b7d815456afaa3e1c447))
* **azure:** allow passing custom scopes ([#541](https://github.com/openai/openai-go/issues/541)) ([dffa08e](https://github.com/openai/openai-go/commit/dffa08ece6c860ae1f87a01a5b8c26f18ce7ab2b))


### Bug Fixes

* **api:** docs updates ([94d54c1](https://github.com/openai/openai-go/commit/94d54c1e19d0d58875f56058042e06410b23ac49))

## 3.6.1 (2025-10-20)

Full Changelog: [v3.6.0...v3.6.1](https://github.com/openai/openai-go/compare/v3.6.0...v3.6.1)

### Bug Fixes

* **api:** fix discriminator propertyName for ResponseFormatJsonSchema ([57b0505](https://github.com/openai/openai-go/commit/57b0505361029563b5fd56fb6085b58e813936cc))

## 3.6.0 (2025-10-20)

Full Changelog: [v3.5.0...v3.6.0](https://github.com/openai/openai-go/compare/v3.5.0...v3.6.0)

### Features

* **api:** Add responses.input_tokens.count ([a43f2ce](https://github.com/openai/openai-go/commit/a43f2cef132d4cbd4a4a3dedf600f2da0a1ea2f5))


### Bug Fixes

* **api:** internal openapi updates ([7ad9b02](https://github.com/openai/openai-go/commit/7ad9b02d1e86cb3235c779e4e0f6e2ee226662d3))

## 3.5.0 (2025-10-17)

Full Changelog: [v3.4.0...v3.5.0](https://github.com/openai/openai-go/compare/v3.4.0...v3.5.0)

### Features

* **api:** api update ([1aa78dd](https://github.com/openai/openai-go/commit/1aa78dda7aae7b72ce021250b5357ead8db36f46))

## 3.4.0 (2025-10-16)

Full Changelog: [v3.3.0...v3.4.0](https://github.com/openai/openai-go/compare/v3.3.0...v3.4.0)

### Features

* **api:** Add support for gpt-4o-transcribe-diarize on audio/transcriptions endpoint ([ee32400](https://github.com/openai/openai-go/commit/ee32400f70d6d16c583978c574806648bdeecd91))


### Chores

* **api:** internal updates ([74c8031](https://github.com/openai/openai-go/commit/74c8031304013f5d7c24bd9db93d73da80efba9f))
* **client:** undo more naming changes ([db441bc](https://github.com/openai/openai-go/commit/db441bcb7fb830743d9489589a3a48ca79d2f80a))
* **client:** undo some naming changes ([a5aa3d6](https://github.com/openai/openai-go/commit/a5aa3d6e0d6773f838f826bbd68f96b70fef0653))

## 3.3.0 (2025-10-10)

Full Changelog: [v3.2.0...v3.3.0](https://github.com/openai/openai-go/compare/v3.2.0...v3.3.0)

### Features

* **api:** comparison filter in/not in ([d6daca0](https://github.com/openai/openai-go/commit/d6daca0eedd998f49d8bfde0c3caba74d762c0d6))

## 3.2.0 (2025-10-06)

Full Changelog: [v3.1.0...v3.2.0](https://github.com/openai/openai-go/compare/v3.1.0...v3.2.0)

### Features

* **api:** dev day 2025 launches ([d40a768](https://github.com/openai/openai-go/commit/d40a7689c769fd8b581fa753c5b748805c8d7bd1))

## 3.1.0 (2025-10-02)

Full Changelog: [v3.0.1...v3.1.0](https://github.com/openai/openai-go/compare/v3.0.1...v3.1.0)

### Features

* **api:** add support for realtime calls ([565ca67](https://github.com/openai/openai-go/commit/565ca678729182ae35c634ff7791383273b29993))

## 3.0.1 (2025-10-01)

Full Changelog: [v3.0.0...v3.0.1](https://github.com/openai/openai-go/compare/v3.0.0...v3.0.1)

### Bug Fixes

* **api:** add status, approval_request_id to MCP tool call ([a7f95e4](https://github.com/openai/openai-go/commit/a7f95e4ef4335a8eb3fc0e51e0b70b11b144e5aa))

## 3.0.0 (2025-09-30)

Full Changelog: [v2.7.1...v3.0.0](https://github.com/openai/openai-go/compare/v2.7.1...v3.0.0)

### ⚠ BREAKING CHANGES

* **api:** `ResponseFunctionToolCallOutputItem.output` and `ResponseCustomToolCallOutput.output` now return `string | Array<ResponseInputText | ResponseInputImage | ResponseInputFile>` instead of `string` only. This may break existing callsites that assume `output` is always a string.

### Features

* **api:** Support images and files for function call outputs in responses, BatchUsage ([21901ef](https://github.com/openai/openai-go/commit/21901ef84eac7028b92939c3e54c4ec7f2c8663f))

## 2.7.1 (2025-09-29)

Full Changelog: [v2.7.0...v2.7.1](https://github.com/openai/openai-go/compare/v2.7.0...v2.7.1)

### Bug Fixes

* bugfix for setting JSON keys with special characters ([f9ae028](https://github.com/openai/openai-go/commit/f9ae0283fe34fef6a8a7909655423b45795e41fc))

## 2.7.0 (2025-09-23)

Full Changelog: [v2.6.1...v2.7.0](https://github.com/openai/openai-go/compare/v2.6.1...v2.7.0)

### Features

* **api:** gpt-5-codex ([b0eac3e](https://github.com/openai/openai-go/commit/b0eac3ed2bcf2b7f0a5d6d68c9e13e7b7e409f0f))

## 2.6.1 (2025-09-22)

Full Changelog: [v2.6.0...v2.6.1](https://github.com/openai/openai-go/compare/v2.6.0...v2.6.1)

### Bug Fixes

* **api:** fix mcp tool name ([6de601a](https://github.com/openai/openai-go/commit/6de601aa71c7325938f839cdc0f3b7c808a5d7f8))
* use slices.Concat instead of sometimes modifying r.Options ([7312ee7](https://github.com/openai/openai-go/commit/7312ee73efec4bd523e18b9524072d6dcf8bab09))


### Chores

* **api:** openapi updates for conversations ([4a7d204](https://github.com/openai/openai-go/commit/4a7d204a4e1140babdeab43bdac59dfc8dae95b5))
* bump minimum go version to 1.22 ([8396ab5](https://github.com/openai/openai-go/commit/8396ab5d918bf068b6d6f342c825ba32d1d982b0))
* do not install brew dependencies in ./scripts/bootstrap by default ([d519b81](https://github.com/openai/openai-go/commit/d519b8100047bae1dbd1458112097c1c21880977))
* update more docs for 1.22 ([1b0514d](https://github.com/openai/openai-go/commit/1b0514df9508a652a11cb8efa70ac30eaa088dbe))

## 2.6.0 (2025-09-19)

Full Changelog: [v2.5.0...v2.6.0](https://github.com/openai/openai-go/compare/v2.5.0...v2.6.0)

### Features

* **api:** add reasoning_text ([6ebf50d](https://github.com/openai/openai-go/commit/6ebf50d756f06d951cdccff432615835bbf3165f))

## 2.5.0 (2025-09-17)

Full Changelog: [v2.4.3...v2.5.0](https://github.com/openai/openai-go/compare/v2.4.3...v2.5.0)

### Features

* **api:** type updates for conversations, reasoning_effort and results for evals ([3e68a60](https://github.com/openai/openai-go/commit/3e68a60d764645c5bfc9003f61525401268ef3a1))

## 2.4.3 (2025-09-15)

Full Changelog: [v2.4.2...v2.4.3](https://github.com/openai/openai-go/compare/v2.4.2...v2.4.3)

### Chores

* **api:** docs and spec refactoring ([e67af66](https://github.com/openai/openai-go/commit/e67af66b35df49267ccc7e3af73220d8f51339e9))

## 2.4.2 (2025-09-12)

Full Changelog: [v2.4.1...v2.4.2](https://github.com/openai/openai-go/compare/v2.4.1...v2.4.2)

### Chores

* **api:** Minor docs and type updates for realtime ([d92ea48](https://github.com/openai/openai-go/commit/d92ea4850f3720ba7a372f7bc9f8ecff07392ba0))

## 2.4.1 (2025-09-10)

Full Changelog: [v2.4.0...v2.4.1](https://github.com/openai/openai-go/compare/v2.4.0...v2.4.1)

### Chores

* **api:** fix realtime GA types ([012b83e](https://github.com/openai/openai-go/commit/012b83e3fa37a69d39eeaf6b227c37f5d3e42134))

## 2.4.0 (2025-09-08)

Full Changelog: [v2.3.1...v2.4.0](https://github.com/openai/openai-go/compare/v2.3.1...v2.4.0)

### Features

* **api:** ship the RealtimeGA API shape ([2b6c6db](https://github.com/openai/openai-go/commit/2b6c6db63e4871f3fa12a29c568365ac09290b9d))

## 2.3.1 (2025-09-05)

Full Changelog: [v2.3.0...v2.3.1](https://github.com/openai/openai-go/compare/v2.3.0...v2.3.1)

### Bug Fixes

* **internal:** unmarshal correctly when there are multiple discriminators ([98596b2](https://github.com/openai/openai-go/commit/98596b2183dcf3a13297b0dc07b0efc015dff83f))

## 2.3.0 (2025-09-03)

Full Changelog: [v2.2.2...v2.3.0](https://github.com/openai/openai-go/compare/v2.2.2...v2.3.0)

### Features

* **api:** Add gpt-realtime models ([3cf6a34](https://github.com/openai/openai-go/commit/3cf6a3484108786df49cd8e44356fc5fcaf58d8a))

## 2.2.2 (2025-09-02)

Full Changelog: [v2.2.1...v2.2.2](https://github.com/openai/openai-go/compare/v2.2.1...v2.2.2)

### Bug Fixes

* update url to refresh pkg.go.dev ([edf94ce](https://github.com/openai/openai-go/commit/edf94ce95a9f3fae87722a338c213dcf57ac1bf2))
* use release please annotations on more places ([2ff82f9](https://github.com/openai/openai-go/commit/2ff82f98ae636ff942cbdd8b909854f01279af90))

## 2.2.1 (2025-09-02)

Full Changelog: [v2.2.0...v2.2.1](https://github.com/openai/openai-go/compare/v2.2.0...v2.2.1)

### Chores

* **api:** manual updates for ResponseInputAudio ([8c0ebe5](https://github.com/openai/openai-go/commit/8c0ebe566fb03be01cd772a80eb2581b46b78f5c))

## 2.2.0 (2025-09-02)

Full Changelog: [v2.1.1...v2.2.0](https://github.com/openai/openai-go/compare/v2.1.1...v2.2.0)

### Features

* **api:** Add connectors support for MCP tool ([35888bc](https://github.com/openai/openai-go/commit/35888bcd26c7633e8ea68f9213cc3977b8ac49eb))
* **api:** add web search filters ([6f2c71d](https://github.com/openai/openai-go/commit/6f2c71d4e28971fc73e7e291d40f3b875d9cc42a))
* **api:** adding support for /v1/conversations to the API ([5b7c31b](https://github.com/openai/openai-go/commit/5b7c31bde9c1086d3fb71c88dfdf74228845b22e))
* **api:** realtime API updates ([130fc8e](https://github.com/openai/openai-go/commit/130fc8ea5ba39e6c1457ed6d26ef827d931a6242))
* **client:** add support for verifying signatures on incoming webhooks ([f7c8dbb](https://github.com/openai/openai-go/commit/f7c8dbb6b5bd5bab72b7d146dc255d543b0b5a71))


### Bug Fixes

* **azure:** compatibility with edit image endpoint ([#477](https://github.com/openai/openai-go/issues/477)) ([d156eec](https://github.com/openai/openai-go/commit/d156eeca37bc86a5d8e1c973063a8425744810f1))
* close body before retrying ([8dfed35](https://github.com/openai/openai-go/commit/8dfed35f11a00970ad804ab985cf393c2332ea8f))


### Chores

* **internal/ci:** setup breaking change detection ([0af0cd0](https://github.com/openai/openai-go/commit/0af0cd01302d3859a4e43554ed8e665007f69aad))
* **internal:** version bump ([3265795](https://github.com/openai/openai-go/commit/3265795fffa44fb40d65a800b300807d9f1e7b2b))

## 2.1.1 (2025-08-20)

Full Changelog: [v2.1.0...v2.1.1](https://github.com/openai/openai-go/compare/v2.1.0...v2.1.1)

### Chores

* **api:** accurately represent shape for verbosity on Chat Completions ([f81197b](https://github.com/openai/openai-go/commit/f81197b4b02f3aa022bc363d6db6949d0d105d92))

## 2.1.0 (2025-08-18)

Full Changelog: [v2.0.2...v2.1.0](https://github.com/openai/openai-go/compare/v2.0.2...v2.1.0)

### Features

* **api:** add new text parameters, expiration options ([323154c](https://github.com/openai/openai-go/commit/323154ccec2facf80d9ada76ed3c35553cb8896d))


### Documentation

* give https its missing "h" in Azure OpenAI REST API link ([#480](https://github.com/openai/openai-go/issues/480)) ([8a401c9](https://github.com/openai/openai-go/commit/8a401c9eecbe4936de487447be09757859001009))

## 2.0.2 (2025-08-09)

Full Changelog: [v2.0.1...v2.0.2](https://github.com/openai/openai-go/compare/v2.0.1...v2.0.2)

### Chores

* **internal:** update comment in script ([4be24de](https://github.com/openai/openai-go/commit/4be24dee6ab7b116ed34e50d56c99c1a36c0ef9d))
* update @stainless-api/prism-cli to v5.15.0 ([eca22af](https://github.com/openai/openai-go/commit/eca22af6f1d1f2ac36fbee365616210c12267bb1))

## 2.0.1 (2025-08-08)

Full Changelog: [v2.0.0...v2.0.1](https://github.com/openai/openai-go/compare/v2.0.0...v2.0.1)

### Bug Fixes

* **client:** fix verbosity parameter location in Responses ([6e2e903](https://github.com/openai/openai-go/commit/6e2e903e7c63a3e2a5aef5c81bdae55d220c0292))

## 2.0.0 (2025-08-07)

Full Changelog: [v1.12.0...v2.0.0](https://github.com/openai/openai-go/compare/v1.12.0...v2.0.0)

### Breaking changes

With the launch of `custom` tools in Chat Completions, `function` tools have been renamed to clarify the difference between the two.

`ChatCompletionToolParam` has become a union and is now named `ChatCompletionToolUnionParam`.

Older versions of the SDK used function tools: to migrate 


```diff
- openai.ChatCompletionToolParam{
-  Function: openai.FunctionDefinitionParam{
+ openai.ChatCompletionFunctionTool(
+  openai.FunctionDefinitionParam{
    Name:        "get_weather",
    Description: openai.String("Get weather at the given location"),
    Parameters: openai.FunctionParameters{ … },
+  },
+ )
- },
```

### Features

* **api:** adds GPT-5 and new API features: platform.openai.com/docs/guides/gpt-5 ([af46c88](https://github.com/openai/openai-go/commit/af46c885ea2414ba2b960f5d3accce89699a6250))
* **api:** manual updates ([219f209](https://github.com/openai/openai-go/commit/219f2092a6d7f1952d119b5b4ec32512956825ff))
* **client:** remove HTML escaping in JSON ([aea5ebc](https://github.com/openai/openai-go/commit/aea5ebccacb4fd854197dbf2547821860a62debc))
* **client:** rename union helpers ([645e881](https://github.com/openai/openai-go/commit/645e881dee5799d81fb4fd40d6494a296710d0ce))
* **client:** support optional json html escaping ([1d2336b](https://github.com/openai/openai-go/commit/1d2336b0d92f810fad3bf5faf5bf9e74975adf61))


### Bug Fixes

* **client:** revert path param changes ([9239f06](https://github.com/openai/openai-go/commit/9239f06bf0cb537d80980cee140a90d07b6d14f2))


### Chores

* change readme warning and minimum version ([1d0e22f](https://github.com/openai/openai-go/commit/1d0e22f85593a70f006f285f4461a05243b0fd74))
* document breaking changes ([afaa2b8](https://github.com/openai/openai-go/commit/afaa2b8482e8d10ea508716ad9b241517c9affa1))
* migrate examples ([9c57dd7](https://github.com/openai/openai-go/commit/9c57dd72515aab1c6d05d604870c5d0cf7fc1652))

## 1.12.0 (2025-07-30)

Full Changelog: [v1.11.1...v1.12.0](https://github.com/openai/openai-go/compare/v1.11.1...v1.12.0)

### Features

* **api:** manual updates ([16312ea](https://github.com/openai/openai-go/commit/16312ea2fea76c7cd2db4f38dfa10e0839f52d3e))


### Chores

* **client:** refactor streaming slightly to better future proof it ([0b9cb85](https://github.com/openai/openai-go/commit/0b9cb85a6bf0f2386e5db13aed34fbfad645efbe))

## 1.11.1 (2025-07-22)

Full Changelog: [v1.11.0...v1.11.1](https://github.com/openai/openai-go/compare/v1.11.0...v1.11.1)

### Bug Fixes

* **client:** process custom base url ahead of time ([cc1c23e](https://github.com/openai/openai-go/commit/cc1c23e3b1f4645004cb07b75816e3df445e73df))


### Chores

* **api:** event shapes more accurate ([2acd10d](https://github.com/openai/openai-go/commit/2acd10df4df52d1954d9ee3a98e5a4e56531533b))

## 1.11.0 (2025-07-16)

Full Changelog: [v1.10.3...v1.11.0](https://github.com/openai/openai-go/compare/v1.10.3...v1.11.0)

### Features

* **api:** manual updates ([97ed7fd](https://github.com/openai/openai-go/commit/97ed7fd1d432ad0144ec76bcebb61c9aaa1148de))

## 1.10.3 (2025-07-15)

Full Changelog: [v1.10.2...v1.10.3](https://github.com/openai/openai-go/compare/v1.10.2...v1.10.3)

## 1.10.2 (2025-07-15)

Full Changelog: [v1.10.1...v1.10.2](https://github.com/openai/openai-go/compare/v1.10.1...v1.10.2)

### Chores

* **api:** update realtime specs, build config ([3d2afda](https://github.com/openai/openai-go/commit/3d2afda006bd1f9e7ebde27b2873efa67e5e480d))

## 1.10.1 (2025-07-11)

Full Changelog: [v1.10.0...v1.10.1](https://github.com/openai/openai-go/compare/v1.10.0...v1.10.1)

### Chores

* **api:** specification cleanup ([5dbf6d2](https://github.com/openai/openai-go/commit/5dbf6d2cebe770d980db7888d705d1642ccd9cbc))
* lint tests in subpackages ([02f440d](https://github.com/openai/openai-go/commit/02f440dc6d899d7816b9fec9c47c09b393a7dd6c))

## 1.10.0 (2025-07-10)

Full Changelog: [v1.9.0...v1.10.0](https://github.com/openai/openai-go/compare/v1.9.0...v1.10.0)

### Features

* **api:** add file_url, fix event ID ([cb33971](https://github.com/openai/openai-go/commit/cb339714b65249844a87009192b2cf1508329673))

## 1.9.0 (2025-07-10)

Full Changelog: [v1.8.3...v1.9.0](https://github.com/openai/openai-go/compare/v1.8.3...v1.9.0)

### Features

* **client:** expand max streaming buffer size ([44390c8](https://github.com/openai/openai-go/commit/44390c81fdf33144f088b3ee8fef02269634dbe9))

## 1.8.3 (2025-07-08)

Full Changelog: [v1.8.2...v1.8.3](https://github.com/openai/openai-go/compare/v1.8.2...v1.8.3)

### Chores

* **ci:** only run for pushes and fork pull requests ([d6aab99](https://github.com/openai/openai-go/commit/d6aab99dadf267201add9812ba34ab2d5c70e0f4))
* **internal:** fix lint script for tests ([9c0a745](https://github.com/openai/openai-go/commit/9c0a74553c57ea5c29fb55f5ca2e122ca96031a4))
* lint tests ([2bd38d2](https://github.com/openai/openai-go/commit/2bd38d248cf2097254d1821a44c87827805732d1))

## 1.8.2 (2025-06-27)

Full Changelog: [v1.8.1...v1.8.2](https://github.com/openai/openai-go/compare/v1.8.1...v1.8.2)

### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([74ad0f8](https://github.com/openai/openai-go/commit/74ad0f8fab0f956234503a9ba26fbd395944dcf8))
* **pagination:** check if page data is empty in GetNextPage ([c9becdc](https://github.com/openai/openai-go/commit/c9becdc9908f2a1961160837c6ab8cd9064e7854))

## 1.8.1 (2025-06-26)

Full Changelog: [v1.8.0...v1.8.1](https://github.com/openai/openai-go/compare/v1.8.0...v1.8.1)

### Chores

* **api:** remove unsupported property ([e22316a](https://github.com/openai/openai-go/commit/e22316adcd8f2c5aa672b12453cbd287de0e1878))
* **docs:** update README to include links to docs on Webhooks ([7bb8f85](https://github.com/openai/openai-go/commit/7bb8f8549fdd98997b1d145cbae98ff0146b4e43))

## 1.8.0 (2025-06-26)

Full Changelog: [v1.7.0...v1.8.0](https://github.com/openai/openai-go/compare/v1.7.0...v1.8.0)

### Features

* **api:** webhook and deep research support ([f6a7e7d](https://github.com/openai/openai-go/commit/f6a7e7dcd8801facc4f8d981f1ca43786c10de1e))


### Chores

* **internal:** add tests for breaking change detection ([339522d](https://github.com/openai/openai-go/commit/339522d38cd31b0753a8df37b8924f7e7dfb0b1d))

## 1.7.0 (2025-06-23)

Full Changelog: [v1.6.0...v1.7.0](https://github.com/openai/openai-go/compare/v1.6.0...v1.7.0)

### Features

* **api:** make model and inputs not required to create response ([19f0b76](https://github.com/openai/openai-go/commit/19f0b76378d35b3d81c60c85bf2e64d6bf85b9c2))
* **api:** update api shapes for usage and code interpreter ([d24d42c](https://github.com/openai/openai-go/commit/d24d42cba60e565627e8ffb1cac63a5085ddb6da))
* **client:** add escape hatch for null slice & maps ([9c633d6](https://github.com/openai/openai-go/commit/9c633d6f1dbcc0b153f42f831ee7e13d6fe62296))


### Chores

* fix documentation of null map ([8f3a134](https://github.com/openai/openai-go/commit/8f3a134e500b1b7791ab855adaef2d7b10d2d1c3))

## 1.6.0 (2025-06-17)

Full Changelog: [v1.5.0...v1.6.0](https://github.com/openai/openai-go/compare/v1.5.0...v1.6.0)

### Features

* **api:** add reusable prompt IDs ([280c698](https://github.com/openai/openai-go/commit/280c698015eba5f6bd47e2fce038eb401f6ef0f2))
* **api:** manual updates ([740f840](https://github.com/openai/openai-go/commit/740f84006ac283a25f5ad96aaf845a3c8a51c6ac))
* **client:** add debug log helper ([5715c49](https://github.com/openai/openai-go/commit/5715c491c483f8dab4ea2a900c400384f6810024))


### Chores

* **ci:** enable for pull requests ([9ed793a](https://github.com/openai/openai-go/commit/9ed793a51010423db464a7b7bd263d2fd275967f))

## 1.5.0 (2025-06-10)

Full Changelog: [v1.4.0...v1.5.0](https://github.com/openai/openai-go/compare/v1.4.0...v1.5.0)

### Features

* **api:** Add o3-pro model IDs ([3bbd0b8](https://github.com/openai/openai-go/commit/3bbd0b8f09030a6c571900d444742c4fc2a3c211))

## 1.4.0 (2025-06-09)

Full Changelog: [v1.3.0...v1.4.0](https://github.com/openai/openai-go/compare/v1.3.0...v1.4.0)

### Features

* **client:** allow overriding unions ([27c6299](https://github.com/openai/openai-go/commit/27c6299cb4ac275c6542b5691d81b795e65eeff6))


### Bug Fixes

* **client:** cast to raw message when converting to params ([a3282b0](https://github.com/openai/openai-go/commit/a3282b01a8d9a2c0cd04f24b298bf2ffcd160ebd))

## 1.3.0 (2025-06-03)

Full Changelog: [v1.2.1...v1.3.0](https://github.com/openai/openai-go/compare/v1.2.1...v1.3.0)

### Features

* **api:** add new realtime and audio models, realtime session options ([8b8f62b](https://github.com/openai/openai-go/commit/8b8f62b8e185f3fe4aaa99e892df5d35638931a1))

## 1.2.1 (2025-06-02)

Full Changelog: [v1.2.0...v1.2.1](https://github.com/openai/openai-go/compare/v1.2.0...v1.2.1)

### Bug Fixes

* **api:** Fix evals and code interpreter interfaces ([7e244c7](https://github.com/openai/openai-go/commit/7e244c73caad6b4768cced9a798452f03b1165c8))
* fix error ([a200fca](https://github.com/openai/openai-go/commit/a200fca92c3fa413cf724f424077d1537fa2ca3e))


### Chores

* make go mod tidy continue on error ([48f41c2](https://github.com/openai/openai-go/commit/48f41c2993bf6181018da859ae759951261f9ee2))

## 1.2.0 (2025-05-29)

Full Changelog: [v1.1.0...v1.2.0](https://github.com/openai/openai-go/compare/v1.1.0...v1.2.0)

### Features

* **api:** Config update for pakrym-stream-param ([84d59d5](https://github.com/openai/openai-go/commit/84d59d5cbc7521ddcc04435317903fd4ec3d17f6))


### Bug Fixes

* **client:** return binary content from `get /containers/{container_id}/files/{file_id}/content` ([f8c8de1](https://github.com/openai/openai-go/commit/f8c8de18b720b224267d54da53d7d919ed0fdff3))


### Chores

* deprecate Assistants API ([027470e](https://github.com/openai/openai-go/commit/027470e066ea6bbca1aeeb4fb9a8a3430babb84c))
* **internal:** fix release workflows ([fd46533](https://github.com/openai/openai-go/commit/fd4653316312755ccab7435fca9fb0a2d8bf8fbb))

## 1.1.0 (2025-05-22)

Full Changelog: [v1.0.0...v1.1.0](https://github.com/openai/openai-go/compare/v1.0.0...v1.1.0)

### Features

* **api:** add container endpoint ([2bd777d](https://github.com/openai/openai-go/commit/2bd777d6813b5dfcd3a2d339047a944c478dcd64))
* **api:** new API tools ([e7e2123](https://github.com/openai/openai-go/commit/e7e2123de7cafef515e07adde6edd45a7035b610))
* **api:** new streaming helpers for background responses ([422a0db](https://github.com/openai/openai-go/commit/422a0db3c674135e23dd200f5d8d785bd0be33e6))


### Chores

* **docs:** grammar improvements ([f4b23dd](https://github.com/openai/openai-go/commit/f4b23dd31facfc8839310854521b48060ef76be2))
* improve devcontainer setup ([dfdaeec](https://github.com/openai/openai-go/commit/dfdaeec2d6dd5cd679514d60c49b68c5df9e1b1e))

## 1.0.0 (2025-05-19)

Full Changelog: [v0.1.0-beta.11...v1.0.0](https://github.com/openai/openai-go/compare/v0.1.0-beta.11...v1.0.0)

### ⚠ BREAKING CHANGES

* **client:** rename file array param variant
* **api:** improve naming and remove assistants
* **accumulator:** update casing ([#401](https://github.com/openai/openai-go/issues/401))

### Features

* **api:** improve naming and remove assistants ([4c623b8](https://github.com/openai/openai-go/commit/4c623b88a9025db1961cc57985eb7374342f43e7))


### Bug Fixes

* **accumulator:** update casing ([#401](https://github.com/openai/openai-go/issues/401)) ([d59453c](https://github.com/openai/openai-go/commit/d59453c95b89fdd0b51305778dec0a39ce3a9d2a))
* **client:** correctly set stream key for multipart ([0ec68f0](https://github.com/openai/openai-go/commit/0ec68f0d779e7726931b1115eca9ae81eab59ba8))
* **client:** don't panic on marshal with extra null field ([9c15332](https://github.com/openai/openai-go/commit/9c153320272d212beaa516d4c70d54ae8053a958))
* **client:** increase max stream buffer size ([9456455](https://github.com/openai/openai-go/commit/945645559c5d68d9e28cf445d9c3b83e5fc6bd35))
* **client:** rename file array param variant ([4cfcf86](https://github.com/openai/openai-go/commit/4cfcf869280e7531fbbc8c00db0dd9271d07c423))
* **client:** use scanner for streaming ([aa58806](https://github.com/openai/openai-go/commit/aa58806bffc3aed68425c480414ddbb4dac3fa78))


### Chores

* **docs:** typo fix ([#400](https://github.com/openai/openai-go/issues/400)) ([bececf2](https://github.com/openai/openai-go/commit/bececf24cd0324b7c991b7d7f1d3eff6bf71f996))
* **examples:** migrate enum ([#447](https://github.com/openai/openai-go/issues/447)) ([814dd8b](https://github.com/openai/openai-go/commit/814dd8b6cfe4eeb535dc8ecd161a409ea2eb6698))
* **examples:** migrate to latest version ([#444](https://github.com/openai/openai-go/issues/444)) ([1c8754f](https://github.com/openai/openai-go/commit/1c8754ff905ed023f6381c8493910d63039407de))
* **examples:** remove beta assisstants examples ([#445](https://github.com/openai/openai-go/issues/445)) ([5891583](https://github.com/openai/openai-go/commit/589158372be9c0517b5508f9ccd872fdb1fe480b))
* **example:** update fine-tuning ([#450](https://github.com/openai/openai-go/issues/450)) ([421e3c5](https://github.com/openai/openai-go/commit/421e3c5065ace2d5ddd3d13a036477fff9123e5f))

## 0.1.0-beta.11 (2025-05-16)

Full Changelog: [v0.1.0-beta.10...v0.1.0-beta.11](https://github.com/openai/openai-go/compare/v0.1.0-beta.10...v0.1.0-beta.11)

### ⚠ BREAKING CHANGES

* **client:** clearer array variant names
* **client:** rename resp package
* **client:** improve core function names
* **client:** improve union variant names
* **client:** improve param subunions & deduplicate types

### Features

* **api:** add image sizes, reasoning encryption ([0852fb3](https://github.com/openai/openai-go/commit/0852fb3101dc940761f9e4f32875bfcf3669eada))
* **api:** add o3 and o4-mini model IDs ([3fabca6](https://github.com/openai/openai-go/commit/3fabca6b5c610edfb7bcd0cab5334a06444df0b0))
* **api:** Add reinforcement fine-tuning api support ([831a124](https://github.com/openai/openai-go/commit/831a12451cfce907b5ae4d294b9c2ac95f40d97a))
* **api:** adding gpt-4.1 family of model IDs ([1ef19d4](https://github.com/openai/openai-go/commit/1ef19d4cc94992dc435d7d5f28b30c9b1d255cd4))
* **api:** adding new image model support ([bf17880](https://github.com/openai/openai-go/commit/bf17880e182549c5c0fc34ec05df3184f223bc00))
* **api:** manual updates ([11f5716](https://github.com/openai/openai-go/commit/11f5716afa86aa100f80f3fa127e1d49203e5e21))
* **api:** responses x eval api ([183aaf7](https://github.com/openai/openai-go/commit/183aaf700f1d7ffad4ac847627d9ace65379c459))
* **api:** Updating Assistants and Evals API schemas ([47ca619](https://github.com/openai/openai-go/commit/47ca619fa1b439cf3a68c98e48e9bf1942f0568b))
* **client:** add dynamic streaming buffer to handle large lines ([8e6aad6](https://github.com/openai/openai-go/commit/8e6aad6d54fc73f1fcc174e1f06c9b3cf00c2689))
* **client:** add helper method to generate constant structs ([ff82809](https://github.com/openai/openai-go/commit/ff828094b561fc11184fed83f04424b6f68f7781))
* **client:** add support for endpoint-specific base URLs in python ([072dce4](https://github.com/openai/openai-go/commit/072dce46486d373fa0f0de5415f5270b01c2d972))
* **client:** add support for reading base URL from environment variable ([0d37268](https://github.com/openai/openai-go/commit/0d372687d673990290bad583f1906a2b121960b2))
* **client:** clearer array variant names ([a5d8b5d](https://github.com/openai/openai-go/commit/a5d8b5d6b161e3083184586840b2cbe0606d8de1))
* **client:** experimental support for unmarshalling into param structs ([5234875](https://github.com/openai/openai-go/commit/523487582e15a47e2f409f183568551258f4b8fe))
* **client:** improve param subunions & deduplicate types ([8a78f37](https://github.com/openai/openai-go/commit/8a78f37c25abf10498d16d210de3078f491ff23e))
* **client:** rename resp package ([4433516](https://github.com/openai/openai-go/commit/443351625ee290937a25425719b099ce785bd21b))
* **client:** support more time formats ([ec171b2](https://github.com/openai/openai-go/commit/ec171b2405c46f9cf04560760da001f7133d2fec))
* fix lint ([9c50a1e](https://github.com/openai/openai-go/commit/9c50a1eb9f93b578cb78085616f6bfab69f21dbc))


### Bug Fixes

* **client:** clean up reader resources ([710b92e](https://github.com/openai/openai-go/commit/710b92eaa7e94c03aeeca7479668677b32acb154))
* **client:** correctly update body in WithJSONSet ([f2d7118](https://github.com/openai/openai-go/commit/f2d7118295dd3073aa449426801d02e6f60bdaa3))
* **client:** improve core function names ([9f312a9](https://github.com/openai/openai-go/commit/9f312a9b14f5424d44d5834f1b82f3d3fcd57db2))
* **client:** improve union variant names ([a2c3de9](https://github.com/openai/openai-go/commit/a2c3de9e6c9f6e406b953f6de2eb78d1e72ec1b5))
* **client:** include path for type names in example code ([69561c5](https://github.com/openai/openai-go/commit/69561c549e18bd16a3641d62769479b125a4e955))
* **client:** resolve issue with optional multipart files ([910d173](https://github.com/openai/openai-go/commit/910d1730e97a03898e5dee7c889844a2ccec3e56))
* **client:** time format encoding fix ([ca17553](https://github.com/openai/openai-go/commit/ca175533ac8a17d36be1f531bbaa89c770da3f58))
* **client:** unmarshal responses properly ([fc9fec3](https://github.com/openai/openai-go/commit/fc9fec3c466ba9f633c3f7a4eebb5ebd3b85e8ac))
* handle empty bodies in WithJSONSet ([8372464](https://github.com/openai/openai-go/commit/83724640c6c00dcef1547dcabace309f17d14afc))
* **pagination:** handle errors when applying options ([eebf84b](https://github.com/openai/openai-go/commit/eebf84bf19f0eb6d9fa21e64bb83b0258e8cb42c))


### Chores

* **ci:** add timeout thresholds for CI jobs ([26b0dd7](https://github.com/openai/openai-go/commit/26b0dd760c142ca3aa287e8441bbe44cc8b3be0b))
* **ci:** only use depot for staging repos ([7682154](https://github.com/openai/openai-go/commit/7682154fdbcbe2a2ffdb2df590647a1712d52275))
* **ci:** run on more branches and use depot runners ([d7badbc](https://github.com/openai/openai-go/commit/d7badbc0d17bcf3cffec332f65cb68e531cb3176))
* **docs:** document pre-request options ([4befa5a](https://github.com/openai/openai-go/commit/4befa5a48ca61372715f36c45e72eb159d95bf2d))
* **docs:** update respjson package name ([9a00229](https://github.com/openai/openai-go/commit/9a002299a91e1145f053c51b1a4de10298fd2f43))
* **readme:** improve formatting ([a847e8d](https://github.com/openai/openai-go/commit/a847e8df45f725f9652fcea53ce57d3b9046efc7))
* **utils:** add internal resp to param utility ([239c4e2](https://github.com/openai/openai-go/commit/239c4e2cb32c7af71ab14668ccc2f52ea59653f9))


### Documentation

* update documentation links to be more uniform ([f5f0bb0](https://github.com/openai/openai-go/commit/f5f0bb05ee705d84119806f8e703bf2e0becb1fa))

## 0.1.0-beta.10 (2025-04-14)

Full Changelog: [v0.1.0-beta.9...v0.1.0-beta.10](https://github.com/openai/openai-go/compare/v0.1.0-beta.9...v0.1.0-beta.10)

### Chores

* **internal:** expand CI branch coverage ([#369](https://github.com/openai/openai-go/issues/369)) ([258dda8](https://github.com/openai/openai-go/commit/258dda8007a69b9c2720b225ee6d27474d676a93))
* **internal:** reduce CI branch coverage ([a2f7c03](https://github.com/openai/openai-go/commit/a2f7c03eb984d98f29f908df103ea1743f2e3d9a))

## 0.1.0-beta.9 (2025-04-09)

Full Changelog: [v0.1.0-beta.8...v0.1.0-beta.9](https://github.com/openai/openai-go/compare/v0.1.0-beta.8...v0.1.0-beta.9)

### Chores

* workaround build errors ([#366](https://github.com/openai/openai-go/issues/366)) ([adeb003](https://github.com/openai/openai-go/commit/adeb003cab8efbfbf4424e03e96a0f5e728551cb))

## 0.1.0-beta.8 (2025-04-09)

Full Changelog: [v0.1.0-beta.7...v0.1.0-beta.8](https://github.com/openai/openai-go/compare/v0.1.0-beta.7...v0.1.0-beta.8)

### Features

* **api:** Add evalapi to sdk ([#360](https://github.com/openai/openai-go/issues/360)) ([88977d1](https://github.com/openai/openai-go/commit/88977d1868dbbe0060c56ba5dac8eb19773e4938))
* **api:** manual updates ([#363](https://github.com/openai/openai-go/issues/363)) ([5d068e0](https://github.com/openai/openai-go/commit/5d068e0053172db7f5b75038aa215eee074eeeed))
* **client:** add escape hatch to omit required param fields ([#354](https://github.com/openai/openai-go/issues/354)) ([9690d6b](https://github.com/openai/openai-go/commit/9690d6b49f8b00329afc038ec15116750853e620))
* **client:** support custom http clients ([#357](https://github.com/openai/openai-go/issues/357)) ([b5a624f](https://github.com/openai/openai-go/commit/b5a624f658cad774094427b36b05e446b41e8c52))


### Chores

* **docs:** readme improvements ([#356](https://github.com/openai/openai-go/issues/356)) ([b2f8539](https://github.com/openai/openai-go/commit/b2f8539d6316e3443aa733be2c95926696119c13))
* **internal:** fix examples ([#361](https://github.com/openai/openai-go/issues/361)) ([de398b4](https://github.com/openai/openai-go/commit/de398b453d398299eb80c15f8fdb2bcbef5eeed6))
* **internal:** skip broken test ([#362](https://github.com/openai/openai-go/issues/362)) ([cccead9](https://github.com/openai/openai-go/commit/cccead9ba916142ac8fbe6e8926d706511e32ae3))
* **tests:** improve enum examples ([#359](https://github.com/openai/openai-go/issues/359)) ([e0b9739](https://github.com/openai/openai-go/commit/e0b9739920114d6e991d3947b67fdf62cfaa09c7))

## 0.1.0-beta.7 (2025-04-07)

Full Changelog: [v0.1.0-beta.6...v0.1.0-beta.7](https://github.com/openai/openai-go/compare/v0.1.0-beta.6...v0.1.0-beta.7)

### Features

* **client:** make response union's AsAny method type safe ([#352](https://github.com/openai/openai-go/issues/352)) ([1252f56](https://github.com/openai/openai-go/commit/1252f56c917e57d6d2b031501b2ff5f89f87cf87))


### Chores

* **docs:** doc improvements ([#350](https://github.com/openai/openai-go/issues/350)) ([80debc8](https://github.com/openai/openai-go/commit/80debc824eaacb4b07c8f3e8b1d0488d860d5be5))

## 0.1.0-beta.6 (2025-04-04)

Full Changelog: [v0.1.0-beta.5...v0.1.0-beta.6](https://github.com/openai/openai-go/compare/v0.1.0-beta.5...v0.1.0-beta.6)

### Features

* **api:** manual updates ([4e39609](https://github.com/openai/openai-go/commit/4e39609d499b88039f1c90cc4b56e26f28fd58ea))
* **client:** support unions in query and forms ([#347](https://github.com/openai/openai-go/issues/347)) ([cf8af37](https://github.com/openai/openai-go/commit/cf8af373ab7c019c75e886855009ffaca320d0e3))

## 0.1.0-beta.5 (2025-04-03)

Full Changelog: [v0.1.0-beta.4...v0.1.0-beta.5](https://github.com/openai/openai-go/compare/v0.1.0-beta.4...v0.1.0-beta.5)

### Features

* **api:** manual updates ([563cc50](https://github.com/openai/openai-go/commit/563cc505f2ab17749bb77e937342a6614243b975))
* **client:** omitzero on required id parameter ([#339](https://github.com/openai/openai-go/issues/339)) ([c0b4842](https://github.com/openai/openai-go/commit/c0b484266ccd9faee66873916d8c0c92ea9f1014))


### Bug Fixes

* **client:** return error on bad custom url instead of panic ([#341](https://github.com/openai/openai-go/issues/341)) ([a06c5e6](https://github.com/openai/openai-go/commit/a06c5e632242e53d3fdcc8964931acb533a30b7e))
* **client:** support multipart encoding array formats ([#342](https://github.com/openai/openai-go/issues/342)) ([5993b28](https://github.com/openai/openai-go/commit/5993b28309d02c2d748b54d98934ef401dcd193a))
* **client:** unmarshal stream events into fresh memory ([#340](https://github.com/openai/openai-go/issues/340)) ([52c3e08](https://github.com/openai/openai-go/commit/52c3e08f51d471d728e5acd16b3c304b51be2d03))

## 0.1.0-beta.4 (2025-04-02)

Full Changelog: [v0.1.0-beta.3...v0.1.0-beta.4](https://github.com/openai/openai-go/compare/v0.1.0-beta.3...v0.1.0-beta.4)

### Features

* **api:** manual updates ([bc4fe73](https://github.com/openai/openai-go/commit/bc4fe73eec9c4d39229e4beae8eaafb55b1d3364))
* **api:** manual updates ([aa7ff10](https://github.com/openai/openai-go/commit/aa7ff10b0616a6b2ece45cb10e9c83f25e35aded))


### Chores

* **docs:** update file uploads in README ([#333](https://github.com/openai/openai-go/issues/333)) ([471c452](https://github.com/openai/openai-go/commit/471c4525c94e83cf4b78cb6c9b2f65a8a27bf3ce))
* **internal:** codegen related update ([#335](https://github.com/openai/openai-go/issues/335)) ([48422dc](https://github.com/openai/openai-go/commit/48422dcca333ab808ccb02506c033f1c69d2aa19))
* Remove deprecated/unused remote spec feature ([c5077a1](https://github.com/openai/openai-go/commit/c5077a154a6db79b73cf4978bdc08212c6da6423))

## 0.1.0-beta.3 (2025-03-28)

Full Changelog: [v0.1.0-beta.2...v0.1.0-beta.3](https://github.com/openai/openai-go/compare/v0.1.0-beta.2...v0.1.0-beta.3)

### ⚠ BREAKING CHANGES

* **client:** add enums ([#327](https://github.com/openai/openai-go/issues/327))

### Features

* **api:** add `get /chat/completions` endpoint ([e8ed116](https://github.com/openai/openai-go/commit/e8ed1168576c885cb26fbf819b9c8d24975749bd))
* **api:** add `get /responses/{response_id}/input_items` endpoint ([8870c26](https://github.com/openai/openai-go/commit/8870c26f010a596adcf37ac10dba096bdd4394e3))


### Bug Fixes

* **client:** add enums ([#327](https://github.com/openai/openai-go/issues/327)) ([b0e3afb](https://github.com/openai/openai-go/commit/b0e3afbd6f18fd9fc2a5ea9174bd7ec0ac0614db))


### Chores

* add hash of OpenAPI spec/config inputs to .stats.yml ([104b786](https://github.com/openai/openai-go/commit/104b7861bb025514999b143f7d1de45d2dab659f))
* add request options to client tests ([#321](https://github.com/openai/openai-go/issues/321)) ([f5239ce](https://github.com/openai/openai-go/commit/f5239ceecf36835341eac5121ed1770020c4806a))
* **api:** updates to supported Voice IDs ([#325](https://github.com/openai/openai-go/issues/325)) ([477727a](https://github.com/openai/openai-go/commit/477727a44b0fb72493c4749cc60171e0d30f98ec))
* **docs:** improve security documentation ([#319](https://github.com/openai/openai-go/issues/319)) ([0271053](https://github.com/openai/openai-go/commit/027105363ab30ac3e189234908169faf94e0ca49))
* fix typos ([#324](https://github.com/openai/openai-go/issues/324)) ([dba15f7](https://github.com/openai/openai-go/commit/dba15f74d63814ce16f778e1017a209a42f46179))

## 0.1.0-beta.2 (2025-03-22)

Full Changelog: [v0.1.0-beta.1...v0.1.0-beta.2](https://github.com/openai/openai-go/compare/v0.1.0-beta.1...v0.1.0-beta.2)

### Bug Fixes

* **client:** elide fields in ToAssistantParam ([#309](https://github.com/openai/openai-go/issues/309)) ([1fcd837](https://github.com/openai/openai-go/commit/1fcd83753ea806745d278a5b94797bbee0f018ed))

## 0.1.0-beta.1 (2025-03-22)

Full Changelog: [v0.1.0-alpha.67...v0.1.0-beta.1](https://github.com/openai/openai-go/compare/v0.1.0-alpha.67...v0.1.0-beta.1)

### Chores

* **docs:** clarify breaking changes ([#306](https://github.com/openai/openai-go/issues/306)) ([db4bd1f](https://github.com/openai/openai-go/commit/db4bd1f5304aa523a6b62da6e2571487d4248518))

## 0.1.0-alpha.67 (2025-03-21)

Full Changelog: [v0.1.0-alpha.66...v0.1.0-alpha.67](https://github.com/openai/openai-go/compare/v0.1.0-alpha.66...v0.1.0-alpha.67)

### ⚠ BREAKING CHANGES

* **api:** migrate to v2

### Features

* **api:** migrate to v2 ([9377508](https://github.com/openai/openai-go/commit/9377508e45ae485d11c3199d6d3d91d345f1b76e))
* **api:** new models for TTS, STT, + new audio features for Realtime ([#298](https://github.com/openai/openai-go/issues/298)) ([48fa064](https://github.com/openai/openai-go/commit/48fa064202a6e4a3e850d435b29f6fe9a1fe53f4))


### Chores

* **internal:** bugfix ([0d8c1f4](https://github.com/openai/openai-go/commit/0d8c1f4e801785728b6ad3342146fe38874d6c04))


### Documentation

* add migration guide ([#302](https://github.com/openai/openai-go/issues/302)) ([19e32fa](https://github.com/openai/openai-go/commit/19e32fa595e65048bb129e813c697991117abca2))
