---
"@livekit/protocol": patch
"github.com/livekit/protocol": patch
---

Record the Agents 1.7.0 renames of `lk.user_transcript` to `lk.pii.user_transcript` and `lk.response.text` to `lk.pii.response.text` in the semconv registry, so `RenamedKeys` / `RENAMED_KEYS`, `NormalizeKey` / `normalizeKey` and `AliasesFor` / `aliasesFor` cover them.
