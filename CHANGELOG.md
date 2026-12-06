# Changelog

All notable changes to this project will be documented in this file.

## [v1.0.0-alpha.8](https://github.com/paroki/domus/compare/v1.0.0-alpha.7...v1.0.0-alpha.8) (2026-12-06)

### ⚙️ API

#### ✨ Features

- implement event check-in, public guest, and capacity API ([53f3120](https://github.com/paroki/domus/commit/53f31206fa57c5193495de2126960cece95fd111))
- add event check-in schemas, crypt signing, and scope cutover ([d85cd1c](https://github.com/paroki/domus/commit/d85cd1c9df5ef9fe51005addf6fa848408a7e6a4))
- add S3 logo and cover support for org and ref paroki ([b9b1a75](https://github.com/paroki/domus/commit/b9b1a75ac50cd17fafe155ec6edb5ab6a60c4087))
- add event recurrence engine, extend endpoint, and MCP tools ([007abf8](https://github.com/paroki/domus/commit/007abf8a61b53c88c8d0385edb45ae976ee55455))
- cut over to cantus setlist and remove daftarlagu and liturgi_lagu ([f5eba1f](https://github.com/paroki/domus/commit/f5eba1f3f2f935e61176e47bc9a3fb27680d6318))
- add cantus setlist schemas, endpoints, and mcp tools ([6d3bb38](https://github.com/paroki/domus/commit/6d3bb38f96219aebceb470f2c8777a769897e50f))
- integrate place with event, ref, and app wiring ([9980493](https://github.com/paroki/domus/commit/9980493b3b407d7408acec3be87052e812b90b6c))
- add place feature with map url resolver and mcp tools ([3f66d2b](https://github.com/paroki/domus/commit/3f66d2b424a5195755961cd527392d69415e731f))
- add Place Ent schema and place_id on Event ([f2a0572](https://github.com/paroki/domus/commit/f2a0572b0bbaccbc7dc5bd105e88b5f145e91ef3))

#### 🐛 Bug Fixes

- rename recurring scope to applyTo and harden extend watermark ([760e9cc](https://github.com/paroki/domus/commit/760e9cc7f50e06002df27a5b98033464d5e6299a))
- update event and liturgi petugas service ([a9c9153](https://github.com/paroki/domus/commit/a9c9153bfb59e0bd3c27f0d9302f3e4016903afb))
- handle duplicate oauth callback requests from mobile pwa ([9132e4f](https://github.com/paroki/domus/commit/9132e4ff4be3c9776c58c4a1ee0053d2a4f0b4b7))

### 🖥️ UI

#### ✨ Features

- add event check-in dashboard, poster, ticket QR, and public pages ([2c6fbc6](https://github.com/paroki/domus/commit/2c6fbc6c9a6adbb73432ed96f715c76f0ad7437b))
- cut over event UI from visibility to scope ([57446c7](https://github.com/paroki/domus/commit/57446c7fca6840c14a5e6ea6d3c178a531ab8e05))
- add S3 logo and cover upload and previews for org and paroki ([28f2333](https://github.com/paroki/domus/commit/28f23331572b75774d8ea20e50bcf52ded75c5ee))
- split home page into kegiatan, tugas, and layanan tabs ([3c56a7d](https://github.com/paroki/domus/commit/3c56a7d46f3f881ca85ce80a5ca59b15626d9d58))
- add Dokumen tab for event notes and attachments ([b05a2c7](https://github.com/paroki/domus/commit/b05a2c7ad31d364d4875e4b8d28bae498c544a50))
- add event recurrence selector and extend series page ([42a85ca](https://github.com/paroki/domus/commit/42a85ca5afb933f28ca867631c33772f4517bd6b))
- add cantus setlist pages, sing view, and MediaViewer onRetry ([13e4df0](https://github.com/paroki/domus/commit/13e4df08bc49eb29303f9c52ae32917da1edb8f1))
- add place feature, gps input, event place picker, and i18n ([e69f148](https://github.com/paroki/domus/commit/e69f14895feeedba725acccaf7d26951df75dd56))

#### 🐛 Bug Fixes

- clarify duty capacity and polish home duties tab ([5262b98](https://github.com/paroki/domus/commit/5262b98c5b57073328c0594ef89c31030a5f80ec))
- add CROSSES_MIDNIGHT Indonesian error message ([5af0a95](https://github.com/paroki/domus/commit/5af0a95f9ef9d5b3707c6857efbe4fbb0cf19e35))
- rename recurring mutation scope to applyTo ([358fde8](https://github.com/paroki/domus/commit/358fde894b5d3a2a0c865ceba62e3f9a407a35f4))
- remove impeccable-live script from root layout ([a98546d](https://github.com/paroki/domus/commit/a98546dfa829cfadc69e7998e1a47026313b35fe))
- add Badge variants and liturgi petugas UI updates ([57da805](https://github.com/paroki/domus/commit/57da80560276fa92edaebc7cfb6a026121ec9a1f))
- use event.removeRsvp i18n key in EventRsvpPage ([1be2394](https://github.com/paroki/domus/commit/1be2394bf26c77499e8a3a8d4a9dcf4ae75d996a))
- fix sticky edit bar, fieldset legends, mobile tabs, and empty state ([c815c76](https://github.com/paroki/domus/commit/c815c76056cfe50cf027400f772972cd8e20493d))
- harden event detail edit, modal, and danger actions ([090b0df](https://github.com/paroki/domus/commit/090b0df9d3badd9e78280e6c4f03c20b6bb75a2f))
- polish EventDetailPage hierarchy, layout, i18n, and clearance ([353e4ff](https://github.com/paroki/domus/commit/353e4ff235fa5eacf28e2bce59583065c73c2d68))
- keep event cancel and delete buttons without danger zone card ([da9913e](https://github.com/paroki/domus/commit/da9913e3979038a3c335e028d85ecf9ed3282cd4))
- move event cancel and delete actions into overflow menu ([dd0e0d8](https://github.com/paroki/domus/commit/dd0e0d819df0560a5e3efd458fd926584c4dcbd8))
- show compact buttons when event note or attachments are empty ([f730f21](https://github.com/paroki/domus/commit/f730f211149f094a40eea51bb4d21e3300433735))
- move event summary into Info tab and streamline header ([694afe1](https://github.com/paroki/domus/commit/694afe1dcae91df1e74bbf51e20fe5f80dd1d72a))
- constrain event page containers to w-full min-w-0 on mobile ([9076525](https://github.com/paroki/domus/commit/90765252b2a95cfad5a5caf2797cd2504aef0edf))
- compact Gabriel dock to 46px avatar FAB on mobile ([e015223](https://github.com/paroki/domus/commit/e015223a5c945aff9bacbc6f2e814a805d01f570))
- harden event attachment modal keyboard and close target ([9b6f7fe](https://github.com/paroki/domus/commit/9b6f7fe46315b288e8bdd011b501549e16d94483))
- remove parish switcher from header ([f15460f](https://github.com/paroki/domus/commit/f15460f3f0d986922db1742dfc55a636cf65e201))
- remove header home badge for single-row mobile layout ([dc28fce](https://github.com/paroki/domus/commit/dc28fceaeba26abb2db58424b13886f8ca846110))

### 📦 Dependencies

- **deps:** update module github.com/anthropics/anthropic-sdk-go to v2 (#307) ([511b3c4](https://github.com/paroki/domus/commit/511b3c455a1ce82cecaaf605d6d5773b9c2083a3))
- **deps:** update github.com/cloudwego/eino-ext/components/embedding/openai digest to 03db0f5 (#306) ([3f2e819](https://github.com/paroki/domus/commit/3f2e819db02afe9b02f5759ce6bb4521e864587f))
- **deps:** update github.com/cloudwego/eino-ext/components/embedding/gemini digest to 03db0f5 (#305) ([ed071fd](https://github.com/paroki/domus/commit/ed071fd4688223d278e4db46508c9e98fe7ba1a8))

## [v1.0.0-alpha.7](https://github.com/paroki/domus/compare/v1.0.0-alpha.6...v1.0.0-alpha.7) (2026-12-03)

### ⚙️ API

#### ✨ Features

- add reusable setlists feature and event linkage ([1860ec0](https://github.com/paroki/domus/commit/1860ec0ec36b5385713b735c663f487504623d31))
- support custom song parts, urutan default, and mcp batch ([2506e16](https://github.com/paroki/domus/commit/2506e16cd507acabda10cf1c3e81e734767c505d))
- support nomor filter in cantus search ([256ca90](https://github.com/paroki/domus/commit/256ca90de9bdd57a27e69bf86fba3bcc97ea50e8))
- add whatsapp group coordinator and wire gowa in app ([644b02b](https://github.com/paroki/domus/commit/644b02b52e41bfdc023c9b7104f0506bd178568f))
- hook event and liturgi reminders to org whatsapp groups ([03e4ac3](https://github.com/paroki/domus/commit/03e4ac340e69e9194c247f85e5de9d02c1dcfc14))
- add whatsapp group agent session and non-sse turn ([c0bf334](https://github.com/paroki/domus/commit/c0bf334aadadc39fa8e8d550dbbed9a65f8dff22))
- add org whatsapp binding, prompt, reminder, and notifier ([bdfc60a](https://github.com/paroki/domus/commit/bdfc60a8c5cd3d33a681a155bed62fe6bc35fb23))
- extend gowa client and mount whatsapp webhook ([d72da79](https://github.com/paroki/domus/commit/d72da79f2d1a68d208dc445dd8013363be623a28))
- add ent schemas for org whatsapp group ([8e7c5d6](https://github.com/paroki/domus/commit/8e7c5d60b3fa555a61c1a86fc21c3f636d444a86))
- add dual-sink slog logging with APP_LOG_FILE ([448182f](https://github.com/paroki/domus/commit/448182f35a73e38cc68a1bf215a3b123cda1725f))
- split whatsapp otp into intro and code messages ([cd94aed](https://github.com/paroki/domus/commit/cd94aed7ae69e484567edf570ca78e396467682c))
- strip whitespace from org invite codes ([07a6a25](https://github.com/paroki/domus/commit/07a6a25805c3fb913f51abd689042654b0be7684))
- add org member liturgy attendance confirmation ([818370b](https://github.com/paroki/domus/commit/818370b42b5705547aa532e05064e6974b976692))
- add PWA cache headers and W3C Web Push ([7b90525](https://github.com/paroki/domus/commit/7b9052576a73ce31aad9628dc942c3f8116c2763))
- replace cantus active with status enum and auto-save drafts ([e1aa390](https://github.com/paroki/domus/commit/e1aa39088ec454914d3d307e855f4526f59938b3))
- refine Gabriel frontdesk prompts and event routing ([e48f05c](https://github.com/paroki/domus/commit/e48f05c8483dd219d55ceee080183e28692c0470))
- add liturgi personal duty listing and substitute response ([a9eca61](https://github.com/paroki/domus/commit/a9eca61bc0b1a1e02820a298928aae9f33df0009))
- use integer code and string slug on organization ([c5dd8b0](https://github.com/paroki/domus/commit/c5dd8b0dfdf1b110c743d5275ccd78e15ba2b7b8))
- use integer kode and string slug on territory tables ([ac561db](https://github.com/paroki/domus/commit/ac561db967676074c3b261fde3cf2d0f0253a5d2))
- add manual master data seed upload API and CLI ([cbfcad9](https://github.com/paroki/domus/commit/cbfcad9de6791c14648cc4fe995f7ea0da277ead))
- auto-register Telegram webhook when saving settings over HTTPS ([bfb7c9b](https://github.com/paroki/domus/commit/bfb7c9bfb89b23a8f26be0767e71dd689ac9ed46))
- add GOWA basic auth and device ID settings ([62514ee](https://github.com/paroki/domus/commit/62514eea6751ed13e616e0747835b481cbb17559))
- add Gabriel skill middleware, onboarding skill, and status ([8d1de3e](https://github.com/paroki/domus/commit/8d1de3e42ee40e40899c1a3616aec09ff3f3a90b))
- enforce activeParokiId during user onboarding ([5da8e46](https://github.com/paroki/domus/commit/5da8e46d810faa5547d287ca44b4e53d512921b9))
- implement native push FCM and APNs with device tokens ([834b080](https://github.com/paroki/domus/commit/834b080492cd1a4330fb3c0346d1581faaafd280))
- add Tauri CORS, Bearer auth, and OAuth exchange ([5fb2c40](https://github.com/paroki/domus/commit/5fb2c4049f1ef64629dfa201e93a15ceaf6ae1eb))
- add cantus PDF partitur extraction and Sesilia MCP CRUD ([dfec076](https://github.com/paroki/domus/commit/dfec0765489ca99dce2dceca7de645c44d954746))
- add agent S3 file upload and multimodal chat attachments ([6c8fc8c](https://github.com/paroki/domus/commit/6c8fc8c21ec3d8f47b87d8c242ff3515ac2adc1c))
- add endFrom filter to event and liturgi search ([0144e67](https://github.com/paroki/domus/commit/0144e676f51d4aa87764724c458c669327bd9b1b))
- add event cover, note, attachments, locationUrl, and ics export ([90b2204](https://github.com/paroki/domus/commit/90b220439133544d2fc61907205fa5f001998d49))
- add recurring event series and single or future scope ([c669f66](https://github.com/paroki/domus/commit/c669f66d541bccb2f4e2b8b2d0aee94f88828385))
- add klerus schema, service, api, and mcp tools ([5a52e7c](https://github.com/paroki/domus/commit/5a52e7c687734075afa254bed553ad20923d2741))
- make umat_referensi global and harden umat search ([7babbcd](https://github.com/paroki/domus/commit/7babbcd131117208093a947ecd7c248fe39eda10))
- add AuditMixin, keuskupan enrichment, and kode search ([1f04eb1](https://github.com/paroki/domus/commit/1f04eb1bbd5ccd22ba64ecd55e0db455f5782ca2))
- allow tenant members to list tenant members ([f646f5e](https://github.com/paroki/domus/commit/f646f5e41d214cac9626019c421b6933475c31a2))
- remove legacy paroki_members and ref territory endpoints ([433f1dd](https://github.com/paroki/domus/commit/433f1dd0d8803dfc7e8cd75857eea04484a261c3))
- upgrade hierarchical session and tenant cutover ([78ee7c9](https://github.com/paroki/domus/commit/78ee7c9939fd55cb5ab9d5fe74ca4dd09c8efb75))
- add tenant schema, authx keuskupan, and tenant API ([c3dbad0](https://github.com/paroki/domus/commit/c3dbad007a34932889fb124edfe67337253f1724))
- add s3x client, S3 settings, and cantus media upload ([18be66f](https://github.com/paroki/domus/commit/18be66fcd0fdfacd3c28265ce9937f93ab2a3904))
- support whatsapp guest invite otp and required onboarding email ([1ebc585](https://github.com/paroki/domus/commit/1ebc58513c3158a0b3a726b2d480edbb87140736))
- disable default email OTP sender when unconfigured ([ca374ec](https://github.com/paroki/domus/commit/ca374ec0cbd9dbea215af31777fe16e6f76e3159))
- support custom and reusable org invite codes ([618922e](https://github.com/paroki/domus/commit/618922ec2ad086ec72fe7eb502388e03c6017c86))
- sort event search by start date ascending ([da0decb](https://github.com/paroki/domus/commit/da0decb5248184d6223a9066902e6926947d7ae0))
- auto-resolve and heal active paroki ([4e767ed](https://github.com/paroki/domus/commit/4e767ed3721bd0718d78885731aa37ad011999e8))
- add agent sub-agents, runtime context, and ui tools ([3906375](https://github.com/paroki/domus/commit/3906375bb9149b1a217c46ca0f4d45290cd500ab))
- add umat ids, encrypted dokumen, and vision verification ([cb02ecc](https://github.com/paroki/domus/commit/cb02ecc4aa1d8b1541be73ff9ca35cf7c8beb9a1))
- extract umat lookups into umat_referensi ([b92464e](https://github.com/paroki/domus/commit/b92464eae93009bcc390320b2a2b9a9fc1d1e867))
- implement liturgi petugas, lagu, notifications, and mcp tools ([9079223](https://github.com/paroki/domus/commit/90792237426c9b70ca70c570da3a0c8a24eb1756))
- implement liturgi core schemas, guards, and endpoints ([2a75ee4](https://github.com/paroki/domus/commit/2a75ee47a3cb6c226b9d9ed4d5785081aeb4564c))
- implement global cantus catalog and mcp tools ([290ebe8](https://github.com/paroki/domus/commit/290ebe88a6f349ceee651ade141560caf62f0684))
- add cantus schema and users.cantus_admin with casbin sync ([a995033](https://github.com/paroki/domus/commit/a9950333cf9294017261b238a2813ce50f434afb))
- add notification dispatcher, event triggers, and reminders ([b353a26](https://github.com/paroki/domus/commit/b353a2614bfac8ae1fbff2b8674f69d6eb886a45))
- add Web Push subscriptions, VAPID bootstrap, and channels ([5fcc68c](https://github.com/paroki/domus/commit/5fcc68c9bbe734c5568a784888c915bd3fe43f5a))
- add pushx RFC 8291 and 8292 Web Push engine ([e600d67](https://github.com/paroki/domus/commit/e600d67ddd7226437235a1b4767e56b244096ff5))
- serve sw.js and manifest.webmanifest with no-cache headers ([2976712](https://github.com/paroki/domus/commit/2976712a7ee1b716a4dc25821a44104d35280f35))
- add users.timezone field, validation, and user_get_me ([ec1a347](https://github.com/paroki/domus/commit/ec1a347eaf51dec2a3306bf7303cad3ce95836b0))
- add org_jabatan hierarchy, umat lookup, and auto-sync ([3b73484](https://github.com/paroki/domus/commit/3b734845f747cfde34e4de00cfb1852645c4ea86))
- replace ref.Period with org_periode and slim org members ([df89491](https://github.com/paroki/domus/commit/df89491115111548278b35bd4035441b6b632a35))
- add umat sakramen endpoints and PII-masked MCP tools ([fe74566](https://github.com/paroki/domus/commit/fe745669303fa70cf4ded7861e6f64ddd9960b7d))
- implement keluarga and umat CRUD with PII encryption ([834ed5f](https://github.com/paroki/domus/commit/834ed5fc1849c2d74790757501fa48bd95af9cdc))
- add umat schemas, RBAC, and ref guards ([b389720](https://github.com/paroki/domus/commit/b38972043f7c20debd5679b846dbdb370466231d))
- implement event_lagu schema, CRUD APIs, and MCP tool ([9f88e6f](https://github.com/paroki/domus/commit/9f88e6f36d81ae497cd3efeb839de5340d3c14b3))
- implement event_petugas schema, RBAC, and MCP tools ([d496701](https://github.com/paroki/domus/commit/d4967010a3f25e25e47417752f19f2648cda0bbc))
- add dynamic events.jenis backed by event_type lookup ([d0eeb23](https://github.com/paroki/domus/commit/d0eeb23d7ac514edd4cef8e1ed5e3c9d216e19a0))
- support parish-level events, open RSVP, and paroki.timezone ([ea62fb1](https://github.com/paroki/domus/commit/ea62fb19220624d9749780608f57b55fb3b9f803))
- enrich paroki schema, validations, and delete guards ([598eb44](https://github.com/paroki/domus/commit/598eb445c3d57613d461117200980b6ec265deca))
- add kevikepan and civil territory APIs ([19a6788](https://github.com/paroki/domus/commit/19a67880ec9bdea255c6f6b05d230e3a2e27ee0c))
- add personal access tokens schema, service, and endpoints ([a7c7086](https://github.com/paroki/domus/commit/a7c708635231c8ae6d0ec3357d967377319b3c4b))

#### 🐛 Bug Fixes

- point event and liturgi notification links to event page ([bc47d6a](https://github.com/paroki/domus/commit/bc47d6a95a9e6cbb6c5b132aac75bd5c33a43a18))
- include field details in validation error string ([2ab9ff3](https://github.com/paroki/domus/commit/2ab9ff307ee66acfb83814ac38339c1760a0e96f))
- map gowa invalid JID error to ErrWhatsAppNotRegistered ([b30ce88](https://github.com/paroki/domus/commit/b30ce8814d5fd0b4a916d36fb06520d756c3de4c))
- document valid org jenis values in rafael prompt ([1416ca4](https://github.com/paroki/domus/commit/1416ca4d687f7836ca7877eb1d0015a0a855321c))
- preserve agent attachments and tool notes across turns ([fb8620c](https://github.com/paroki/domus/commit/fb8620c1aedadb207dfa46948747e2508f9f33a9))
- harden agent chat tools, memory search fallback, and validation ([c31fd01](https://github.com/paroki/domus/commit/c31fd0153154193119ae9f25a7d4ae667a4e66a1))
- harden klerus validation, scope guards, and ref sync ([ab3ccea](https://github.com/paroki/domus/commit/ab3cceabba5a6b1f7f3e9949274e4205be1c43c3))
- harden liturgi reminders, substitute tx locks, and query guards ([8868808](https://github.com/paroki/domus/commit/88688082300abc94c63311e8c77341b46b984c90))
- enforce s3Key allowlist, SSRF guards, and reactivation race ([de0686a](https://github.com/paroki/domus/commit/de0686ae21f82401cacb9c281dfadb0c88afebf4))
- harden event security, series, reminders, and liturgi decoupling ([8269c4b](https://github.com/paroki/domus/commit/8269c4b5ed44157aae82676638fda315847ab899))
- add missing event and rsvp indexes ([c393f90](https://github.com/paroki/domus/commit/c393f9069497045b6bd809d59e0422c115ffbb70))
- harden org queries, delete tx, and is_current index ([7dda122](https://github.com/paroki/domus/commit/7dda122f5016180762000c875cdef4954fef1bfe))
- decouple org check, add umat keyset indexes, and guard verify ([409bcfa](https://github.com/paroki/domus/commit/409bcfa2c79127d277c7d58c2c0f8f9f78173623))
- enforce tenant guards on channel and delete ([de63dc8](https://github.com/paroki/domus/commit/de63dc8612d3601bd00be099896979f14e12f2e0))
- scope event_list MCP tool to caller parish and orgs ([60b591c](https://github.com/paroki/domus/commit/60b591c0376c324bd29c4ac4e5ce69949fa5888b))
- serve SPA index.html directly to prevent stale 304 ([07d32b0](https://github.com/paroki/domus/commit/07d32b0fb84640c96c12ed36168a6fa3bebb0ae1))
- preserve custom push channel notification on empty VAPID settings ([2e78342](https://github.com/paroki/domus/commit/2e78342b1d49af7f85459c595801b7f881941902))

#### ⚡ Performance Improvements

- optimize ent schema indexes and mark sensitive fields ([61fcf74](https://github.com/paroki/domus/commit/61fcf746d2e4dc1ed0efc413963873d05aef4771))

### 🖥️ UI

#### ✨ Features

- add reusable setlist CRUD and universal event setlist tab ([3a02f0a](https://github.com/paroki/domus/commit/3a02f0a0b1f70924de2efda3974980ebf32b5dd4))
- unify event and liturgi detail and create views ([d534e95](https://github.com/paroki/domus/commit/d534e95dffb8b658d05b71399a8d626a99f093ab))
- move mass edit to dedicated page and drop summary tab ([e07083b](https://github.com/paroki/domus/commit/e07083bc90788b7976a6374120e1bd4e65ae0431))
- merge RSVP summary into LiturgiDetailPage header ([c052b18](https://github.com/paroki/domus/commit/c052b18b7a99a89104faa91bf02f38c615b870ca))
- redesign LiturgiDetailPage with 3 tabs ([62690ad](https://github.com/paroki/domus/commit/62690ada7c6c4743dff69a9e6e09b655ec9753ca))
- add pater noster, custom song part, and urutan display ([fe98536](https://github.com/paroki/domus/commit/fe9853605f8ac943db66208ef02a96bd5e5ff8b8))
- add org whatsapp group management section ([2a7de9e](https://github.com/paroki/domus/commit/2a7de9e084d2a95fce6c0bb56a31450564a89c26))
- restore oauth login option for existing users ([e485846](https://github.com/paroki/domus/commit/e485846909b13ee973dd76f3d606cf1477927a5d))
- refine login wizard, invite validation, and WA error mapping ([a44bb56](https://github.com/paroki/domus/commit/a44bb56d7248c6cab32c42e0457842ac37ce50a7))
- redesign login as 2-step whatsapp-only otp wizard ([1a83a2d](https://github.com/paroki/domus/commit/1a83a2d6163a9edda4b0accc4d94d808cf579287))
- strip whitespace from invite code inputs ([4eddcec](https://github.com/paroki/domus/commit/4eddceca27bbf290ddac8b23ea2448a2565e9265))
- support org member liturgy attendance confirmation ([e25f016](https://github.com/paroki/domus/commit/e25f01619b9d0d9b8ab5e4384e3943ab6bbe79b8))
- polish agent workspace, dock, sidebar, and i18n ([f8f51b2](https://github.com/paroki/domus/commit/f8f51b2299ebfa424c645f7c3de1c98f4eaff58f))
- redesign org detail page with tabbed workspace ([0f944b2](https://github.com/paroki/domus/commit/0f944b2477056a7b9d4c58a07400c8b24d361b03))
- add installable PWA, offline read-only, and Web Push ([52c8a8a](https://github.com/paroki/domus/commit/52c8a8a7f26488ca3f9e2e8aa723fe7aea4c7129))
- add shared MediaViewer and integrate in cantus and event ([0e6e136](https://github.com/paroki/domus/commit/0e6e1360e568bb89e9817cd8da40c94d9407276b))
- use cantus status draft and published filter and badges ([9da5bb0](https://github.com/paroki/domus/commit/9da5bb02574bc62d33de63d15492993cd8927c13))
- make AI agent model selector searchable via Combobox ([28dded5](https://github.com/paroki/domus/commit/28dded57366d64cdeff65ddb49d937f61be389db))
- add PhoneInput component with +62 3-4-rest formatting ([dfdf052](https://github.com/paroki/domus/commit/dfdf052008b9bc08569ba2d09e1fa279311029d8))
- use manual DateInput for user, umat, and klerus ([c5e7fa3](https://github.com/paroki/domus/commit/c5e7fa3a4058f8c0e641a8cfb9e3c75e6a120ce9))
- display specialist team cards in empty chat ([3567f61](https://github.com/paroki/domus/commit/3567f61eba661c69fd3fb0166359b57b750ac23d))
- polish Gabriel chat dock, timeline, and avatars ([9e61ce7](https://github.com/paroki/domus/commit/9e61ce7ca5c7008668e01274e7738b2f6ac2b08a))
- support integer code and string slug in org pages ([d2bb25e](https://github.com/paroki/domus/commit/d2bb25e9900343db708f1ba15a08272045d9eee3))
- add searchable Combobox component ([623d13f](https://github.com/paroki/domus/commit/623d13f50eee7faa0cd210373eee82c29deb49a9))
- support integer kode and string slug in ref and tenant forms ([239a0a1](https://github.com/paroki/domus/commit/239a0a1b861d10e14dee353eb56aef33aa559c2b))
- add superadmin seed upload page with live progress ([374ca0f](https://github.com/paroki/domus/commit/374ca0f9d2f8d0222c10637dfecf176fd86205b7))
- unify home liturgical duties and events feed ([17106d1](https://github.com/paroki/domus/commit/17106d101241a72de6dddd92deb09990c21f9fa4))
- add Paroki selector and Gabriel AI step to onboarding ([5933672](https://github.com/paroki/domus/commit/5933672008b2193dccaadae240e2e03d6b8fa546))
- retire PWA layer and add DeviceNotificationCard ([19fe045](https://github.com/paroki/domus/commit/19fe0458d8f9042bec772fc272df54e5177443c0))
- add Tauri Bearer auth, OS keyring storage, and OAuth deep link ([49509a5](https://github.com/paroki/domus/commit/49509a53e806101e80ff8eb099fc725151877159))
- add tauri v2 shell and configurable server url ([dac5c36](https://github.com/paroki/domus/commit/dac5c36311299a2d4f408ecfe943e025f1798361))
- add agent chatbox file upload and attachment chips ([442b5c0](https://github.com/paroki/domus/commit/442b5c0352bb99891e440deed0558b2985be86fd))
- add HomePage Event Feeds and Menu tabs ([c654f62](https://github.com/paroki/domus/commit/c654f62a2f08bb01fa4054357696a1235c0f5a26))
- add event cover, note, attachments, locationUrl, and ics download ([fef3ea3](https://github.com/paroki/domus/commit/fef3ea3da3e03b778b4b56d8703569c8b0562a34))
- add recurring event form, badges, and scope selector ([7afb0e4](https://github.com/paroki/domus/commit/7afb0e486c91e7602b8a756e65f85c3ef8499744))
- implement klerus inductive ui and shortcuts ([3d0f6d9](https://github.com/paroki/domus/commit/3d0f6d978f7d42349e161f8762367aa75c04be98))
- update kamus referensi umat UI for global dictionary ([6e4b1fb](https://github.com/paroki/domus/commit/6e4b1fb22b85774a0b77bf0a6a859cf26ad549d3))
- enrich Keuskupan and Kevikepan forms ([32370a3](https://github.com/paroki/domus/commit/32370a3e635fa47eb11e942d7346bb324590ddbb))
- remove legacy settings paroki routes and ref paroki-admin ([0946600](https://github.com/paroki/domus/commit/09466002a5d2d8b1c2e5ca37cc6ed3b806ea1c6e))
- build tenant workspace, switcher, and 4-scope users ([f6b5ba8](https://github.com/paroki/domus/commit/f6b5ba8723a1ceb0e5cdc5a52263dc28fc817f93))
- add S3 Storage settings page and cantus S3 upload UI ([10ea9cc](https://github.com/paroki/domus/commit/10ea9cc6fc40f9d3ff512442b3cdd1e81c63a66b))
- support whatsapp invite otp and required onboarding email ([431c3c8](https://github.com/paroki/domus/commit/431c3c841ea88795d48e85faa785c4fe0e9fa87f))
- select login OTP channel in email, whatsapp, telegram order ([4cd7336](https://github.com/paroki/domus/commit/4cd73366971b9c9a029ee11783ebe3fb5290d14f))
- support custom invite codes and code-based org joining ([6298977](https://github.com/paroki/domus/commit/6298977126408b5f5435c2bdad46064f80bc3f17))
- default events page to user organizations ([8e0f0d6](https://github.com/paroki/domus/commit/8e0f0d685abecb32f992d7a33c88c8452f27ace0))
- refine umat filters, 3-step KK wizard, and detail cards ([f16ce2a](https://github.com/paroki/domus/commit/f16ce2a7162a5c5f17f6ba2e0c92aeff0f9bb625))
- refine event directory, create route, and read-first detail ([cab2212](https://github.com/paroki/domus/commit/cab22129a463fc2a54c6166fa0898c9e04f31d8f))
- refine org pages with inductive ui and dedicated routes ([395e473](https://github.com/paroki/domus/commit/395e47373a711f3952a8ac02b86429ccde0c725a))
- refine system settings with inductive UI and AI provider routes ([a4e5b93](https://github.com/paroki/domus/commit/a4e5b9346cea90d335c871363ce235ce91f8281f))
- refine wilayah, sipil, and lookup pages for IUI ([663aff0](https://github.com/paroki/domus/commit/663aff09206f18ffa59ae95bdbe69e4e07b647ea))
- refine gerejawi and paroki UI, remove inline members ([faee602](https://github.com/paroki/domus/commit/faee60251b8bc42cc46a934d9fb13a31fa41a393))
- refine user directory, creation, and detail pages with IUI ([5038653](https://github.com/paroki/domus/commit/50386534e8be4f181f20878050d3c21f02150a91))
- refine login, onboarding, and me pages with inductive ui ([f146d13](https://github.com/paroki/domus/commit/f146d13360a7c1a21e4043f49c9c1d0b8a08c081))
- refactor agent memories to inductive routes and mobile ergonomics ([b6ab0c3](https://github.com/paroki/domus/commit/b6ab0c3eaa7857786cc6eddc0e68e9a5f90f0f6c))
- add global collapsible AgentBottomDock in AppShell ([903730e](https://github.com/paroki/domus/commit/903730eaf5f87e3d916bf0939906266e92adfa7f))
- render internal links and interactive question and navigate cards ([f6e6d2c](https://github.com/paroki/domus/commit/f6e6d2caaad49fddca968808132191ddb5740aee))
- extend agent types, safe URLs, SSE frames, and meta parsers ([8c9957b](https://github.com/paroki/domus/commit/8c9957b5e5e654ff95b3aada4e366a7db0f84b41))
- add yosef, gregorius, sesilia agent settings and i18n ([71defe0](https://github.com/paroki/domus/commit/71defe040c963d8789a513635d66834fa8236075))
- regenerate openapi schema types for agent chat context ([74c39e8](https://github.com/paroki/domus/commit/74c39e8dcaacc67aea813379e07a98c2698f4a1e))
- show nomor induk and nomor registrasi on umat pages ([f1a2182](https://github.com/paroki/domus/commit/f1a2182b79820a31d6686f3e76c4e96c6e2064d6))
- add self-verification wizard and data umat card ([e82da58](https://github.com/paroki/domus/commit/e82da58336dea5ccbc78e3d3e004d178d15e1066))
- add client-side image compression utility ([e814a28](https://github.com/paroki/domus/commit/e814a2854425c98986790d472c8106349070b5bd))
- add umat referensi API client, model, and pages ([ba834b4](https://github.com/paroki/domus/commit/ba834b44786ec5680ccc4fdebe3672fd37d42a27))
- add liturgi detail page and sub-form routes ([29d0f21](https://github.com/paroki/domus/commit/29d0f217abf6cfd60f236d6003e33a22dabe2014))
- add liturgi detail helpers and cantus search query ([e5c99c3](https://github.com/paroki/domus/commit/e5c99c354055cd822a44345df48e5976f6e84197))
- add liturgi api layer, schedules, create, and ministries pages ([d7a5dfc](https://github.com/paroki/domus/commit/d7a5dfce1a5e466bb176a2c00c8ba423fe13201e))
- add liturgi shortcut card on misa event detail ([52a0b62](https://github.com/paroki/domus/commit/52a0b62316a9ec84db94a4b20459ad469329b0b5))
- update ref lookups and add liturgi:admin delegation ([4a39cf7](https://github.com/paroki/domus/commit/4a39cf70c6add3dccdbcd6e003efc8a468cd5ae9))
- add cantus 3-step creation wizard and 5-section detail page ([c326634](https://github.com/paroki/domus/commit/c3266348d06632b88613862a8fd257e0a7e76443))
- add cantus validation, kredit helpers, and forbidden card ([33e74e7](https://github.com/paroki/domus/commit/33e74e7f1b5b92e6a838f961a10bd38364c78797))
- add cantus api layer, model, launcher, and song directory ([895dc56](https://github.com/paroki/domus/commit/895dc56a8dc8b146e184419c723ae9d027f48b57))
- add cantus:admin delegation in users directory and detail ([6f9aebb](https://github.com/paroki/domus/commit/6f9aebb367f89a51d8715076125141ba8064516d))
- establish mobile-first foundation and PWA safe-area alignment ([e40f24c](https://github.com/paroki/domus/commit/e40f24c4cec5217367d9f4098b113e72a220cb07))
- wire Web Push subscription and channel toggles on profile ([b2278ad](https://github.com/paroki/domus/commit/b2278ad682c73fae72f9abc19db6473f7258b6b7))
- add PWA manifest, minimal service worker, and install UI ([945a551](https://github.com/paroki/domus/commit/945a551e18287f3e12b6b3854fbee566bc5645d3))
- add timezone helper and selector to onboarding and profile ([abc95ad](https://github.com/paroki/domus/commit/abc95ad02027fa86718c2ba942af2438eca8f502))
- build org_periode and org_jabatan IUI and finish ref cleanup ([662c1c0](https://github.com/paroki/domus/commit/662c1c0f203c3288891ea663db87ba437f9babda))
- remove ref.Period UI and slim org member and invite views ([e0434f9](https://github.com/paroki/domus/commit/e0434f950aa099ec0cf9a4b8780e5362336960e7))
- add umat wizard, detail section cards, and sakramen forms ([da69962](https://github.com/paroki/domus/commit/da699620ce132055df1d5a2ca55d2911757eb710))
- add umat:admin delegation and IUI keluarga and umat directory ([504ac49](https://github.com/paroki/domus/commit/504ac49ea33d65553c42c1ed06006bf9088d461c))
- add event_song_part lookup and Daftar Lagu UI ([7710e9f](https://github.com/paroki/domus/commit/7710e9f4a16a07ead8e9fa7dfca163e3753bf560))
- add event_role lookup and Petugas Pelayanan UI ([10397c4](https://github.com/paroki/domus/commit/10397c48688ed6797002f2b99e157396b182f01f))
- add event_type lookup category and jenis UI controls ([2d12406](https://github.com/paroki/domus/commit/2d1240650962d3f898bacca6e5caf9ff1948fdda))
- support parish-level events, open RSVP, and paroki timezone ([df21894](https://github.com/paroki/domus/commit/df21894c17ffad4fcfb37d1151fc8102e78f8e3b))
- add kevikepan, sipil, and enriched paroki IUI ([8393b86](https://github.com/paroki/domus/commit/8393b86e9a71e0a9e60b0bf98ca7e4005210761f))
- consolidate settings IUI hubs and redesign ref UI ([2b8ece5](https://github.com/paroki/domus/commit/2b8ece5d59413f4bb8510e2f18f98703f9a553a2))
- add personal access tokens panel on profile page ([d4bb2d7](https://github.com/paroki/domus/commit/d4bb2d7803139856f79467691ea711cce647bea0))

#### 🐛 Bug Fixes

- align liturgi and home feed links to unified event detail ([f93877f](https://github.com/paroki/domus/commit/f93877fbe690c7097b249d811e8a3f0a9a453b02))
- fix audit contrast, tokens, inputs, and typography ([56bcdc2](https://github.com/paroki/domus/commit/56bcdc25ef267e05b274e09480adeda2a05a8df2))
- simplify liturgi detail header and petugas add button ([a4e0dc4](https://github.com/paroki/domus/commit/a4e0dc4594d95a6e65070d789c4fd5eb2dc42a6d))
- refine liturgi UX, tab lagu, and critique findings ([47b25f7](https://github.com/paroki/domus/commit/47b25f708cdc5faae85f41f34e2d9e066629b6a8))
- harden, distill, layout, and polish liturgi critique fixes ([a758e27](https://github.com/paroki/domus/commit/a758e2774231570ab44697a6c8eb14ae05855f65))
- harden liturgi a11y, i18n, and type scale ([b14c9dd](https://github.com/paroki/domus/commit/b14c9dd0fd675a14de673287bb472e9fa35d46a5))
- fix liturgi detail a11y, nested cards, and mobile layout ([f56102e](https://github.com/paroki/domus/commit/f56102ef8c4c39ad9a31aa50d78197bc2fa3a227))
- improve onboarding biodata and Gabriel AI step UX ([e09c1aa](https://github.com/paroki/domus/commit/e09c1aa788a8552962a4d2fda5669cdb15845d49))
- keep raw invite code input before api sanitization ([132bd0f](https://github.com/paroki/domus/commit/132bd0f0fbb1401a68f1dd2c4c85fde09706bde1))
- keep me query on 401 cache clear to prevent refetch loop ([3186f9c](https://github.com/paroki/domus/commit/3186f9cd817d93fca13acdcded2406cbbe0ad3b1))
- resolve remaining typecheck errors in klerus, user, and query-client ([3918fda](https://github.com/paroki/domus/commit/3918fdaa15ace9a76f3a8f96420a3fb1521c5a61))
- merge duplicate home feed events and redirect RSVP and duty ([1655768](https://github.com/paroki/domus/commit/165576876e0d21d893284ddf38aa59e44cb806a5))
- group interleaved parallel sub-agent timeline entries ([04bfddb](https://github.com/paroki/domus/commit/04bfddb75d1d257bcb3d54b6255011efef939cca))
- prevent ORB block on external header avatar ([5a5bd92](https://github.com/paroki/domus/commit/5a5bd927595ada70152d87bd77464ae4bf21370d))
- fallback header avatar initials when image fails ([4ad6edf](https://github.com/paroki/domus/commit/4ad6edf8e3749bb033257261b43b64bbf2be748b))
- wait for query cache restore before auth redirect ([141ea67](https://github.com/paroki/domus/commit/141ea67e44805800487e2520af438cfcecb6ee35))
- render liveTransfers during subagent streaming ([4a334db](https://github.com/paroki/domus/commit/4a334db4b4083d04b009a3604a74a372835e04b8))
- resolve SSE error codes and add klerus dock label ([e1306ee](https://github.com/paroki/domus/commit/e1306ee7197532f598455c2ab30974e3b7afc951))
- add localized INVALID_URL and MEDIA_URL_OR_KEY_REQUIRED messages ([e8d6fec](https://github.com/paroki/domus/commit/e8d6fecd5c1777d22cf14af33c559c4638eeff1a))
- send option label instead of raw value in agent question chips ([a03c013](https://github.com/paroki/domus/commit/a03c013f0b792ece065572208922c9c7e6d99df6))
- include paroki-wide events in home feed ([2f3a6f2](https://github.com/paroki/domus/commit/2f3a6f2ee5aa7e9655e8dbae2283cb394897af83))
- filter home event feed to user orgs only ([5005ba4](https://github.com/paroki/domus/commit/5005ba42b6a0c2060b242611db0efd17308ad39e))
- harden and polish onboarding flow ([1377840](https://github.com/paroki/domus/commit/1377840dccf0f9323692af539b6e5517f23f48ca))
- polish login UX, accessibility, and server switcher ([c3943aa](https://github.com/paroki/domus/commit/c3943aad3660c55e3c47c30eb6a8de9cecca3930))
- add focus-visible ring to shared buttonClass ([00afb3a](https://github.com/paroki/domus/commit/00afb3a645fb77ec99d827d5c0e4b60db37ae66b))
- polish event detail page UX, accessibility, and copy ([4e13e92](https://github.com/paroki/domus/commit/4e13e92d8a661cb6311f82db1c1b1f85f8026b8e))
- polish home event feeds, header, and parish hints ([4e747e0](https://github.com/paroki/domus/commit/4e747e067d0aec832c50981a8fb1c82ea4fc505e))
- polish event directory and rsvp actions ([c8ff881](https://github.com/paroki/domus/commit/c8ff881aa7f151cda311d7bdce7fa8d41c3c0f0c))
- polish shared button, card, and confirm dialog ([959ddac](https://github.com/paroki/domus/commit/959ddacfe1fb209663e243e06ec71f25e6567581))
- allow skipping Gabriel AI onboarding step ([dfaa142](https://github.com/paroki/domus/commit/dfaa1428991473893c59f7861f49130f6a0828f6))
- preserve userPreview state and link tenant workspace ([0eba63d](https://github.com/paroki/domus/commit/0eba63d771f31ef405864c54d0381756502bed87))
- align session switch types with OpenAPI schema ([1232618](https://github.com/paroki/domus/commit/1232618d4129d075372033d08d46d30a7ad8c448))
- polish onboarding clarity and recovery ([050ae70](https://github.com/paroki/domus/commit/050ae70cf74f8dfb1b53ff819b9ecc4ba0dee6ac))
- harden and clarify user onboarding ([48e0bd2](https://github.com/paroki/domus/commit/48e0bd27fd36cd3e42f863b1914602bfd3183713))
- refine user onboarding flow and copy ([af81f2c](https://github.com/paroki/domus/commit/af81f2c69de654d976e5930c06488901107af3be))
- improve home launcher, header menus, and agent dock ux ([30b4472](https://github.com/paroki/domus/commit/30b44721d8a8be6d54f2b07fd07c9774ac116876))
- polish app launcher metadata, copy, and pwa banner ([d3ed811](https://github.com/paroki/domus/commit/d3ed811b066611ad732fe15309b1175d1ba3a2cb))
- prevent stale session refetch race during agent SSE stream ([e167d59](https://github.com/paroki/domus/commit/e167d59f76149a8cfe069fd67fd0d99f641cc86b))
- reserve bottom dock clearance and read meta.navigation ([ef7cc60](https://github.com/paroki/domus/commit/ef7cc600bb95ab055552d0fb11f7a7134a0c751a))
- hide Tambah Petugas button while form is open ([c4dedd8](https://github.com/paroki/domus/commit/c4dedd876101f8b6d9172f24b980e40894d88b14))

### 📦 Dependencies

- **deps:** add webpush-go and query persist packages ([1607cc7](https://github.com/paroki/domus/commit/1607cc7e1d3d0643c70be171f693402237cf037f))
- **deps:** add pdfjs-dist for client-side pdf rendering ([cd03383](https://github.com/paroki/domus/commit/cd03383552445a6e23b54a7a3f97a5fd1c9696fd))

## [v1.0.0-alpha.6](https://github.com/paroki/domus/compare/v1.0.0-alpha.5...v1.0.0-alpha.6) (2026-11-25)

### ⚙️ API

#### ✨ Features

- add eino multi-agent supervisor, mcp bridge, and sse chat ([5b17a9c](https://github.com/paroki/domus/commit/5b17a9ce59c11b6a08bb773481826758e6c38878))
- add eino factories and session and memory crud api ([056cf30](https://github.com/paroki/domus/commit/056cf30025d6e094e997638b59b53724e7909148))
- add agent session, message, and memory schemas and rag repo ([9720e06](https://github.com/paroki/domus/commit/9720e06453e9dc25b4b6cd35c4d52621b696c49c))
- add ref and user mcp tools and wire agent sql and mcp ([a84fb98](https://github.com/paroki/domus/commit/a84fb98e08a2bd1322475ffb72cda0644017e2fb))
- add agent permissions, settings, and 4xx error mapping ([3a53020](https://github.com/paroki/domus/commit/3a530200c2439a5ca7710061e7304e87f9559c1e))

#### 🐛 Bug Fixes

- wait for cancelled stream wind-down before locking session ([56565ed](https://github.com/paroki/domus/commit/56565edb4b0f78c41a4effe7bf0b997906fa8df9))
- emit tool output in SSE and stabilize agent stream ([0d7e860](https://github.com/paroki/domus/commit/0d7e860277ed7c7a6bc084d69eecf16362e9812d))
- accept YYYY-MM-DD and document event_list schema ([9999a69](https://github.com/paroki/domus/commit/9999a69867f33d46069d6d5247b62b89fa98a9db))
- support chat retry without duplicating user message ([7f94eb9](https://github.com/paroki/domus/commit/7f94eb9c55bc5eac9f1df9d7a81252057c4c7594))

### 🖥️ UI

#### ✨ Features

- polish agent chat UX with copy, prompts, and inline confirm ([672ec52](https://github.com/paroki/domus/commit/672ec52188dcb41582de3fa417f178b5d2936c20))
- add verbose mode and tool error display in agent chat ([8f7c6b6](https://github.com/paroki/domus/commit/8f7c6b667f83af7ed59272b0c76b769d3cfb350f))
- implement ai assistant workspace and clean up shell header ([8c4ab39](https://github.com/paroki/domus/commit/8c4ab39fe832ba1d46a945e327f7bd341228625d))
- add ai-agent settings page and launcher tile ([461d998](https://github.com/paroki/domus/commit/461d998b35884dd5ca998a1da552c6599ce7d3e6))

#### 🐛 Bug Fixes

- add retry action for failed or unanswered agent chat ([028ce26](https://github.com/paroki/domus/commit/028ce264f9568fb38d438ba7554c14ec683f29b2))

### 📦 Dependencies

- **deps:** update dependency @cucumber/cucumber to v13 (#165) ([cf342a1](https://github.com/paroki/domus/commit/cf342a1d746b61167091858a41d33f3779123b21))
- **deps:** add react-markdown for safe agent markdown rendering ([fdfbe4b](https://github.com/paroki/domus/commit/fdfbe4b829e24924fbe53f205d53cc5feb357e7d))
- **deps:** replace genkit with eino model and embedding sdks ([d14d791](https://github.com/paroki/domus/commit/d14d791caa06e44fdb409e9a060c8e17e789a184))
- **deps:** remove unused a2ui and markdown packages ([173d37d](https://github.com/paroki/domus/commit/173d37dd3aa68d1728928cfced85f648987844b0))
- **deps:** update dependency atlas to v1.4.0 (#164) ([82558d4](https://github.com/paroki/domus/commit/82558d496e70f689280b857a3fd0050c36da9e70))
- **deps:** update dependency typescript to v7 (#166) ([c32dd3c](https://github.com/paroki/domus/commit/c32dd3c22dd015ba3c007690e3d1ef755e41ab68))

## [v1.0.0-alpha.5](https://github.com/paroki/domus/compare/v1.0.0-alpha.4...v1.0.0-alpha.5) (2026-11-23)

### ⚙️ API

#### ✨ Features

- add a2ui v0.9 web prompt instructions and block sanitizer ([f09ac9d](https://github.com/paroki/domus/commit/f09ac9d0d4becf59887426b56e89e5cbb3c90233))
- add org_create MCP tool for parish admins ([4311ed3](https://github.com/paroki/domus/commit/4311ed31b251ec1f9e46ef03abfa72f5f64f3be3))
- handoff directly to specialist on delegation ([3892998](https://github.com/paroki/domus/commit/38929986b35e344d25918997e972faa2a8c30a7c))
- support continuing interrupted agent chat turns ([83cc776](https://github.com/paroki/domus/commit/83cc776d3d8d4e91912f594bb6d1f8cb9eef325e))
- allow emoji and unicode characters in agent prompts ([8e225eb](https://github.com/paroki/domus/commit/8e225ebcd2671d0b76b72d4a56b54a9b271d95fa))
- support multi-config LLM providers with UUID binding ([9e71463](https://github.com/paroki/domus/commit/9e71463720f05ca5fc3ff676e437395d86f655fe))

#### 🐛 Bug Fixes

- inject Casbin user roles into agent system prompt ([31c8111](https://github.com/paroki/domus/commit/31c81119cdc5f84951e5ed9c223b0122c475a93b))
- instruct Gabriel to delegate silently ([71b1275](https://github.com/paroki/domus/commit/71b127578ab228ad65e15f8a1315b6ac7a9f07b3))
- add ErrProviderOverloaded sentinel for upstream 5xx responses ([8a10293](https://github.com/paroki/domus/commit/8a10293304b69ee2c393decef546e5ed03fa717e))
- normalize Gemini type arrays and separate provider error sentinels ([bf11e65](https://github.com/paroki/domus/commit/bf11e65cd17036650b5ab6281a456c7b4f3a85a0))
- disable Fiber WriteTimeout and add SSE keepalive for agent chat ([f5d5383](https://github.com/paroki/domus/commit/f5d538357eb80697aa273456a1a85e21c2a50c1b))
- log agent SSE stream errors and preserve provider details ([93c4690](https://github.com/paroki/domus/commit/93c469072a23e628129dd569856b7c2c3009ad8a))
- capture all 5xx errors in sentry middleware ([0b5b4d9](https://github.com/paroki/domus/commit/0b5b4d911ce17a74d74c95cd10405b1c24f26a44))
- return 400 for unavailable AI provider ([d5e84f7](https://github.com/paroki/domus/commit/d5e84f7b8cd00ca265e7999487aa86b6045c5da1))
- skip unavailable errors in sentry middleware ([0d53b43](https://github.com/paroki/domus/commit/0d53b43042bbcfdfa2165e90b59c70cd9b4c7ba2))
- skip 4xx errors in sentry middleware ([edcbe84](https://github.com/paroki/domus/commit/edcbe84a995caae86b3247ee501fe8f8492934e5))
- allow empty baseUrl on provider update ([fc0ec7c](https://github.com/paroki/domus/commit/fc0ec7c654b695cb699c09731d5d0141f54b66d1))
- skip gemma thinkingConfig and strip unsupported schema keys ([040d25f](https://github.com/paroki/domus/commit/040d25f6639f22e3e137e012b5dd1f41bd9f0568))
- require only bot token for telegram config ([8beffd0](https://github.com/paroki/domus/commit/8beffd0d42e8a9fd5d1eb7eb30840fa5a89fc937))
- prevent stale SPA cache and missing asset HTML fallback ([967ab10](https://github.com/paroki/domus/commit/967ab10a015cb8234bd198f8e3f042c75c3e9bba))
- add missing agent_providers migration ([d7c964a](https://github.com/paroki/domus/commit/d7c964a5e52a62ee1e8d9b0abd1e5c513babbff6))
- require postgres extensions on startup ([7033a6b](https://github.com/paroki/domus/commit/7033a6b0ad636ce9b029dbf9e4a9095326d3b0b4))

### 🖥️ UI

#### ✨ Features

- add a2ui theme tokens and refine agent chat and settings ([7eed469](https://github.com/paroki/domus/commit/7eed4690b2c20efd28f8026c80a468a9f0084b8a))
- add a2ui surface renderer and agent streaming fixes ([605b658](https://github.com/paroki/domus/commit/605b658d917d034887f4ddfb1b7d3e3a599b885e))
- add continue from last support on interrupted turns ([1e800dc](https://github.com/paroki/domus/commit/1e800dce8d2fe686e782bcd46f7d7101d238ba06))
- render markdown in agent chat timeline ([454c292](https://github.com/paroki/domus/commit/454c2924ec30aeecbcef12a61edf157ef64a3884))
- add retry button to agent chat error banner ([ae6c612](https://github.com/paroki/domus/commit/ae6c612da2fb2aa284d674a8cb254aa6dc4a2d16))
- show Gabriel and Menu tabs on root home ([f2a0b3d](https://github.com/paroki/domus/commit/f2a0b3de5b0c12505e204350f659a96ccd52e472))
- add Update API Key toggle button on provider edit form ([2cb61ea](https://github.com/paroki/domus/commit/2cb61ea083920784beb37827e175372f31c83ade))
- manage multiple LLM provider configs by UUID ([fce60e7](https://github.com/paroki/domus/commit/fce60e7daa4b00e13b73560f0af5309780522dd8))

#### 🐛 Bug Fixes

- add AGENT_PROVIDER_OVERLOADED error message ([2336654](https://github.com/paroki/domus/commit/233665420492b37f14a32c2df6e060f5fd8a3854))
- map distinct agent provider error codes ([b95c5cf](https://github.com/paroki/domus/commit/b95c5cf4d71bafae7187b1591a86a64cc8f1e964))
- surface provider error details from agent SSE stream ([a04686e](https://github.com/paroki/domus/commit/a04686e5a3889925d97592a291731b8b620e2db1))
- use Button and canvas theme tokens instead of text-bg ([a27a9b4](https://github.com/paroki/domus/commit/a27a9b401841176e2b9e86ba718aaea35ae85665))

### 🔧 Other

#### 🐛 Bug Fixes

- **tools:** restore postgres extensions after e2e schema reset ([7725c25](https://github.com/paroki/domus/commit/7725c2506ed3fd99733d7a7d06735ee609a1c2f1))

### 📦 Dependencies

- **deps:** add a2ui react and web_core packages ([56e7cda](https://github.com/paroki/domus/commit/56e7cda29859fcef6762444e63991904b7f5fd9c))
- **deps:** add firebase genkit go v1.14.0 ([3f8723a](https://github.com/paroki/domus/commit/3f8723a0cb5ee4c15ac5c2fb2766d1161d79a1fc))
- **deps:** add react-markdown and remark-gfm for agent chat ([4ebcbd1](https://github.com/paroki/domus/commit/4ebcbd179327722dd6c3315a17ef3442ea4cec20))
- **deps:** remove modernc sqlite ([0c02ceb](https://github.com/paroki/domus/commit/0c02cebbb30edfe17467394411a1d046aef5a7b1))

## [v1.0.0-alpha.4](https://github.com/paroki/domus/compare/v1.0.0-alpha.3...v1.0.0-alpha.4) (2026-11-22)

### ⚙️ API

#### ✨ Features

- add telegram and gowa whatsapp webhook adapters for agent ([c1030ca](https://github.com/paroki/domus/commit/c1030cae6041b3222c7f0069d21684e36a6d33e6))
- add user gowa settings and ref parish code lookup ([a14b7cf](https://github.com/paroki/domus/commit/a14b7cfbd11c97197d4b2a142cee9b8f18a9a4a0))
- extend gowa and telegram clients for agent webhooks ([33b3b82](https://github.com/paroki/domus/commit/33b3b82222ec2d1e47af3d65a0df00bb52ccd3ba))
- add agent http/sse api, permissions, and serve wiring ([7720e21](https://github.com/paroki/domus/commit/7720e21e8f36d96fac3d495146bcbbf595f2d512))
- add memory tools and multi-agent react orchestrator ([2a3a104](https://github.com/paroki/domus/commit/2a3a10437d00a81a9233d34ade074bfc320af604))
- add in-process mcp bridge and user channel lookup ([a95e004](https://github.com/paroki/domus/commit/a95e0044a0c8ace25913a5b2ef0c38dc4ad642b5))
- add agent settings registration and model sync ([b52e9c0](https://github.com/paroki/domus/commit/b52e9c074414453ff18c097ac5161b83edad79fa))
- add multi-provider llm and embedding drivers ([cc5df05](https://github.com/paroki/domus/commit/cc5df05cc9680d713491cce730b42f9454af87c8))
- add embedded agent persona prompts ([f999620](https://github.com/paroki/domus/commit/f99962073bd5dfee5e359d6573d4119f6c2e821e))
- encrypt secret settings and support defaults ([43721b6](https://github.com/paroki/domus/commit/43721b6504de62d8d4d79ce9eeb2ab8ebca07f88))
- add agent domain contract and 3-tier memory repo ([c2ce72c](https://github.com/paroki/domus/commit/c2ce72c60924a15c0c4beedbc861e3c9489b52cf))
- add errx KindUnavailable and httpx 503 mapping ([7d1d672](https://github.com/paroki/domus/commit/7d1d6725c06622ea6c52f7496a04dfceaf1c2c34))
- add agent session, message, and memory schemas ([15db6cc](https://github.com/paroki/domus/commit/15db6cccdba72c5b82ba0200439698a735e8a2f4))
- add gender and birthDate to user schema and me endpoint ([27cbfb0](https://github.com/paroki/domus/commit/27cbfb0666a6f074a0f9d369829a62d239df8995))

#### 🐛 Bug Fixes

- drop overall llm client timeout for sse streams ([a1456d2](https://github.com/paroki/domus/commit/a1456d219f946a1d9d5fbfe47d9fb019ebed8fb5))
- block nested specialist delegation ([6478c5b](https://github.com/paroki/domus/commit/6478c5b1fe6521c985b381049af602389fee158f))
- sanitize agent history and cap tool results ([c82fcb5](https://github.com/paroki/domus/commit/c82fcb5f309bd51cdcd7014e7e88150be2091204))
- match whatsapp group mentions against bot number ([033517c](https://github.com/paroki/domus/commit/033517ccc5a95871219653085eb3153272fcf7bc))
- run agent webhooks async with dedup and fix mentions ([42aa6ee](https://github.com/paroki/domus/commit/42aa6eebba1fd1578fb0bf5a0ebbf5dedce953ac))
- cancel agent sse turn on disconnect and timeout ([e50460d](https://github.com/paroki/domus/commit/e50460d8e369aefd9778a0be7d5d6e95ac05ce64))
- add lowercase json tags on ProviderModelItem ([8ba1ada](https://github.com/paroki/domus/commit/8ba1ada04f4ff8af235a6703abf0e22b09b9c4aa))

### 🖥️ UI

#### ✨ Features

- add ai assistant workspace, memory drawer, and sse chat ([5a56515](https://github.com/paroki/domus/commit/5a56515339aae9bf8e03b9cabcc6bfb8875b32d8))
- add llm providers and agent config tabs to settings ([1b19225](https://github.com/paroki/domus/commit/1b1922519d6c55f88a38c98232bd720e968363e1))
- add gender and birthDate fields to onboarding and profile ([0d192ff](https://github.com/paroki/domus/commit/0d192ff78bd970cf111112081f4bcb0db842e153))

## [v1.0.0-alpha.3](https://github.com/paroki/domus/compare/v1.0.0-alpha.2...v1.0.0-alpha.3) (2026-11-21)

### ⚙️ API

#### ✨ Features

- wire telegram and gowa settings hot-reload ([ea14e0b](https://github.com/paroki/domus/commit/ea14e0b667d3199c6aa47e517f976437106b47b3))
- add platform setting store and api ([1f92516](https://github.com/paroki/domus/commit/1f92516927a90bf51cfa9aaeebf8d1e22637d680))
- replace meta schema with setting ([f09f419](https://github.com/paroki/domus/commit/f09f419963eb6835b2c87186786348f2f544691c))
- require APP_SECRET at startup and initialize cipher ([9cb65af](https://github.com/paroki/domus/commit/9cb65af37c8dff47b6fef03c4a27f44863594ed6))
- add platform crypt package for AES-256-GCM and blind index ([db8ac32](https://github.com/paroki/domus/commit/db8ac329e4106d2b90453d8936555a997f22a674))
- add role catalog, roleDetails, and org:admin resolution ([c824f1a](https://github.com/paroki/domus/commit/c824f1aba2833d1f9eb101ac49c45cf74fc35eb4))
- add onboarding flag, linking, and Telegram webhook ([7951c2e](https://github.com/paroki/domus/commit/7951c2e024a4644fa0252ec51891090b73034dc4))
- add multi-channel OTP auth and startup env validation ([896eea0](https://github.com/paroki/domus/commit/896eea010da1329dcd73ed82bea7e5b33d93bf70))
- add GOWA WhatsApp REST client and JID normalizer ([560253c](https://github.com/paroki/domus/commit/560253c4080e4766c4b07a160ad695a993605a5a))
- add Telegram Bot HTTP client and webhook verifier ([fcf5783](https://github.com/paroki/domus/commit/fcf5783a2ce62f2e133093547edf335cdd4bd1c7))

#### 🐛 Bug Fixes

- remove trailing punctuation in setting error strings ([3572409](https://github.com/paroki/domus/commit/35724099426410ccccb76da9cae3bd24fa272b85))
- set user avatar from oauth when empty ([ae9138c](https://github.com/paroki/domus/commit/ae9138c1c967627b06c83c559899fd5e8d327a7b))
- normalize timestamptz to timestamp for sqlite migrations ([8b9929f](https://github.com/paroki/domus/commit/8b9929ff3fcbe85e14a5854d8b1ec39f6262ec0c))

### 🖥️ UI

#### ✨ Features

- add super admin settings page ([77e8714](https://github.com/paroki/domus/commit/77e8714a201f307aa95cff7ea68a67caf4128e8c))
- centralize parish and org member management in users page ([51d4e95](https://github.com/paroki/domus/commit/51d4e95764bbd000786ece6cb9c7b556c78f21ac))
- add 3-step onboarding wizard and RequireAuth gate ([bad514e](https://github.com/paroki/domus/commit/bad514e5edeacd524a00a8024e3f60a118d4e489))
- support multi-channel OTP login and channel linking ([250cc42](https://github.com/paroki/domus/commit/250cc429a4297bfcdec3634683b75ee906aa4728))

#### 🐛 Bug Fixes

- restore Church import and format ([dbdb3ba](https://github.com/paroki/domus/commit/dbdb3ba0b6c2a2d2a34f61c4e4101fd894ad2ae4))
- add shared unwrapVoid for 204 No Content mutations ([45d0b46](https://github.com/paroki/domus/commit/45d0b469a351346a9a38f57db1582a41f761b5ba))
- sync verified WhatsApp phone in onboarding state ([da90606](https://github.com/paroki/domus/commit/da90606e0de0e3de63a7daabcd90619e331f0261))

### 📦 Dependencies

- **deps:** pin ui typescript to ~5.9.3 for openapi-typescript ([8a1bf68](https://github.com/paroki/domus/commit/8a1bf68899a047a297556787768a17d96649737b))
- **deps:** add uqr for client-side Telegram QR SVG rendering ([e02abea](https://github.com/paroki/domus/commit/e02abea843a29eefe719aaac4eb734b7c8ce78ca))

## [v1.0.0-alpha.2](https://github.com/paroki/domus/compare/v1.0.0-alpha.1...v1.0.0-alpha.2) (2026-11-21)

### ⚙️ API

#### ✨ Features

- expose event MCP tools and integration tests ([1d0fe8d](https://github.com/paroki/domus/commit/1d0fe8d56ce5ed99418cad3c838bb0d5f3746c26))
- implement event RSVP upsert, cutoff, summary, and roster API ([f03c412](https://github.com/paroki/domus/commit/f03c412c30fdf143e98b644cf184cfd097d30915))
- implement event CRUD, visibility rules, and Casbin RBAC ([7662db1](https://github.com/paroki/domus/commit/7662db1103edb39631910e49854479871a340636))
- add Event and EventRSVP Ent schemas, migration, and in-use guards ([3e2350a](https://github.com/paroki/domus/commit/3e2350a115aac4148e055c7a1fdc70f2350ee7ac))
- add org mcp tools and tests ([d2e1466](https://github.com/paroki/domus/commit/d2e146673486584fbf80cf740feee8b70adda9c1))
- add org invites and guest auth onboarding ([4ea2784](https://github.com/paroki/domus/commit/4ea2784130c1239bb80c1940adb99a95e059fdaf))
- implement org crud, members, casbin, and facade ([682d210](https://github.com/paroki/domus/commit/682d210bd5f0e4603f75bbb648f1fe9bb5fec728))
- add org ent schemas and migration ([cef0a34](https://github.com/paroki/domus/commit/cef0a34e32546a13f8cec03c09949eb9d70a04cb))
- add stdlib SMTP mailer and wire email OTP delivery ([24700a4](https://github.com/paroki/domus/commit/24700a48a3818ab754b7f6a9af279982a2442748))
- add zone ward lookup and period CRUD ([3925cd9](https://github.com/paroki/domus/commit/3925cd94f5450092d086787b0f4e11263e268fe4))
- add ref feature for diocese parish and members ([36da2b0](https://github.com/paroki/domus/commit/36da2b06ab30d6849702a2ca9daa41fe7c9fb909))
- include parish roles in user session and profile ([5555272](https://github.com/paroki/domus/commit/55552727a780cf99c15e56addbd5a79bce4b10cc))
- add ref Ent schemas and Atlas migration ([16b727b](https://github.com/paroki/domus/commit/16b727b7937f4754b432db479bbb38f4a2f100bc))

#### 🐛 Bug Fixes

- fix org migration indexes, invite maxUses, member and period guards ([ecdfe3c](https://github.com/paroki/domus/commit/ecdfe3c45fade0a6dfa1f22097a0c0e1fd6d4ec0))
- enforce parish membership on session switch and header ([4eb20c4](https://github.com/paroki/domus/commit/4eb20c430dd0d99d82789f64000e776f84bdedc9))
- enforce global lookup uniqueness, member name, and sort order ([d602f13](https://github.com/paroki/domus/commit/d602f139ea662b9524003704ac82b7f200dd9069))

### 🖥️ UI

#### ✨ Features

- implement event feed, detail workspace, RSVP widget, and roster ([6c25ec7](https://github.com/paroki/domus/commit/6c25ec7778b68630fcd590d7c9b57bded5a7c5b6))
- implement org directory, roster, invites, and join ui ([c0a8da0](https://github.com/paroki/domus/commit/c0a8da06b256f099e539ccc44f5d50a6f8094190))
- add territory, lookup, and period management pages ([3131d60](https://github.com/paroki/domus/commit/3131d601d9ce1455f923162672c3c96619ce90b4))
- add parish switcher, settings grid, and parish pages ([c4af258](https://github.com/paroki/domus/commit/c4af2589c18f039113749a75c460013e4e0671be))

#### 🐛 Bug Fixes

- fix org period filter, inline edit, invite revoke and join flash ([dcc9435](https://github.com/paroki/domus/commit/dcc9435d3ca0c70b84196de732ff8b5031658afb))
- clear optional ref fields and share session hooks ([cf6f83c](https://github.com/paroki/domus/commit/cf6f83cc4d8060a9fff538ab87317aae41a7b7d7))

## [v1.0.0-alpha.1](https://github.com/paroki/domus/releases/tag/v1.0.0-alpha.1) (2026-11-20)

### ⚙️ API

#### ✨ Features

- add sentry error reporting ([dbce31c](https://github.com/paroki/domus/commit/dbce31c2a3a51d37a9a22b38623ca388f795e580))
- add me and users endpoints, serve wiring, and openapi spec ([e0716c4](https://github.com/paroki/domus/commit/e0716c4c32d9b614465fb6db21d67f9817f73625))
- add auth middleware, channel resolver, and bootstrap ([7620ff7](https://github.com/paroki/domus/commit/7620ff7b3d00e555872c426dc44ae75f405d9edb))
- add email otp, oauth2, and session auth ([63a0d50](https://github.com/paroki/domus/commit/63a0d50f31a2597e12949f341fd7286da6b10235))
- add user, account, otp, and session ent schemas ([4310503](https://github.com/paroki/domus/commit/4310503fb5f68de63e4850e936414af71b8bbbfe))
- annotate health endpoint and generate OpenAPI spec ([c211d52](https://github.com/paroki/domus/commit/c211d52495106434e26d6b8c2e78ac1d80e5c51b))
- mount mcp endpoint and exclude from SPA fallback ([73746f5](https://github.com/paroki/domus/commit/73746f5e0e1872162978b97d079cea29e681b5fa))
- add MCP server foundation in mcpx ([43e79a5](https://github.com/paroki/domus/commit/43e79a52432743962269bd9e34b4fdede800d287))
- add Casbin RBAC enforcer and Ent adapter in authz ([ff4c80c](https://github.com/paroki/domus/commit/ff4c80ce60241be844bbe6a6d70b31d9fc231b66))
- add Principal context helpers in authx ([b73e18d](https://github.com/paroki/domus/commit/b73e18d7e0d13f40cecfffc9c402e4c05d36ede9))
- add CasbinRule Ent schema and generated client ([d8e914c](https://github.com/paroki/domus/commit/d8e914c0aa12d3bb4eb5804c6a70ef18a4493f2f))
- add domus migrate CLI and serve AutoMigrate ([f4e1dba](https://github.com/paroki/domus/commit/f4e1dbab38feef8e2d7b3bea44afc1239dda7f4c))
- add RunMigrations runner and AutoMigrate config ([d99b301](https://github.com/paroki/domus/commit/d99b30131f699486b97e5e3e6bf5132efffdb8b4))
- add embedded initial SQL migration and atlas.sum ([c67ef15](https://github.com/paroki/domus/commit/c67ef151181b76dad2851ba682539739640a6b3f))
- add database config and OpenDB multi-dialect helper ([873fe12](https://github.com/paroki/domus/commit/873fe12814ab717ed75a1968e284536dccd7f1d6))
- initialize entgo schemas, mixins, and generated client ([631d81d](https://github.com/paroki/domus/commit/631d81d6dec70bafd65eddb375c3daa1a332d563))
- wire httpx ErrorHandler and health envelope ([be562c8](https://github.com/paroki/domus/commit/be562c8cd431b5b4f2f53ad6c5fdd1965e94fb08))
- add httpx envelope, pagination, and error handler ([d67cd49](https://github.com/paroki/domus/commit/d67cd49b8f7f19ecfe73d3c94c23cc6562793212))
- integrate validator/v10 into Fiber StructValidator ([77b9980](https://github.com/paroki/domus/commit/77b99804724aab66ed7badd2c716a7ecfc95435c))

### 🖥️ UI

#### ✨ Features

- add sentry error, tracing and replay reporting ([d68bb1b](https://github.com/paroki/domus/commit/d68bb1bfa54d9ecadd3fb2972d25120dd90ff80b))
- add auth guard, login, me workspace, and users directory ([6dff958](https://github.com/paroki/domus/commit/6dff9581d5f0deed3db4286c3a869800e9da975f))
- add shared API client, QueryClient, and schema types ([6122748](https://github.com/paroki/domus/commit/6122748667e95bfdc9db18688cea969a94e5299f))

### 🔧 Other

#### 🐛 Bug Fixes

- **ci:** prepare release alpha release ([bc154a9](https://github.com/paroki/domus/commit/bc154a9eaed6cb0dd1ac3af79b472bfaf7cb6557))

### 📦 Dependencies

- **deps:** update azure/setup-helm action to v5 (#59) ([2b3afd3](https://github.com/paroki/domus/commit/2b3afd3f41e4799e730fb455c48edaf7c1fe6d91))
- **deps:** update actions/setup-go action to v7 (#58) ([221bb0f](https://github.com/paroki/domus/commit/221bb0f89c76f04ab1a28e03350c432d7e26fbb7))
- **deps:** update module golang.org/x/oauth2 to v0.38.0 (#56) ([80fa215](https://github.com/paroki/domus/commit/80fa215922eb4704594a7318ca3dd79d885e044b))
- **deps:** update module github.com/sethvargo/go-envconfig to v2 (#63) ([465d668](https://github.com/paroki/domus/commit/465d6684538a8637d83b80a0e4ae0587c8f048cb))
- **deps:** update module github.com/casbin/casbin/v2 to v3 (#62) ([50b5647](https://github.com/paroki/domus/commit/50b5647411a43678fe3f1aed43fa16418812d616))
- **deps:** update dependency typescript to v7 (#61) ([10ba153](https://github.com/paroki/domus/commit/10ba153416d689d5a7eb9979891bd6ed20b0bff7))
- **deps:** update dependency @types/node to v26 (#60) ([2504bac](https://github.com/paroki/domus/commit/2504bac555ee25ae14223381c70aeee9f03cd597))
- **deps:** update actions/checkout action to v7 (#57) ([3f06532](https://github.com/paroki/domus/commit/3f06532bcbe72ad8088e59c9a804021867619fcb))
- **deps:** lock file maintenance (#64) ([ec94dc7](https://github.com/paroki/domus/commit/ec94dc7d0dc46977c1c9f3c9793d98c188d1a806))
- **deps:** add react-query, openapi-fetch, and openapi-typescript ([3bb23e3](https://github.com/paroki/domus/commit/3bb23e327361235dc661b7b709cf00dd91b918a0))
- **deps:** include ent codegen CLI checksums in go.sum ([9fa5bd6](https://github.com/paroki/domus/commit/9fa5bd6e45b0dedb5025332afe322b202f089bf8))
- **deps:** add modelcontextprotocol go-sdk dependency ([b06b9df](https://github.com/paroki/domus/commit/b06b9df624815197b708674ff2bdf6703844ca26))
- **deps:** add casbin v2 dependency ([96fc0fa](https://github.com/paroki/domus/commit/96fc0fa2c8a5b48d7521bb51ba1c525654b602bc))
- **deps:** include ent codegen CLI checksums in go.sum ([4fb1404](https://github.com/paroki/domus/commit/4fb14045a8ba99f2a5d46f31f37f1a5489ade7fe))
- **deps:** add ent, uuid, pgx v5, and modernc sqlite ([9b85cbd](https://github.com/paroki/domus/commit/9b85cbd2a3a76552d91a2a05001d13f39b65d19b))
- **deps:** add testify and ubermock v0.6.0 ([882ef93](https://github.com/paroki/domus/commit/882ef93bdf361005f45a67361198566e417daca8))
- **deps:** add go-playground/validator/v10 ([f70877a](https://github.com/paroki/domus/commit/f70877a666864e80fc6d23c226d82e0d2265b726))
- **deps:** add lucide-react and i18next for ui shell ([7c755e8](https://github.com/paroki/domus/commit/7c755e815a0d8146f158d6e75c452ed1bd72b708))
