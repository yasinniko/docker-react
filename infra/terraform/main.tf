terraform {
  required_version = ">= 1.6, < 2.0"
  required_providers {
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.17"
    }
  }
}

provider "helm" {
  kubernetes {
    config_path    = var.kubeconfig
    config_context = var.kube_context
  }
}

resource "helm_release" "platform" {
  name             = "delivery-platform"
  namespace        = var.namespace
  create_namespace = true
  chart            = "${path.module}/../../deploy/helm/platform"
  atomic           = true
  wait             = true
  timeout          = 180
  values = [yamlencode({
    image = {
      repository = var.image_repository
      tag        = var.image_tag
    }
  })]
}
