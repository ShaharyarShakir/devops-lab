# AWS

A local AWS API for the AWS CLI, OpenTofu and SDKs, with no cloud account and no cost. It runs [Floci](https://github.com/floci-io/floci) (MIT) under your own rootless Podman.

## Parts

| Service | Image | Address |
| --- | --- | --- |
| Floci | `floci/floci:2.6.0` | `http://127.0.0.1:4566` |

Needs Podman (tested with 5.8), podman-compose and curl. Tier: lite. Floci's console sidecar is off, and no container socket is mounted, so Floci runs no helper containers. TODO(verify): Lambda, ECS, RDS and other Docker-backed services need the Podman socket (`$XDG_RUNTIME_DIR/podman/podman.sock`) mounted at `/var/run/docker.sock` and `-u root`; this module does not do that yet.

## Start

From the repository root:

    ./lab up aws
    ./lab status aws

`./lab down aws` keeps your buckets and other resources; `./lab reset aws` deletes them.

## Use it

Dummy credentials are enough. Do not use real ones.

    export AWS_ENDPOINT_URL=http://127.0.0.1:4566
    export AWS_DEFAULT_REGION=us-east-1
    export AWS_ACCESS_KEY_ID=test
    export AWS_SECRET_ACCESS_KEY=test
    aws s3 mb s3://lab-demo
    aws s3 ls

The AWS CLI is in `nix develop` (or run `nix shell nixpkgs#awscli2`).

## Exercises

- Create a bucket, upload a file, list it, download it, delete both.
- Create a DynamoDB table, put and get an item.
- Create an SQS queue, send and receive a message.
- Run `./lab down aws` then `./lab up aws`: your bucket is still there. Run `./lab reset aws`: it is gone.

## OpenTofu exercises

Five exercises in `exercises/terraform/` use OpenTofu (`tofu`) against Floci: wrong endpoint, missing argument, bad reference, variable with no value, wrong `for_each`. Run `./lab list`, then `./lab verify terraform/01_endpoint`. They start this module for you, keep their state in `workspace/terraform/<name>/`, and name everything `lab-...`. The first run downloads the AWS provider into `workspace/.plugin-cache/`.

To use Terraform instead, install it yourself and set `LAB_TF`:

    LAB_TF=terraform ./lab verify terraform/01_endpoint

Run `./lab reset <exercise>` when you switch tools: each one records its own provider registry in the state.

## Break and fix

- Run `./lab down aws`, then `aws s3 ls`. Read the connection error and fix it.
- Unset `AWS_ENDPOINT_URL` and run `aws s3 ls`. Read the credentials error and explain why it never reached Floci.
- Create a bucket named `Lab_Demo` and read the error; find the naming rule.
- Run another service on port 4566, then `./lab up aws`. Read the error and fix it.

## Privacy

Floci needs no account or token. TODO(verify): Floci sends no telemetry; none was found in its source or docs.
