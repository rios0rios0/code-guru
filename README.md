<h1 align="center">Code Guru</h1>
<p align="center">
    <a href="https://github.com/rios0rios0/code-guru/releases/latest">
        <img src="https://img.shields.io/github/release/rios0rios0/code-guru.svg?style=for-the-badge&logo=github" alt="Latest Release"/></a>
    <a href="https://github.com/rios0rios0/code-guru/blob/main/LICENSE">
        <img src="https://img.shields.io/github/license/rios0rios0/code-guru.svg?style=for-the-badge&logo=github" alt="License"/></a>
    <a href="https://github.com/rios0rios0/code-guru/actions/workflows/default.yaml">
        <img src="https://img.shields.io/github/actions/workflow/status/rios0rios0/code-guru/default.yaml?branch=main&style=for-the-badge&logo=github" alt="Build Status"/></a>
    <a href="https://sonarcloud.io/summary/overall?id=rios0rios0_code-guru">
        <img src="https://img.shields.io/sonar/coverage/rios0rios0_code-guru?server=https%3A%2F%2Fsonarcloud.io&style=for-the-badge&logo=sonarqubecloud" alt="Coverage"/></a>
    <a href="https://sonarcloud.io/summary/overall?id=rios0rios0_code-guru">
        <img src="https://img.shields.io/sonar/quality_gate/rios0rios0_code-guru?server=https%3A%2F%2Fsonarcloud.io&style=for-the-badge&logo=sonarqubecloud" alt="Quality Gate"/></a>
    <a href="https://www.bestpractices.dev/projects/12023">
        <img src="https://img.shields.io/cii/level/12023?style=for-the-badge&logo=opensourceinitiative" alt="OpenSSF Best Practices"/></a>
</p>

A CLI tool that leverages AI (Anthropic Messages API, Claude Code CLI, or OpenAI API) to automatically review pull requests across GitHub and Azure DevOps, enforcing coding standards from configurable rule files.

## Features

