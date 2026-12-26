# Changelog

## [0.12.0](https://github.com/adrianmross/pursuit/compare/v0.11.0...v0.12.0) (2026-12-26)


### Features

* **pursuit:** Name the JSON Schema of application and event responses in a $schema field and reword the application routes' validation refusals, now that they are typed operations ([#180](https://github.com/adrianmross/pursuit/issues/180)) ([0283be0](https://github.com/adrianmross/pursuit/commit/0283be0d6ce361a829130ec44f72f12d39eeff61))
* **pursuit:** Name the JSON Schema of capture, prepare, queue and approval responses in a $schema field and reword those routes' validation refusals, now that they are typed operations ([#181](https://github.com/adrianmross/pursuit/issues/181)) ([13a26a4](https://github.com/adrianmross/pursuit/commit/13a26a4a95835a3aeca9d555ff45e710d07951cc))
* **pursuit:** Name the JSON Schema of company and role responses in a $schema field and reword those routes' validation refusals, now that they are typed operations ([#177](https://github.com/adrianmross/pursuit/issues/177)) ([f290b52](https://github.com/adrianmross/pursuit/commit/f290b52392d8d0ec92ba8c3e8664a3bb3473fa05))
* **pursuit:** Name the JSON Schema of custom field, webhook and standing answer responses in a $schema field and reword those routes' validation refusals, now that they are typed operations ([#176](https://github.com/adrianmross/pursuit/issues/176)) ([d416259](https://github.com/adrianmross/pursuit/commit/d4162594be5bb63b763f3d4ec671c1f9bb366a75))
* **pursuit:** Name the JSON Schema of feature, plan, profile, posting and document responses in a $schema field and reword those routes' validation refusals, now that they are typed operations ([#179](https://github.com/adrianmross/pursuit/issues/179)) ([d3afbec](https://github.com/adrianmross/pursuit/commit/d3afbecbb40d0f11a02cb79587e99177ce251cfc))
* **pursuit:** Name the JSON Schema of round, task and notes file responses in a $schema field and reword those routes' validation refusals, now that they are typed operations ([#178](https://github.com/adrianmross/pursuit/issues/178)) ([b3c42ae](https://github.com/adrianmross/pursuit/commit/b3c42ae29ec771606e3d0014e8e7988eb94973fa))
* **pursuit:** Write notes in an editor that shows formatting as you type and saves by itself, and list an application's notes beside the open one ([#190](https://github.com/adrianmross/pursuit/issues/190)) ([0f0b8a1](https://github.com/adrianmross/pursuit/commit/0f0b8a1b83bdfbe86f32a94dd815f12dba0b7000))


### Bug Fixes

