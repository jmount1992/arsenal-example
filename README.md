# arsenal-example

A complete, working organisation repo for [Arsenal](https://github.com/jmount1992/arsenal). Use it to try Arsenal and to see what a finished repo looks like.

To set up your own, follow [Getting started](https://github.com/jmount1992/arsenal/blob/main/docs/getting-started.md).

## What is here

| Path | What it is |
|---|---|
| `config/org/config.json` | The settings: name, version, signing public key, access tiers |
| `tools/<name>/` | One folder per tool |
| `.github/workflows/release.yml` | Builds and publishes, by calling Arsenal's release workflow at a pinned version |
| `.github/workflows/checks.yml` | Runs `./check` on every pull request into `main` |
| `check`, `commitlint.config.js` | This repo's checks |

## Try it

Three example tools, one per access tier:

| Tool | Language | Tier | Passphrase |
|---|---|---|---|
| `example-bash` | Bash | `public` | none |
| `example-python` | Python | `restricted` | `restricted-demo-123` |
| `example-go` | Go | `developer` | `developer-demo-123` |

> [!WARNING]
> These passphrases are public because this is a demo. They unlock only the example tools. Keep your own passphrases secret.

Set up a machine as in [Part 2 of Getting started](https://github.com/jmount1992/arsenal/blob/main/docs/getting-started.md#part-2-set-up-a-machine), with the `arsenal-example` entrypoint from this repo's latest release. Then:

```bash
arsenal-example list
arsenal-example install example-bash
arsenal-example example-bash hello world

arsenal-example install example-python
arsenal-example access sync
arsenal-example access unlock restricted    # enter: restricted-demo-123
arsenal-example example-python
arsenal-example access lock
```

## What you may wish to change

If you take files from this repo into your own:

- **The Arsenal version.** Change the commit and tag on the `uses:` line in `release.yml`. See [Move to a new Arsenal version](https://github.com/jmount1992/arsenal/blob/main/docs/guides/keep-up-to-date.md#move-to-a-new-arsenal-version).
- **The monthly publish.** `release.yml` publishes from `main` on the 1st of every month, so the registry and access tokens never expire. Change the `cron` line to run it at another time. See [Keep the registry and tokens from expiring](https://github.com/jmount1992/arsenal/blob/main/docs/guides/keep-up-to-date.md#keep-the-registry-and-tokens-from-expiring).
- **The secret names.** Yours are named after your own command, not `ARSENAL_EXAMPLE_…`. `arsenal-dev setup` prints them.
- **The checks.** `./check` validates the config, checks commit messages against Conventional Commits, and scans for secrets. `checks.yml` runs it on every pull request. Both are optional.
- **The commit convention.** To use your own, delete `commitlint.config.js` and remove `commits` from the two lists near the end of `check`.

## Licence

[MIT-0](LICENSE). A copy needs no attribution. You may remove the licence file and the copyright notice.
