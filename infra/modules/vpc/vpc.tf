# VPC
resource "aws_vpc" "main" {
  cidr_block           = var.cidr_block
  enable_dns_support   = var.enable_dns_support
  enable_dns_hostnames = var.enable_dns_hostnames

  tags = var.vpc_tags
}

# Subnets
resource "aws_subnet" "main" {
  for_each = var.subnets

  vpc_id                  = aws_vpc.main.id
  cidr_block              = each.value.cidr_block
  availability_zone       = each.value.availability_zone
  map_public_ip_on_launch = each.value.map_public_ip_on_launch

  tags = each.value.tags
}

# Internet Gateway
resource "aws_internet_gateway" "main" {
  count = var.create_igw ? 1 : 0

  vpc_id = aws_vpc.main.id

  tags = var.igw_tags
}

# Route Tables
resource "aws_route_table" "main" {
  for_each = var.route_tables

  vpc_id = aws_vpc.main.id

  dynamic "route" {
    for_each = each.value.routes

    content {
      cidr_block                = route.value.cidr_block
      gateway_id                = route.value.use_igw ? aws_internet_gateway.main[0].id : route.value.gateway_id
      nat_gateway_id            = route.value.nat_gateway_id
      network_interface_id      = route.value.network_interface_id
      transit_gateway_id        = route.value.transit_gateway_id
      vpc_peering_connection_id = route.value.vpc_peering_connection_id
      egress_only_gateway_id    = route.value.egress_only_gateway_id
      local_gateway_id          = route.value.local_gateway_id
      carrier_gateway_id        = route.value.carrier_gateway_id
      core_network_arn          = route.value.core_network_arn
      vpc_endpoint_id           = route.value.vpc_endpoint_id
    }
  }

  tags = each.value.tags
}

# Flatten subnet associations
locals {
  associations = flatten([
    for rt_key, rt in var.route_tables : [
      for subnet_key in rt.subnet_keys : {
        route_table_key = rt_key
        subnet_key      = subnet_key
      }
    ]
  ])
}

# Route Table Associations
resource "aws_route_table_association" "main" {
  for_each = {
    for association in local.associations :
    "${association.route_table_key}-${association.subnet_key}" => association
  }

  subnet_id = aws_subnet.main[each.value.subnet_key].id

  route_table_id = aws_route_table.main[
    each.value.route_table_key
  ].id
}
