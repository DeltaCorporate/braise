package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"time"

	"github.com/DeltaCorporate/braise/internal/brand"
)

const totpPeriod = 30

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func newTOTPSecret() []byte {
	secret := make([]byte, 20)
	rand.Read(secret)
	return secret
}

// TOTPCode returns the RFC 6238 code of a time step.
func TOTPCode(secret []byte, counter int64) string {
	mac := hmac.New(sha1.New, secret)
	binary.Write(mac, binary.BigEndian, counter)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0xf
	n := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1_000_000)
}

// TOTPCounter returns the time step of t.
func TOTPCounter(t time.Time) int64 { return t.Unix() / totpPeriod }

// matchTOTP returns the step a code belongs to, one step of drift allowed on each side.
func matchTOTP(secret []byte, code string, now time.Time) (int64, bool) {
	current := TOTPCounter(now)
	found, ok := int64(0), false
	for c := current - 1; c <= current+1; c++ {
		if subtle.ConstantTimeCompare([]byte(TOTPCode(secret, c)), []byte(code)) == 1 {
			found, ok = c, true
		}
	}
	return found, ok
}

func totpURI(secret []byte, host string) string {
	q := url.Values{"secret": {b32.EncodeToString(secret)}, "issuer": {brand.Name}}
	return "otpauth://totp/" + url.PathEscape(brand.Name+":"+host) + "?" + q.Encode()
}
