resource "aws_s3_bucket" "docs" {
  bucket = "lab-ex03-docs"
}

resource "aws_s3_object" "readme" {
  bucket  = aws_s3_bucket.docs.id
  key     = "README.txt"
  content = "hello from the lab"
}
