variable "name" {
  description = "SG name"
  type        = string
}

variable "vpc_id" {
  description = "Associated VPC id"
  default     = null
  type        = string
}

variable "ingress_rules" {
  description = "A map of ingress rules"
  type = map(object({
    cidr      = string
    protocol  = string
    from_port = optional(number)
    to_port   = optional(number)
  }))
}

variable "egress_rules" {
  description = "A map of egress rules"
  type = map(object({
    cidr      = string
    protocol  = string
    from_port = optional(number)
    to_port   = optional(number)
  }))
}