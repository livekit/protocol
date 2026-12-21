package agent

import (
	"errors"
	"regexp"
	"strings"

	"github.com/nyaruka/phonenumbers"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/utils/guid"
)

// A thread key names one conversation. The platform resolves it to an agent thread with
// ResolveThread (get-or-create), so every service that builds a key for the same conversation must
// build the same key. A key never leaves the platform.
const (
	ThreadKeyPhonePrefix          = "phone:"
	ThreadKeyPhoneMessagingPrefix = "phonemessaging:"
)

// PhoneThreadKey is the key of the calls from one number: "phone:+14155552671".
func PhoneThreadKey(number string) (string, error) {
	e164, err := threadKeyE164(number)
	if err != nil {
		return "", err
	}
	return ThreadKeyPhonePrefix + e164, nil
}

// PhoneMessagingThreadKey is the key of the messages between a messaging trunk and one far-end
// number, in both directions: "phonemessaging:MT_xxx:+14155552671". The far end is the sender of an
// inbound message and the recipient of an outbound one. The key names the trunk rather than the
// project's number, because providers send from number pools. It names no channel, because
// providers switch between SMS, MMS and RCS within one conversation.
func PhoneMessagingThreadKey(trunkID, farEnd string) (string, error) {
	if !guid.IsValidWithPrefix(guid.MessagingTrunkPrefix, trunkID) {
		return "", errors.New("trunk id must be a " + guid.MessagingTrunkPrefix + " messaging trunk id")
	}
	e164, err := threadKeyE164(farEnd)
	if err != nil {
		return "", err
	}
	return ThreadKeyPhoneMessagingPrefix + trunkID + ":" + e164, nil
}

var reE164 = regexp.MustCompile(`^\+\d+$`)

// threadKeyE164 normalizes a number to E.164. The number must start with "+": a national number can
// name another person once a "+" is added ("6465551234" is in New York, "+6465551234" in New
// Zealand). A number that is not valid, or has anything after its digits ("+14155552671x123",
// "+1800FLOWERS"), is rejected, because parsing would drop or convert that part.
func threadKeyE164(number string) (string, error) {
	if !strings.HasPrefix(number, "+") {
		return "", errors.New("phone number must start with +")
	}
	normalized := livekit.NormalizeNumber(number)
	if !reE164.MatchString(normalized) {
		return "", errors.New("phone number must contain only digits")
	}
	num, err := phonenumbers.Parse(normalized, "")
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", errors.New("phone number is not a valid E.164 number")
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}
