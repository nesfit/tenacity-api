package fabric

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"log/slog"
	"os"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/nesfit/tenacity-chaincode/pkg/entities"
	"github.com/nesfit/tenacity-api/internal/config"
)

type FabricContract interface {
	EvaluateTransaction(name string, args ...string) ([]byte, error)
	Submit(transactionName string, options ...client.ProposalOption) ([]byte, error)
	SubmitTransaction(name string, args ...string) ([]byte, error)
	Close()
}

type closeableNetworkContract struct {
	contract *client.Contract
	client   *grpc.ClientConn
	gw       *client.Gateway
}

func (c *closeableNetworkContract) EvaluateTransaction(name string, args ...string) ([]byte, error) {
	return c.contract.EvaluateTransaction(name, args...)
}

func (c *closeableNetworkContract) Submit(transactionName string, options ...client.ProposalOption) ([]byte, error) {
	return c.contract.Submit(transactionName, options...)
}

func (c *closeableNetworkContract) SubmitTransaction(name string, args ...string) ([]byte, error) {
	return c.contract.SubmitTransaction(name, args...)
}

func (c *closeableNetworkContract) Close() {
	if c.gw != nil {
		c.gw.Close()
	}

	if c.client != nil {
		c.client.Close()
	}
}

type FabricUsecase struct {
	contract FabricContract
	msp      string
}

func newGrpcConnection(cfg config.HyperledgerConfig) (*grpc.ClientConn, error) {
	certificatePEM, err := os.ReadFile(cfg.TlsCert)
	if err != nil {
		return nil, err
	}

	certificate, err := identity.CertificateFromPEM(certificatePEM)
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	certPool.AddCert(certificate)
	transportCredentials := credentials.NewClientTLSFromCert(certPool, cfg.PeerHost)

	connection, err := grpc.Dial(cfg.PeerEndpoint, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		return nil, err
	}

	return connection, nil
}

func newIdentity(cfg config.HyperledgerConfig) (*identity.X509Identity, error) {
	certificatePEM, err := os.ReadFile(cfg.Cert)
	if err != nil {
		return nil, err
	}

	certificate, err := identity.CertificateFromPEM(certificatePEM)
	if err != nil {
		return nil, err
	}

	id, err := identity.NewX509Identity(cfg.Msp, certificate)
	if err != nil {
		return nil, err
	}

	return id, nil
}

func newSign(cfg config.HyperledgerConfig) (identity.Sign, error) {
	privateKeyPEM, err := os.ReadFile(cfg.Key)
	if err != nil {
		return nil, err
	}

	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, err
	}

	sign, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		return nil, err
	}

	return sign, nil
}

func newFabricContract(cfg config.HyperledgerConfig) (FabricContract, error) {
	clientConnection, err := newGrpcConnection(cfg)

	if err != nil {
		return nil, err
	}

	id, err := newIdentity(cfg)

	if err != nil {
		return nil, err
	}

	sign, err := newSign(cfg)

	if err != nil {
		return nil, err
	}

	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithClientConnection(clientConnection),
		client.WithEvaluateTimeout(15*time.Second),
		client.WithEndorseTimeout(30*time.Second),
		client.WithSubmitTimeout(15*time.Second),
		client.WithCommitStatusTimeout(2*time.Minute),
	)

	if err != nil {
		return nil, err
	}

	network := gw.GetNetwork(cfg.ChannelName)
	return &closeableNetworkContract{
		client:   clientConnection,
		gw:       gw,
		contract: network.GetContract(cfg.ChaincodeName),
	}, nil
}

func NewFabricUsecase(cfg config.HyperledgerConfig) (*FabricUsecase, error) {
	contract, err := newFabricContract(cfg)

	if err != nil {
		return nil, err
	}

	return &FabricUsecase{
		contract: contract,
		msp:      cfg.Msp,
	}, nil
}

func (u FabricUsecase) SetPIUInfo(ctx context.Context, input entities.PIUInfo, output *entities.SetPIUInfoOutput) error {
	slog.Debug(
		"SetPIUInfo called",
		"input", input,
	)

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	_, err = u.contract.SubmitTransaction("SetPIUInfo", string(inputJSON))

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "SetPIUInfo",
			"error", err,
		)
		return err
	}

	return nil
}

