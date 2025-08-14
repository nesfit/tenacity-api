package adapters

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/nesfit/tenacity-chaincode/pkg/entities"
	"github.com/nesfit/tenacity-chaincode/pkg/usecase"

	api "github.com/nesfit/tenacity-api/internal/api/v2"
)

type V2Usecase interface {
	SetPIUInfo(ctx context.Context, input api.SetPIUInfoInput, output *api.SetPIUInfoOutput) error
	GetPIUs(ctx context.Context, input api.GetPIUsInput, output *api.GetPIUsOutput) error
	GetPNRs(ctx context.Context, input api.GetPNRsInput, output *api.GetPNRsOutput) error
	NewPNRRequest(ctx context.Context, input api.NewPNRRequestInput, output *api.NewPNRRequestOutput) error
	SubmitPNRResponseAck(ctx context.Context, input api.SubmitPNRResponseInput, output *api.SubmitPNRResponseOutput) error
	SubmitPNRResponseNack(ctx context.Context, input api.SubmitPNRResponseInput, output *api.SubmitPNRResponseOutput) error
	ConfirmPNR(ctx context.Context, input api.ConfirmPNRInput, output *api.ConfirmPNROutput) error
	TerminatePNRRequest(ctx context.Context, input api.TerminatePNRRequestInput, output *api.TerminatePNRRequestOutput) error
}

type V2AdapterUsecase struct {
	u usecase.PNRExchangeUsecase
}

func NewV2AdapterUsecase(u usecase.PNRExchangeUsecase) V2AdapterUsecase {
	return V2AdapterUsecase{
		u: u,
	}
}

func (u V2AdapterUsecase) SetPIUInfo(ctx context.Context, input api.SetPIUInfoInput, output *api.SetPIUInfoOutput) error {
	slog.Debug(
		"called SetPIUInfo",
		"input", input,
	)

	entityInput := api.MapSetPIUInfoInputModelToEntity(input)

	var entityOutput entities.SetPIUInfoOutput

	err := u.u.SetPIUInfo(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished SetPIUInfo",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) GetPIUs(ctx context.Context, input struct{}, output *api.GetPIUsOutput) error {
	slog.Debug(
		"called GetPIUs",
		"input", input,
	)

	var entityOutput []entities.PIU

	err := u.u.GetPIUs(ctx, input, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapGetPIUsOutputEntityToModel(entityOutput)

	slog.Debug(
		"finished GetPIUs",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) GetPNRs(ctx context.Context, input api.GetPNRsInput, output *api.GetPNRsOutput) error {
	slog.Debug(
		"called GetPNRs",
		"input", input,
	)

	entityInput := api.MapGetPNRsInputModelToEntity(input)
	var entityOutput []entities.PNR

	err := u.u.GetPNRs(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapGetPNRsOutputEntityToModel(entityOutput)

	slog.Debug(
		"finished GetPNRs",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) NewPNRRequest(ctx context.Context, input api.NewPNRRequestInput, output *api.NewPNRRequestOutput) error {
	slog.Debug(
		"called NewPNRRequest",
		"input", input,
	)

	entityInput := api.MapPNRRequestInputModelToEntity(input)
	entityInput.Id = uuid.NewString()
	entityInput.RequestTimestamp = time.Now()

	var entityOutput entities.NewPNRRequestOutput

	err := u.u.NewPNRRequest(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapNewPNRRequestOutputEntityToModel(entityOutput)

	slog.Debug(
		"finished NewPNRRequest",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) SubmitPNRResponseAck(ctx context.Context, input api.SubmitPNRResponseInput, output *api.SubmitPNRResponseOutput) error {
	slog.Debug(
		"called SubmitPNRResponseAck",
		"input", input,
	)

	entityInput := api.MapPNRResponseInputModelToEntity(input)
	entityInput.ResponseTimestamp = time.Now()

	var entityOutput entities.SubmitPNRResponseOutput

	err := u.u.SubmitPNRResponseAck(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapSubmitPNRRequestOutputEntityToModel(entityOutput)

	slog.Debug(
		"finished SubmitPNRResponseAck",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) SubmitPNRResponseNack(ctx context.Context, input api.SubmitPNRResponseInput, output *api.SubmitPNRResponseOutput) error {
	slog.Debug(
		"called SubmitPNRResponseNack",
		"input", input,
	)

	entityInput := api.MapPNRResponseInputModelToEntity(input)
	entityInput.ResponseTimestamp = time.Now()

	var entityOutput entities.SubmitPNRResponseOutput

	err := u.u.SubmitPNRResponseNack(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapSubmitPNRRequestOutputEntityToModel(entityOutput)

	slog.Debug(
		"finished SubmitPNRResponseNack",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) ConfirmPNR(ctx context.Context, input api.ConfirmPNRInput, output *api.ConfirmPNROutput) error {
	slog.Debug(
		"called ConfirmPNR",
		"input", input,
	)

	entityInput := api.MapConfirmPNRInputModelToEntity(input)
	var entityOutput entities.ConfirmPNROutput

	err := u.u.ConfirmPNR(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapConfirmPNROutputEntityToModel(entityOutput)

	slog.Debug(
		"finished ConfirmPNR",
		"output", output,
	)

	return nil
}

func (u V2AdapterUsecase) TerminatePNRRequest(ctx context.Context, input api.TerminatePNRRequestInput, output *api.TerminatePNRRequestOutput) error {
	slog.Debug(
		"called TerminatePNR",
		"input", input,
	)

	entityInput := api.MapTerminatePNRRequestInputModelToEntity(input)
	var entityOutput entities.TerminatePNRRequestOutput

	err := u.u.TerminatePNRRequest(ctx, entityInput, &entityOutput)

	if err != nil {
		return err
	}

	*output = api.MapTerminatePNRRequestEntityToModel(entityOutput)

	slog.Debug(
		"finished TerminatePNR",
		"output", output,
	)

	return nil
}
