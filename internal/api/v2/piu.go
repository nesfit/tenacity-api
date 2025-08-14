package v2

import (
	"github.com/nesfit/tenacity-chaincode/pkg/entities"
)

type PIUInfo struct {
	Name       string `json:"name" required:"false" description:"Name of PIU"`
	AdminEmail string `json:"adminEmail" required:"false" description:"Email of Administrator"`
}

type PIU struct {
	Id         string `json:"id" required:"true" description:"ID is a unique string that identifies a PIU."`
	Name       string `json:"name" required:"false" description:"Name of PIU"`
	AdminEmail string `json:"adminEmail" required:"false" description:"Email of Administrator"`
}

func MapPIUModelToEntity(piu PIU) entities.PIU {
	return entities.PIU{
		Id:         piu.Id,
		Name:       piu.Name,
		AdminEmail: piu.AdminEmail,
	}
}

func MapPIUEntityToModel(piu entities.PIU) PIU {
	return PIU{
		Id:         piu.Id,
		Name:       piu.Name,
		AdminEmail: piu.AdminEmail,
	}
}

type SetPIUInfoInput struct {
	PIUInfo
}

func MapSetPIUInfoInputModelToEntity(input SetPIUInfoInput) entities.PIUInfo {
	return entities.PIUInfo{
		Name:       input.Name,
		AdminEmail: input.AdminEmail,
	}
}

type SetPIUInfoOutput struct {
}

type GetPIUsInput struct {
}

type GetPIUsOutput []PIU

func MapGetPIUsOutputEntityToModel(output []entities.PIU) GetPIUsOutput {
	var result GetPIUsOutput
	for _, piu := range output {
		result = append(result, MapPIUEntityToModel(piu))
	}

	return result
}
