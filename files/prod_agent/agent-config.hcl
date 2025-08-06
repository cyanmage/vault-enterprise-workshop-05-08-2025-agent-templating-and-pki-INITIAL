pid_file = "./pidfile"

vault {
   address         = "https://127.0.0.1:8200/"
   tls_skip_verify = true
}

auto_auth {
   method {
      type = "approle"
      namespace = "admin/roleplay"
      config = {
         role_id_file_path   = "/opt/vcdl/files/prod_agent/.role_id"
         secret_id_file_path = "/opt/vcdl/files/prod_agent/.secret_id"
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
