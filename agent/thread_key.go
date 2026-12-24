package agent

import (
	"errors"
	"regexp"
	"strings"

	"github.com/nyaruka/phonenumbers"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/utils/guid"
)

// Keys passed to ResolveThread. Every service must build them with these helpers.
const (
	ThreadKeyPhonePrefix          = "phone:"
	ThreadKeyPhoneMessagingPrefix = "phonemessaging:"
)

// PhoneThreadKey is the key of the calls from a number: "phone:+14155552671".
func PhoneThreadKey(number string) (string, error) {
	e164, err := threadKeyE164(number)
	if err != nil {
		return "", err
	}
	return ThreadKeyPhonePrefix + e164, nil
}

// NormalizeThreadKey is the thread_key of a dispatch request in the form that ResolveThread stores.
// It accepts only a "phone:" key. Two spellings of a number must give one key, or each gets its own
// thread.
func NormalizeThreadKey(key string) (string, error) {
	number, ok := strings.CutPrefix(key, ThreadKeyPhonePrefix)
	if !ok {
		return "", errors.New(`thread key must start with "` + ThreadKeyPhonePrefix + `"`)
	}
	return PhoneThreadKey(number)
}

// PhoneMessagingThreadKey is the key of the messages between a messaging trunk and a far-end number
// or short code, in both directions: "phonemessaging:MT_xxx:+14155552671", "phonemessaging:MT_xxx:12345".
func PhoneMessagingThreadKey(trunkID, farEnd string) (string, error) {
	if !guid.IsValidWithPrefix(guid.MessagingTrunkPrefix, trunkID) {
		return "", errors.New("invalid messaging trunk id")
	}
	if reShortCode.MatchString(farEnd) {
		return ThreadKeyPhoneMessagingPrefix + trunkID + ":" + farEnd, nil
	}
	e164, err := threadKeyE164(farEnd)
	if err != nil {
		return "", err
	}
	return ThreadKeyPhoneMessagingPrefix + trunkID + ":" + e164, nil
}

// Short codes have no "+" and are only unique within a country, which the trunk scopes.
var reShortCode = regexp.MustCompile(`^\d{3,8}$`)

var reE164 = regexp.MustCompile(`^\+\d+$`)

// threadKeyE164 requires a leading "+": a national number would name someone else once prefixed.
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
		return "", errors.New("invalid E.164 phone number")
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}
