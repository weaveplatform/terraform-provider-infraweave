package crud

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

// workerCredentials creates a worker pool signing request and matching private key as base64-encoded PEM.
func workerCredentials() (string, string, error) {
	key, e := rsa.GenerateKey(rand.Reader, 4096)
	if e != nil {
		return "", "", fmt.Errorf("generate worker key: %w", e)
	}
	csr, e := x509.CreateCertificateRequest(
		rand.Reader,
		&x509.CertificateRequest{Subject: pkix.Name{CommonName: "infraweave worker pool"}},
		key,
	)
	if e != nil {
		return "", "", fmt.Errorf("create worker signing request: %w", e)
	}
	der, e := x509.MarshalPKCS8PrivateKey(key)
	if e != nil {
		return "", "", fmt.Errorf("encode worker key: %w", e)
	}
	encode := func(kind string, data []byte) string {
		return base64.StdEncoding.EncodeToString(
			pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}),
		)
	}
	return encode("CERTIFICATE REQUEST", csr), encode("PRIVATE KEY", der), nil
}

// resetWorker rotates a worker pool's credentials after its signing request changes.
func (c Client) resetWorker(ctx context.Context, id, csr string, v object) error {
	r, e := c.SDK.API.WorkerPoolResetWithResponse(
		ctx,
		id,
		nil,
		api.WorkerPoolResetJSONRequestBody{CertificateSigningRequest: csr},
	)
	if e != nil {
		return fmt.Errorf("reset worker: %w", e)
	}
	if e = sdk.Check(r.HTTPResponse, r.Body); e != nil {
		return fmt.Errorf(
			"reset worker: %w",
			resterrors.ForRequest(e, http.MethodPost, "/worker-pools/{workerPoolId}/reset"),
		)
	}
	if r.JSON200 == nil {
		return fmt.Errorf(
			"worker or run operation: %w",
			resterrors.LocalError("Expected worker pool credentials."),
		)
	}
	v["config"] = r.JSON200.Config
	v["csr"] = csr
	v["private_key"] = nil
	return nil
}

// waitRun polls until a configured continuation state, a terminal failure or the timeout.
func (c Client) waitRun(ctx context.Context, id string, m object) error {
	options := block(m, "wait")
	if options == nil || options["disabled"] == true {
		return nil
	}
	target := arr(options["continueOnState"])
	if len(target) == 0 {
		target = []any{string(api.RunStateFINISHED)}
	}
	// Only the configured operation deadline may satisfy continue_on_timeout.
	// Terraform cancellation and earlier parent deadlines must still fail.
	interrupted := func() error {
		if options["continueOnTimeout"] == true &&
			errors.Is(context.Cause(ctx), errOperationTimeout) {
			return nil
		}
		return fmt.Errorf("wait for run: %w", ctx.Err())
	}
	ticker := time.NewTicker(constants.DefaultPollingInterval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return interrupted()
		}
		response, e := c.SDK.API.RunWithResponse(ctx, id)
		if ctx.Err() != nil {
			return interrupted()
		}
		if e != nil {
			return fmt.Errorf("poll run: %w", e)
		}
		if e = sdk.Check(response.HTTPResponse, response.Body); e != nil {
			return fmt.Errorf("poll run: %w", e)
		}
		if response.JSON200 == nil {
			return fmt.Errorf(
				"worker or run operation: %w",
				resterrors.LocalError("Expected a run response."),
			)
		}
		state := response.JSON200.State
		for _, v := range target {
			if strings.EqualFold(str(v), string(state)) {
				return nil
			}
		}
		switch state {
		case api.RunStateFINISHED,
			api.RunStateCANCELED,
			api.RunStateDISCARDED,
			api.RunStateFAILED,
			api.RunStateSKIPPED,
			api.RunStateSTOPPED:
			return fmt.Errorf(
				"worker or run operation: %w",
				resterrors.LocalError(fmt.Sprintf("Run ended in %s.", state)),
			)
		}
		select {
		case <-ctx.Done():
			return interrupted()
		case <-ticker.C:
		}
	}
}
