# Forgejo

A local Git forge for the CI/CD lab, with no account and no cost. It runs [Forgejo](https://forgejo.org) (GPL-3.0-or-later; we only run it) under your own rootless Podman, with SQLite storage. See [decision 12](../../docs/decisions/0012-forgejo.md).

## Parts

| Service | Image | Address |
| --- | --- | --- |
| Forgejo | `codeberg.org/forgejo/forgejo:17.0.3-rootless` | `http://127.0.0.1:3001` |

Needs Podman (tested with 5.8), podman-compose and curl. Tier: lite. Port 3000 belongs to Semaphore, so Forgejo uses 3001. Registration is off; the Actions feature is on, but there is no runner yet (TODO(decision): Forgejo Runner module). Git over SSH is not published; use HTTP.

## Start

From the repository root:

    ./lab up forgejo
    ./lab status forgejo

`./lab down forgejo` keeps repositories and users; `./lab reset forgejo` deletes them.

## First use

Create an admin user. Pick your own password; do not commit it.

    podman exec lab-forgejo_forgejo_1 forgejo admin user create \
      --admin --username lab --password '<password>' --email lab@example.invalid

Then open http://127.0.0.1:3001 and sign in.

## Exercises

- Create a repository in the web page, then clone it over HTTP, commit and push.
- Create a token (Settings, Applications) and make a repository with `curl` and the API at `/api/v1`.
- Run `./lab down forgejo` then `./lab up forgejo`: your repository is still there. Run `./lab reset forgejo`: it is gone.

## Break and fix

- Run `./lab up forgejo` while another program holds port 3001. Read the error, free the port, run it again.
