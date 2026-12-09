package client

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

func WithBaseURL(url string) Option {
	return func(c *thalassaCloudClient) error {
		c.resty.SetBaseURL(url)
		c.baseURL = url
		return nil
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *thalassaCloudClient) error {
		c.resty.SetTimeout(d)
		return nil
	}
}

func WithOrganisation(organisationIdentity string) Option {
	return func(c *thalassaCloudClient) error {
		c.organisationIdentity = &organisationIdentity
		return nil
	}
}

func WithProject(projectIdentity string) Option {
	return func(c *thalassaCloudClient) error {
		c.projectIdentity = &projectIdentity
		return nil
	}
}

func WithRetries(count int, waitTime, maxWaitTime time.Duration) Option {
	return func(c *thalassaCloudClient) error {
		if count > 0 {
			c.resty.
				SetRetryCount(count).
				SetRetryWaitTime(waitTime).
				SetRetryMaxWaitTime(maxWaitTime)
		}
		return nil
	}
}

// WithRetriesForMethods enables retries for transient transport failures on the
// given HTTP methods only. Other methods are not retried, so a connection reset
// cannot duplicate an unsafe write unless that method is explicitly allowed.
func WithRetriesForMethods(count int, waitTime, maxWaitTime time.Duration, methods ...string) Option {
	return func(c *thalassaCloudClient) error {
		if count <= 0 {
			return nil
		}
		allowed, err := normalizeHTTPMethods(methods)
		if err != nil {
			return err
		}
		c.resty.
			SetRetryCount(count).
			SetRetryWaitTime(waitTime).
			SetRetryMaxWaitTime(maxWaitTime).
			AddRetryCondition(retryTransportErrorForMethods(allowed))
		return nil
	}
}

func normalizeHTTPMethods(methods []string) (map[string]struct{}, error) {
	if len(methods) == 0 {
		return nil, errors.New("at least one HTTP method is required")
	}
	allowed := make(map[string]struct{}, len(methods))
	for _, method := range methods {
		method = strings.ToUpper(strings.TrimSpace(method))
		if method == "" {
			return nil, errors.New("HTTP method cannot be empty")
		}
		allowed[method] = struct{}{}
	}
	return allowed, nil
}

func retryTransportErrorForMethods(allowed map[string]struct{}) resty.RetryConditionFunc {
	return func(resp *resty.Response, err error) bool {
		if err == nil {
			return false
		}
		if resp == nil || resp.Request == nil {
			return false
		}
		_, ok := allowed[strings.ToUpper(strings.TrimSpace(resp.Request.Method))]
		return ok
	}
}

func WithAuthCustom() Option {
	return func(c *thalassaCloudClient) error {
		c.authType = AuthCustom
		return nil
	}
}

func WithRateLimit(rps float64, burst int) Option {
	return func(c *thalassaCloudClient) error {
		c.limiter = rate.NewLimiter(rate.Limit(rps), burst)
		return nil
	}
}

// WithCircuitBreaker configures a circuit breaker using sony/gobreaker.
func WithCircuitBreaker(name string, st gobreaker.Settings) Option {
	return func(c *thalassaCloudClient) error {
		st.Name = name
		c.breaker = gobreaker.NewCircuitBreaker(st)
		return nil
	}
}

func WithMiddleware(mw func(*resty.Client, *resty.Request) error) Option {
	return func(c *thalassaCloudClient) error {
		c.resty.OnBeforeRequest(mw)
		return nil
	}
}

// AddMiddleware is a convenience to add further request hooks after creation.
func (c *thalassaCloudClient) AddMiddleware(mw func(*resty.Client, *resty.Request) error) {
	c.resty.OnBeforeRequest(mw)
}

func WithUserAgent(ua string) Option {
	return func(c *thalassaCloudClient) error {
		c.userAgent = ua
		return nil
	}
}

// WithInsecure disables SSL certificate verification.
// This should only be used for development/testing purposes.
func WithInsecure() Option {
	return func(c *thalassaCloudClient) error {
		c.insecure = true
		c.resty.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
		return nil
	}
}

// WithRootCAs configures a custom root CA pool for TLS verification.
func WithRootCAs(pool *x509.CertPool) Option {
	return func(c *thalassaCloudClient) error {
		if pool == nil {
			return errors.New("root CA pool cannot be nil")
		}
		c.rootCAs = pool
		c.resty.SetTLSClientConfig(&tls.Config{
			RootCAs:    pool,
			MinVersion: tls.VersionTLS12,
		})
		return nil
	}
}
