# lab.yaml (sandbox projects)

Status: draft. Not implemented.

`lab init <project> [--template]` creates `workspace/<project>/lab.yaml`.

## Example (proposal)

```yaml
apiVersion: TODO(decision)
name: shop
needs: [containers, terraform, aws]   # modules
aws_backend: floci                    # floci | aws-emulator
deploy:                               # run in order
  - type: terraform
    path: infra/
  - type: compose
    path: compose.yaml
ci: gitlab                            # github | gitlab
```

## Fields

| Field | Required | Meaning |
| --- | --- | --- |
| `apiVersion` | yes | Format version, used by `lab upgrade` |
| `name` | `TODO(decision)` | Project name; or derived from the directory |
| `needs` | yes | Modules to start |
| `aws_backend` | no | Default `floci` |
| `deploy` | yes | Ordered steps |
| `ci` | no | CI flavour |

## Deploy step types

`compose`, `k8s`, `helm`, `kustomize`, `terraform`, `ansible`, `script`.

`TODO(decision)`: keys for each type beyond `type` and `path`.

## Behaviour

- `lab up <project>` starts only the modules in `needs`, then runs `deploy` in order and stops at the first failure.
- `lab validate` checks the file without starting anything.

## Guardrails

- Per-project namespace, network and state.
- Resource limits. `TODO(decision)`: defaults per tier.
- Secrets through SOPS or OpenBao, never plain text in `lab.yaml`.
- `lab snapshot` and `lab restore`. `TODO(decision)`: what a snapshot contains.
- `script` steps run learner code. `TODO(decision)`: sandboxing.
- `TODO(decision)`: whether `workspace/` is ignored by Git.
