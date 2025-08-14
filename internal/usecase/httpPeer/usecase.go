package httppeer

import (
	"context"
	"log/slog"

	v2 "github.com/nesfit/tenacity-api/internal/api/v2"
	repository "github.com/nesfit/tenacity-api/internal/repository/httpPeer"
)

type HTTPeerUsecase struct {
	rep repository.HTTPPeerRepository
}

func NewHTTPPeerUsecase(rep repository.HTTPPeerRepository) *HTTPeerUsecase {
	return &HTTPeerUsecase{rep: rep}
}

func (u *HTTPeerUsecase) InsertOnlyPIU(ctx context.Context, input v2.InsertOnlyPIUInput, output *v2.InsertOnlyPIUOutput) error {
	slog.Debug(
		"called InsertOnlyPIU",
		"input", input,
	)

	id := input.Id
	piu := v2.MapPIUModelToEntity(input.PIU)

	err := u.rep.InsertOnlyPIU(id, piu)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished InsertOnlyPIU",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) UpdateOnlyPIU(ctx context.Context, input v2.UpdateOnlyPIUInput, output *v2.UpdateOnlyPIUOutput) error {
	slog.Debug(
		"called UpdateOnlyPIU",
		"input", input,
	)

	id := input.Id
	piu := v2.MapPIUModelToEntity(input.PIU)

	err := u.rep.UpdateOnlyPIU(id, piu)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished UpdateOnlyPIU",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) InsertOnlyPNR(ctx context.Context, input v2.InsertOnlyPNRInput, output *v2.InsertOnlyPNROutput) error {
	slog.Debug(
		"called InsertOnlyPNR",
		"input", input,
	)

	id := input.Id
	pnr := v2.MapPNRModelToEntity(input.PNR)

	err := u.rep.InsertOnlyPNR(id, pnr)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished InsertOnlyPNR",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) UpdateOnlyPNR(ctx context.Context, input v2.UpdateOnlyPNRInput, output *v2.UpdateOnlyPNROutput) error {
	slog.Debug(
		"called UpdateOnlyPNR",
		"input", input,
	)

	id := input.Id
	pnr := v2.MapPNRModelToEntity(input.PNR)

	err := u.rep.UpdateLocalPNR(id, pnr)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished UpdateOnlyPNR",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) PurgeOnlyPNRData(ctx context.Context, input v2.PurgeOnlyPNRDataInput, output *v2.PurgeOnlyPNRDataOutput) error {
	slog.Debug(
		"called PurgeOnlyPNRData",
		"input", input,
	)

	id := input.Id

	err := u.rep.PurgeLocalPNRData(id)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished PurgeOnlyPNRData",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) InsertOnlyGCMetadata(ctx context.Context, input v2.InsertOnlyGCMetadataInput, output *v2.InsertOnlyGCMetadataOutput) error {
	slog.Debug(
		"called InsertOnlyGCMetadata",
		"input", input,
	)

	err := u.rep.InsertOnlyGCMetadata(input.PNR, input.GC)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished InsertOnlyGCMetadata",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) UpdateOnlyGCMetadata(ctx context.Context, input v2.UpdateOnlyGCMetadataInput, output *v2.UpdateOnlyGCMetadataOutput) error {
	slog.Debug(
		"called UpdateOnlyGCMetadata",
		"input", input,
	)

	err := u.rep.UpdateOnlyGCMetadata(input.PNR, input.GC)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished UpdateOnlyGCMetadata",
		"output", output,
	)

	return nil
}

func (u *HTTPeerUsecase) DeleteOnlyGCMetadata(ctx context.Context, input v2.DeleteOnlyGCMetadataInput, output *v2.DeleteOnlyGCMetadataOutput) error {
	slog.Debug(
		"called DeleteOnlyGCMetadata",
		"input", input,
	)

	err := u.rep.DeleteLocalGCMetadata(input.PNR.Id)

	if err != nil {
		return err
	}

	slog.Debug(
		"finished DeleteOnlyGCMetadata",
		"output", output,
	)

	return nil
}