* **pursuit:** Fill the demo with current dates, rounds, tasks and answers, open the tour on an application with rounds, show each status on phones without scrolling, and leave Experimental and Plan out of Settings while everything in them is coming soon ([#186](https://github.com/adrianmross/pursuit/issues/186)) ([9c13d3d](https://github.com/adrianmross/pursuit/commit/9c13d3d6b46c997006e4e5e8fba64a71fb1e24ae))
* **pursuit:** Import CSV, JSON and Markdown files from the dashboard, show on the application page when your approval is next, and count and add only the rounds you made ([#185](https://github.com/adrianmross/pursuit/issues/185)) ([454b38f](https://github.com/adrianmross/pursuit/commit/454b38ffdeed4ed25b951433c6c6ec558a302d9f))
* **pursuit:** List only the versions in the changelog page's table of contents, not each release's Features and Bug Fixes ([#174](https://github.com/adrianmross/pursuit/issues/174)) ([e23d75d](https://github.com/adrianmross/pursuit/commit/e23d75d7873e3489df439cb7b0f733c4ec7a4f7e))
* **pursuit:** Refilm the 0.8 announcement clip sharper, show the 0.8 card as it looked then, and correct the 0.8 page's note on self-hosted premium features ([#183](https://github.com/adrianmross/pursuit/issues/183)) ([d880870](https://github.com/adrianmross/pursuit/commit/d880870a0107da57658b0d3d69079f4317f4d269))
* **pursuit:** Show a preview card when a link to the site is shared, add a hosted quick start to the docs, let hosted deployments allow the browser extension with PURSUIT_CORS_ORIGINS, and stop the start page feed and docs header from overflowing on phones ([#184](https://github.com/adrianmross/pursuit/issues/184)) ([ed66252](https://github.com/adrianmross/pursuit/commit/ed66252bb2472cf360be24c5d622f9ade07a8e2a))
* **pursuit:** Start each docs clip when it scrolls into view and pause it when it leaves, unless the viewer paused it ([#173](https://github.com/adrianmross/pursuit/issues/173)) ([5b6f20d](https://github.com/adrianmross/pursuit/commit/5b6f20dd574da48edab59c667441e00d66de81f2))

## [0.11.0](https://github.com/adrianmross/pursuit/compare/v0.10.1...v0.11.0) (2026-11-25)


### Features

* **pursuit:** Name the JSON Schema of a tag response in a $schema field, served under /schemas/, and reword the tag routes' validation refusals, now that they are typed operations ([#172](https://github.com/adrianmross/pursuit/issues/172)) ([8d0b716](https://github.com/adrianmross/pursuit/commit/8d0b7160cbeb010f18c18e32dcda7c53ce0df367))


### Bug Fixes

* **pursuit:** Show play, pause and replay controls on the docs clips, and refilm the 0.8 compare clip sharper ([#169](https://github.com/adrianmross/pursuit/issues/169)) ([197a548](https://github.com/adrianmross/pursuit/commit/197a548cf52ed197d95249e37cd1c42cb5dff981))
* **pursuit:** Upgrade Next.js to 16.4.6 for two cache disclosure advisories, which also fixes the web build ([#163](https://github.com/adrianmross/pursuit/issues/163)) ([e95e932](https://github.com/adrianmross/pursuit/commit/e95e932b8de5e67e5d7fbb5a13c0c4adac8daf4f))
* **sqlstore:** freeze merged migrations and require a minor release for new ones ([#60](https://github.com/adrianmross/pursuit/issues/60)) ([0b499c4](https://github.com/adrianmross/pursuit/commit/0b499c4a3aaf92faf14936c147fbb9c0638f1c2c))

## [0.10.1](https://github.com/adrianmross/pursuit/compare/v0.10.0...v0.10.1) (2026-11-22)


### Bug Fixes

* **pursuit:** Add What's new pages for 0.9 and 0.10 with a clip for each feature, and PURSUIT_FIXED_TIME to freeze the server clock so recordings of the example data repeat exactly ([#153](https://github.com/adrianmross/pursuit/issues/153)) ([6fa44db](https://github.com/adrianmross/pursuit/commit/6fa44db490dd28e898411f9651f79d77bddf0882))

## [0.10.0](https://github.com/adrianmross/pursuit/compare/v0.9.0...v0.10.0) (2026-11-20)


### Features

* **pursuit:** Add an MCP server at /mcp so claude.ai connectors and ChatGPT apps can list, save and prepare your applications after signing in with OAuth ([#141](https://github.com/adrianmross/pursuit/issues/141)) ([956af79](https://github.com/adrianmross/pursuit/commit/956af793f5b2e6180e8718579da8bb258b374f3e))
* **pursuit:** Let API keys expire, sign out other sessions when a passkey is removed or the email changes, and prefix the hosted app's sign-in cookie with __Host- in production ([#150](https://github.com/adrianmross/pursuit/issues/150)) ([58612a7](https://github.com/adrianmross/pursuit/commit/58612a70931d0aa80a6d88b0f408af05c1d4a252))
* **pursuit:** Let ChatGPT and Claude apps sign in to Pursuit with OAuth: discovery documents, client metadata URLs and dynamic registration, a consent page that names the app, hour-long access tokens with rotating refresh tokens, and a Connected apps list in Settings ([#140](https://github.com/adrianmross/pursuit/issues/140)) ([80884a8](https://github.com/adrianmross/pursuit/commit/80884a8eab03fbe1584c5192489b035683b6a529))
* **pursuit:** Show a button for each configured identity provider on the self-hosted sign-in page ([#162](https://github.com/adrianmross/pursuit/issues/162)) ([14b191a](https://github.com/adrianmross/pursuit/commit/14b191a6ac012773546e526581a371a038769c73))
* **pursuit:** Treat dashboard sign-ins as sessions with idle and absolute lifetimes, a passkey step-up for approvals, and a Sessions list in Settings ([#138](https://github.com/adrianmross/pursuit/issues/138)) ([9b9811d](https://github.com/adrianmross/pursuit/commit/9b9811d4c3e1ede315e0e010d8753392910f5a5f))


### Bug Fixes

* **pursuit:** Accept quoted values in the search box, like company:"Acme Corp", and tie each settings label to its input for screen readers ([#161](https://github.com/adrianmross/pursuit/issues/161)) ([29c03cc](https://github.com/adrianmross/pursuit/commit/29c03cc03a873bbd08faf67550ee50d28d77b187))
* **pursuit:** Answer a crashed request with 500 internal error instead of 409 conflict ([#142](https://github.com/adrianmross/pursuit/issues/142)) ([f835710](https://github.com/adrianmross/pursuit/commit/f835710a4d7caa7da8a25faafc2d1b768ff1ae49))
* **pursuit:** Count rate limits in the database so they hold across serverless instances, add limits to the OAuth token endpoint and MCP calls, and let a refresh token be retried for a few seconds without revoking the connection ([#148](https://github.com/adrianmross/pursuit/issues/148)) ([9f996a6](https://github.com/adrianmross/pursuit/commit/9f996a6622e1be22ee868360ea56a4ac35a55e5e))
* **pursuit:** Refuse the reserved name login for an API token, and reword the unknown-scope refusal, now that users, tokens and the audit list come from appkit ([#167](https://github.com/adrianmross/pursuit/issues/167)) ([4dbfcfb](https://github.com/adrianmross/pursuit/commit/4dbfcfba2f465961bed05de8d477a0d4fee8130d))
* **pursuit:** Remove the Accent color, Row density and Striped rows settings, which changed nothing ([#159](https://github.com/adrianmross/pursuit/issues/159)) ([13714eb](https://github.com/adrianmross/pursuit/commit/13714ebe1296db944baf222a08cebdce3a238657))
* **pursuit:** Reword three OAuth refusals (too many requests, a scope OAuth cannot grant, an unsupported grant type) now that the OAuth server comes from appkit ([#164](https://github.com/adrianmross/pursuit/issues/164)) ([c36b86a](https://github.com/adrianmross/pursuit/commit/c36b86adc04442b4d6a45754340201f12ed0f558))
* **pursuit:** Reword two passkey refusals (too many sign-in attempts, a passkey that was not accepted) now that passkeys come from appkit ([#165](https://github.com/adrianmross/pursuit/issues/165)) ([b140f07](https://github.com/adrianmross/pursuit/commit/b140f07831775d37139488aa9e2a9693406d9d96))
* **pursuit:** Send a refused provider sign-in back to the sign-in page with a message, and limit sign-in attempts to 20 a minute per address, now that dashboard sign-in comes from appkit ([#166](https://github.com/adrianmross/pursuit/issues/166)) ([17e7b6f](https://github.com/adrianmross/pursuit/commit/17e7b6fe1b48b63ffb7a7fe1aca85a9819405d27))

## [0.9.0](https://github.com/adrianmross/pursuit/compare/v0.8.0...v0.9.0) (2026-11-09)


### Features

* **pursuit:** Show the newest announcement as a card in the start page feed, with a What's new page per release, your own announcements, and the changelog behind it ([#135](https://github.com/adrianmross/pursuit/issues/135)) ([ce51825](https://github.com/adrianmross/pursuit/commit/ce518256aa2667c3704d08480dfd610d074e0fda))


### Bug Fixes

* **pursuit:** Park premium features and Stripe plans as coming soon and disabled until PURSUIT_PREMIUM_FEATURES is on ([#134](https://github.com/adrianmross/pursuit/issues/134)) ([c4544a1](https://github.com/adrianmross/pursuit/commit/c4544a136769772b3ab6c87e15a47395a7b35553))
* **pursuit:** Replay the guided tour from Settings, About in any account, not only in a demo sandbox ([#132](https://github.com/adrianmross/pursuit/issues/132)) ([9eb529a](https://github.com/adrianmross/pursuit/commit/9eb529a38769aeed3c5c5ce6884d5ed6f65061b6))
* **pursuit:** Run a local S3 with devenv up --profile s3, name a missing document bucket in the error, and log unexpected request errors instead of hiding them ([#130](https://github.com/adrianmross/pursuit/issues/130)) ([76f0233](https://github.com/adrianmross/pursuit/commit/76f0233f9233e534956ec0fe6f33e74a0df145f9))

## [0.8.0](https://github.com/adrianmross/pursuit/compare/v0.7.0...v0.8.0) (2026-11-08)


### Features

* **pursuit:** Announce minor releases and other news in a dismissible card on the start page, and remember the dismissal on the account ([#129](https://github.com/adrianmross/pursuit/issues/129)) ([3e5cf14](https://github.com/adrianmross/pursuit/commit/3e5cf14360966550ffd10c925ad9baf81f6d7420))
* **pursuit:** Report dashboard browser errors to Sentry and send page views and a few named events to PostHog on the hosted service, with no cookies, storage, or replay, and nothing in self-hosted builds ([#126](https://github.com/adrianmross/pursuit/issues/126)) ([7e54791](https://github.com/adrianmross/pursuit/commit/7e5479141f0c7460e0bc1f408279b887f1b2cec0))
* **pursuit:** Smart search and suggested answers ([#105](https://github.com/adrianmross/pursuit/issues/105)) ([6007073](https://github.com/adrianmross/pursuit/commit/6007073edcb5b49a1c0dd0c824878e4dd151b42f))
* **pursuit:** Tailored résumé and cover letter per application, with a diff against the main one ([#106](https://github.com/adrianmross/pursuit/issues/106)) ([dd70a25](https://github.com/adrianmross/pursuit/commit/dd70a251d9c3a283b320ebd5fa5ed7abf2c56f75))

## [0.7.0](https://github.com/adrianmross/pursuit/compare/v0.6.0...v0.7.0) (2026-11-08)


### Features

* **pursuit:** Documents tab, main résumé and cover letter, S3 storage ([#103](https://github.com/adrianmross/pursuit/issues/103)) ([8bff0c3](https://github.com/adrianmross/pursuit/commit/8bff0c383ab74d812bb0132e001b1b2d2f129a2a))
* **pursuit:** One outline and notes card for rounds, tasks and notes, with notes files, stage plans and a start page feed ([#99](https://github.com/adrianmross/pursuit/issues/99)) ([1054b0b](https://github.com/adrianmross/pursuit/commit/1054b0b8e8872995422883662da6ab13cd941e1b))
* **pursuit:** Publish the changelog in the docs with an Atom and a JSON feed to follow releases, and link it from the newer-release log line ([#124](https://github.com/adrianmross/pursuit/issues/124)) ([c1b241b](https://github.com/adrianmross/pursuit/commit/c1b241b61f8d971a5cf8ef86c3863488126f9620))
* **pursuit:** Stripe plans and per-user feature switches ([#102](https://github.com/adrianmross/pursuit/issues/102)) ([4af1a2d](https://github.com/adrianmross/pursuit/commit/4af1a2dcfba5c95b4cd4d44a3c99b8272877e31f))
* **pursuit:** Welcome new accounts and demo sandboxes with a short guided tour of the dashboard, replayable from Settings, and rename the start page's Get started cards to Feed ([#117](https://github.com/adrianmross/pursuit/issues/117)) ([f4ef879](https://github.com/adrianmross/pursuit/commit/f4ef87989e2085ed867c1d00b25e2c67de8075fb))


### Bug Fixes

* **pursuit:** Disclose the Cloudflare page-view analytics in the privacy page and update the legal review brief for Sentry and the telemetry ping ([#125](https://github.com/adrianmross/pursuit/issues/125)) ([ff77851](https://github.com/adrianmross/pursuit/commit/ff77851b3f9fef04de9fea1216987de13c57925a))

## [0.6.0](https://github.com/adrianmross/pursuit/compare/v0.5.0...v0.6.0) (2026-11-07)


### Features

* **pursuit:** Send an anonymous install ping from pursuit serve that also reports newer releases, and report hosted server errors to Sentry when PURSUIT_SENTRY_DSN is set ([#119](https://github.com/adrianmross/pursuit/issues/119)) ([4fdb9e5](https://github.com/adrianmross/pursuit/commit/4fdb9e584da13b918182b2a0b26c6431e0f694e2))
* **pursuit:** Track postings at one company under a single application ([#94](https://github.com/adrianmross/pursuit/issues/94)) ([c4b3a46](https://github.com/adrianmross/pursuit/commit/c4b3a465ba86e06fa81d6209bc3c914e1f8ac3ad))

## [0.5.0](https://github.com/adrianmross/pursuit/compare/v0.4.0...v0.5.0) (2026-11-07)


### Features

* **pursuit:** Redesign the sign-in page like the error pages, with the wordmark, and make the public pages' theme toggle light or dark only, starting on the system's choice ([#116](https://github.com/adrianmross/pursuit/issues/116)) ([acb198a](https://github.com/adrianmross/pursuit/commit/acb198af4d1dbe290d2ca79165a70658f14a9b64))


### Bug Fixes

* **pursuit:** Publish a privacy policy and terms of service for the hosted service and the extension, and add briefs for a lawyer-style review ([#118](https://github.com/adrianmross/pursuit/issues/118)) ([d0d48da](https://github.com/adrianmross/pursuit/commit/d0d48da5e5bc454163889b83e646803b38d420dc))

## [0.4.0](https://github.com/adrianmross/pursuit/compare/v0.3.1...v0.4.0) (2026-11-07)


### Features

* **pursuit:** Fill applications from an in-page extension panel, and see changes in the dashboard live with notifications ([#107](https://github.com/adrianmross/pursuit/issues/107)) ([c97177c](https://github.com/adrianmross/pursuit/commit/c97177ca20b33516e6755ee54b64d943d9dd58d4))
* **pursuit:** Remove demo sandboxes after 24 hours, and let a local pursuit serve turn demo mode on with PURSUIT_DEMO_MODE ([#114](https://github.com/adrianmross/pursuit/issues/114)) ([aa4a25f](https://github.com/adrianmross/pursuit/commit/aa4a25fb6aa697aa7b779138cea4f979b6cf55ea))
* **pursuit:** Try the extension on a made-up Acme Robotics application from the tutorial, see autofill on the homepage, and a privacy page plus listing copy for the Chrome Web Store ([#110](https://github.com/adrianmross/pursuit/issues/110)) ([00d139b](https://github.com/adrianmross/pursuit/commit/00d139b8587ce48f65e923f781cf8e0f05587eb0))


### Bug Fixes

* **pursuit:** Hide the API-token sign-in option in multi-tenant mode ([#113](https://github.com/adrianmross/pursuit/issues/113)) ([639b07e](https://github.com/adrianmross/pursuit/commit/639b07e88eb4e4d140732b860e4c7ee6de9f4fff))
* **pursuit:** Install the dashboard and docs build dependencies from the committed lockfiles ([#95](https://github.com/adrianmross/pursuit/issues/95)) ([4ef5bf7](https://github.com/adrianmross/pursuit/commit/4ef5bf7d231453ff113965ae6efc06dd84d68f7a))
* **pursuit:** Organize the API reference by resource and describe every route's parameters, bodies, responses, and pursuit command ([#104](https://github.com/adrianmross/pursuit/issues/104)) ([f8daf62](https://github.com/adrianmross/pursuit/commit/f8daf62be910bde3cc7af10cd3fc071a8625e36f))
* **pursuit:** Run pursuit-preview detached with up, down, status, and logs, one preview per worktree at a branch.pursuit.localhost URL ([#112](https://github.com/adrianmross/pursuit/issues/112)) ([ffbf150](https://github.com/adrianmross/pursuit/commit/ffbf1503f5f7522c8b8f3f2204870ec805b15c1e))

## [0.3.1](https://github.com/adrianmross/pursuit/compare/v0.3.0...v0.3.1) (2026-11-03)


### Bug Fixes

* **pursuit:** Pin the Dockerfile and go.mod toolchain to the dev environment Go and Node versions ([#91](https://github.com/adrianmross/pursuit/issues/91)) ([2273c12](https://github.com/adrianmross/pursuit/commit/2273c12369eaf6ec07f7887203dae1edf45a43c2))
* **pursuit:** Stop direnv from activating the dev shell on cd and keep it for background warm-ups ([#90](https://github.com/adrianmross/pursuit/issues/90)) ([4af1306](https://github.com/adrianmross/pursuit/commit/4af13067f0da4a792a36236af257ebefe853854c))
* **pursuit:** Stop Vercel cold boots from hanging on a leaked migration lock and serve hashed assets from the CDN ([#93](https://github.com/adrianmross/pursuit/issues/93)) ([1493402](https://github.com/adrianmross/pursuit/commit/1493402f0f7b5ec2bf47fe4ecd524eefb67536b2))

## [0.3.0](https://github.com/adrianmross/pursuit/compare/v0.2.1...v0.3.0) (2026-11-02)


### Features

* **pursuit:** Add passkey sign-in ([#88](https://github.com/adrianmross/pursuit/issues/88)) ([127280e](https://github.com/adrianmross/pursuit/commit/127280ec5bbf7a2353688d74953f75c919e260aa))
* **pursuit:** Add password reset to the dashboard ([#70](https://github.com/adrianmross/pursuit/issues/70)) ([ca1dad5](https://github.com/adrianmross/pursuit/commit/ca1dad5bc41d9e70f5b28dffe03fafb128fa7fc7))
* **pursuit:** Add PURSUIT_SIGNUPS=closed to pause new accounts while existing users keep signing in ([#69](https://github.com/adrianmross/pursuit/issues/69)) ([dc7b865](https://github.com/adrianmross/pursuit/commit/dc7b865122f4004e86612c40208f16d97d0a0438))
* **pursuit:** Cache dashboard assets on the CDN and add Cloudflare Web Analytics ([#66](https://github.com/adrianmross/pursuit/issues/66)) ([0a023e8](https://github.com/adrianmross/pursuit/commit/0a023e8552733befacda355b5b58a172de550143))
* **pursuit:** Edit every application field in place, company included, with silent background saves ([#84](https://github.com/adrianmross/pursuit/issues/84)) ([4f80a08](https://github.com/adrianmross/pursuit/commit/4f80a08f0c91ff4800942789924516d4e1c0e65e))
* **pursuit:** Hide row selection behind a Select toggle, collapse table controls on mobile and soften dark-mode and failure colors ([#82](https://github.com/adrianmross/pursuit/issues/82)) ([d5d8d82](https://github.com/adrianmross/pursuit/commit/d5d8d82935cff0fa6441fd1552725c06708cb2be))
* **pursuit:** Keep the dashboard session in an httpOnly cookie, refuse cross-site writes, and honor proxy auth only on Vercel previews ([#64](https://github.com/adrianmross/pursuit/issues/64)) ([65080ea](https://github.com/adrianmross/pursuit/commit/65080ea22830bfccc46ae931ffe9dc207e98f5e8))
* **pursuit:** Move standing questions to their own searchable page and make them easier to add and edit ([#80](https://github.com/adrianmross/pursuit/issues/80)) ([11700f9](https://github.com/adrianmross/pursuit/commit/11700f91f299b51af7ab28457d061d765c4100dd))
* **pursuit:** rebuild account settings with a change-password dialog ([#86](https://github.com/adrianmross/pursuit/issues/86)) ([bc35541](https://github.com/adrianmross/pursuit/commit/bc355412f9e93718d138c664874826965c6160c2))
* **web-app:** add a theme toggle to the public pages ([#87](https://github.com/adrianmross/pursuit/issues/87)) ([875d7f2](https://github.com/adrianmross/pursuit/commit/875d7f29de43e3b03ac381c852ceb4ffee3f0eb3))
* **web-app:** add back navigation, move the command palette to Cmd+P and use Cmd+K for search ([#81](https://github.com/adrianmross/pursuit/issues/81)) ([117e72a](https://github.com/adrianmross/pursuit/commit/117e72adbb7dc1431c2b2603869ccc61bd33e77c))


### Bug Fixes

* **cli:** Reach a deployment behind Vercel protection with a bypass secret ([#68](https://github.com/adrianmross/pursuit/issues/68)) ([0a23635](https://github.com/adrianmross/pursuit/commit/0a23635a7ae56f5b02f983130586ace0b50ed74c))
* **pursuit:** Add a hot-reloading pursuit-preview command for worktrees ([#85](https://github.com/adrianmross/pursuit/issues/85)) ([7f879d2](https://github.com/adrianmross/pursuit/commit/7f879d228d7d74869236e1956efe480a390c4ff0))
* **pursuit:** Deploy each release to production with the Vercel CLI instead of a release branch push ([#89](https://github.com/adrianmross/pursuit/issues/89)) ([6603a80](https://github.com/adrianmross/pursuit/commit/6603a80e4093daca4a5358ae043cd26eb6a70e7c))
* **pursuit:** Deploy the hosted app to production only from release tags, not every merge to main ([#79](https://github.com/adrianmross/pursuit/issues/79)) ([c5e5409](https://github.com/adrianmross/pursuit/commit/c5e5409e1c6e42d1f84f68e955f46055f0c89b3c))
* **pursuit:** fix the API reference page, a command palette crash and stalls between the home page and sign-in ([#83](https://github.com/adrianmross/pursuit/issues/83)) ([a0ec57f](https://github.com/adrianmross/pursuit/commit/a0ec57f1ab26ceff0ed356d9644093fbda1d5501))
* **pursuit:** Keep dashboard sign-ins alive instead of expiring with the 15-minute Neon Auth token ([#77](https://github.com/adrianmross/pursuit/issues/77)) ([1f4c067](https://github.com/adrianmross/pursuit/commit/1f4c0673b3ce3ce18bf9f4841e682785cb9e3f8a))
* **pursuit:** Keep production data out of preview databases with Neon masking rules ([#72](https://github.com/adrianmross/pursuit/issues/72)) ([47771f0](https://github.com/adrianmross/pursuit/commit/47771f0ac79bb9fe1067a611439c9c42a4322759))
* **pursuit:** serve one llms.txt and make the root copy a pointer to it ([#74](https://github.com/adrianmross/pursuit/issues/74)) ([b5e0e8d](https://github.com/adrianmross/pursuit/commit/b5e0e8deca9bb370f3357191fb4e8646663428e2))
* **pursuit:** Show where a device login came from and explain why some sessions cannot approve ([#75](https://github.com/adrianmross/pursuit/issues/75)) ([29b7a4c](https://github.com/adrianmross/pursuit/commit/29b7a4ca87684d26a5a4bc9bdddd0fdda8d110e4))
* **pursuit:** Simplify the home page hero and turn Get started into a wordmark link ([#78](https://github.com/adrianmross/pursuit/issues/78)) ([d4a1894](https://github.com/adrianmross/pursuit/commit/d4a1894bfea7f900bdf2ede3ddf32d20e271ca25))

## [0.2.1](https://github.com/adrianmross/pursuit/compare/v0.2.0...v0.2.1) (2026-10-31)


### Bug Fixes

* **pursuit:** Deploy Vercel previews only for pull requests labeled preview ([#62](https://github.com/adrianmross/pursuit/issues/62)) ([f70b43d](https://github.com/adrianmross/pursuit/commit/f70b43db6c1fa87111d3a41730ae4713687e8305))

## [0.2.0](https://github.com/adrianmross/pursuit/compare/v0.1.0...v0.2.0) (2026-10-31)


### Features

* **pursuit:** Add a Connect an agent page with a setup prompt, skill and token ([#59](https://github.com/adrianmross/pursuit/issues/59)) ([d2ddaaa](https://github.com/adrianmross/pursuit/commit/d2ddaaa45540f9dcda09f3745ca4372e031e3b93))
* **pursuit:** Add a profile page, user documents with previews, and owner identity with avatars ([84a0a1c](https://github.com/adrianmross/pursuit/commit/84a0a1cf0316e74d93390acbf37629b19dd49b14))
* **pursuit:** Add a status chooser, rounds as pies, and tasks on every stage ([#58](https://github.com/adrianmross/pursuit/issues/58)) ([db9037c](https://github.com/adrianmross/pursuit/commit/db9037c0e1587b7c786d84ba344b6c5ed047b73e))
* **pursuit:** Add pursuit auth login with browser and device OAuth2 flows ([#48](https://github.com/adrianmross/pursuit/issues/48)) ([4502fb6](https://github.com/adrianmross/pursuit/commit/4502fb6c1547f7c2ba98cd93b828161d13b6b9df))
* **pursuit:** Let the owner behind Vercel deployment protection change their email ([#57](https://github.com/adrianmross/pursuit/issues/57)) ([2720c4d](https://github.com/adrianmross/pursuit/commit/2720c4dfba6f937c35551859981cefa93196a28b))


### Bug Fixes

* **pursuit:** generate api/openapi.json from the served spec and fail CI on drift ([#52](https://github.com/adrianmross/pursuit/issues/52)) ([a90bd16](https://github.com/adrianmross/pursuit/commit/a90bd162a1adaad02dc78fbaad8d316d21430854))
* **pursuit:** Restore the shadcn styling on the pipeline, sign-in and audit search ([#55](https://github.com/adrianmross/pursuit/issues/55)) ([3d2ea09](https://github.com/adrianmross/pursuit/commit/3d2ea0916d7ee6fcebce87a739228c56175a7ff7))
* **pursuit:** Test migrations and the store against Postgres in CI ([#56](https://github.com/adrianmross/pursuit/issues/56)) ([b89be44](https://github.com/adrianmross/pursuit/commit/b89be447369e0724aca75b1a08f4057843fd2813))
* **pursuit:** Tokens can only mint scopes they already hold ([#54](https://github.com/adrianmross/pursuit/issues/54)) ([f01328c](https://github.com/adrianmross/pursuit/commit/f01328ced149016714b63488c3482ac34aa77c3d))

## 0.1.0 (2026-10-31)


### Features

* **api:** POST /v1/batch runs up to 100 requests as the caller ([a9717aa](https://github.com/adrianmross/pursuit/commit/a9717aa964e324b9a955ed3d985892b186c23ff0))
* audit search and filters, search syntax and autocomplete, keyboard table navigation, quick actions ([db649dd](https://github.com/adrianmross/pursuit/commit/db649ddc9c9cccd57f9cf91d21aea9cbe185cea2))
* audit search and time filters, search syntax settings page, responsive search bar ([217824d](https://github.com/adrianmross/pursuit/commit/217824dc01a8b74764ef2453f6962260adba1e69))
* batch API requests and --all-pages for agents ([9009017](https://github.com/adrianmross/pursuit/commit/9009017005e0f87e3672628fa323ff19728294d5))
* **cli:** pursuit batch and a global --all-pages flag ([6ae94cb](https://github.com/adrianmross/pursuit/commit/6ae94cb3a8329f6d91beaec0fab24cd3cb21f99c))
* **dashboard:** themed 404 page served with a 404 status ([308bfaf](https://github.com/adrianmross/pursuit/commit/308bfafd5351ff5880f28054e6999c8ae312ebef))
* **docs:** document batch requests and --all-pages for agents ([43a842b](https://github.com/adrianmross/pursuit/commit/43a842b9ad095a1664de0fb72d1bc1ed35f68f8a))
* **favicon:** validate fetched icons, per-company icon_url, optional Google fallback ([9faa39a](https://github.com/adrianmross/pursuit/commit/9faa39a861a19413321f89e247f05331e2d81f48))
* **favicon:** validate fetched icons, per-company icon_url, optional Google fallback ([d7567bb](https://github.com/adrianmross/pursuit/commit/d7567bbfb71a1df28f4d853e638236ad4fa79326))
* **footer:** link the brand to / and light the heart on hover ([137f9f8](https://github.com/adrianmross/pursuit/commit/137f9f876efca744f8c8572e283db31995cb7d2c))
* **pursuit:** Version the CLI, API, docs and extension together and publish pre-releases ([#44](https://github.com/adrianmross/pursuit/issues/44)) ([624f194](https://github.com/adrianmross/pursuit/commit/624f194009a170c54557fe722a1b1d981c6d6071))
* **web-app:** /start and /applications routes, themed error states ([17dc605](https://github.com/adrianmross/pursuit/commit/17dc605be15387a5f2c78dee74107df2005978af))
* **web-app:** hand-drawn crash and failed sign-in states ([9799112](https://github.com/adrianmross/pursuit/commit/9799112826a358c3e963320464ed883695850834))
* **web-app:** signed-in home at /start, pipeline at /applications ([566e363](https://github.com/adrianmross/pursuit/commit/566e363278caa1244fcd7118c946952b2bbd299a))


### Bug Fixes

* **docs:** green app icon in the welcome hero, uniform step cards ([59fa461](https://github.com/adrianmross/pursuit/commit/59fa46176da74ddc28ed7dd3f7abaf6e4e576efd))
* **docs:** green app icon in the welcome hero, uniform step cards ([994dfcc](https://github.com/adrianmross/pursuit/commit/994dfccfde61fede53c9ac952742cc07a8c7148d))
