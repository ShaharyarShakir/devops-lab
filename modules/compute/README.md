# compute

`lab-compute` serves the [AWS Lambda MicroVMs](https://docs.aws.amazon.com/lambda/latest/dg/lambda-microvms-guide.html) API with real Firecracker microVMs: it builds your Dockerfile, snapshots the running application, and starts every microVM from that snapshot. Design: [compute-backend.md](../../docs/specs/compute-backend.md).

Needs `/dev/kvm`, rootless Podman, Nix (for Firecracker and the guest kernel) and the `standard` tier. No root. On a smaller machine, try it with `LAB_TIER=standard`: microVMs together get at most 4 GiB.

## Start

    ./lab up compute

This also starts the [aws module](../aws/README.md), which has the S3 that images are built from. The first start downloads the toolchain.

| What | Address |
| --- | --- |
| API | `http://127.0.0.1:4568` |
| MicroVMs | `https://<id>.lambda-microvm.localhost:4569` |

| Command | Does |
| --- | --- |
| `./lab status compute` | Shows the process, its log file and its health |
| `./lab down compute` | Stops it and terminates the microVMs; keeps images. The aws module keeps running |
| `./lab reset compute` | Also deletes the images and the certificate |
| `./lab doctor compute` | Checks tier and KVM |

State is in `.lab/lambda-microvms/`. To run it in the foreground with other options, use `modules/compute/service.sh build`, then `nix develop .#compute -c cli/bin/lab-compute -h`.

## Use it

Dummy credentials are enough. Use boto3 (tested with 1.45.8) or an AWS CLI that knows `lambda-microvms`; the one in `nix develop` is too old.

```sh
export AWS_ENDPOINT_URL=http://127.0.0.1:4566
export AWS_ENDPOINT_URL_LAMBDA_MICROVMS=http://127.0.0.1:4568
```

Follow [AWS's first tutorial](https://docs.aws.amazon.com/lambda/latest/dg/microvms-getting-started.html), or use [example/](example/), which also serves the lifecycle hooks. The endpoints have a self-signed certificate; trust it per command:

```sh
curl --cacert .lab/lambda-microvms/endpoint.pem -H "X-aws-proxy-auth: $TOKEN" "https://$ENDPOINT/"
```

Not every program resolves names under `localhost`; curl does.

## Exercises

- Build an image from [example/](example/), run two microVMs from it and call both: each has its own counter.
- Suspend one and call it again: the counter continues.
- Run `./lab down compute`, then `./lab up compute`: the image is still there, the microVMs are gone.

## Break and fix

- Call an endpoint without a token. Read the error and create one.
- Run `./lab down aws`, then build an image. Read the state reason and fix it.
- Run another service on port 4568, then `./lab up compute`. Read the error and fix it.

## Differences from AWS

- No outbound network. `INTERNET_EGRESS` is accepted and does nothing; responses list no egress connector.
- Images are for this machine's architecture, and get 512 MiB unless you set `resources`. AWS defaults to ARM_64 and 2048 MiB.
- Memory is fixed at the baseline; AWS bursts to four times as much.
- The guest is the lab's kernel and `lab-guest`, not Amazon Linux 2023.
- Without a `ready` hook, the snapshot is taken when port 8080 answers, or after 10 seconds.
- Any credentials are accepted. Roles, KMS keys and logging are stored, not used. Application output is in `vms/<id>/console.log` under the state directory while the microVM exists.
- The application is reached over plain HTTP/1.1 (also WebSockets), not TLS or HTTP/2.
- Not served yet: updating images and their versions, listing versions and builds, tags, shell access, VPC connectors.

## Test

`nix develop .#compute -c modules/compute/test.sh`, with the aws module up.

## Spike

[Dockerfile](Dockerfile) and [init](init) are the first spike: boot, snapshot, restore.

```sh
nix develop .#compute -c sh -c 'go build -C cli -o bin/compute-spike ./cmd/compute-spike && cli/bin/compute-spike'
```

Files are written to `.lab/compute/`.
