# Changelog

# [0.13.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.12.0...v0.13.0) (2026-12-19)

### Bug Fixes

* **lint:** accept Spanish question words and tidy the question code ([8004042](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/80040429ea4b6915d5ea448254881a071ac02ee1))

### Features

* detect question headings in French, Spanish, German and Arabic ([3a065e7](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/3a065e7a7a41dbdb75813a8960a6c4020271d6c9))

# [0.12.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.11.0...v0.12.0) (2026-12-17)

### Features

* **action:** pass a config file with the config input ([bc5b203](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/bc5b2030decfabf57d746d6af1a625f0b037c81e))
* grade with a configurable set of weights, thresholds and checks ([95a81f6](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/95a81f62dec51575d98a769681c5c121886bded0))
* read weights, thresholds and checks from --config ([034b151](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/034b151a65fbb4dc68e839d95344839f8c5418a1))

# [0.11.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.10.0...v0.11.0) (2026-12-16)

### Features

* add a canonical URL and hreflang check ([5fae023](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/5fae023c70ba7278e0093fd2fd0cad9f47f39656))

# [0.10.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.9.0...v0.10.0) (2026-12-15)

### Features

* check that llms.txt links resolve and report llms-full.txt ([4367a5b](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/4367a5b5d228d744eb4e2667752bba10aa5bc26c))

# [0.9.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.8.0...v0.9.0) (2026-12-14)

### Features

* **domain:** load the crawler list from an embedded JSON file ([a486fa6](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/a486fa6fac6e144d0d736ed5f23e4024f922c387))

# [0.8.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.7.1...v0.8.0) (2026-12-11)

### Features

* **action:** add the as input ([d31c306](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/d31c3068a13da510d80231252b4821a23d815a77))
* **cli:** add --as to fetch the page as a named crawler ([652be94](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/652be94d9f4b851937233dd314e208f45b9b7c3e))
* **domain:** compare a page fetched with a crawler's user agent ([63e219f](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/63e219f4d2408ecb659cb4e512bb1268add9e984))

## [0.7.1](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.7.0...v0.7.1) (2026-12-10)

### Bug Fixes

* **release:** move v0 without failing a published release ([de6e5cf](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/de6e5cf707dad863fed079a3d0010f3843c36635))
* **release:** publish a version that was tagged but never released ([845e8c5](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/845e8c5e364cc1ef05a96a02832d9d125cc31571))

# [0.7.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.6.0...v0.7.0) (2026-12-10)

### Features

* **action:** download the prebuilt binary instead of building with Go ([0923cbf](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/0923cbfab42985d33b3566023b946cf4a5c1b6b4))
* **release:** attach prebuilt binaries and checksums to each release ([50e31f2](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/50e31f277910352acb3eebde7b7e476c3fb2b5e0))

# [0.6.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.5.0...v0.6.0) (2026-12-09)

### Bug Fixes

* **site:** give each new file a minute to reach the edge in the smoke test ([c746592](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/c74659235b8c956f71f09aa0c07c832734cb24fa))

### Features

* **action:** use the Markdown report as the job summary ([dd44a42](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/dd44a424f37061d1214ca30fad7088aee194fb80))
* **report:** add a Markdown report with --format markdown and --markdown ([dfdeac7](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/dfdeac765a79db5eefe6860c7b9627e836ebf6c0))

# [0.5.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.4.0...v0.5.0) (2026-12-08)

### Features

* **audit:** audit several pages at once and aggregate their scores ([0f5b193](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/0f5b1934d69d397004ec2678936a3e66ab3cfe4d))
* **cli:** accept several URLs, and --sitemap with --limit ([037a7ea](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/037a7eacf3bfa6623d4af551df3cdb5b0b6c6919))
* **report:** text, JSON and HTML reports for several pages ([7a114ff](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/7a114ff0593bf3da2e828868c2f002bf134ad58a))

# [0.4.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.3.1...v0.4.0) (2026-12-07)

### Bug Fixes

