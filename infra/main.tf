resource "aws_key_pair" "go_webserver_key" {
  key_name   = "ec2-ssh-key"
  public_key = file(pathexpand(var.ssh_key_path))
}

module "vpc" {
  source     = "./modules/vpc"
  cidr_block = "10.10.0.0/16"
  vpc_tags = {
    Name = "go-todo-vpc"
  }

  subnets = {
    public_subnet_1 = {
      cidr_block        = "10.10.10.0/24"
      availability_zone = "us-east-1a"
      tags = {
        Name = "public-subnet-1a"
      }
    }
  }

  create_igw = true
  igw_tags = {
    Name = "igw-public-go-todo-app"
  }

  route_tables = {
    public = {
      subnet_keys = ["public_subnet_1"]
      routes = [
        {
          cidr_block = "0.0.0.0/0"
          use_igw    = true
        }
      ]
    }
  }


}

module "security_group" {
  source = "./modules/network_sg"
  name   = "todo-webserver-sg"
  vpc_id = module.vpc.vpc_id

  ingress_rules = {
    ssh  = { cidr = var.my_ip_address, protocol = "tcp", from_port = 22, to_port = 22 }
    http = { cidr = var.my_ip_address, protocol = "tcp", from_port = 3000, to_port = 3000 }
  }

  egress_rules = {
    default = { cidr = "0.0.0.0/0", protocol = "-1" }
  }
}

data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"] # Canonical

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-noble-24.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

resource "aws_instance" "go_webserver" {
  ami           = data.aws_ami.ubuntu.id
  instance_type = "t3.small"

  key_name  = aws_key_pair.go_webserver_key.key_name
  subnet_id = module.vpc.subnet_ids["public_subnet_1"]

  vpc_security_group_ids = [
    module.security_group.sg_id
  ]

  metadata_options {
    http_endpoint = "enabled"
    http_tokens   = "required"
  }

  associate_public_ip_address = true

  lifecycle {
    ignore_changes = [ami]
  }
  tags = {
    Name = "EC2 hosting Go-Todo App"
  }
}

moved {
  from = aws_key_pair.ec2-key
  to   = aws_key_pair.go-webserver-key
}

moved {
  from = aws_key_pair.go-webserver-key
  to   = aws_key_pair.go_webserver_key
}

moved {
  from = aws_instance.go-webserver
  to   = aws_instance.go_webserver
}

moved {
  from = module.vpc.aws_subnet.main["public-subnet-1"]
  to   = module.vpc.aws_subnet.main["public_subnet_1"]
}

moved {
  from = module.vpc.aws_route_table_association.main["public-public-subnet-1"]
  to   = module.vpc.aws_route_table_association.main["public_public_subnet_1"]
}