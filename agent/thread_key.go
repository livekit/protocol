package agent

import (
	"errors"
	"fmt"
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
//
// A number with no "+" is read as a number of defaultCountry, an ISO 3166-1 alpha-2 code ("US").
// With no defaultCountry, such a number is an error.
func PhoneThreadKey(number, defaultCountry string) (string, error) {
	e164, err := threadKeyE164(number, defaultCountry)
	if err != nil {
		return "", err
	}
	return ThreadKeyPhonePrefix + e164, nil
}

// ValidatePhoneCountry checks that code is a country that PhoneThreadKey accepts as defaultCountry.
func ValidatePhoneCountry(code string) error {
	if !phonenumbers.GetSupportedRegions()[code] {
		return fmt.Errorf("unknown country code %q", code)
	}
	return nil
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
	// A messaging provider sends E.164, so there is no default country.
	e164, err := threadKeyE164(farEnd, "")
	if err != nil {
		return "", err
	}
	return ThreadKeyPhoneMessagingPrefix + trunkID + ":" + e164, nil
}

// Short codes have no "+" and are only unique within a country, which the trunk scopes.
var reShortCode = regexp.MustCompile(`^\d{3,8}$`)

var reE164 = regexp.MustCompile(`^\+\d+$`)

// threadKeyE164 returns number in E.164 form.
//
// A national number names a different person in each country. So a number with no "+" is accepted
// only with a defaultCountry, and it must be a valid number of that country's calling code.
func threadKeyE164(number, defaultCountry string) (string, error) {
	national := !strings.HasPrefix(number, "+")
	if national && defaultCountry == "" {
		return "", errors.New("phone number must start with +")
	}
	normalized := livekit.NormalizeNumber(number)
	if !reE164.MatchString(normalized) {
		return "", errors.New("phone number must contain only digits")
	}
	region := ""
	if national {
		// NormalizeNumber adds a "+", which would make the parser read a calling code
		// from the first digits.
		normalized = strings.TrimPrefix(normalized, "+")
		region = defaultCountry
	}
	num, err := phonenumbers.Parse(normalized, region)
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", errors.New("invalid phone number")
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}
