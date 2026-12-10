locals {
  buckets = ["logs", "data", "backup"]
}

resource "aws_s3_bucket" "tier" {
  for_each = toset(local.buckets)
  bucket   = "lab-ex05-${each.key}"
}
