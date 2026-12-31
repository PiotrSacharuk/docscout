resource "kind_cluster" "docscout" {
  name           = "docscout"
  wait_for_ready = true
}

provider "kubernetes" {
  host                   = kind_cluster.docscout.endpoint
  client_certificate     = kind_cluster.docscout.client_certificate
  client_key             = kind_cluster.docscout.client_key
  cluster_ca_certificate = kind_cluster.docscout.cluster_ca_certificate
}

provider "helm" {
  kubernetes = {
    host                   = kind_cluster.docscout.endpoint
    client_certificate     = kind_cluster.docscout.client_certificate
    client_key             = kind_cluster.docscout.client_key
    cluster_ca_certificate = kind_cluster.docscout.cluster_ca_certificate
  }
}

resource "helm_release" "argocd" {
  name             = "argocd"
  namespace        = "argocd"
  create_namespace = true
  repository       = "https://argoproj.github.io/argo-helm"
  chart            = "argo-cd"
  version          = "10.21.1" # ArgoCD v3.6.7
}

locals {
  environments = toset(["staging", "prod"])
}

resource "kubernetes_namespace_v1" "environment" {
  for_each = local.environments

  metadata {
    name = "docscout-${each.key}"
  }
}

resource "random_password" "database" {
  for_each = local.environments

  length  = 32
  special = false
}

resource "kubernetes_secret_v1" "database" {
  for_each = local.environments

  metadata {
    name      = "database"
    namespace = kubernetes_namespace_v1.environment[each.key].metadata[0].name
  }

  data = {
    password = random_password.database[each.key].result
    url      = "postgres://docscout:${random_password.database[each.key].result}@postgres:5432/docscout"
  }
}
