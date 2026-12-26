variable "cluster_name" {
  type        = string
  description = "Talos cluster name."
}

variable "cluster_endpoint" {
  type        = string
  description = "Stable Kubernetes API URL reachable from all nodes."

  validation {
    condition     = can(regex("^https://[a-zA-Z0-9.-]+:6443$", var.cluster_endpoint))
    error_message = "Use an HTTPS API endpoint on port 6443."
  }
}

variable "xcpng" {
  description = "Xen Orchestra labels and the resource set available to the caller."
  type = object({
    template           = string
    storage_repository = string
    network            = string
    resource_set       = string
  })
}

variable "network" {
  description = "Static IPv4 network shared by the guests. Nameservers default to the gateway. Set nameservers to [] to omit the resolver patch."
  type = object({
    prefix_length = number
    gateway       = string
    nameservers   = optional(list(string))
  })

  validation {
    condition = (
      var.network.prefix_length >= 1 && var.network.prefix_length <= 30 &&
      can(cidrnetmask("${var.network.gateway}/${var.network.prefix_length}")) &&
      try(alltrue([for n in [0, -1] : cidrhost("${var.network.gateway}/${var.network.prefix_length}", n) != var.network.gateway]), false)
    )
    error_message = "Supply a valid IPv4 gateway and prefix length."
  }
}

variable "trust_forgejo_registry" {
  description = "Trust the internal server CA for image pulls from forgejo.alwaldend.com."
  type        = bool
  default     = true
  nullable    = false
}

variable "nodes" {
  description = "Hostnames default to VM keys. Each node can override the hostname, sizing and Talos configuration."
  type = map(object({
    machine_type   = string
    hostname       = optional(string)
    address        = string
    cpus           = optional(number, 2)
    memory_gib     = optional(number, 4)
    memory_min_gib = optional(number)
    patches        = optional(list(string), [])
  }))

  validation {
    condition = (
      length(distinct([for key, node in var.nodes : lower(coalesce(node.hostname, key))])) == length(var.nodes) &&
      length(distinct([for node in var.nodes : node.address])) == length(var.nodes) &&
      alltrue([for key, node in var.nodes :
        contains(["controlplane", "worker"], node.machine_type) &&
        can(regex("^[A-Za-z0-9][A-Za-z0-9.-]*$", coalesce(node.hostname, key))) &&
        node.cpus >= 1 && floor(node.cpus) == node.cpus && node.memory_gib >= 1 &&
        node.address != var.network.gateway &&
        try(
          cidrhost("${node.address}/${var.network.prefix_length}", 0) == cidrhost("${var.network.gateway}/${var.network.prefix_length}", 0) &&
          !contains([for n in [0, -1] : cidrhost("${var.network.gateway}/${var.network.prefix_length}", n)], node.address),
          false
        )
      ])
    )
    error_message = "Use distinct names and usable IPv4 addresses on the guest subnet, positive sizing and controlplane or worker roles."
  }

  validation {
    condition = alltrue([for node in var.nodes :
      node.memory_min_gib == null ? true : node.memory_min_gib >= 1 && node.memory_min_gib <= node.memory_gib
    ])
    error_message = "Each memory_min_gib must be at least 1 GiB and no greater than memory_gib."
  }
}

variable "bootstrap_node" {
  type        = string
  description = "Stable key of the control plane that bootstraps etcd."

  validation {
    condition     = try(var.nodes[var.bootstrap_node].machine_type == "controlplane", false)
    error_message = "bootstrap_node must select a controlplane entry in nodes."
  }
}

variable "single_node" {
  description = "Allow workloads on the sole control plane. Requires exactly one node."
  type        = bool
  default     = false
  nullable    = false

  validation {
    condition     = !var.single_node || length(var.nodes) == 1
    error_message = "Set single_node to true only with one control plane and no workers."
  }
}

variable "talos_version" {
  type        = string
  description = "Talos machine configuration version matching the NoCloud template."
  default     = "v1.14"
}

variable "kubernetes_version" {
  type        = string
  description = "Kubernetes version used for machine generation and cluster lifecycle."
  default     = "1.37.1"
}

variable "patches" {
  description = "Talos patch contents applied in order after the XCP-ng defaults and before node patches."
  type = object({
    common       = optional(list(string), [])
    controlplane = optional(list(string), [])
    worker       = optional(list(string), [])
  })
  default = {}
}
