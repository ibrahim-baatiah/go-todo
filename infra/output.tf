output "ec2_public_ip" {
  value = aws_instance.go-webserver.public_ip
}