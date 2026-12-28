# Changelog

## Unreleased

- fix: the run log no longer shows the values of the properties in the "Parameter" parameter whose name looks like a secret (it contains key, token, secret, pass, pwd, credential, auth, cookie, session, bearer, jwt or dsn), nor the passwords in URL values, when the simulation prints them, e.g. in a URL or a header. Other properties, such as the number of users, are settings and stay readable
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.70

- chore: update pebble in the bundled Gatling to 4.2.2 (CVE-2026-155153)

## v1.0.69

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.0.68

- chore: update the bundled Gatling to 3.17.0 and the Gatling Maven plugin to 4.23.0
- chore: update the bundled Maven to 3.10.3
- chore: update zstd-jni in the bundled Maven plugins to 1.6.0-2 (CVE-2026-150713, CVE-2026-150714, CVE-2026-150715)

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3
- maven 3.9.16 → 3.10.3

## v1.0.67

- chore(deps): bump github.com/getkin/kin-openapi to v0.154.0

## v1.0.66

_Not published: the release build failed the Snyk check on github.com/getkin/kin-openapi v0.153.0. These changes ship with v1.0.67._

- fix: hints and error details state the fact or the next step directly, without "please"
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)
- fix: the run error title says "failed with exit code", like the run log

## v1.0.65

- build(deps): bump the gatling-maven-scaffold group
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: mask system property values in the logged gatling command
- chore: stop logging the gatling enterprise start request body
- chore: stop passing the unused token to ghcr-cleanup (#182)
- fix: system property values are masked in the logged Gatling command
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.0.64

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump the gatling-maven-scaffold group
- build(deps): bump the steadybit group with 3 updates
- chore: ignore CVE-2026-77423 for jline pulled in by scala-compiler
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#173)
- ci: restart test environments without the deployer token (#176)
- ci: stop passing unused secrets to the shared workflow (#175)
- fix: always close gatling enterprise response bodies
- refactor: extract closeBody helper for gatling enterprise responses

## v1.0.63

- ci: install the Snyk CLI for the prune with extension-kit's setup-snyk action
- fix(deps): pin plexus-archiver for maven-jar-plugin to drop zstd-jni 1.5.7-9

## v1.0.62

- build(deps): bump the gatling-maven-scaffold group
- chore(deps): bump golang.org/x/net to v0.62.0
- chore(deps): bump jackson to 2.22.4 and force brotli4j 1.24.0 in gatling maven scaffold (#165)
- feat: show Gatling Enterprise simulation inputs in a parameter group (#164)
- feat: the Gatling Enterprise run shows its Java system properties and environment variables in a "Simulation Inputs" group on platforms that support parameter groups

## v1.0.61

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/extension-kit

## v1.0.60

- chore(deps): bump action_kit_test to v1.4.13 (#160)

## v1.0.59

- chore(deps): bump gatling to 3.16.0 and gatling-maven-plugin to 4.21.12
- chore: ignore util-linux CVE-2026-53615 until debian ships a fix
- chore: remove stale trivyignore entry for netty CVE-2026-75595

## v1.0.58

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): bump jackson to 2.21.7 in gatling maven scaffold
- chore(deps): bump jackson to 2.22.3, including on the gatling maven plugin classpath
- fix: validate image and org before passing them to the snyk cli

## v1.0.57

- Add OpenTelemetry tracing support
- Update dependencies

## v1.0.56

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- chore: remove fixed CVEs from ignore list

## v1.0.55

- Tolerate a prepare request without an experiment key
- Update dependencies

## v1.0.54

- build(deps): bump docker/login-action from 3 to 4
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- build(deps): bump golang from 1.26-trixie to 1.27-trixie
- chore: drop the zip/unzip binaries in favour of archive/zip (#146)
- feat(ci): prune stale snyk projects after a release (#147)
- fix: attach the gatling report again
- refa: drop the dead -Dgatling.resultsFolder flag
- test(e2e): wait for the run and assert the report artifact

## v1.0.53

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#144)

## v1.0.52

- feat: support filtering targets out of discovery

## v1.0.51

- chore(deps): update dependencies
- fix: force netty 4.2.16 and jackson 2.21.4 to resolve transitive CVEs

## v1.0.50

- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v1.0.49

- chore(deps): bump go to 1.26.5 (#142)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#143)

## v1.0.48

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/extension-kit
- chore: add Claude Code workflows (#136)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: resolve data race on the Gatling process exit code (#138)
- fix: resolve the data race on the Gatling process exit code between the process-reaping goroutine and the status/stop handlers
- fix: set a timeout on the Gatling Enterprise HTTP client (#137)
- fix: set a timeout on the Gatling Enterprise HTTP client so a slow or unresponsive API cannot block discovery, status checks or the run lifecycle indefinitely

## v1.0.47

- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#132)

## v1.0.46

- chore: update gatling to 3.15.1 and ignore new netty CVEs (#129)
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## (next)

- Update Gatling to 3.15.1 and gatling-maven-plugin to 4.21.7

## v1.0.45

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.44

- Bump Go to 1.26.3
- Update dependencies

## v1.0.43

- Bump Go to 1.25.9

## v1.0.42

- Update dependencies

## v1.0.41

- fix: move index handler outside conditional block
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.40

- Update dependencies

## v1.0.39

- Update dependencies

## v1.0.38

- Update dependencies

## v1.0.37

- Update dependencies

## v1.0.36

- Update dependencies

## v1.0.35

- Update dependencies

## v1.0.34

- Update dependencies

## v1.0.33

- Update dependencies

## v1.0.32

- Update dependencies

## v1.0.31

- Update dependencies

## v1.0.30

- Update dependencies
- Parameters are optional

## v1.0.29

- Update dependencies

## v1.0.28

- Update dependencies

## v1.0.27

- Update dependencies

## v1.0.26

- Update dependencies

## v1.0.25

- fix: add missing content-type header to POST requests

## v1.0.23

- feat: Add support to ignore tls verification

## v1.0.22

- Show links in experiment logs only for Gatling Enterprise SaaS

## v1.0.21

- Add support for self-signed certificates in Gatling Enterprise
- Updated dependencies

## v1.0.20

- Support Gatling Enterprise
- Updated dependencies

## v1.0.19

- Updated dependencies
- Updated Gatling to 3.13.4
- Removed the old bundle, call via Maven, compare to [this guide](https://docs.gatling.io/release-notes/upgrading/3.10-to-3.11/#replacing-the-hand-made-bundle-with-a-maven-wrapper-based-one)

## v1.0.18

- Optional location selection (can be enabled via STEADYBIT_EXTENSION_ENABLE_LOCATION_SELECTION env var, requires platform => 2.1.27)
- Use uid instead of name for user statement in Dockerfile

## v1.0.17

- Update dependencies (go 1.23)

## v1.0.16

- Set new `Technology` property in extension description
- "Fail" instead of "Error" if the Script is starting but containing some issues.
- Update dependencies

## v1.0.15

- Fix exit code handling

## v1.0.14

- Update dependencies

## v1.0.13

- Update dependencies (go 1.22)

## v1.0.12

- Update dependencies

## v1.0.11

- Update dependencies

## v1.0.10

- Update logo

## v1.0.9

- Update to Gatling 3.10.3

## v1.0.8

- Update dependencies

## v1.0.7

- Update dependencies

## v1.0.6

- Added `pprof` endpoints for debugging purposes
- Update dependencies

## v1.0.4

- update dependencies

## v1.0.2

- migration to new unified steadybit actionIds and targetTypes

## v1.0.1

- update dependencies

## v1.0.0

 - Initial release
