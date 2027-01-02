# Terraform Provider for Apache Cassandra

[![Terraform Registry](https://img.shields.io/badge/terraform-registry-blueviolet)](https://registry.terraform.io/providers/DrFaust92/cassandra/latest)
[![Release](https://img.shields.io/github/v/release/DrFaust92/terraform-provider-cassandra)](https://github.com/DrFaust92/terraform-provider-cassandra/releases)
[![Tests](https://github.com/DrFaust92/terraform-provider-cassandra/actions/workflows/test.yml/badge.svg)](https://github.com/DrFaust92/terraform-provider-cassandra/actions/workflows/test.yml)

Manage [Apache Cassandra](https://cassandra.apache.org/) keyspaces, roles and grants with Terraform, over CQL. Supports TLS, client certificates and multi-data-center clusters.

[Documentation](https://registry.terraform.io/providers/DrFaust92/cassandra/latest/docs) | [Releases](https://github.com/DrFaust92/terraform-provider-cassandra/releases) | [Issues](https://github.com/DrFaust92/terraform-provider-cassandra/issues)

## Usage

```terraform
terraform {
  required_providers {
    cassandra = {
      source  = "DrFaust92/cassandra"
      version = "~> 2.0"
    }
  }
}

provider "cassandra" {
  host     = "localhost"
  username = "cassandra"
  password = var.cassandra_password
}

variable "cassandra_password" {
  type      = string
  sensitive = true
}

variable "app_password" {
  type      = string
  sensitive = true # 40 to 512 characters
}

resource "cassandra_keyspace" "app" {
  name                 = "app"
  replication_strategy = "SimpleStrategy"
  strategy_options = {
    replication_factor = 1
  }
}

resource "cassandra_role" "app" {
  name     = "app_user"
  password = var.app_password
}

resource "cassandra_grant" "read" {
  privilege     = "select"
  resource_type = "keyspace"
  keyspace_name = cassandra_keyspace.app.name
  grantee       = cassandra_role.app.name
}
```

## Authentication

Set `username`, `password` and `host`, or the `CASSANDRA_USERNAME`, `CASSANDRA_PASSWORD` and `CASSANDRA_HOST` environment variables. For TLS, client certificates and multi-data-center clusters, see the [provider documentation](docs/index.md).

## Resources and data sources

**Resources:** [`cassandra_grant`](docs/resources/grant.md), [`cassandra_keyspace`](docs/resources/keyspace.md), [`cassandra_role`](docs/resources/role.md)

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install) 1.0 or later (1.11 or later for write-only passwords)
- Apache Cassandra 4.1 or 5.0, the versions the acceptance tests run against

## Development

You need [Go](https://go.dev/doc/install), at the version in `go.mod`.

```sh
make build  # build and install the provider
make test   # unit tests
make docs   # regenerate docs/
```

Acceptance tests run against Cassandra in Docker:

```sh
make testacc_setup
make testacc
make testacc_cleanup
```

## Credits

Based on the work of [daryl-d](https://github.com/daryl-d/terraform-provider-cassandra) and [bartoszj](https://github.com/bartoszj/terraform-provider-cassandra). Thank you to everyone who has contributed.
