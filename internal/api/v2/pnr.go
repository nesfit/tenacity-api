package v2

import (
	"encoding/json"
	"time"

	"github.com/nesfit/tenacity-chaincode/pkg/entities"
)

type PNR struct {
	Id                string                `json:"requestId" required:"true" format:"uuid" description:"Id of PNR"`
	RequestingPIU     string                `json:"requestingPIU" required:"true" description:"Id of requesting PIU"`
	RespondingPIU     string                `json:"respondingPIU" required:"true" description:"Id of responding PIU"`
	RequestTimestamp  time.Time             `json:"requestTimestamp" required:"false" description:"Timestamp of request"`
	ResponseTimestamp time.Time             `json:"responseTimestamp" required:"false" description:"Timestamp of response"`
	State             entities.RequestState `json:"state" required:"true" enum:"Pending,PendingConfirmed,Ack,AckConfirmed,Nack,NackConfirmed,Terminated" description:"State of the PNR"`
	RequestData       *json.RawMessage      `json:"requestData" required:"true" description:"PNR Request Data"`
	ResponseData      *json.RawMessage      `json:"responseData" required:"true" description:"PNR Response Data"`
	PNRHashes         []string              `json:"pnrHashes" required:"true" description:"Hashes of PNRs included in response"`
}

func MapPNRModelToEntity(pnr PNR) entities.PNR {
	return entities.PNR{
		Id:                pnr.Id,
		RequestingPIU:     pnr.RequestingPIU,
		RespondingPIU:     pnr.RespondingPIU,
		RequestTimestamp:  pnr.RequestTimestamp,
		ResponseTimestamp: pnr.ResponseTimestamp,
		State:             pnr.State,
		RequestData:       entities.OptionalMessage(pnr.RequestData),
		ResponseData:      entities.OptionalMessage(pnr.ResponseData),
		PNRHashes:         pnr.PNRHashes,
	}
}

func MapPNREntityToModel(pnr entities.PNR) PNR {
	return PNR{
		Id:                pnr.Id,
		RequestingPIU:     pnr.RequestingPIU,
		RespondingPIU:     pnr.RespondingPIU,
		RequestTimestamp:  pnr.RequestTimestamp,
		ResponseTimestamp: pnr.ResponseTimestamp,
		State:             pnr.State,
		RequestData:       entities.OptionalJSONMessage(pnr.RequestData),
		ResponseData:      entities.OptionalJSONMessage(pnr.ResponseData),
		PNRHashes:         pnr.PNRHashes,
	}
}

type GetPNRsInput struct {
	Start         time.Time             `query:"start" required:"false" description:"Start of time period"`
	End           time.Time             `query:"end" required:"false" description:"End of time period"`
	State         entities.RequestState `query:"state" required:"false" enum:"Pending,Ack,Nack" description:"State of the PNR"`
	RequestingPIU string                `query:"requestingPIU" required:"false" description:"Id of requesting PIU"`
	RespondingPIU string                `query:"respondingPIU" required:"false" description:"Id of responding PIU"`
}

type GetPNRsOutput []PNR

func MapGetPNRsInputModelToEntity(i GetPNRsInput) entities.PNRFilter {
	return entities.PNRFilter{
		Start:         i.Start,
		End:           i.End,
		State:         i.State,
		RequestingPIU: i.RequestingPIU,
		RespondingPIU: i.RespondingPIU,
	}
}

func MapGetPNRsOutputEntityToModel(output []entities.PNR) GetPNRsOutput {
	var result GetPNRsOutput
	for _, pnr := range output {
		result = append(result, MapPNREntityToModel(pnr))
	}

	return result
}

type NewPNRRequestInput struct {
	RespondingPIU string           `query:"respondingPIU" required:"true"`
	RequestData   *json.RawMessage `json:"requestData" required:"true"`
}

func MapPNRRequestInputModelToEntity(i NewPNRRequestInput) entities.NewPNRRequestInput {
	return entities.NewPNRRequestInput{
		RespondingPIU: i.RespondingPIU,
		RequestData:   i.RequestData,
	}
}

type NewPNRRequestOutput struct {
	Id string `json:"requestId" required:"true" format:"uuid"`
}

func MapNewPNRRequestOutputEntityToModel(o entities.NewPNRRequestOutput) NewPNRRequestOutput {
	return NewPNRRequestOutput{
		Id: o.Id,
	}
}

type SubmitPNRResponseInput struct {
	Id           string           `json:"requestId" required:"true" format:"uuid"`
	ResponseData *json.RawMessage `json:"responseData" required:"true"`
}

func MapPNRResponseInputModelToEntity(i SubmitPNRResponseInput) entities.SubmitPNRResponseInput {
	return entities.SubmitPNRResponseInput{
		Id:           i.Id,
		ResponseData: i.ResponseData,
	}
}

type SubmitPNRResponseOutput struct {
}

func MapSubmitPNRRequestOutputEntityToModel(o entities.SubmitPNRResponseOutput) SubmitPNRResponseOutput {
	return SubmitPNRResponseOutput{}
}

type ConfirmPNRInput struct {
	Id string `json:"requestId" required:"true" format:"uuid"`
}

func MapConfirmPNRInputModelToEntity(i ConfirmPNRInput) entities.ConfirmPNRInput {
	return entities.ConfirmPNRInput{
		Id: i.Id,
	}
}

type ConfirmPNROutput struct {
}

func MapConfirmPNROutputEntityToModel(o entities.ConfirmPNROutput) ConfirmPNROutput {
	return ConfirmPNROutput{}
}

type TerminatePNRRequestInput struct {
	Id string `query:"id" required:"true" format:"uuid"`
}

func MapTerminatePNRRequestInputModelToEntity(i TerminatePNRRequestInput) entities.TerminatePNRRequestInput {
	return entities.TerminatePNRRequestInput{
		Id: i.Id,
	}
}

type TerminatePNRRequestOutput struct {
}

func MapTerminatePNRRequestEntityToModel(o entities.TerminatePNRRequestOutput) TerminatePNRRequestOutput {
	return TerminatePNRRequestOutput{}
}
