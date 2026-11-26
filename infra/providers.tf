terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.74"
    }
  }
  required_version = ">= 1.2"
}

provider "aws" {
  region = "us-east-1"

  default_tags {
    tags = {
      Project   = "go-todo"
      ManagedBy = "terraform"
    }
  }
}