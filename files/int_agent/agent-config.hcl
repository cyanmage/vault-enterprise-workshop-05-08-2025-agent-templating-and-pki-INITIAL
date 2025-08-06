pid_file = "./pidfile"

vault {
   address         = "https://127.0.0.1:8200/"
   tls_skip_verify = true
}

auto_auth {
   method {
      type = "token_file"
      config = {
         token_file_path = "./.vault-agent-token"
      }
   }
   sink {
      type = "file"
      config = {
         path = "./.vault-token-via-agent"
         mode = 0640
      }
   }
}

template_config {
  static_secret_render_interval = "5m"
}

# Insert template
