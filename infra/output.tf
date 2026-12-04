output "ec2_public_ip" {
  value = aws_eip.webserver_eip.public_ip
}