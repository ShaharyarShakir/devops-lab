# hosts

Reusable Ubuntu 24.04 SSH host image. Shared building block, not a lab of its own.

## Use it from a module

```yaml
services:
  myhost:
    build: ../hosts
    environment:
      LAB_HOSTNAME: myhost
    volumes:
      - ./.lab/ssh/id_ed25519.pub:/run/lab/id_ed25519.pub:ro
```

## Contract

- Needs a public key mounted at `/run/lab/id_ed25519.pub`; exits without it.
- Provides user `learner` (key login only, passwordless sudo), Python 3, sshd on port 22.
- Disposable lab use only. Publish ports on `127.0.0.1` only.
