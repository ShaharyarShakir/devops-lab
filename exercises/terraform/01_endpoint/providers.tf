terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.74.0"
    }
  }
}

# Floci, the lab's local AWS. The credentials are dummies; nothing leaves your machine.
provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true

  endpoints {
    s3       = "http://127.0.0.1:4567"
    dynamodb = "http://127.0.0.1:4566"
    sqs      = "http://127.0.0.1:4566"
  }
}
