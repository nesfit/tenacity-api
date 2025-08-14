package httppeer

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/nesfit/tenacity-chaincode/pkg/entities"
	"github.com/nesfit/tenacity-chaincode/pkg/repository/inmemory"

	"github.com/nesfit/tenacity-api/internal/api/v2"
)

type HTTPPeerCall struct {
	Method   string
	Endpoint string
}

type HTTPClient interface {
	Do(req *http.Request) (res *http.Response, err error)
}

type HTTPPeerRepository struct {
	piuId             string
	client            HTTPClient
	peers             map[string]string
	internalCalls     map[string]HTTPPeerCall
	backingRepository inmemory.InMemoryRepository
}

func NewHTTPPeerRepository(piuId string, client HTTPClient, peers map[string]string, calls map[string]HTTPPeerCall) *HTTPPeerRepository {
	return &HTTPPeerRepository{
		piuId:             piuId,
		client:            client,
		peers:             peers,
		internalCalls:     calls,
		backingRepository: *inmemory.NewInMemoryRepository(),
	}
}

func (r *HTTPPeerRepository) forwardData(method string, url string, data interface{}) error {
	body, err := json.Marshal(data)

	if err != nil {
		slog.Error(
			"Failed to marshal data",
			"error", err,
		)
		return err
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	return nil
}

func (r *HTTPPeerRepository) forwardBroadcast(endpoint string, data interface{}) {
	var err error

	for id, host := range r.peers {
		url := host + r.internalCalls[endpoint].Endpoint

		err = r.forwardData(
			r.internalCalls[endpoint].Method,
			url,
			data,
		)

		if err != nil {
			slog.Error(
				"Could not communicate with remote peer",
				"peer", id,
				"url", url,
				"error", err,
			)
		}
	}
}

func (r *HTTPPeerRepository) forwardUnicast(peerId string, endpoint string, data interface{}) error {
	host := r.peers[peerId]

	url := host + r.internalCalls[endpoint].Endpoint

	err := r.forwardData(
		r.internalCalls[endpoint].Method,
		url,
		data,
	)

	if err != nil {
		slog.Error(
			"Could not communicate with remote peer",
			"peer", peerId,
			"url", url,
			"error", err,
		)
	}

	return err
}

func (r *HTTPPeerRepository) getPeerFromPNR(pnr entities.PNR) string {
	if r.piuId == pnr.RequestingPIU {
		return pnr.RespondingPIU
	} else {
		return pnr.RequestingPIU
	}
}

func (r *HTTPPeerRepository) PIUExists(id string) (bool, error) {
	return r.backingRepository.PIUExists(id)
}

func (r *HTTPPeerRepository) GetPIU(id string) (entities.PIU, error) {
	return r.backingRepository.GetPIU(id)
}

func (r *HTTPPeerRepository) GetPIUs() ([]entities.PIU, error) {
	return r.backingRepository.GetPIUs()
}

func (r *HTTPPeerRepository) InsertPIU(id string, piu entities.PIU) error {
	input := v2.InsertOnlyPIUInput{
		Id:  piu.Id,
		PIU: v2.MapPIUEntityToModel(piu),
	}

	r.forwardBroadcast("InsertPIU", input)
	return r.backingRepository.InsertPIU(id, piu)
}

func (r *HTTPPeerRepository) InsertOnlyPIU(id string, piu entities.PIU) error {
	return r.backingRepository.InsertPIU(id, piu)
}

func (r *HTTPPeerRepository) UpdatePIU(id string, piu entities.PIU) error {
	input := v2.UpdateOnlyPIUInput{
		Id:  piu.Id,
		PIU: v2.MapPIUEntityToModel(piu),
	}

	r.forwardBroadcast("UpdatePIU", input)
	return r.backingRepository.UpdatePIU(id, piu)
}

func (r *HTTPPeerRepository) UpdateOnlyPIU(id string, piu entities.PIU) error {
	return r.backingRepository.UpdatePIU(id, piu)
}

func (r *HTTPPeerRepository) PNRExists(id string) (bool, error) {
	return r.backingRepository.PNRExists(id)
}

func (r *HTTPPeerRepository) GetPNR(id string) (entities.PNR, error) {
	return r.backingRepository.GetPNR(id)
}

func (r *HTTPPeerRepository) GetPNRs(filter entities.PNRFilter) ([]entities.PNR, error) {
	return r.backingRepository.GetPNRs(filter)
}

func (r *HTTPPeerRepository) InsertPNR(id string, pnr entities.PNR) error {
	input := v2.InsertOnlyPNRInput{
		Id:  id,
		PNR: v2.MapPNREntityToModel(pnr),
	}

	err := r.forwardUnicast(r.getPeerFromPNR(pnr), "InsertPNR", input)

	if err != nil {
		return err
	}

	return r.backingRepository.InsertPNR(id, pnr)
}

func (r *HTTPPeerRepository) InsertOnlyPNR(id string, pnr entities.PNR) error {
	return r.backingRepository.InsertPNR(id, pnr)
}

func (r *HTTPPeerRepository) UpdatePNR(id string, pnr entities.PNR) error {
	input := v2.UpdateOnlyPNRInput{
		Id:  pnr.Id,
		PNR: v2.MapPNREntityToModel(pnr),
	}

	err := r.forwardUnicast(r.getPeerFromPNR(pnr), "UpdatePNR", input)

	if err != nil {
		return err
	}

	return r.backingRepository.UpdatePNR(id, pnr)
}

func (r *HTTPPeerRepository) UpdateLocalPNR(id string, pnr entities.PNR) error {
	return r.backingRepository.UpdateLocalPNR(id, pnr)
}

func (r *HTTPPeerRepository) PurgePNRData(id string) error {
	pnr, err := r.backingRepository.GetPNR(id)

	if err != nil {
		return err
	}

	err = r.forwardUnicast(r.getPeerFromPNR(pnr), "PurgePNRData", pnr)

	if err != nil {
		return err
	}

	return r.backingRepository.PurgePNRData(id)
}

func (r *HTTPPeerRepository) PurgeLocalPNRData(id string) error {
	return r.backingRepository.PurgeLocalPNRData(id)
}

func (r *HTTPPeerRepository) GCMetadataExists(id string) (bool, error) {
	return r.backingRepository.GCMetadataExists(id)
}

func (r *HTTPPeerRepository) InsertGCMetadata(pnr entities.PNR, gc entities.GCMetadata) error {
	input := v2.InsertOnlyGCMetadataInput{
		PNR: pnr,
		GC:  gc,
	}

	r.forwardBroadcast("InsertGCMetadata", input)
	return r.backingRepository.InsertGCMetadata(pnr, gc)
}

func (r *HTTPPeerRepository) InsertOnlyGCMetadata(pnr entities.PNR, gc entities.GCMetadata) error {
	return r.backingRepository.InsertGCMetadata(pnr, gc)
}

func (r *HTTPPeerRepository) UpdateGCMetadata(pnr entities.PNR, gc entities.GCMetadata) error {
	input := v2.UpdateOnlyGCMetadataInput{
		PNR: pnr,
		GC:  gc,
	}

	r.forwardBroadcast("UpdateGCMetadata", input)
	return r.backingRepository.UpdateGCMetadata(pnr, gc)
}

func (r *HTTPPeerRepository) UpdateOnlyGCMetadata(pnr entities.PNR, gc entities.GCMetadata) error {
	return r.backingRepository.UpdateGCMetadata(pnr, gc)
}

func (r *HTTPPeerRepository) DeleteGCMetadata(pnr entities.PNR) error {
	input := v2.DeleteOnlyGCMetadataInput{
		PNR: pnr,
	}

	r.forwardBroadcast("DeleteGCMetadata", input)
	return r.backingRepository.DeleteGCMetadata(pnr)
}

func (r *HTTPPeerRepository) DeleteLocalGCMetadata(id string) error {
	return r.backingRepository.DeleteLocalGCMetadata(id)
}

func (r *HTTPPeerRepository) GetGCMetadata(id string) (entities.GCMetadata, error) {
	return r.backingRepository.GetGCMetadata(id)
}

func (r *HTTPPeerRepository) GetGCMetadatas() ([]entities.GCMetadata, error) {
	return r.backingRepository.GetGCMetadatas()
}

func (r *HTTPPeerRepository) Close() {
}
