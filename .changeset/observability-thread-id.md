---
"github.com/livekit/protocol": patch
---

Add `ReportThreadID` to the room session, agent job, SIP call and core call observability reporters, and `ReportSessionChannel` to the room session and agent job reporters, plus `roomobs.ToSessionChannel` to map a dispatch's free-form channel to a known one (sms, email, phone, chat).
