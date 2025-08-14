package controller

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/samber/lo"
	"github.com/swaggest/openapi-go/openapi3"
	"github.com/swaggest/rest/nethttp"
	"github.com/swaggest/rest/web"
	"github.com/swaggest/swgui/v4emb"
	uc "github.com/swaggest/usecase"

	"github.com/nesfit/tenacity-chaincode/pkg/entities"
	"github.com/nesfit/tenacity-chaincode/pkg/repository"
	"github.com/nesfit/tenacity-chaincode/pkg/repository/inmemory"
	"github.com/nesfit/tenacity-chaincode/pkg/usecase"

	"github.com/nesfit/tenacity-api/internal/adapters"
	"github.com/nesfit/tenacity-api/internal/config"
	httppeerRepository "github.com/nesfit/tenacity-api/internal/repository/httpPeer"
	fabricUsecase "github.com/nesfit/tenacity-api/internal/usecase/fabric"
	httppeerUsecase "github.com/nesfit/tenacity-api/internal/usecase/httpPeer"
)

const (
	httpPeerInternalPIUEndpoint string = "/internal/PIU"
	httpPeerInternalPNREndpoint string = "/internal/PNR"
	httpPeerInternalGCEndpoint  string = "/internal/GC"
	isV2Deprecated                     = false
)

var calls = map[string]httppeerRepository.HTTPPeerCall{
	"InsertPIU": {
		Method:   "POST",
		Endpoint: httpPeerInternalPIUEndpoint,
	},
	"UpdatePIU": {
		Method:   "PUT",
		Endpoint: httpPeerInternalPIUEndpoint,
	},
	"InsertPNR": {
		Method:   "POST",
		Endpoint: httpPeerInternalPNREndpoint,
	},
	"UpdatePNR": {
		Method:   "PUT",
		Endpoint: httpPeerInternalPNREndpoint,
	},
	"PurgeData": {
		Method:   "DELETE",
		Endpoint: httpPeerInternalPNREndpoint,
	},
	"InsertGCMetadata": {
		Method:   "POST",
		Endpoint: httpPeerInternalGCEndpoint,
	},
	"UpdateGCMetadata": {
		Method:   "PUT",
		Endpoint: httpPeerInternalGCEndpoint,
	},
	"DeleteGCMetadata": {
		Method:   "DELETE",
		Endpoint: httpPeerInternalGCEndpoint,
	},
}

func addSchemaMetadata(service *web.Service, cfg config.Config) {
	service.OpenAPISchema().SetTitle("Tenacity.Blockchain.Api")
	service.OpenAPISchema().SetDescription("This service provides API for the Tenacity project.")
	service.OpenAPISchema().SetVersion(cfg.Meta.Version)
}

func annotateUsecase[i, o any](method func(ctx context.Context, input i, output *o) error, title string, deprecated bool, tags ...string) uc.Interactor {
	var ui = uc.NewInteractor(method)
	ui.SetTags(tags...)
	ui.SetTitle(title)
	ui.SetIsDeprecated(deprecated)
	return ui
}