func (u FabricUsecase) GetPIUs(ctx context.Context, input entities.GetPIUsInput, output *[]entities.PIU) error {
	slog.Debug(
		"GetPIUs called",
		"input", input,
	)

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	outputJSON, err := u.contract.EvaluateTransaction("GetPIUs", string(inputJSON))

	if err != nil {
		slog.Error(
			"Failed to evaluate transaction",
			"method", "GetPIUs",
			"error", err,
		)
		return err
	}

	if outputJSON != nil {
		err = json.Unmarshal(outputJSON, output)

		if err != nil {
			slog.Error(
				"Failed to unmarshal input from JSON",
				"error", err,
			)
			return err
		}
	}

	slog.Debug(
		"GetPIUs finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) GetPNRs(ctx context.Context, input entities.PNRFilter, output *[]entities.PNR) error {
	slog.Debug(
		"GetPNRs called",
		"input", input,
	)

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	outputJSON, err := u.contract.EvaluateTransaction("GetPNRs", string(inputJSON))

	if err != nil {
		slog.Error(
			"Failed to evaluate transaction",
			"method", "GetPNRs",
			"error", err,
		)
		return err
	}

	if outputJSON != nil {
		err = json.Unmarshal(outputJSON, output)

		if err != nil {
			slog.Error(
				"Failed to unmarshal input from JSON",
				"error", err,
			)
			return err
		}
	}

	slog.Debug(
		"GetPNRs finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) NewPNRRequest(ctx context.Context, input entities.NewPNRRequestInput, output *entities.NewPNRRequestOutput) error {
	slog.Debug(
		"NewPNRRequest called",
		"input", input,
	)

	transient := map[string][]byte{
		entities.RequestDataTransientKey: *input.RequestData,
	}

	input.RequestData = nil

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	outputJSON, err := u.contract.Submit(
		"NewPNRRequest",
		client.WithArguments(string(inputJSON)),
		client.WithTransient(transient),
		client.WithEndorsingOrganizations(u.msp),
	)

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "NewPNRRequest",
			"error", err,
		)
		return err
	}

	err = json.Unmarshal(outputJSON, output)

	if err != nil {
		slog.Error(
			"Failed to unmarshal input from JSON",
			"error", err,
		)
		return err
	}

	slog.Debug(
		"NewPNRRequest finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) SubmitPNRResponseAck(ctx context.Context, input entities.SubmitPNRResponseInput, output *entities.SubmitPNRResponseOutput) error {
	slog.Debug(
		"SubmitPNRResponseAck called",
		"input", input,
	)

	transient := map[string][]byte{
		entities.ResponseDataTransientKey: *input.ResponseData,
	}

	input.ResponseData = nil

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	_, err = u.contract.Submit(
		"SubmitPNRResponseAck",
		client.WithArguments(string(inputJSON)),
		client.WithTransient(transient),
		client.WithEndorsingOrganizations(u.msp),
	)

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "SubmitPNRResponseAck",
			"error", err,
		)
		return err
	}

	slog.Debug(
		"SubmitPNRResponseAck finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) SubmitPNRResponseNack(ctx context.Context, input entities.SubmitPNRResponseInput, output *entities.SubmitPNRResponseOutput) error {
	slog.Debug(
		"SubmitPNRResponseNack called",
		"input", input,
	)

	transient := map[string][]byte{
		entities.ResponseDataTransientKey: *input.ResponseData,
	}

	input.ResponseData = nil

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	_, err = u.contract.Submit(
		"SubmitPNRResponseAck",
		client.WithArguments(string(inputJSON)),
		client.WithTransient(transient),
		client.WithEndorsingOrganizations(u.msp),
	)

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "SubmitPNRResponseNack",
			"error", err,
		)
		return err
	}

	slog.Debug(
		"SubmitPNRResponseNack finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) ConfirmPNR(ctx context.Context, input entities.ConfirmPNRInput, output *entities.ConfirmPNROutput) error {
	slog.Debug(
		"ConfirmPNR called",
		"input", input,
	)

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	_, err = u.contract.SubmitTransaction("ConfirmPNR", string(inputJSON))

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "ConfirmPNR",
			"error", err,
		)
		return err
	}

	slog.Debug(
		"ConfirmPNR finished",
		"output", output,
	)

	return nil
}

func (u FabricUsecase) TerminatePNRRequest(ctx context.Context, input entities.TerminatePNRRequestInput, output *entities.TerminatePNRRequestOutput) error {
	slog.Debug(
		"TerminatePNRRequest called",
		"input", input,
	)

	inputJSON, err := json.Marshal(input)

	if err != nil {
		slog.Error(
			"Failed to marshal input to JSON",
			"error", err,
		)
		return err
	}

	_, err = u.contract.SubmitTransaction("TerminatePNRRequest", string(inputJSON))

	if err != nil {
		slog.Error(
			"Failed to submit transaction",
			"method", "TerminatePNRRequest",
			"error", err,
		)
		return err
	}

	slog.Debug(
		"TerminatePNRRequest finished",
		"output", output,
	)

	return nil
}
