variable "kubeconfig" {
  type    = string
  default = "~/.kube/config"
}

variable "kube_context" {
  type = string
}

variable "namespace" {
  type    = string
  default = "delivery-platform"
}

variable "image_repository" {
  type = string
}

variable "image_tag" {
  type = string
}
