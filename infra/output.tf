output "ec2_public_ip" {
  value = aws_instance.go_webserver.public_ip
}