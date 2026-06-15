grpcurl \
-plaintext \
-emit-defaults \
-proto '///wsl.localhost/Ubuntu/home/config-audit/app/proto/config_check.proto' \
-import-path '///wsl.localhost/Ubuntu/home/config-audit/app/proto' \
-d '{"config":"app:\n  mode: \"debug\"\n  version: \"1.0.0\"\nnetwork:\n  interface: \"0.0.0.0\"\n  port: 9000\nauth:\n  credentials:\n    username: \"admin\"\n    password: \"qwerty123\"\nsecurity:\n  tls:\n    insecure_skip_verify: true\n    min_version: \"TLS1.0\"\nfiles:\n  upload_dir: \"/tmp/uploads\"\n  permissions: \"world_readable\"\ncrypto:\n  legacy_algorithm: \"RC4\"\n  key_length: 128"}' \
'localhost:10011' \
configcheck.ConfigCheckService.CheckConfig