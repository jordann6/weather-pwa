variable "resource_group_name" {
  type    = string
  default = "weather-pwa-rg"
}

variable "location" {
  type    = string
  default = "eastus"
}

variable "acr_name" {
  type    = string
  default = "jordann6weatheracr"  
}

variable "container_env_name" {
  type    = string
  default = "weather-env"
}

variable "weather_api_key" {
  type = string
}
