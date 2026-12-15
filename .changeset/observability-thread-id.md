---
"github.com/livekit/protocol": patch
---

Add `ReportThreadID` to the room session, agent job, SIP call and core call observability reporters, and `ReportSessionChannel` to the room session and agent job reporters, plus `roomobs.ToSessionChannel` to map a dispatch's `ThreadSessionChannel` to the reported value (voice, chat, phone, sms, email, a2a).
