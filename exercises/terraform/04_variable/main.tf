resource "aws_sqs_queue" "events" {
  name = "lab-ex04-${var.environment}"
}
