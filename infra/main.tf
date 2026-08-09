resource "aws_security_group" "open_ingress" {
  name = "open-ingress"

  ingress {
    from_port   = 0
    to_port     = 65535
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_s3_bucket" "logs" {
  bucket = "reporting-logs"
  acl    = "public-read"
}
