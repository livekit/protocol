package agent

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"

	"github.com/nyaruka/phonenumbers"

	"github.com/livekit/protocol/livekit"
)

// A thread key names the conversation of one person on one kind of channel. The platform resolves
// it to an agent thread with ResolveThread (get-or-create), so every service that builds a key for
// the same person must build the same key. Calls, SMS and WhatsApp from one number share its phone
// key, so they continue one conversation. A key never leaves the platform.
const (
	ThreadKeyPhonePrefix = "phone:"
	ThreadKeyEmailPrefix = "email:"
)

var reE164 = regexp.MustCompile(`^\+\d+$`)

// PhoneThreadKey is the key of a phone number: "phone:+14155552671". The number must start with
// "+": a national number can name a caller in another country once a "+" is added
// ("6465551234" is in New York, "+6465551234" in New Zealand). A number that is not a valid E.164
// number, or that has anything after its digits ("+14155552671x123", "+1800FLOWERS"), is
// rejected, because parsing would drop or convert that part and name another person.
func PhoneThreadKey(number string) (string, error) {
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
	return ThreadKeyPhonePrefix + phonenumbers.Format(num, phonenumbers.E164), nil
}

// EmailThreadKey is the key of an email address, lower-cased: "email:ana@example.com". It takes a
// bare address or a header value with a display name ("Ana <Ana@Example.com>").
func EmailThreadKey(address string) (string, error) {
	addr, err := mail.ParseAddress(address)
	if err != nil {
		return "", err
	}
	return ThreadKeyEmailPrefix + strings.ToLower(addr.Address), nil
}
