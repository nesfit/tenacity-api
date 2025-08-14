package httppeer_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/nesfit/tenacity-chaincode/pkg/repository"
	"github.com/nesfit/tenacity-chaincode/pkg/testdata"

	"github.com/nesfit/tenacity-api/internal/api/v2"
	"github.com/nesfit/tenacity-api/internal/repository/httpPeer"
)

var (
	testPIUId           = testdata.PIUs[0].Id
	emptyHandler        = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	internalPIUEndpoint = "/internal/PIU"
	internalPNREndpoint = "/internal/PNR"
	repositoryFactory   httpPeerRepositoryFactory
)

type httpPeerTransactionManager struct {
}

func (txm httpPeerTransactionManager) Start() {
}

func (txm httpPeerTransactionManager) End() {
}

type httpPeerRepositoryFactory struct {
}

type mockedHTTPClient struct {
	mock.Mock
}

func (c *mockedHTTPClient) Do(req *http.Request) (*http.Response, error) {
	args := c.Called(req)
	return args.Get(0).(*http.Response), args.Error(1)
}

func (f httpPeerRepositoryFactory) New() (repository.Repository, repository.TransactionManager) {
	httpClient := &mockedHTTPClient{}
	httpClient.
		On("Do", mock.Anything).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader([]byte(""))),
		}, nil)

	return f.newWithHTTP(emptyHandler, httpClient), httpPeerTransactionManager{}
}

func (f httpPeerRepositoryFactory) newWithHTTP(handler http.HandlerFunc, client httppeer.HTTPClient) repository.Repository {
	server := httptest.NewServer(handler)

	peers := make(map[string]string)

	for _, piu := range testdata.PIUs {
		peers[piu.Id] = server.URL
	}

	calls := map[string]httppeer.HTTPPeerCall{
		"InsertPIU": {
			Method:   "POST",
			Endpoint: internalPIUEndpoint,
		},
		"UpdatePIU": {
			Method:   "PUT",
			Endpoint: internalPIUEndpoint,
		},
		"InsertPNR": {
			Method:   "POST",
			Endpoint: internalPNREndpoint,
		},
		"UpdatePNR": {
			Method:   "PUT",
			Endpoint: internalPNREndpoint,
		},
		"PurgePNRData": {
			Method:   "DELETE",
			Endpoint: internalPNREndpoint,
		},
	}

	return httppeer.NewHTTPPeerRepository(testPIUId, client, peers, calls)
}

func (f httpPeerRepositoryFactory) newWithHTTPSinglePeer(client httppeer.HTTPClient, peerId string) (repository.Repository, *httptest.Server) {
	server := httptest.NewServer(emptyHandler)

	peers := make(map[string]string)
	peers[peerId] = server.URL

	calls := map[string]httppeer.HTTPPeerCall{
		"InsertPIU": {
			Method:   "POST",
			Endpoint: internalPIUEndpoint,
		},
		"UpdatePIU": {
			Method:   "PUT",
			Endpoint: internalPIUEndpoint,
		},
		"InsertPNR": {
			Method:   "POST",
			Endpoint: internalPNREndpoint,
		},
		"UpdatePNR": {
			Method:   "PUT",
			Endpoint: internalPNREndpoint,
		},
		"PurgePNRData": {
			Method:   "DELETE",
			Endpoint: internalPNREndpoint,
		},
	}

	return httppeer.NewHTTPPeerRepository(testPIUId, client, peers, calls), server
}

func createVerifyingHandler[D any](assert *assert.Assertions, called *bool, url string, expected D) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*called = true

		assert.Equal(url, r.URL.Path)

		var body D
		err := json.NewDecoder(r.Body).Decode(&body)

		assert.NoError(err)

		assert.Equal(body, expected)

		expectedContentType := "application/json"
		actualContentType := r.Header.Get("Content-Type")
		assert.Equal(actualContentType, expectedContentType)
	})
}

func TestRepositorySuite(t *testing.T) {
	s := repository.NewRepositoryTestSuite(httpPeerRepositoryFactory{})
	suite.Run(t, s)
}

func TestInsertPIUCallsPeerEndpoint(t *testing.T) {
	assert := assert.New(t)

	called := false

	piu := testdata.PIUs[0]
	expected := v2.InsertOnlyPIUInput{
		Id:  piu.Id,
		PIU: v2.MapPIUEntityToModel(piu),
	}

	verifyingHandler := createVerifyingHandler(assert, &called, internalPIUEndpoint, expected)

	r := repositoryFactory.newWithHTTP(verifyingHandler, http.DefaultClient)
	r.InsertPIU(piu.Id, piu)

	assert.True(called)
}

func TestUpdatePIUCallsPeerEndpoint(t *testing.T) {
	assert := assert.New(t)

	called := false

	piu := testdata.PIUs[0]
	expected := v2.UpdateOnlyPIUInput{
		Id:  piu.Id,
		PIU: v2.MapPIUEntityToModel(piu),
	}

	verifyingHandler := createVerifyingHandler(assert, &called, internalPIUEndpoint, expected)

	r := repositoryFactory.newWithHTTP(verifyingHandler, http.DefaultClient)
	r.UpdatePIU(piu.Id, piu)

	assert.True(called)
}

func TestInsertPNRCallsPeerEndpoint(t *testing.T) {
	assert := assert.New(t)

	called := false

	pnr := testdata.PNRs[0]
	expected := v2.InsertOnlyPNRInput{
		Id:  pnr.Id,
		PNR: v2.MapPNREntityToModel(pnr),
	}

	r, s := repositoryFactory.newWithHTTPSinglePeer(http.DefaultClient, pnr.RespondingPIU)
	s.Config.Handler = createVerifyingHandler(assert, &called, internalPNREndpoint, expected)

	r.InsertPNR(pnr.Id, pnr)

	assert.True(called)
}

func TestUpdatePNRCallsPeerEndpoint(t *testing.T) {
	assert := assert.New(t)

	called := false

	pnr := testdata.PNRs[0]

	r, s := repositoryFactory.newWithHTTPSinglePeer(http.DefaultClient, pnr.RespondingPIU)

	s.Config.Handler = emptyHandler
	r.InsertPNR(pnr.Id, pnr)

	pnr.RequestData = "\"otherdata\""

	expected := v2.UpdateOnlyPNRInput{
		Id:  pnr.Id,
		PNR: v2.MapPNREntityToModel(pnr),
	}

	s.Config.Handler = createVerifyingHandler(assert, &called, internalPNREndpoint, expected)

	r.UpdatePNR(pnr.Id, pnr)

	assert.True(called)
}

func TestPurgePNRDataCallsPeerEndpoint(t *testing.T) {
	assert := assert.New(t)

	called := false

	pnr := testdata.PNRs[0]
	expected := v2.PurgeOnlyPNRDataInput{
		Id: pnr.Id,
	}

	r, s := repositoryFactory.newWithHTTPSinglePeer(http.DefaultClient, pnr.RespondingPIU)

	s.Config.Handler = emptyHandler
	r.InsertPNR(pnr.Id, pnr)

	s.Config.Handler = createVerifyingHandler(assert, &called, internalPNREndpoint, expected)

	r.PurgePNRData(pnr.Id)

	assert.True(called)
}
