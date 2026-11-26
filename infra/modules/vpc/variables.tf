
variable "cidr_block" {
  description = "CIDR block for the VPC"
  type        = string
}

variable "enable_dns_support" {
  type    = bool
  default = true
}

variable "enable_dns_hostnames" {
  type    = bool
  default = false
}

variable "vpc_tags" {
  description = "Tags assigned to the VPC"
  type        = map(string)
  default     = {}
}

variable "subnets" {
  description = "Subnets to create within the VPC"

  type = map(object({
    cidr_block              = string
    availability_zone       = optional(string)
    map_public_ip_on_launch = optional(bool, false)
    tags                    = optional(map(string), {})
  }))
}

variable "create_igw" {
  description = "Whether to create an Internet Gateway"
  type        = bool
  default     = false
}

variable "igw_tags" {
  description = "Tags assigned to the Internet Gateway"
  type        = map(string)
  default     = {}
}

variable "route_tables" {
  description = "Route tables and their subnet associations"

  type = map(object({
    subnet_keys = list(string)

    routes = optional(list(object({
      cidr_block                = string
      use_igw                   = optional(bool, false)
      gateway_id                = optional(string)
      nat_gateway_id            = optional(string)
      network_interface_id      = optional(string)
      transit_gateway_id        = optional(string)
      vpc_peering_connection_id = optional(string)
      egress_only_gateway_id    = optional(string)
      local_gateway_id          = optional(string)
      carrier_gateway_id        = optional(string)
      core_network_arn          = optional(string)
      vpc_endpoint_id           = optional(string)
    })), [])

    tags = optional(map(string), {})
  }))
  default = {}
}
