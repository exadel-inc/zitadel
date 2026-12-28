package http

import (
	errorsAs "errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/zitadel/zitadel/internal/zerrors"
)

type CheckType int

const (
	CheckTypeHTTP CheckType = iota
	CheckTypeDNS

	HTTPPattern = "https://%s/.well-known/%s/%s.txt"
	DNSPattern  = "_%s.%s"

	// DefaultChallengeName is used for the HTTP path and the DNS record name if no other name is configured.
	DefaultChallengeName = "zitadel-challenge"
)

func ValidateDomain(domain, token, verifier, challengeName string, checkType CheckType, client *http.Client) error {
	switch checkType {
	case CheckTypeHTTP:
		return ValidateDomainHTTP(domain, token, verifier, challengeName, client)
	case CheckTypeDNS:
		return ValidateDomainDNS(domain, verifier, challengeName)
	default:
		return zerrors.ThrowInvalidArgument(nil, "HTTP-Iqd11", "Errors.Internal")
	}
}

func ValidateDomainHTTP(domain, token, verifier, challengeName string, client *http.Client) error {
	if client == nil {
		return zerrors.ThrowInternal(nil, "HTTP-NilCl", "Errors.Internal")
	}
	resp, err := client.Get(tokenUrlHTTP(domain, token, challengeName))
	if err != nil {
		return zerrors.ThrowInternal(err, "HTTP-BH42h", "Errors.Internal")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		if resp.StatusCode == 404 {
			return zerrors.ThrowNotFound(err, "ORG-F4zhw", "Errors.Org.DomainVerificationHTTPNotFound")
		}
		return zerrors.ThrowInternal(err, "HTTP-G2zsw", "Errors.Internal")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zerrors.ThrowInternal(err, "HTTP-HB432", "Errors.Internal")
	}
	if string(body) == verifier {
		return nil
	}
	return zerrors.ThrowNotFound(err, "ORG-GH422", "Errors.Org.DomainVerificationHTTPNoMatch")
}

func ValidateDomainDNS(domain, verifier, challengeName string) error {
	txtRecords, err := net.LookupTXT(tokenUrlDNS(domain, challengeName))
	if err != nil {
		var dnsError *net.DNSError
		if errorsAs.As(err, &dnsError) {
			if dnsError.IsNotFound {
				return zerrors.ThrowNotFound(err, "ORG-G241f", "Errors.Org.DomainVerificationTXTNotFound")
			}
			if dnsError.IsTimeout {
				return zerrors.ThrowNotFound(err, "ORG-K563l", "Errors.Org.DomainVerificationTimeout")
			}
		}
		return zerrors.ThrowInternal(err, "HTTP-Hwsw2", "Errors.Internal")
	}

	for _, record := range txtRecords {
		if record == verifier {
			return nil
		}
	}
	return zerrors.ThrowNotFound(err, "ORG-G28if", "Errors.Org.DomainVerificationTXTNoMatch")
}

func TokenUrl(domain, token, challengeName string, checkType CheckType) (string, error) {
	switch checkType {
	case CheckTypeHTTP:
		return tokenUrlHTTP(domain, token, challengeName), nil
	case CheckTypeDNS:
		return tokenUrlDNS(domain, challengeName), nil
	default:
		return "", zerrors.ThrowInvalidArgument(nil, "HTTP-Iqd11", "")
	}
}

func tokenUrlHTTP(domain, token, challengeName string) string {
	return fmt.Sprintf(HTTPPattern, domain, challengeNameOrDefault(challengeName), token)
}

func tokenUrlDNS(domain, challengeName string) string {
	return fmt.Sprintf(DNSPattern, challengeNameOrDefault(challengeName), domain)
}

func challengeNameOrDefault(challengeName string) string {
	if challengeName == "" {
		return DefaultChallengeName
	}
	return challengeName
}
