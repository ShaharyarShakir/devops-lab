resource "aws_dynamodb_table" "orders" {
  name         = "lab-ex02-orders"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "order_id"

  attribute {
    name = "order_id"
    type = "S"
  }
}
