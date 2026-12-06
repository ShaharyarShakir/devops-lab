# Contributing

Read [AGENTS.md](AGENTS.md): its rules apply to people and agents. Current work is in [docs/STATUS.md](docs/STATUS.md).

## Workflow

1. Branch from an up-to-date `main`: `<type>/<short-kebab-description>`.
2. Keep one feature per branch and PR, with small commits.
3. Done means code, tests, docs and green CI. CI does not exist yet: run the module's test gate and report the result.
4. Open a PR saying what changed, why and how to verify.

## Test gate for the Ansible lab

See [modules/ansible/AGENTS.md](modules/ansible/AGENTS.md).

## Claude Code

- `.claude/settings.json` allows the git workflow and blocks merging, force-pushing and similar. Its patterns are a safety net, not a security boundary: other spellings (such as `git -C <dir> push`) are not matched.
- Worktrees use `wt` (Worktrunk). Its `worktree-path` is a user setting, so add this to `~/.config/worktrunk/config.toml`:

  ```toml
  [projects."github.com/ShaharyarShakir/devops-lab"]
  worktree-path = "{{ repo_path }}/../{{ repo }}.{{ branch | sanitize }}"
  ```

- Access outside the repo is not denied by rule, because that would also block sibling worktrees.
- `TODO(verify)`: that the `../devops-lab.*` and `../devops-lab-*` path rules work. They assume the checkout folder is named `devops-lab`.
- Procedures in `.claude/skills/` are plain Markdown; other agents can follow them too.

## License

`TODO(decision)`: leaning Apache 2.0.
