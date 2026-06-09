# rt debug-logger — Artifactory Debug Logging via CLI

Temporarily raise log levels on a live Artifactory instance without editing `logback.xml` or restarting the server. All changes are **in-memory and auto-expire** when the timer elapses, so there is no risk of leaving a production instance in a debug-logging state.

---

## Table of Contents

- [Background](#background)
- [Prerequisites](#prerequisites)
- [Commands](#commands)
  - [set](#set)
  - [reset](#reset)
  - [list](#list)
- [Preset Catalog](#preset-catalog)
  - [package-managers (23 presets)](#package-managers)
  - [internal (36 presets)](#internal)
  - [security (7 presets)](#security)
- [Safety: Verbose Presets](#safety-verbose-presets)
- [Level-Merging Rules](#level-merging-rules)
- [Version Requirement](#version-requirement)
- [Known Limitations and TODOs](#known-limitations-and-todos)
- [Architecture](#architecture)

---

## Background

Artifactory 7.x uses the Java [Logback](https://logback.qos.ch/) framework. Normally, changing log levels requires editing `$JFROG_HOME/artifactory/var/etc/artifactory/logback.xml` and either waiting for the 60-second hot-reload or restarting the service — both are disruptive in production.

Since **Artifactory 7.77.0**, the platform exposes a REST endpoint that applies logger-level changes **in memory only**, with a configurable auto-expiry timer:

| Method   | Endpoint                                    | Action                                         |
|----------|---------------------------------------------|------------------------------------------------|
| `POST`   | `/artifactory/api/system/debug/loggers`     | Raise one or more loggers to debug/trace level |
| `DELETE` | `/artifactory/api/system/debug/loggers`     | Immediately reset all loggers to their defaults |

This CLI feature wraps that API with **named presets** — curated sets of logger names sourced directly from the `ST-Artifactory 7.x - logback.xml` support reference guide. Instead of copying class names from a PDF, you select a preset by a human-readable ID.

---

## Prerequisites

- **JFrog CLI** `2.x`
- **Self-hosted Artifactory 7.77.0 or later** (SaaS/Cloud instances are not supported by this API)
- **Admin credentials** (the API requires admin access)
- **Pro or Enterprise license** (required for the debug logger API endpoint)

---

## Commands

### `set`

Enable debug logging for one or more presets.

```
jf rt debug-logger set --preset <id>[,<id>...] [--timer <seconds>] [--level debug|trace] [--force] [connection flags]
```

**Flags**

| Flag        | Required | Default                              | Description                                                                                   |
|-------------|----------|--------------------------------------|-----------------------------------------------------------------------------------------------|
| `--preset`  | Yes      | —                                    | Comma-separated preset ID(s). Run `jf rt debug-logger list` to see all available IDs.        |
| `--timer`   | No       | 300 for verbose; 3600 for all others | How long (in seconds) Artifactory keeps the elevated log level before auto-resetting.        |
| `--level`   | No       | Per-preset default                   | Override the level for every logger in all selected presets. Accepts `debug` or `trace`.     |
| `--force`   | No       | false                                | **Required** when any selected preset is marked verbose (⚠). Without it the command errors. |

**Connection flags** (`--url`, `--user`, `--password`, `--access-token`, `--server-id`, etc.) follow the standard JFrog CLI pattern.

**Examples**

```bash
# Debug a slow Maven deploy — active for 10 minutes
jf rt debug-logger set --preset maven --timer 600

# Debug Docker pushes with trace-level output
jf rt debug-logger set --preset docker --level trace --timer 300

# Debug both Docker and NPM simultaneously
jf rt debug-logger set --preset docker,npm --timer 300

# Debug JDBC queries — verbose preset, requires --force
jf rt debug-logger set --preset jdbc --force --timer 120

# Debug outgoing HTTP (very noisy) — verbose preset
jf rt debug-logger set --preset http-diagnosis --force --timer 60

# Target a specific server profile
jf rt debug-logger set --preset replication --server-id prod-us
```

**What happens on success**

The command prints each logger name and the level it was set to, plus a reminder of how to reset early:

```
[Info] Debug loggers set successfully for 1 logger(s) — active for 600 seconds.
[Info] Loggers set:
[Info]   org.artifactory.maven                                                                    [debug]
[Info]
[Info] To reset before the timer expires, run: jf rt debug-logger reset
```

---

### `reset`

Immediately restore all loggers to their default levels, without waiting for the timer.

```
jf rt debug-logger reset [connection flags]
```

No preset flag is needed — the DELETE endpoint resets everything at once. If no active debug configuration exists, the command prints an informational message and exits successfully (404 is treated as a no-op).

**Example**

```bash
jf rt debug-logger reset --server-id prod-us
```

---

### `list`

Print all available presets in a formatted table. No API call is made — output comes from the embedded preset catalog.

```
jf rt debug-logger list [--category <category>]
```

**Flags**

| Flag         | Required | Default | Description                                                                |
|--------------|----------|---------|----------------------------------------------------------------------------|
| `--category` | No       | all     | Filter output to one category: `package-managers`, `internal`, `security` |

**Example output (truncated)**

```
PRESET             DESCRIPTION                                             LOGGERS  VERBOSE
docker             Docker and OCI image push/pull and metadata events      3        no
jdbc               Every SQL statement Artifactory executes...             1        ⚠ yes
maven              Maven metadata calculation and upload/download events   1        no
npm                NPM metadata extraction, indexing, upload/download      5        no
token-debug        Access token exchange details...                        3        ⚠ yes
```

---

## Preset Catalog

All 66 presets are organized into three categories. The **VERBOSE** column marks presets that require `--force`.

### package-managers

| ID             | Description                                                              | Verbose |
|----------------|--------------------------------------------------------------------------|---------|
| `alpine`       | Alpine package metadata calculation and indexing                         |         |
| `cargo`        | Cargo (Rust) crate metadata and publish events                           |         |
| `cocoapods`    | CocoaPods pod specification and download events                          |         |
| `composer`     | PHP Composer metadata calculation and re-indexing                        |         |
| `conda`        | Conda package metadata and repository events                             |         |
| `conan`        | Conan C/C++ package metadata and upload/download                         |         |
| `cran`         | CRAN (R) package metadata and indexing events                            |         |
| `debian`       | Debian/APT metadata calculation and indexing events                      |         |
| `docker`       | Docker and OCI image push/pull and metadata events                       |         |
| `golang`       | Go module proxy events and metadata                                      |         |
| `helm`         | Helm chart repository index and push/pull events                         |         |
| `huggingface`  | HuggingFace ML model repository events (added in 7.69)                   |         |
| `maven`        | Maven metadata calculation and upload/download events                    |         |
| `npm`          | NPM metadata extraction, indexing, upload/download                       |         |
| `nuget`        | NuGet package metadata and feed events                                   |         |
| `nvidia-nim`   | NVIDIA NIM model repository events                                       |         |
| `opkg`         | OpenWRT opkg package metadata events                                     |         |
| `puppet`       | Puppet Forge module download and metadata events                         |         |
| `pypi`         | PyPI package indexing, upload/download, and metadata extraction          |         |
| `rpm`          | RPM/Yum metadata calculation and re-indexing                             |         |
| `rpm-advanced` | Detailed RPM metadata calculation with timestamps (re-index delay diag.) | ⚠ yes  |
| `rubygems`     | RubyGems metadata extraction and indexing                                |         |
| `terraform`    | Terraform registry module and provider events                            |         |

### internal

| ID                   | Description                                                                              | Verbose |
|----------------------|------------------------------------------------------------------------------------------|---------|
| `aql`                | AQL-to-SQL translation details                                                           |         |
| `binarystore-servlet`| Binarystore servlet extra info for sharding-cluster                                      |         |
| `build-deletions`    | Build deletion process details                                                           |         |
| `build-promotions`   | Build promotion artifact placement and lookup events                                     |         |
| `cache-fs`           | Local Cache-FS / storage provider events                                                 |         |
| `cloud-azure`        | Azure Blob Storage upload/download/delete details                                        |         |
| `cloud-gcs`          | Google Cloud Storage upload/download/delete details                                      |         |
| `cloud-s3`           | S3 object storage upload/download/delete details (7.43+)                                 |         |
| `cold-storage`       | Cold Storage (Warm) retention and eviction events                                        |         |
| `data-transfer`      | JFrog CLI data-transfer plugin (transfer-files command) execution                        |         |
| `derby`              | Derby database and Spring transaction manager events                                     |         |
| `federated`          | Federated repository sync details and shift events (legacy RTFS path)                   | ⚠ yes  |
| `file-locks`         | Filesystem lock events when Artifactory writes to disk                                   | ⚠ yes  |
| `gc`                 | Binary garbage collector (filestore delete) process — not JVM GC                        | ⚠ yes  |
| `general-search`     | General Artifactory request/search events                                                |         |
| `grpc`               | gRPC communication between Artifactory and the Access microservice                       | ⚠ yes  |
| `ha`                 | HA propagation events between cluster nodes                                              |         |
| `heartbeat`          | Artifactory heartbeat check-in events (several lines per heartbeat)                      | ⚠ yes  |
| `hikari`             | HikariCP JDBC connection pool events (parent of `jdbc`)                                  |         |
| `http-diagnosis`     | Outgoing HTTP request headers, TLS, and proxy details (~50 lines per request)            | ⚠ yes  |
| `http-pool`          | Outbound HTTP connection pool usage per route (Access client, S3, etc.)                  |         |
| `import-export`      | Artifactory import/export process (writes to artifactory-import-export-log.log)          |         |
| `jdbc`               | Every SQL statement Artifactory executes, including duration                             | ⚠ yes  |
| `jfconnect`          | Artifactory-side JFConnect microservice interactions                                     |         |
| `leak-detector`      | InputStream leak detector — holds data in JVM heap for 7 days (7.7x+)                   | ⚠ yes  |
| `nfs`                | NFS filestore persistence helper events                                                  |         |
| `quartz-tasks`       | Quartz scheduled task events and lock state in HA clusters                               | ⚠ yes  |
| `replication`        | Classic push/pull replication events (pre-Federated Repositories)                       |         |
| `retention`          | Retention policy execution events                                                        |         |
| `sha256-migration`   | SHA256 column migration job (relevant only for upgrades from pre-5.4.6)                  |         |
| `sharding`           | Sharding filestore read/write operations and logic                                       |         |
| `sharding-cluster`   | Sharding-cluster / cluster-file-system filestore with remote binary provider             |         |
| `sumologic`          | SumoLogic log forwarding events                                                          |         |
| `support-bundle`     | Support bundle generation and download process                                           |         |
| `test-button`        | Remote repository 'Test' button connectivity check                                       |         |
| `user-plugins`       | User plugin loading and execution framework events                                       |         |
| `watch-email`        | Artifactory Watch and email notification events                                          |         |

### security

| ID           | Description                                                                                      | Verbose |
|--------------|--------------------------------------------------------------------------------------------------|---------|
| `crowd`      | Atlassian Crowd/JIRA SSO login events on the Artifactory side                                   |         |
| `http-sso`   | HTTP SSO (Kerberos / external auth header) authentication events                                 |         |
| `ldap-legacy`| LDAP authentication debug logs for Artifactory 7.70 and below                                   |         |
| `oauth`      | GitHub, Google, or OpenID Connect login events                                                   |         |
| `saml-legacy`| SAML SSO sign-in events including decoded Assertion XML (Artifactory < 7.98)                     |         |
| `token-debug`| Access token exchange details between Artifactory and Access (prints token details — sensitive) | ⚠ yes  |

> **Access microservice loggers** (Access LDAP 7.71+, Access SAML 7.98+, SCIM, OIDC, Projects, JFConnect) are not yet included. They target `$JF_HOME/etc/access/logback.xml` via a separate API and will be added in a follow-up.

---

## Safety: Verbose Presets

Some presets are tagged **verbose** because enabling them produces extremely high log volume that can degrade Artifactory performance:

| Preset          | Why it's noisy                                               |
|-----------------|--------------------------------------------------------------|
| `jdbc`          | One log line per SQL statement — can be thousands per second |
| `http-diagnosis`| ~50 log lines per outgoing HTTP request                      |
| `heartbeat`     | Several lines every few seconds, even at idle                |
| `federated`     | High-frequency event stream during active sync               |
| `quartz-tasks`  | Fires on every scheduled task lock/unlock cycle              |
| `file-locks`    | Fires on every file write operation                          |
| `gc`            | High volume during garbage collection runs                   |
| `leak-detector` | Retains JVM heap data — must be removed promptly             |
| `grpc`          | Full gRPC frame tracing between Artifactory and Access       |
| `token-debug`   | Prints authentication token details — security-sensitive     |
| `rpm-advanced`  | Full metadata trace including per-package timestamps         |

For verbose presets:
1. The command **errors** without `--force`, printing the names of the offending presets.
2. With `--force`, a **warning** is always printed even when the command succeeds.
3. The default timer is **300 seconds** (5 minutes) instead of 3600.
4. You should almost always pass `--timer` explicitly to keep the window as short as possible.

---

## Level-Merging Rules

When two presets define the same logger at different levels and no `--level` override is given, the **higher verbosity** wins:

```
trace > debug > info > warn > error
```

For example, if preset A sets `org.artifactory.addon.docker` to `debug` and preset B sets it to `trace`, the merged level is `trace`.

With `--level`, the supplied level overrides every logger in every selected preset, regardless of the per-preset defaults.

---

## Version Requirement

The underlying API (`POST /artifactory/api/system/debug/loggers`) requires **Artifactory 7.77.0 or later**.

The `set` command fetches the Artifactory version at runtime and returns a clear error if the requirement is not met:

```
Error: the debug-logger API requires Artifactory 7.77.0 or later (found 7.71.5)
```

---

## Known Limitations and TODOs

- **Max 100 loggers per call**: the API rejects requests with more than 100 distinct logger entries. Selecting many presets simultaneously may hit this limit; the command reports the count in the error.
- **One active configuration at a time**: the API does not stack calls. A second `POST` while a previous one is active replaces it. Run `reset` first if you need to change the active set.
- **Self-hosted only**: SaaS/Cloud Artifactory does not expose this API.
- **Access microservice presets not yet included**: LDAP (7.71+), SAML (7.98+), SCIM, OIDC, JFConnect-access, Projects loggers target `$JF_HOME/etc/access/logback.xml` and require a dedicated command or `--service` flag. Tracked as a TODO in `presets.go`.

---

## Architecture

The implementation spans two repositories following the standard JFrog CLI split:

### `jfrog-cli-core` — command logic

```
artifactory/commands/debuglogger/
├── presets.go          — 66-entry preset catalog, constants, GetPresetsByCategory()
├── setdebuglogger.go   — SetDebugLoggerCommand (POST)
├── resetdebuglogger.go — ResetDebugLoggerCommand (DELETE)
└── listdebuglogger.go  — ListDebugLoggersCommand (local, no API call)
```

**HTTP pattern** follows the `transferfiles` package convention:
1. `utils.CreateServiceManager(serverDetails, -1, 0, false)`
2. `servicesManager.GetConfig().GetServiceDetails()` → `CreateHttpClientDetails()`
3. `httpDetails.SetContentTypeApplicationJson()`
4. `servicesManager.Client().SendPost/SendDelete(url, body, &httpDetails)`
5. `errorutils.CheckResponseStatusWithBody(resp, body, http.StatusOK)`

**Version check** uses `github.com/jfrog/gofrog/version`:
```go
version.NewVersion(artVersion).AtLeast("7.77.0")
```

### `jfrog-cli` — CLI wiring

```
docs/artifactory/
├── debugloggerset/help.go    — Usage, GetDescription(), GetAIDescription()
├── debugloggerreset/help.go
└── debugloggerlist/help.go

utils/cliutils/commandsflags.go  — flag constants + flagsMap entries
artifactory/cli.go               — "debug-logger" parent command with set/reset/list subcommands
```

The parent command is registered in the `Diagnostics` category in `artifactory/cli.go`, alongside the transfer commands.

**Flag reuse**: the `--force` flag reuses the existing `Force = "force"` constant from `commandsflags.go` (adding a duplicate constant caused a compile error in the map literal).
