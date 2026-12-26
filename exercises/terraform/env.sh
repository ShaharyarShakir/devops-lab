# Sourced by every exercise here, from exercises/terraform/<name>/ or
# workspace/terraform/<name>/. Points the tools at Floci and sets $tf, the
# command to run: OpenTofu, or Terraform with LAB_TF=terraform.
export AWS_ENDPOINT_URL=http://127.0.0.1:4566 AWS_DEFAULT_REGION=us-east-1 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_PAGER=
export TF_IN_AUTOMATION=1 TF_PLUGIN_CACHE_DIR="$(cd ../../.. && pwd)/workspace/.plugin-cache"
export CHECKPOINT_DISABLE=1 # no version check calls to HashiCorp
mkdir -p "$TF_PLUGIN_CACHE_DIR"

tf="${LAB_TF:-tofu}"
case "$tf" in
  tofu) install="run inside 'nix develop'" ;;
  terraform) install="install Terraform, or unset LAB_TF to use OpenTofu" ;;
  *)
    echo "error: unknown LAB_TF \"$tf\"; use tofu or terraform, or unset it" >&2
    exit 1
    ;;
esac
if ! command -v "$tf" >/dev/null; then
  echo "error: $tf is not installed; $install" >&2
  exit 1
fi
