package internal

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"

	"helm.sh/helm/v4/pkg/registry"
)

func newRegistryClient(certFile, keyFile, caFile string, insecureSkipTLSVerify, plainHTTP bool, registryConfig string, debug bool) (*registry.Client, error) {
	if certFile != "" && keyFile != "" || caFile != "" || insecureSkipTLSVerify {
		registryClient, err := newRegistryClientWithTLS(certFile, keyFile, caFile, insecureSkipTLSVerify, registryConfig, debug)
		if err != nil {
			return nil, err
		}
		return registryClient, nil
	}
	registryClient, err := newDefaultRegistryClient(plainHTTP, registryConfig, debug)
	if err != nil {
		return nil, err
	}
	return registryClient, nil
}

func newDefaultRegistryClient(plainHTTP bool, registryConfig string, debug bool) (*registry.Client, error) {
	opts := []registry.ClientOption{
		registry.ClientOptDebug(debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(os.Stderr),
		registry.ClientOptCredentialsFile(registryConfig),
	}
	if plainHTTP {
		opts = append(opts, registry.ClientOptPlainHTTP())
	}

	// Create a new registry client
	registryClient, err := registry.NewClient(opts...)
	if err != nil {
		return nil, err
	}
	return registryClient, nil
}

// newRegistryClientWithTLS mirrors newRegistryClientWithTLS in helm v4's pkg/cmd/root.go. Helm v4 removed
// registry.NewRegistryClientWithTLS and moved its TLS helper to an internal package, so the TLS config is built here.
func newRegistryClientWithTLS(certFile, keyFile, caFile string, insecureSkipTLSVerify bool, registryConfig string, debug bool) (*registry.Client, error) {
	tlsConf, err := newTLSConfig(certFile, keyFile, caFile, insecureSkipTLSVerify)
	if err != nil {
		return nil, fmt.Errorf("can't create TLS config for client: %w", err)
	}

	// Create a new registry client
	registryClient, err := registry.NewClient(
		registry.ClientOptDebug(debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(os.Stderr),
		registry.ClientOptCredentialsFile(registryConfig),
		registry.ClientOptHTTPClient(&http.Client{
			Transport: &http.Transport{
				TLSClientConfig: tlsConf,
				Proxy:           http.ProxyFromEnvironment,
			},
		}),
	)
	if err != nil {
		return nil, err
	}
	return registryClient, nil
}

// newTLSConfig follows helm v4's internal/tlsutil.NewTLSConfig: the client certificate is loaded only when both
// files are given, and the CA bundle replaces the system roots when given.
func newTLSConfig(certFile, keyFile, caFile string, insecureSkipTLSVerify bool) (*tls.Config, error) {
	config := &tls.Config{
		InsecureSkipVerify: insecureSkipTLSVerify, //nolint:gosec // only when the user passes --insecure-skip-tls-verify
	}

	if certFile != "" || keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, fmt.Errorf("unable to load cert from key pair: %w", err)
		}
		config.Certificates = []tls.Certificate{cert}
	}

	if caFile != "" {
		caPEMBlock, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("can't read CA file: %q: %w", caFile, err)
		}
		cp := x509.NewCertPool()
		if !cp.AppendCertsFromPEM(caPEMBlock) {
			return nil, errors.New("failed to append certificates from pem block")
		}
		config.RootCAs = cp
	}

	return config, nil
}
