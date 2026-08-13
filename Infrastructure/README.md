# Infrastructure contract reference

`cloud-functions` is a private, development-only Git submodule. Network
Decomplexer uses its pinned revision to test compatibility with:

- signed mobile-policy API schemas;
- immutable GeoDB compiler output;
- K3S egress path identifiers and transport metadata;
- rollout, rollback and acceptance evidence.

It is not compiled, copied or embedded into the iOS/macOS application. Runtime
clients download signed artifacts from the policy API, never from GitHub.

Local update:

```bash
scripts/update-cloud-functions-reference.sh
git diff --submodule=log Infrastructure/cloud-functions
```

The scheduled workflow requires repository secrets
`CLOUD_FUNCTIONS_READ_TOKEN` (read access to the private infrastructure repo)
and `NETWORK_DECOMPLEXER_BOT_TOKEN` (permission to create the update PR).
