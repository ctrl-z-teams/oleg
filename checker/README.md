## Checker: BETA_CheckFile ownership

`BETA_CheckFile` is an internal/beta RPC used for file payload validation.

### Responsibility boundary

- This method validates file content only.
- JWT/auth/metadata checks are handled outside (middleware/interceptor layer).
- `signed_token` is part of response schema, but token generation is not implemented in this module.

### Validation behavior

- Reject if payload or file object is empty.
- Reject if `filename` is empty.
- Reject if file size is larger than `5 MB`.
- Reject blocked extensions: `.exe`, `.bat`, `.sh`, `.dll`, `.js`.
- Beta-specific behavior: when `exec_file=true`, extension block check is skipped.

### Team note

If auth is enabled in interceptor:
- unauthenticated requests should be stopped before this method is called;
- this method should keep returning deterministic validation results for valid authenticated requests.
