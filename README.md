# http-timed

minimal go server that shows the current server time and your desync from it

## Cross-origin requests

Set `CORS_ALLOWED_ORIGINS` at startup to let other sites read `/_time`. By default, the server sends no CORS permissions.

```sh
CORS_ALLOWED_ORIGINS='https://app.example.com,http://localhost:5173' go run .
```

Use comma-separated origins with the scheme and any non-default port. Omit paths and trailing slashes. Set `CORS_ALLOWED_ORIGINS='*'` to allow every origin. The endpoint supports GET, HEAD and OPTIONS preflight requests without credentials.