func registerV2Endpoints(service *web.Service, u usecase.PNRExchangeUsecase) {
	v2u := adapters.NewV2AdapterUsecase(u)

	service.Post(
		"/v2/PIU",
		annotateUsecase(v2u.SetPIUInfo, "Set information for current PIU", isV2Deprecated, "PIU"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Get(
		"/v2/PIU",
		annotateUsecase(v2u.GetPIUs, "Get information about all PIUs in the network", isV2Deprecated, "PIU"),
	)

	service.Get(
		"/v2/PNR",
		annotateUsecase(v2u.GetPNRs, "Get filtered PNRs", isV2Deprecated, "PNR"),
	)
	service.Post(
		"/v2/PNR/request",
		annotateUsecase(v2u.NewPNRRequest, "Submit a new PNR request", isV2Deprecated, "PNR"),
		nethttp.SuccessStatus(http.StatusOK),
	)
	service.Post(
		"/v2/PNR/response/ack",
		annotateUsecase(v2u.SubmitPNRResponseAck, "Respond to a PNR request with an Ack", isV2Deprecated, "PNR"),
		nethttp.SuccessStatus(http.StatusOK),
	)
	service.Post(
		"/v2/PNR/response/nack",
		annotateUsecase(v2u.SubmitPNRResponseNack, "Respond to a PNR request with an Nack", isV2Deprecated, "PNR"),
		nethttp.SuccessStatus(http.StatusOK),
	)
	service.Post(
		"/v2/PNR/confirm",
		annotateUsecase(v2u.ConfirmPNR, "Confirm the reception of PNR data", isV2Deprecated, "PNR"),
		nethttp.SuccessStatus(http.StatusOK),
	)
	service.Post(
		"/v2/PNR/terminate",
		annotateUsecase(v2u.TerminatePNRRequest, "Mark a PNR request as terminated and purge sensitive data.", isV2Deprecated, "PNR"),
		nethttp.SuccessStatus(http.StatusOK),
	)
}

func registerDocsEndpoints(service *web.Service) {
	service.Docs("/docs", v4emb.New)
}

func registerHTTPPeerEndpoints(service *web.Service, r httppeerRepository.HTTPPeerRepository) {
	u := httppeerUsecase.NewHTTPPeerUsecase(r)

	service.Post(
		httpPeerInternalPIUEndpoint,
		annotateUsecase(u.InsertOnlyPIU, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Put(
		httpPeerInternalPIUEndpoint,
		annotateUsecase(u.UpdateOnlyPIU, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Post(
		httpPeerInternalPNREndpoint,
		annotateUsecase(u.InsertOnlyPNR, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Put(
		httpPeerInternalPNREndpoint,
		annotateUsecase(u.UpdateOnlyPNR, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Delete(
		httpPeerInternalPNREndpoint,
		annotateUsecase(u.PurgeOnlyPNRData, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Post(
		httpPeerInternalGCEndpoint,
		annotateUsecase(u.InsertOnlyGCMetadata, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Put(
		httpPeerInternalGCEndpoint,
		annotateUsecase(u.UpdateOnlyGCMetadata, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)

	service.Delete(
		httpPeerInternalGCEndpoint,
		annotateUsecase(u.DeleteOnlyGCMetadata, "DO NOT USE", false, "Internal"),
		nethttp.SuccessStatus(http.StatusOK),
	)
}

func createRepository(cfg config.Config) (repository.Repository, error) {
	implementationName := cfg.Api.Implementation

	slog.Debug(
		"Using API implementation",
		"implementation", implementationName,
	)

	switch implementationName {
	case config.ImplementationInProcess, config.ImplementationFabric:
		return inmemory.NewInMemoryRepository(), nil
	case config.ImplementationHTTPPeer:
		return httppeerRepository.NewHTTPPeerRepository(cfg.Tenacity.Id, http.DefaultClient, cfg.Api.Http.Peers, calls), nil
	default:
		return nil, fmt.Errorf("repository implementation %v not found", implementationName)
	}
}

func createUsecase(cfg config.Config, rep repository.Repository) (usecase.PNRExchangeUsecase, error) {
	implementationName := cfg.Api.Implementation

	switch implementationName {
	case config.ImplementationInProcess, config.ImplementationHTTPPeer:
		return usecase.NewRMTUsecase(cfg.Tenacity.Id, rep), nil
	case config.ImplementationFabric:
		return fabricUsecase.NewFabricUsecase(cfg.Api.Fabric)
	default:
		return nil, fmt.Errorf("usecase implementation %v not found", implementationName)
	}
}

func createService(cfg config.Config, r repository.Repository, u usecase.PNRExchangeUsecase) (*web.Service, error) {
	service := web.NewService(openapi3.NewReflector())

	service.Wrap(
		requestLogger,
	)

	addSchemaMetadata(service, cfg)
	registerV2Endpoints(service, u)
	registerDocsEndpoints(service)

	if cfg.Api.Implementation == config.ImplementationHTTPPeer {
		realRepository, ok := r.(*httppeerRepository.HTTPPeerRepository)
		if !ok {
			slog.Error("Unexpected repository type")
			return nil, fmt.Errorf("Unexpected repository type")
		}
		registerHTTPPeerEndpoints(service, *realRepository)
	} else {
		var pius []entities.PIU

		err := u.GetPIUs(context.TODO(), entities.GetPIUsInput{}, &pius)

		if err != nil {
			return nil, err
		}

		alreadyRegistered := lo.ContainsBy(pius, func(piu entities.PIU) bool {
			return piu.Id == cfg.Tenacity.Id
		})

		if !alreadyRegistered {
			piuInfo := entities.PIUInfo{
				Name:       cfg.Tenacity.Name,
				AdminEmail: cfg.Tenacity.AdminEmail,
			}

			var piuInfoOutput entities.SetPIUInfoOutput
			err = u.SetPIUInfo(context.TODO(), piuInfo, &piuInfoOutput)

			if err != nil {
				return nil, err
			}
		}
	}

	return service, nil
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)

		slog.Info(
			"calling",
			"method", r.Method,
			"url", r.RequestURI,
		)
	})
}

func cleanup(u usecase.PNRExchangeUsecase, retentionPeriod time.Duration, currentTime time.Time, lastCleanupTime time.Time) time.Time {
	slog.Info(
		"Running PNR cleanup",
		"currentTime", currentTime,
		"lastCleanupTime", lastCleanupTime,
	)

	filter := entities.PNRFilter{
		Start: lastCleanupTime.Add(-1 * retentionPeriod),
		End:   currentTime.Add(-1 * retentionPeriod),
	}

	var expiredPNRs []entities.PNR

	err := u.GetPNRs(context.TODO(), filter, &expiredPNRs)

	if err != nil {
		return lastCleanupTime
	}

	nextLastCleanupTime := currentTime

	for _, pnr := range expiredPNRs {
		if pnr.State == entities.RequestStateTerminated &&
			pnr.RequestData == "" &&
			pnr.ResponseData == "" {
			continue
		}

		input := entities.TerminatePNRRequestInput{
			Id: pnr.Id,
		}

		var output entities.TerminatePNRRequestOutput

		err := u.TerminatePNRRequest(context.TODO(), input, &output)

		if err != nil {
			slog.Error(
				"Failed to terminate PNR request",
				"error", err,
			)
			nextLastCleanupTime = lastCleanupTime
		}
	}

	return nextLastCleanupTime
}

func Run(cfg config.Config) error {
	rep, err := createRepository(cfg)

	if err != nil {
		return err
	}

	if rep != nil {
		defer rep.Close()
	}

	u, err := createUsecase(cfg, rep)

	if err != nil {
		return err
	}

	service, err := createService(cfg, rep, u)

	if err != nil {
		return err
	}

	address := cfg.Host.Address
	port := cfg.Host.Port

	host := fmt.Sprintf("%s:%d", address, port)

	ticker := time.NewTicker(12 * time.Hour)

	go func() {
		var lastCleanupTime time.Time
		day := 24 * time.Hour
		retentionPeriod := time.Duration(cfg.Tenacity.RetentionPeriodDays) * day
		for t := range ticker.C {
			lastCleanupTime = cleanup(u, retentionPeriod, t, lastCleanupTime)
		}
	}()

	slog.Info(
		"Starting service",
		"address", address,
		"port", port,
	)

	return http.ListenAndServe(host, service)
}