* **site:** fit the checks tables inside their block on a phone ([0c5056d](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/0c5056d0528e25ba1a9bf3c2cfde0e83d08acd24))

### Features

* **report:** build the HTML report from the site's shared blocks ([1c8d6d0](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/1c8d6d04c77a7b9a4df2ba898136fbb7b2a16dff))

## [0.3.1](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.3.0...v0.3.1) (2026-12-06)

### Bug Fixes

* take the shared stylesheet with the violet accent ([7b9cef8](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/7b9cef8bf0e5aa75be4ba3f43fc28133c5cb2239))

# [0.3.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.2.1...v0.3.0) (2026-12-04)

### Bug Fixes

* **assets:** grey logo, banner, social preview and demo terminal theme ([42cca3f](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/42cca3f697ec2a7d99815f35638378a546798fed))

### Features

* **report:** black and white HTML report with a light theme switch ([92c953f](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/92c953fa917854d3b327849290a9cfef0a92decf))
* **site:** add the shared black and white stylesheet, script and fonts ([8325143](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/8325143062513e27288b44adcb72ab48c8256cbc))
* **site:** restyle the home page, playground and 404 in black and white ([83ceb76](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/83ceb7652aff8d11e7fdd8b6a1f7ec266253942f))

## [0.2.1](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.2.0...v0.2.1) (2026-12-03)

### Bug Fixes

* **site:** wait for the new version to reach the edge before the smoke test ([062d766](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/062d76610344cec9ae72d79a3b812db7da7e004b))

# [0.2.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.1.0...v0.2.0) (2026-12-03)

### Bug Fixes

* **stats:** compare coverage with a half-point tolerance ([baf97b4](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/baf97b4ea7006f6452571418f63a568cf4bafd9a))

### Features

* **adapters:** in-memory fetcher for pasted documents ([00bd35e](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/00bd35e70da6914f46cf49ec129fd96c0dd79e0c))
* **application:** optional Renderer port for the text check ([01370f7](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/01370f70e2e94e16d2467562a9a32ec60fbf43d9))
* **chrome:** headless Chrome renderer over DevTools behind the address guard ([621957c](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/621957c4ef127729ba3497bc67529a01253c0456))
* **cli:** --render and --chrome flags, render input for the Action ([6f7a56c](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/6f7a56cb720e4024a1bb7a0338ec9efaf178fef2))
* **domain:** measure the share of rendered text present in the raw HTML ([9279d21](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/9279d2166edf07f7400a06613fe5de69d0839ddc))
* **playground:** run the audit as WebAssembly on pasted input or a live URL ([16e9927](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/16e9927b573aee0eb7e4f3b0cd2eaeadcd178713))
* **site:** guarded fetch endpoint for the playground in the site Worker ([d3b242c](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/d3b242cf3935e367b0e74b60dd04fd2f580f06a6))
* **site:** playground page with presets from the fixture sites ([c4f7bcb](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/c4f7bcb4561ca6fd528a24469d9aedad77fbb219))

# [0.1.0](https://github.com/issamYahiaoui/ai-crawl-readiness/compare/v0.0.0...v0.1.0) (2026-12-01)

### Features

* audit use case, terminal, JSON and HTML reports, crawl-ready CLI ([c937dc4](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/c937dc40694375210bfb16dd439cd36a26bbb429))
* **demo:** logo, banner, social preview, VHS demo and captioned walkthrough ([cee7f48](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/cee7f4806fb4a2327f7377fc70bbb04393510208))
* **domain:** robots, sitemap, text, JSON-LD, llms.txt, heading and date checks with weighted score ([4e16139](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/4e16139a2a63b2656b2a70e9b2ca827be1fb90fd))
* **fetch:** HTTP fetcher that refuses private and internal addresses ([574ade5](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/574ade57ffbe2578d78dd85f52060346a0f3034f))
* **tools:** time-per-site benchmark and generated README numbers ([862ab5d](https://github.com/issamYahiaoui/ai-crawl-readiness/commit/862ab5d69ade11a2ca43a5771ec32968c4dcd5be))

Entries are written by semantic-release on every release from `main`.
