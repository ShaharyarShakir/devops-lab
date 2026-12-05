# Glossary

| Term | Meaning |
| --- | --- |
| module | A self-contained lab under `modules/` or `~/.lab/modules/` that follows the [module contract](specs/module-contract.md) |
| shared module | A building block other modules reuse, such as `modules/hosts/`; not a lab |
| pack | Optional Ops Pack (MLOps, LLMOps, ...); same contract as a module |
| tier | Capability level picked from the machine's hardware |
| exercise | A task with broken or missing pieces, hints and a check |
| check | Verifies an exercise by outcome |
| solution | Reference fix for an exercise, kept on a separate branch |
| workspace | `workspace/`, where learners' own projects live |
| project | One sandbox project, described by `lab.yaml` |
| backend | The implementation behind an API, such as Floci or AWS Emulator for AWS |
| track | Set of exercises tagged for a certification |
| microVM | A minimal virtual machine, here run by Firecracker or Kata |