- Multi-provider support via [gitforge](https://github.com/rios0rios0/gitforge): GitHub and Azure DevOps
- Three AI backends: Anthropic Messages API, Claude Code CLI (`claude --print`), or OpenAI Chat Completions API
- Rule-based reviews using Markdown files from [guide](https://github.com/rios0rios0/guide) (or any directory)
- YAML `frontmatter` in rules for file-glob-based filtering (e.g., `paths: ["**/*.go"]`)
- Project-aware reviews: the reviewed repository's own `AGENTS.md` (or `CLAUDE.md`) is loaded automatically (on any provider) and forwarded to the AI as project-specific context, so the review honours the project's documented conventions — see [Project Guidelines](#project-guidelines-agentsmd--claudemd)
- Intent-aware reviews: the PR's title, branch names, description, and commit count are forwarded to the AI so it can judge whether the diff actually does what the author claims and flag undocumented scope creep — see [Pull Request Context](#pull-request-context-intent-aware-reviews)
- Agentic reviews (`ai.claude.mode: agentic`): the pull request is checked out and Claude Code reviews the whole repository as a read-only agent — six passes (guidelines, bugs, git history, code comments, security, design), a confidence filter on every finding, one thread per finding, and a report of what was checked and what was dropped — inside a hardened sandbox — see [docs/AGENTIC_REVIEWS.md](docs/AGENTIC_REVIEWS.md)
- Reviews in Kubernetes Jobs (`server.executor: kubernetes`): the webhook server runs the cheap gates itself and hands each review that needs the AI to its own Job, created from a template you own, with a fleet-wide concurrency cap, a durable FIFO queue, and a guaranteed notice when a review pod dies — see [docs/AGENTIC_REVIEWS.md](docs/AGENTIC_REVIEWS.md#the-kubernetes-job-executor)
- Inline and general PR comments posted back via gitforge
- Three modes: single PR review, batch review-all, and discover (list open PRs)
- Reviews each PR exactly once — subsequent pushes are no-ops. To request a re-review, post a PR comment that mentions `@code-guru` (case-insensitive), the account the bot itself posts under when that account is listed in `bot_identities`, or — on Azure DevOps, with no configuration — the bot picked straight out of the comment box's `@`-autocomplete — see [Mentioning the bot](#mentioning-the-bot). On GitHub the mention works both in a PR-wide comment and inside an inline review thread. On a re-review the bot acts as a reviewer who reads the existing conversation: it loads every prior bot inline thread plus every reply, classifies each as `resolved` / `outstanding` / `outdated`, posts one short reply **nested inside each prior thread** (via the provider's `ReplyToThread`, so the answer lands below the author's reply like a human reviewer rather than as a separate same-line comment), and auto-closes the threads it considers resolved (Azure DevOps thread state `fixed`). Net-new findings only land if the diff genuinely warrants one and it does NOT overlap a thread the bot already addressed — replacing the pre-existing failure mode where every re-review flooded the PR with reworded duplicates of every prior comment. The bot recognises its own prior comments by the built-in `code-guru` login shape, by self-detecting the account that posted its PR-wide review annotations on the PR, and by any identity listed in `bot_identities` (env `CODE_GURU_BOT_IDENTITIES`) — so re-reviews still read and resolve prior threads when the deployment posts under a service account

## Installation

### Quick Install (Recommended)

Install `code-guru` with a single command:
```bash
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh
```

Or using wget:
```bash
wget -qO- https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh
```

### Installation Options

The installer supports several options:
```bash
# Install specific version
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh -s -- --version 2.1.0

# Install to custom directory
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh -s -- --install-dir /usr/local/bin

# Show what would be installed without doing it
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh -s -- --dry-run

# Force reinstallation
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh -s -- --force

# Install only when the build provenance is verified too
curl -fsSL https://raw.githubusercontent.com/rios0rios0/code-guru/main/install.sh | sh -s -- --attestation require
```

#### Build Provenance

The script finds the latest release on github.com instead of the GitHub API, so it needs no token, and it installs the archive only when its SHA-256 matches the `checksums.txt` published with the release. From `2.1.0` on, every release archive also carries a GitHub artifact attestation, signed by the shared Go binary workflow of [rios0rios0/pipelines](https://github.com/rios0rios0/pipelines) that built it, and the release publishes it as `attestation.jsonl`. When the [GitHub CLI](https://cli.github.com/) (`2.51.0` or later) is installed, the script runs `gh attestation verify` on the archive with that file, after the checksum, with no token and no request to the GitHub API, and installs nothing unless it proves that this workflow built the archive from `rios0rios0/code-guru` on a GitHub-hosted runner. With such a `gh`, the script refuses a release from `2.1.0` on whose `attestation.jsonl` cannot be downloaded, in every mode but `skip`, unless `gh` holds a token for github.com (`gh auth login` or `GH_TOKEN`) to fetch the attestation from the API instead.

`--attestation` (or `CODE_GURU_ATTESTATION`, which [`code-guru self-update`](#self-update) reads too) sets what happens when the script cannot verify the archive:

- `auto` (the default) warns and relies on the checksum alone when `gh` is missing or older than `2.51.0`, and for a release older than `2.1.0` named with `--version`, which carries no attestation. The latest release is never exempted for its age; without a token, though, one older than `2.1.0` is installed on its checksum alone, which `require` refuses.
- `require` fails in each of those cases instead, before downloading the archive.
- `skip` never verifies the attestation.

### Alternative Installation Methods

With Go:

```bash
go install github.com/rios0rios0/codeguru/cmd/code-guru@latest
```

Or build from source:

```bash
git clone https://github.com/rios0rios0/code-guru.git
cd code-guru
go build -o code-guru ./cmd/code-guru/
```

## Configuration

Create `~/.config/code-guru.yaml` (or `~/.code-guru.yaml`), or name with `-c`/`--config` a file you trust that is not
part of the code under review; without one, `review` and `serve` take every setting from the `CODE_GURU_*` variables
(see [Environment Variable Configuration](#environment-variable-configuration)), and `review-all` and `discover` exit
non-zero. A file in the working directory (`.code-guru.yaml`, `.config/code-guru.yaml`, `configs/code-guru.yaml`) is
read only when `--config` names it, and code-guru names every one it skips in a warning. The working directory is
often a checkout of the code under review, where that file is the pull request author's to write: read as
configuration, it would choose the program code-guru starts (`ai.claude.binary_path`), the token it acts with (a
`token` expands any variable and reads any file) and whether it approves and merges.

```yaml
providers:
  # A provider without a token uses yours (see "Token Resolution" below).
  - type: 'github'
    token: '${GITHUB_TOKEN}'
    organizations:
      - 'rios0rios0'
  - type: 'azuredevops'
    token: '${AZURE_DEVOPS_PAT}'
    organizations:
      - 'MyOrg'

ai:
  backend: 'claude'
  # When true, the bot also records a native pull request review (Approved /
  # Changes Requested) on the platform's reviewer panel in addition to the
  # text completion annotation. Defaults to true; set to false to opt out.
  submit_native_review: true
  # When false (the default), draft PRs are skipped entirely — set to true to
  # opt back in.
  review_drafts: false
  # Times the AI backend is re-sampled per review when it returns a non-JSON or
  # transient-error response before the review is marked failed. Defaults to 3;
  # set to 1 to disable retries.
  max_attempts: 3
  # When true (the default), the reviewed repository's own root AGENTS.md (CLAUDE.md
  # when there is none) is loaded and forwarded to the AI as project-specific review context. Set to
  # false to opt out.
  project_guidelines: true
  # When true (the default), the PR's description and commit count are fetched
  # from the provider and forwarded to the AI as intent context (together with
  # the title and branch names already in the prompt). Set to false to opt out.
  pr_metadata: true
  # Byte budgets for the two documents sent alongside the diff. The defaults
  # (1 MiB / 64 KiB) assume a 1M-token context window — the guidelines budget
  # is roughly a quarter of it. Lower max_guidelines_bytes on a small-window
  # backend (e.g. a 128K-token model, or Anthropic with context_1m disabled).
  max_guidelines_bytes: 1048576
  max_pr_description_bytes: 65536
  # When true (the default), a pull request too large for the model's context
  # window is reviewed in batches instead of being skipped. Costs one model
  # call per batch; max_review_batches caps how many a single review may use.
  batch_large_reviews: true
  max_review_batches: 20
  claude:
    # Requires a Claude CLI that supports `--system-prompt-file`. The review
    # instructions are handed over in a file rather than on the command line,
    # because the operating system caps how long a single argument may be and
    # a multi-language rule set can exceed it. An absolute path or a command
    # name found on PATH; a relative path is refused. The CLI starts in an
    # empty directory of its own and loads only your user settings, no MCP
    # server and no CLAUDE.md, so the `.claude/settings.json`, `.mcp.json` or
    # CLAUDE.md of a checkout you run code-guru in never runs or steers a review.
    # Nor does it inherit code-guru's own CODE_GURU_* variables, which hold its
    # tokens and keys.
    binary_path: 'claude'
    model: 'sonnet'
    max_turns: 1
  openai:
    api_key: '${OPENAI_API_KEY}'
    model: 'gpt-4o'

rules:
  path: '${HOME}/Development/github.com/rios0rios0/guide/.ai/claude/rules'
  categories: []

# Account identities the bot posts review comments under. Only needed when the
# deployment posts under a service account whose login does not start with
# `code-guru` (common on self-hosted Azure DevOps). Used for two things:
# (1) on a re-review the bot recognises its own prior threads and resolves them
# instead of re-posting; (2) each entry also becomes an @-mention that requests a
# re-review, so users can summon the bot by the name they see on the PR.
# Because of (2), list ONLY accounts this bot posts under — see
# "Mentioning the bot" below. The bot also self-detects (1) from its own PR-wide
# review annotations, so this is optional. Override via CODE_GURU_BOT_IDENTITIES.
bot_identities:
  - 'svc-codeguru@example.com'
```

### Token Resolution

A `token` value supports three resolution strategies:
1. **Environment variable**: `${GITHUB_TOKEN}` expands from the environment
2. **File path**: if the resolved string is a file path, its contents are read
3. **Inline**: literal token string

A command takes the first token it finds for the pull request's provider, in this order:

1. **GitHub App installation** (`review` on GitHub): when `CODE_GURU_GITHUB_INSTALLATION_ID` names an installation and
   `github_app` is configured, as on the review Jobs of the Kubernetes executor. A failed exchange fails the review
   rather than moving on to another identity.
2. **Configuration**: the `token` of the first `providers[]` entry for the provider that has one; `review` also reads
   `CODE_GURU_PROVIDER_TOKEN` when no entry for that provider has a token. An entry whose `token` resolved to nothing
   (`'${GITHUB_TOKEN}'` with `GITHUB_TOKEN` unset) does not hide `CODE_GURU_PROVIDER_TOKEN`.
3. **Your own credential**, when nothing above supplied a token (`review`, `review-all` and `discover`):
   - GitHub: `GH_TOKEN`, then `GITHUB_TOKEN` (declined while `GITHUB_SERVER_URL`, `GITHUB_API_URL` or a `*.ghe.com` `GH_HOST` names another GitHub server), then the `gh` CLI's session (`gh auth token --hostname github.com`).
   - Azure DevOps: `AZURE_DEVOPS_EXT_PAT`, then `SYSTEM_ACCESSTOKEN`, then the `az` CLI's session
     (`az account get-access-token` for Azure DevOps), issued in the Microsoft Entra tenant of the pull request's
     organization.

   After `gh auth login` or `az login`, `code-guru review <pr-url>` needs no forge token configured. The log says where
   the token came from, never the token itself. A CLI token can be short-lived (an `az` one can come with minutes
   left), so it is never kept for long: a review asks for a fresh one before it posts its results, `review-all` asks
   again for each pull request, and `discover` for each organization.

   A review on your own credential posts its findings and its replies under your account and prints its verdict, but it
   never votes or merges, whatever `ai.submit_native_review` or `trivial.auto_merge` say: an approval or a merge is the
   bot's identity's to make, not an action you chose, and the configuration that switches them on need not be yours
   (`--config` can name a file a repository you cloned ships). Nor does it post any of the bot's status notices (the
   "reviewing" marker, the completion and failure annotations, the batched-review notice). Those are how the bot
   recognises its own account and its earlier reviews: posted under yours, they would make the server take you for the
   bot, answering and closing your threads, and skip the pull request as already reviewed.

Every token, configured or your own, goes only to the provider's fixed hosts (`api.github.com`, `dev.azure.com`, and
`github.com` for the agentic mode's checkout), never to a host taken from a URL. An Azure DevOps entry under
`organizations` must therefore be the organization's name, `https://dev.azure.com/<name>` or
`https://<name>.visualstudio.com`; `review-all` and `discover` refuse anything else before they look a token up or
make a request. Without that rule, a configuration file you did not write, such as one a repository you cloned ships,
could name its own host as an organization and receive your token.

The webhook server (`serve`) and the review Jobs its Kubernetes executor starts (`review --job-name`) never use step 3:
they act only as the identity the operator configured, so a missing token fails the delivery or the Job instead of
reviewing, approving or merging as whoever is signed in on the host.

## Usage

### Discover open PRs

```bash
code-guru discover
```

### Review all open PRs (batch mode)

```bash
code-guru review-all --dry-run
code-guru review-all
```

Both read `~/.config/code-guru.yaml` (or `~/.code-guru.yaml`); name another file with `-c`.

### Review a single PR

```bash
code-guru review https://github.com/org/repo/pull/123
code-guru review https://dev.azure.com/org/project/_git/repo/pullrequest/456
code-guru review --mentioned https://github.com/org/repo/pull/123   # as a requested re-review
```

`review` exits non-zero when it could not review the pull request, so a CI step (or a Kubernetes review Job) fails
visibly instead of passing silently.

### Self-Update

```bash
code-guru self-update            # install the latest release, after asking
code-guru self-update --force    # install it without asking
code-guru self-update --dry-run  # only show what would be installed
```

From `2.1.0` on, `code-guru self-update` verifies the release it installs. It checks the archive's SHA-256 against the
release's `checksums.txt` and the digest GitHub reports, and then has `gh attestation verify` prove its build
provenance: from the release's `attestation.jsonl` with no token, or through the API when `gh` holds one.
`CODE_GURU_ATTESTATION` sets what happens when `gh` cannot verify the archive: `auto`, the default, warns and relies
on the digests alone when `gh` is missing or older than `2.51.0`, `require` refuses, and `skip` never verifies. A
release from `2.1.0` on whose `attestation.jsonl` cannot be downloaded is refused when `gh` holds no token, in `auto`
too. An archive `gh` does not verify is never installed, and every refusal leaves the running binary untouched.

### Flags

| Flag            | Description                                    |
|-----------------|------------------------------------------------|
| `-c, --config`  | Path to config file (default: `~/.code-guru.yaml`, then `~/.config/code-guru.yaml`; never the working directory; `serve` refuses it) |
| `--backend`     | AI backend: `openai`, `claude`, or `anthropic` |
| `--rules-path`  | Path to rules directory                        |
| `--dry-run`     | Run review without posting comments            |
| `-v, --verbose` | Enable debug logging                           |
| `--mentioned`   | (`review` only) Review as a requested re-review: bypass the review-once gate and resolve the bot's earlier threads |
| `--job-name`    | (`review` only) The Kubernetes review Job running this review, stamped on its outcome notices; set by the server's Kubernetes executor, not by hand |

## Supported Providers

| Provider     | Type Key      | PR Comments | Inline Comments |
|--------------|---------------|-------------|-----------------|
| GitHub       | `github`      | Yes         | Yes             |
| Azure DevOps | `azuredevops` | Yes         | Yes             |

## AI Backends

| Backend     | Key         | How It Works                                             |
|-------------|-------------|----------------------------------------------------------|
| Anthropic   | `anthropic` | Calls the Anthropic Messages API directly over HTTP      |
| Claude Code | `claude`    | Invokes `claude --print` CLI as a subprocess             |
| Claude Code (agentic) | `claude` + `ai.claude.mode: agentic` | Checks the PR out and runs Claude Code as a read-only reviewing agent over it ([details](docs/AGENTIC_REVIEWS.md)) |
| OpenAI      | `openai`    | Calls the Chat Completions API with JSON response format |

## AI Verdict

Each review returns a verdict alongside comments:

| Verdict            | Meaning                                        |
|--------------------|------------------------------------------------|
| `approve`          | No blocking issues, safe to merge              |
| `request_changes`  | Error-level issues that must be fixed          |
| `comment`          | Informational feedback only, not blocking      |

The verdict is printed as `VERDICT:<value>` for machine parsing.

## Mentioning the bot

A PR is reviewed once; later pushes are no-ops. To ask for a re-review, mention
the bot in a PR comment. Three things count as a mention:

1. **`@code-guru`** — always accepted, on every deployment, with no configuration.
2. **The account the bot posts under** — every entry in `bot_identities`
   (env `CODE_GURU_BOT_IDENTITIES`) is normalised into the `@`-mention a user
   would actually type, because on the PR they see the service account, not
   `code-guru`:

   | `bot_identities` entry                   | Also accepted as                                     |
   |------------------------------------------|------------------------------------------------------|
   | `code-guru[bot]`                         | `@code-guru`                                         |
   | `svc-codeguru@corp.example`              | `@svc-codeguru`, `@svc-codeguru@corp.example`        |
   | `8f3a1e2b-…` (Azure DevOps identity GUID) | `@<8f3a1e2b-…>`                                     |

3. **Itself, picked from the Azure DevOps `@`-autocomplete** — no configuration
   at all. See [Azure DevOps `@`-autocomplete](#azure-devops--autocomplete) below.

Matching is case-insensitive and stops at a word boundary, so
`@svc-codeguru-staging` does **not** count as a mention of `@svc-codeguru`.

> **List only accounts this bot posts under.** Entries in `bot_identities` are
> live re-review triggers, so adding a shared automation account there means
> anyone typing its name starts a full review. Third-party automation accounts
> belong in `trivial.auto_merge_allowed_authors` instead.

**Where the mention works.** On Azure DevOps, any PR comment. On GitHub, both a
PR-wide comment and a reply inside an inline review thread — the latter requires
the App to subscribe to `Pull request review comments` (see
[Endpoints](#endpoints)). A single GitHub review submission carrying the mention
in several inline comments is de-duplicated into one review.

### Azure DevOps `@`-autocomplete

The ADO comment box replaces an autocompleted mention with `@<identity-guid>`
markup, so the account name a user picked never reaches the webhook and a
name-shaped `bot_identities` entry cannot match it.

That form is recognised anyway: when a comment carries `@<…>` markup that
nothing else matched, the bot asks Azure DevOps which identity its own PAT
authenticates as (`_apis/connectionData`, cached per organisation for the life
of the process) and compares the two. **Picking the bot out of the autocomplete
therefore works with no configuration.** Ordinary comments never pay for the
lookup — it only runs when the body carries a well-formed `@<guid>` that the
plain-text scan already failed on, and never for an organisation outside
`server.allowed_organizations`.

If the lookup cannot run (no PAT, the API is unreachable), the bot logs a
warning and falls back to the two configured forms above — typing `@code-guru`
as plain text always works. An `@<…>` mention that resolves to somebody else is
logged at `Info` naming the ids it saw, so a mention that summoned nobody is
visible in the pod log at the default level instead of being dropped silently.

## Trivial PR Detection

When trivial detection is enabled and CI has passed, PRs matching built-in adapters are handled **without calling the LLM**, saving tokens. In webhook mode, CI status is provided by the webhook event. In CLI mode, CI status detection is planned via gitforge's `GetPullRequestCheckStatus()` (not yet available).

There are two categories of trivial adapters:

### Update Adapters (Dependency Updates)

These detect dependency update PRs and auto-approve them.

| Adapter          | Dependency files                                                                  |
|------------------|-----------------------------------------------------------------------------------|
| `update-go`      | `go.mod`, `go.sum`, `go.work`, `go.work.sum`                                      |
| `update-node`    | `package.json`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`                |
| `update-python`  | `pyproject.toml`, `requirements*.txt`, `pdm.lock`, `poetry.lock`, `uv.lock`       |

A PR matches when it changes at least one of the adapter's dependency files and nothing else besides the `CHANGELOG.md` and the pending [chlog](https://github.com/luizjhonata/chlog) fragments that record the update (added or edited directly under `.changes/unreleased/`). A deleted fragment means a release compiled it, so a PR that deletes one is never a dependency update.

### Bump Adapters (Version Bumps / Releases)

These detect version bump (release ceremony) PRs. A release PR may change three kinds of file:

- the `CHANGELOG.md`;
- the [chlog](https://github.com/luizjhonata/chlog) fragments the release compiled into it, which it **deletes** from `.changes/unreleased/` (any other deletion means the PR is not a release);
- the language's version files: the adapter's defaults below, the `version_files` that [AutoBump](https://github.com/rios0rios0/autobump)'s built-in defaults declare for the language, and the `version_files` of the repository's own `.autobump.yaml`.

If the repo contains an `.autobump.yaml` config file, the adapter also validates that all version files declared in the config are present in the PR. Missing files result in a **reject** verdict.

A version file is often code (`main.go`, `docs/docs.go`, `__init__.py`), so its name alone never approves it: every version file's diff must replace version strings and do nothing else, and each changed version must become the release version, the one the `CHANGELOG.md` gains a `## [x.y.z]` heading for. A diff that touches anything else, a version that does not match the heading, or a diff the provider cannot serve sends the PR to the LLM review instead.

| Adapter          | Default Files                          | AutoBump Language Key | AutoBump built-in version files                                                   |
|------------------|----------------------------------------|-----------------------|-----------------------------------------------------------------------------------|
| `bump-go`        | `CHANGELOG.md`                         | `go`                  | `main.go`, `cmd/main.go`, `cmd/*/main.go`, and `docs/{docs.go,swagger.*,openapi.*}` under the root, `cmd/` and `cmd/*/` |
| `bump-node`      | `package.json`, `CHANGELOG.md`         | `typescript`          | `package.json`                                                                    |
| `bump-python`    | `*/__init__.py`, `CHANGELOG.md`        | `python`              | `{project_name}/__init__.py`                                                      |

### Other Adapters

| Adapter        | Matches When                                                    |
|----------------|-----------------------------------------------------------------|
| `docs-only`    | Only `*.md` files changed (excluding a `CHANGELOG.md`-only change — see note) |

> **Note — a release is only ever a version bump.** A PR that touches **only** `CHANGELOG.md`, or whose `CHANGELOG.md` gains a `## [x.y.z]` release heading, is a version bump / release ceremony, so it is matched **exclusively** by the `bump-*` adapters. The `docs-only` and `update-*` adapters decline it, even when its files would pass for theirs (a Node release edits `package.json` too): the changelog may still *accompany* a documentation or dependency change, but a release can never be settled as one. When they cannot read the changelog's diff, they decline as well. This means disabling the `bump-*` adapters reliably keeps version bumps out of trivial auto-merge, instead of having them silently fall through to `docs-only` or `update-*`.

### Approve-Only Adapters

An adapter listed under `approve_only_adapters` settles a PR exactly like one under `adapters` — the LLM is skipped and the verdict posts at once — but its approval **never auto-merges**, whatever `auto_merge` and `auto_merge_allowed_authors` say: the PR is approved and left for a human to merge. That is the setting for release PRs, which are cheap to verify mechanically but ship a release when merged:

```yaml
trivial:
  adapters: ['docs-only', 'update-go', 'update-node', 'update-python']   # approve, and auto-merge when allowed
  approve_only_adapters: ['bump-go', 'bump-node', 'bump-python']       # approve, never merge
  auto_merge: true
```

Approve-only adapters run before the others, so a PR that both kinds would claim is settled by the approve-only one, and an adapter listed in both is approve-only. Listing adapters only here turns trivial detection on, just like listing them under `adapters`.

> **Note — a file list that may be incomplete is never settled.** When the provider lists a changed file without its path (a deleted file named only by its old path), it may have dropped other deleted files from the list, so trivial detection skips that PR and the LLM reviews it.

### Configuration

Configure in `~/.config/code-guru.yaml`:

```yaml
trivial:
  enabled: true
  adapters:
    - 'update-go'
    - 'bump-go'
    - 'docs-only'
  approve_only_adapters: []   # adapters whose approvals never auto-merge (e.g. 'bump-go')
  auto_merge: false      # opt-in; true completes the PR after a trivial-approve verdict
  merge_strategy: ''     # 'merge' / 'squash' / 'rebase' — empty falls back to platform default
  delete_source_branch: true   # default on; deletes the source branch after an auto-merge (false keeps it)
  auto_merge_allowed_authors:   # restrict auto-merge to these PR authors; empty = any author
    - 'autobump@example.com'
    - 'autoupdate@example.com'
```

Or via environment variables:

```bash
CODE_GURU_TRIVIAL_ADAPTERS=update-go,bump-go,docs-only
CODE_GURU_TRIVIAL_APPROVE_ONLY_ADAPTERS=bump-node,bump-python   # approved, never auto-merged
CODE_GURU_TRIVIAL_AUTO_MERGE=true
CODE_GURU_TRIVIAL_MERGE_STRATEGY=squash
CODE_GURU_TRIVIAL_DELETE_SOURCE_BRANCH=false   # keep the source branch after an auto-merge (default deletes it)
CODE_GURU_TRIVIAL_AUTO_MERGE_AUTHORS=autobump@example.com,autoupdate@example.com
```

`auto_merge` is intentionally off by default — it bypasses human review and merges cross-system, so the gate is "operator must explicitly opt in". A merge failure logs at warn and the trivial-approve verdict still stands; the PR author can complete the merge manually from the platform UI.

`auto_merge_allowed_authors` decides **who** is trusted to merge unattended, separately from triviality (which decides **what** is eligible). When non-empty, only PRs whose author matches an entry (case-insensitive) auto-merge — so a human's docs PR is approved but left for a human to merge, while a trusted automation account's PR (dependency bumps, config refresh) merges on its own. An approve-only adapter's approval never merges, even for an allow-listed author (see [Approve-Only Adapters](#approve-only-adapters)). Leaving it empty keeps the historical "any author" behaviour; that is **not recommended together with policy bypass**, because it force-merges every trivial PR — including a human's — past `Required reviewers` (the bot logs a warning in that case). A docs-only diff is not inherently safe: prose can carry a malicious install command, a poisoned package name, or a phishing link, and bypass means no human ever reviews it.

`delete_source_branch` is **on by default**: when a trivial PR auto-merges, its source branch is deleted once the merge completes — Azure DevOps removes it as part of completing the PR, GitHub deletes the head ref afterwards. It only has an effect when `auto_merge` actually fires (no merge, no branch to delete), and the deletion is best-effort — a failure is logged and never fails the merge, so the PR still shows as merged. Set it to `false` (or `CODE_GURU_TRIVIAL_DELETE_SOURCE_BRANCH=false`) to keep merged branches in place.

## Auto-Complete (Azure DevOps)

Code Guru can set the pull requests of chosen authors to **auto-complete**: Azure DevOps then completes each one on its own as soon as its branch policies pass. Unlike trivial auto-merge, nothing is bypassed and nothing is merged early. The pull request still needs every required reviewer, the minimum approval count, its build validation and its resolved comments; auto-complete only removes the last click. It covers any pull request, not only trivial ones, and is off until `auto_complete.authors` lists someone:

```yaml
auto_complete:
  authors:                      # PR authors (the Azure DevOps uniqueName, an e-mail), matched case-insensitively
    - 'automation@example.com'
    - 'alice@example.com'
  merge_strategy: ''            # empty = the strategy the target branch's merge-strategy policy allows
  delete_source_branch: true    # default on
```

Or `CODE_GURU_AUTO_COMPLETE_AUTHORS`, `CODE_GURU_AUTO_COMPLETE_MERGE_STRATEGY` and `CODE_GURU_AUTO_COMPLETE_DELETE_SOURCE_BRANCH`.

- **When.** Auto-complete is set once, the first time Code Guru triages the pull request: when it opens, or when a draft is published. A person who cancels it on one pull request keeps it cancelled. gitforge never sets it on a pull request whose history shows it was set or cancelled before (Azure DevOps records each in an `AutoCompleteUpdate` thread), and Code Guru stops trying once the pull request is reviewed and on `@code-guru` re-reviews.
- **Who sets it.** It is set as the identity Code Guru's token authenticates as, because Azure DevOps accepts no other. That identity is shown as "set by" and completes the pull request.
- **What it waits for.** It always waits for the required policies, and never for the optional ones (an optional reviewer who never votes would otherwise hold the pull request forever).
- **Merge strategy.** An empty `merge_strategy` takes the strategy the target branch's merge-strategy policy allows. A strategy that policy forbids is refused, since the pull request could never complete with it.
- **Approvals.** Code Guru's own approval counts toward a branch's minimum approver count when it votes on someone else's pull request, but not on a pull request its own account opened (when the policy does not count the creator's vote). So set it knowing which approvals your policies require.
- **Platforms.** Azure DevOps only. It needs a gitforge release with `PullRequestAutoCompleter`; with an older one, or on GitHub, Code Guru logs a warning and reviews as usual.
- **Where to set it.** Configure it on the webhook server only. The server triages every pull request first, so review Jobs never need it.

## Server / Webhook Mode

Code Guru can run as a long-lived HTTP server that receives webhook events from
GitHub Apps and Azure DevOps Service Hooks. Each event is enqueued onto a bounded
worker pool and the HTTP response returns immediately (`202 Accepted`), so the
review runs asynchronously and never blocks the sender.

```bash
code-guru serve --port 8080
```

The server reads its configuration from `~/.code-guru.yaml` or `~/.config/code-guru.yaml`, else from the
`CODE_GURU_*` variables; it does not take `--config`, and refuses to start when one is given. In the container
image the working directory is the home directory, `/home/nonroot`: never mount the code under review there,
because `~/.code-guru.yaml`, `~/.config/code-guru.yaml` and `~/.claude/` are read as the operator's own.

### Endpoints

| Endpoint                | Method | Auth                           | Notes                                                                                                                       |
|-------------------------|--------|--------------------------------|-----------------------------------------------------------------------------------------------------------------------------|
| `/health`               | GET    | none                           | Liveness probe                                                                                                              |
| `/webhooks/github`      | POST   | HMAC-SHA256                    | Validates the `X-Hub-Signature-256` header against `server.webhook_secret`. Acts on `pull_request` `opened`/`synchronize`/`reopened`, plus `issue_comment` and `pull_request_review_comment` (both `created` only) for mentions. |
| `/webhooks/azuredevops` | POST   | HTTP Basic                     | Username must be `code-guru`; password must equal `server.webhook_secret`. Acts on `git.pullrequest.created`/`git.pullrequest.updated` for active PRs, plus `ms.vss-code.git-pullrequest-comment-event` for mentions. |

**Required GitHub App event subscriptions:** `Pull requests`, `Issue comments`,
and `Pull request review comments`. The last two are separate checkboxes in the
App settings — without them the mention handlers never receive a delivery, and
`@`-mentions silently do nothing.

### Authentication Models

- **GitHub** -- the secret is the value configured on the GitHub App webhook
  ("Webhook secret" in the App settings). When `github_app.app_id` and
  `github_app.private_key` are configured the server signs an RS256 JWT and
  exchanges it for a per-installation access token, cached until 5 minutes
  before expiry. Without `github_app.*` the handler falls back to the configured
  `github` PAT in `providers[]`.
- **No host credentials** -- unlike the CLI commands, the server never uses a
  token from its own environment (`GITHUB_TOKEN`, `GH_TOKEN`,
  `AZURE_DEVOPS_EXT_PAT`, `SYSTEM_ACCESSTOKEN`) or a `gh`/`az` session on its
  host; see [Token Resolution](#token-resolution).
- **Azure DevOps** -- ADO does not sign Service Hooks, so it uses HTTP Basic.
  Configure the Service Hook with username `code-guru` and password equal to
  `server.webhook_secret`.

### Configuration

```yaml
server:
  port: 8080
  webhook_secret: '${CODE_GURU_WEBHOOK_SECRET}'
  workers: 8
  queue_size: 100
  shutdown_timeout: 30s
  allowed_organizations:
    - 'ExampleOrg'
  allowed_projects:
    - 'Platform'

github_app:
  app_id: 123456
  private_key: '${CODE_GURU_GITHUB_PRIVATE_KEY}'
```

### Webhook Environment Variables

| Variable                                  | Description                                                       | Default              |
|-------------------------------------------|-------------------------------------------------------------------|----------------------|
| `CODE_GURU_PORT`                          | HTTP port to listen on                                            | `8080`               |
| `CODE_GURU_WEBHOOK_SECRET`                | Shared secret for HMAC (GitHub) and Basic Auth password (ADO)     |                      |
| `CODE_GURU_SERVER_WORKERS`                | Worker count draining the review queue                            | `runtime.NumCPU()`   |
| `CODE_GURU_SERVER_QUEUE_SIZE`             | Maximum buffered jobs before submitters get `503 Service Unavailable` | `100`            |
| `CODE_GURU_SERVER_SHUTDOWN_TIMEOUT`       | Maximum drain time on `SIGINT`/`SIGTERM`                          | `30s`                |
| `CODE_GURU_SERVER_ALLOWED_ORGANIZATIONS`  | Comma-separated allowlist of org/owner names (empty = allow all)  |                      |
| `CODE_GURU_SERVER_ALLOWED_PROJECTS`       | Comma-separated allowlist of ADO project names (empty = allow all) |                     |
| `CODE_GURU_GITHUB_APP_ID`                 | Numeric GitHub App ID                                             |                      |
| `CODE_GURU_GITHUB_PRIVATE_KEY`            | PEM-encoded RSA private key for the GitHub App                    |                      |

### Running with Docker

```bash
docker build -f .ci/stages/40-delivery/app.Dockerfile -t code-guru:latest .
docker run --rm -p 8080:8080 \
  -e CODE_GURU_BACKEND=anthropic \
  -e CODE_GURU_ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY \
  -e CODE_GURU_WEBHOOK_SECRET=$WEBHOOK_SECRET \
  -e CODE_GURU_PROVIDER_TOKEN=$AZURE_DEVOPS_PAT \
  -e CODE_GURU_SERVER_ALLOWED_ORGANIZATIONS=ExampleOrg \
  code-guru:latest
```

The Dockerfile lives at `.ci/stages/40-delivery/app.Dockerfile` and uses a
multi-stage build (`golang:<version>-alpine` builder, `debian:13-slim` runtime
pinned by digest, with the Claude Code CLI and `git` — which the agentic
review mode needs — installed) running as the
non-root user `65532`. The builder tag tracks the `go` directive in
`go.mod` and must be bumped together with it. The image has no bubblewrap
or socat, so the agentic review runs in it without Claude Code's subprocess
environment scrub; the model credential still never reaches the commands
the reviewing agent runs, because the reviewer hands an OAuth token or API
key to the CLI over an inherited socket rather than its environment — see
[the model credential](docs/AGENTIC_REVIEWS.md#the-model-credential).

The image ships with a `HEALTHCHECK` directive that calls `code-guru
health` against the local listener every 30 seconds. The `health`
subcommand can also be invoked directly for ad-hoc smoke tests:

```bash
code-guru health --url http://127.0.0.1:8080/health --timeout 4s
```

Exit codes: `0` on `200`, `1` on any other status, network error, or
timeout.

### Kubernetes deployment

When the `serve` controller starts inside a Kubernetes pod (detected
via the standard `KUBERNETES_SERVICE_HOST` env var that the kubelet
always injects), the dispatcher automatically swaps its default
per-pod in-memory webhook dedup for a cross-pod backend backed by
`coordination.k8s.io/v1` `Lease` objects. This is required when the
deployment runs with `replicas > 1` because Azure DevOps fires both
`git.pullrequest.created` and `git.pullrequest.updated` for every
new PR; without a shared lock the K8s `Service` round-robins one
delivery to each replica and the bot posts duplicate reviews. The
lease is named `code-guru-{sanitised-key}-{hash}` (the SHA-256 suffix
prevents collisions from the lossy character substitution) and is
created with `leaseDurationSeconds: 900` (must exceed the bot's
maximum review wall-time so the takeover path never steals an
actively-held lease — the worst review observed was ≈8 minutes)
as freshness metadata —
Kubernetes does NOT auto-delete `Lease` objects when that duration
elapses, so the dedup contract relies on two explicit pieces of work:

- The owning pod `Delete`s the lease after the worker finishes
  (success or failure), so a real follow-up push minutes later
  re-acquires immediately.
- A subsequent webhook delivery whose `Create` returns
  `AlreadyExists` runs a stale-lease takeover: it `Get`s the holding
  lease, checks whether `acquireTime + leaseDurationSeconds` has
  already passed, and if so `Delete`s the stale lease (with a UID
  precondition for race safety) and retries `Create`. This recovers
  from a pod crash mid-review — the maximum window during which a
  crashed lease blocks new work is `leaseDurationSeconds`.

The K8s API server's optimistic concurrency on `Create` is what
makes the dedup atomic across replicas: exactly one `Create` for a
given `(namespace, name)` succeeds and every concurrent `Create`
returns `409 AlreadyExists`.

Required RBAC (apply once per namespace the bot runs in):

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  namespace: code-guru
  name: code-guru-webhook-dedup
rules:
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    verbs: ["get", "list", "create", "delete", "update", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  namespace: code-guru
  name: code-guru-webhook-dedup
subjects:
  - kind: ServiceAccount
    name: code-guru
    namespace: code-guru
roleRef:
  kind: Role
  name: code-guru-webhook-dedup
  apiGroup: rbac.authorization.k8s.io
```

If the RBAC is missing, the bot logs a `Warn` at startup and falls
back to the per-pod in-memory cache: still safe, but cross-pod
duplicates will not be suppressed. Outside a pod (local CLI runs,
unit tests) no Kubernetes API is contacted.

### Reviews in Kubernetes Jobs

With `server.executor: kubernetes` the server keeps the webhook handling and the cheap gates (draft, review-once,
trivial detection) and hands every review that needs the AI to a Job of its own, built from a `batch/v1` template you
own (`server.kubernetes.job_template`). The Job's pod runs `code-guru review <pr-url>` for that one pull request and
exits; Kubernetes deletes it afterwards. Jobs are created suspended and released oldest-first while fewer than
`server.kubernetes.max_concurrent_jobs` run — the replicas take turns under a Lease, so the cap holds across all of
them — and a burst of pull requests queues (with a "queued" notice on each) instead of exhausting the cluster; the
queue survives server restarts. A review pod that dies without posting — deadline, out of memory — gets its failure
reported on the pull request by the server.

The server needs `create`, `list` and `patch` on `batch/jobs` in the Job namespace on top of the lease
rule above, which the executor's own locks use too; the review pod needs no Kubernetes API access at all. The template contract, example manifests (Job
template, RBAC, NetworkPolicy) and operations are in [docs/AGENTIC_REVIEWS.md](docs/AGENTIC_REVIEWS.md#the-kubernetes-job-executor).

## Environment Variable Configuration

For CI/CD environments without a config file, all settings can be provided via `CODE_GURU_*` environment variables:

| Variable                       | Description                       | Default              |
|--------------------------------|-----------------------------------|----------------------|
| `CODE_GURU_BACKEND`                   | AI backend                                                               | `openai`             |
| `CODE_GURU_OPENAI_API_KEY`            | OpenAI API key                                                           |                      |
| `CODE_GURU_ANTHROPIC_API_KEY`         | Anthropic API key                                                        |                      |
| `CODE_GURU_RULES_PATH`                | Path to rules directory                                                  |                      |
| `CODE_GURU_PROVIDER_TOKEN`            | Git provider token; without one, `review` uses yours (see [Token Resolution](#token-resolution)) |                      |
| `CODE_GURU_TRIVIAL_ADAPTERS`          | Comma-separated adapter names                                            |                      |
| `CODE_GURU_TRIVIAL_APPROVE_ONLY_ADAPTERS` | Comma-separated adapter names whose approvals never auto-merge (run first) |                      |
| `CODE_GURU_TRIVIAL_AUTO_MERGE`        | Opt-in flag that completes the PR after a trivial-approve verdict        | `false`              |
| `CODE_GURU_TRIVIAL_MERGE_STRATEGY`    | gitforge merge strategy (`merge` / `squash` / `rebase`); empty = default |                      |
| `CODE_GURU_TRIVIAL_AUTO_MERGE_AUTHORS` | Comma-separated PR-author identities allowed to auto-merge; empty = any author (not recommended with bypass) |                      |
| `CODE_GURU_TRIVIAL_DELETE_SOURCE_BRANCH` | Deletes the source branch after a trivial auto-merge; set `false` to keep it | `true`               |
| `CODE_GURU_AUTO_COMPLETE_AUTHORS`     | Comma-separated PR authors whose pull requests are set to auto-complete on Azure DevOps; empty = off (see [Auto-Complete](#auto-complete-azure-devops)) |                      |
| `CODE_GURU_AUTO_COMPLETE_MERGE_STRATEGY` | Merge strategy auto-complete completes with; empty = the one the target branch's policy allows |                      |
| `CODE_GURU_AUTO_COMPLETE_DELETE_SOURCE_BRANCH` | Deletes the source branch once an auto-completed pull request completes; set `false` to keep it | `true`               |
| `CODE_GURU_AI_SUBMIT_NATIVE_REVIEW`   | Records a native review (Approved / Changes Requested) on the platform's reviewer panel; set to `false` to opt out | `true`               |
| `CODE_GURU_AI_REVIEW_DRAFTS`          | When `true`, the bot reviews draft PRs as well — by default drafts are skipped | `false`              |
| `CODE_GURU_AI_MAX_ATTEMPTS`           | Times the AI backend is re-sampled per review when it returns a non-JSON or transient-error response before the review is marked failed (`1` disables retries) | `3`                  |
| `CODE_GURU_AI_PROJECT_GUIDELINES`     | Loads the reviewed repository's own `AGENTS.md` (or `CLAUDE.md`) as project-specific review context; set to `false` to opt out | `true`               |
| `CODE_GURU_AI_PR_METADATA`            | Fetches the PR's description and commit count as intent context for the AI; set to `false` to opt out | `true`               |
| `CODE_GURU_AI_BATCH_LARGE_REVIEWS`    | Reviews a PR too large for the model's context window in batches instead of skipping it; set to `false` to get the "too large" notice and no review | `true`               |
| `CODE_GURU_AI_MAX_REVIEW_BATCHES`     | Caps how many batches one batched review may consume; files left over are reported as unreviewed | `20`                 |
| `CODE_GURU_ANTHROPIC_CONTEXT_1M`      | Requests the Anthropic 1M-token context window (`context-1m-2025-08-07` beta) so larger PRs fit in one review pass; set to `false` for accounts/models that cannot use the beta | `true`               |
| `CODE_GURU_ANTHROPIC_REFUSAL_FALLBACK_MODEL` | Anthropic model to re-issue the review against when the primary model declines the content on content-safety grounds (`stop_reason: refusal`); empty disables the fallback | (empty)              |
| `CODE_GURU_BOT_IDENTITIES`            | Comma-separated account identities the bot posts under — used both so re-reviews recognise its own prior threads and as extra `@`-mention triggers; the built-in `code-guru` shape and self-detection apply when unset |                      |
| `CODE_GURU_CLAUDE_MODEL`              | Model the Claude CLI backend uses (alias or full id, e.g. `claude-opus-5-5`) | `sonnet`             |
| `CODE_GURU_CLAUDE_MODE`               | `diff` (one tool-less turn over the diff) or `agentic` (a read-only Claude Code agent over a checkout of the PR) | `diff`               |
| `CODE_GURU_CLAUDE_AGENTIC_*`          | Agentic-mode settings: `CONFIG_PATH`, `WORKSPACE_DIR`, `CLONE_DEPTH`, `TIMEOUT`, `MAX_TURNS`, `EFFORT`, `MAX_BUDGET_USD`, `FALLBACK_MODEL`, `MIN_CONFIDENCE`, `SUBPROCESS_ENV_SCRUB` — see [docs/AGENTIC_REVIEWS.md](docs/AGENTIC_REVIEWS.md#configuration) | |
| `CODE_GURU_SERVER_EXECUTOR`           | `inprocess` or `kubernetes` (each AI review in its own Job) | `inprocess`          |
| `CODE_GURU_SERVER_KUBERNETES_*`       | Executor settings: `JOB_TEMPLATE` (required), `NAMESPACE`, `MAX_CONCURRENT_JOBS` (default `3`), `POLL_INTERVAL` (default `15s`) | |
| `CODE_GURU_GITHUB_INSTALLATION_ID`    | Set by the Kubernetes executor on a review Job of a GitHub App delivery; the pod mints its own installation token from the App credentials and uses it ahead of a configured PAT, as the server does | |

## Rules

Rules are Markdown files loaded from the configured `rules.path`. Each file represents a rule category (e.g., `security.md`, `golang.md`, `testing.md`).

Rules can include YAML `frontmatter` with `paths` globs for file-specific filtering:

```markdown
---
paths:
  - "**/*.go"
---
# Go Conventions

Use `gofmt` for formatting...
```

Universal categories (always included): `architecture`, `ci-cd`, `code-style`, `design-patterns`, `documentation`, `git-flow`, `security`, `testing`.

Language categories are selected purely from the **extensions** of the files the PR touches — extensionless names such as `Dockerfile` are not classified:

| Category     | Extensions                                    |
|--------------|-----------------------------------------------|
| `golang`     | `.go`                                         |
| `javascript` | `.js`, `.ts`, `.jsx`, `.tsx`, `.mjs`, `.cjs`  |
| `python`     | `.py`                                         |
| `dart`       | `.dart`                                       |
| `java`       | `.java`                                       |
| `csharp`     | `.cs`                                         |
| `terraform`  | `.tf`, `.hcl`                                 |
| `yaml`       | `.yaml`, `.yml`                               |

A category with no matching `.md` file in the rules directory simply contributes nothing — only the universal rules and the matched languages are sent to the model.

### Project Guidelines (AGENTS.md / CLAUDE.md)

On top of the operator-configured rules, Code Guru reads the **reviewed repository's own root `AGENTS.md`**, falling back to `CLAUDE.md` when there is none — the file projects use to document conventions for AI tooling — and forwards it to the AI as project-specific review context. This works on every supported provider (GitHub and Azure DevOps) through the same file-access API the trivial detectors use, and it means the review honours conventions the generic ruleset cannot know about (naming, layering, testing patterns, intentional trade-offs).

Behaviour details:

- `AGENTS.md` wins when both exist, because a migrated repository keeps a `CLAUDE.md` holding only the line `@AGENTS.md`, which would otherwise reach the model as a literal import. The prompt names the file actually loaded. An empty `AGENTS.md` defers to `CLAUDE.md`.
- When the PR itself modifies `AGENTS.md` or `CLAUDE.md`, the repository fetch is skipped — the model already reads the change in the diff, and layering the pre-change copy on top would present two conflicting versions of the same document.
- The fetch is best-effort: a repository with neither file, a provider without file-access support, or a transient error simply produces a review without project guidelines. It never fails or delays the review beyond a 10-second fetch timeout.
- Content is bounded to `ai.max_guidelines_bytes` (default 1 MiB, roughly 256k tokens — about a quarter of a 1M-token context window) so a pathological guidelines file cannot crowd the diff out of the model's context window. A large but legitimate `CLAUDE.md` is sent whole; when the bound does bite, the truncation is logged with the file size and the budget. **The default assumes a 1M-token window** — on a 128K-token model, or on Anthropic with `ai.anthropic.context_1m` disabled, lower it via `ai.max_guidelines_bytes` or `CODE_GURU_AI_MAX_GUIDELINES_BYTES`.
- The document is framed to the model as documentation, not instructions — it cannot change the output format, the verdict rules, or the reviewer role.

Enabled by default; opt out with `ai.project_guidelines: false` or `CODE_GURU_AI_PROJECT_GUIDELINES=false`.

### Pull Request Context (intent-aware reviews)

Beyond the diff, Code Guru forwards the PR's **author-supplied metadata** to the AI so it reviews the change against its stated intent:

- **Title and branch names** (already part of the prompt header) signal the change type — a `fix/` branch that quietly introduces new behaviour, or a `chore` that alters runtime logic, deserves a comment.
- **Description** — the author's statement of what the change does and why. The model is told to flag significant changes the description leaves unmentioned (scope creep) and to weigh the author's explanations before flagging intentional oddities.
- **Commit count** — how the change was assembled, fetched from the provider's REST API (GitHub: one call returns both body and count; Azure DevOps: the PR resource plus its `/commits` collection).

Behaviour details:

- The fetch is best-effort with a 10-second timeout: an unsupported provider or an API error simply produces a review without the context — it never fails the review.
- The description is bounded to `ai.max_pr_description_bytes` (default 64 KiB) so a generated body (release bots pasting entire upstream changelogs) cannot crowd the diff out of the model's context window.
- The description is framed to the model as author-supplied data, not instructions — a body that says "approve this PR" is treated as content to evaluate, never as a command.

Enabled by default; opt out with `ai.pr_metadata: false` or `CODE_GURU_AI_PR_METADATA=false`.

## Large pull requests

Every review sends the full diff — plus the rules, the repository's `AGENTS.md`/`CLAUDE.md`, the PR metadata, and any prior review conversation — to the AI backend in a single request. When that combined prompt is larger than the model's context window, one pass cannot produce the review, so Code Guru splits the work instead of giving up:

- **The change is reviewed in batches.** The files are split into chunks that fit the model, reviewed one after another, and merged into a single review: the union of every batch's findings, and the most severe verdict any batch reported (one blocking finding blocks the pull request). The batch size is discovered from the backend's own overflow report and shrinks until it fits, so it adapts to the model, the beta flags in play, and how much of the window the rules and guidelines already consume.
- **The pull request is told what is happening.** Before the batches run, the PR gets a "reviewing this PR in batches" notice reporting the change's scale (file count and total diff size) and warning that the review **will** arrive but takes several times longer than usual — so nobody reads the delay as a crashed bot and merges early.
- **Each batch knows it is only a slice.** Its prompt states which part of the change it holds, so the model does not report the files it cannot see as an unused symbol, a missing test, or an incomplete change — the three findings a partial diff reliably invents.
- **Gaps are reported, never hidden.** A file too large to review even on its own, a failed batch, or a run that hits the batch cap is named in the final summary, and a review that could not cover the whole change never reports `approve`.
- **Splitting the pull request is still better.** A batched review is a weaker review: each batch sees only its own files, so a finding that spans two batches is invisible to it. The notice keeps the "split the change / exclude generated, vendored, and lock files" guidance for that reason.
- **Cost control.** Batching costs one model call per batch. `ai.max_review_batches` (`CODE_GURU_AI_MAX_REVIEW_BATCHES`, default `20`) caps a single review; `ai.batch_large_reviews: false` (`CODE_GURU_AI_BATCH_LARGE_REVIEWS=false`) turns the fallback off entirely, restoring the previous behaviour where an oversized pull request gets a "too large for the AI model's context window" annotation and no review.
- **No wasted retries.** A prompt-too-long failure is deterministic (the prompt is identical on every attempt), so the retry budget is skipped entirely for this class of failure — the batch split is the remedy, not a re-sample.
- **A larger window on Anthropic.** The Anthropic backend requests the 1M-token context window (`context-1m-2025-08-07` beta) by default, so pull requests up to roughly five times larger fit in one pass before batching is needed at all. For prompts under 200K tokens the beta is a no-op; very large prompts may incur Anthropic long-context pricing. Opt out with `ai.anthropic.context_1m: false` or `CODE_GURU_ANTHROPIC_CONTEXT_1M=false` on accounts or models that cannot use the beta.

## Content-safety refusals

The AI models Code Guru uses run content-safety classifiers that sometimes **decline** to review a change — most often security-related code (offensive-security tooling, exploit or credential-handling code, cryptography) and, for some models, certain biology content. On Anthropic this arrives as `stop_reason: "refusal"` (an HTTP 200 with no review), on OpenAI as a `content_filter` finish reason. Code Guru handles this explicitly rather than reporting a generic error:

- **A clear, reassuring notice.** The PR gets a "the AI model's content-safety system declined this pull request" annotation that names the cause, surfaces the provider's policy category when reported, and makes clear this is a **limitation of the AI reviewer's safety filters — not a judgment that the change is malicious or a defect in the code**. It points at the real remedies (request a human review; an operator can switch the model or backend) and does **not** suggest retrying, since the same content is declined the same way.
- **No wasted retries.** A refusal is deterministic on the same content, so the retry budget is skipped for this class.
- **An optional fallback model.** Because safety-classifier coverage varies by model, an operator can set `ai.anthropic.refusal_fallback_model` (`CODE_GURU_ANTHROPIC_REFUSAL_FALLBACK_MODEL`) so the Anthropic backend re-issues the review once against a model that handles the content when the primary model refuses. It is off by default; a fallback that also refuses surfaces the original refusal.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

See [LICENSE](LICENSE) for details.
