# templates/

Sources for the generated files. `./lab regenerate-inventory` reads `../.lab/config/hosts.yml` and writes:

| Template | Output |
| --- | --- |
| `inventory/lab.yml` | `../inventory/lab/hosts.yml` |
| `inventory/local.yml` | `../inventory/local/hosts.yml` |
| `inventory/semaphore.yml` | `../inventory/semaphore/hosts.yml` |
| `compose.yml` | `../compose.yml` |
| `hosts.yml` | `../.lab/config/hosts.yml`, only when it is missing |

Edit the template, then run `./lab regenerate-inventory`. Never edit the outputs.

- Inventories: `all.vars` is copied. Every host goes in the `linux` group and in each group it lists, under `all.children`.
- `x-lab-host-vars`, if present, becomes each host's variables.
- `x-lab-host` in `compose.yml` becomes one service per host, before the other services.
- `__HOST__` and `__PORT__` are replaced by the host's name and port.
- `x-lab-host`, `x-lab-host-vars` and comments are not copied.
