output "vpc_id" {
  value = aws_vpc.main.id
}

output "vpc_cidr_block" {
  value = aws_vpc.main.cidr_block
}

output "subnet_ids" {
  value = {
    for key, subnet in aws_subnet.main : key => subnet.id
  }
}

output "igw_id" {
  value = try(aws_internet_gateway.main[0].id, null)
}

output "route_table_ids" {
  value = {
    for key, rt in aws_route_table.main : key => rt.id
  }
}