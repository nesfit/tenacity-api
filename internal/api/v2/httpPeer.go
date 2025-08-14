package v2

import "github.com/nesfit/tenacity-chaincode/pkg/entities"

type InsertOnlyPIUInput struct {
	Id  string `json:"id" required:"true"`
	PIU PIU    `json:"piu" required:"true"`
}

type InsertOnlyPIUOutput struct {
}

type UpdateOnlyPIUInput struct {
	Id  string `json:"id" required:"true"`
	PIU PIU    `json:"piu" required:"true"`
}

type UpdateOnlyPIUOutput struct {
}

type InsertOnlyPNRInput struct {
	Id  string `json:"id" required:"true" format:"uuid"`
	PNR PNR    `json:"pnr" required:"true"`
}

type InsertOnlyPNROutput struct {
}

type UpdateOnlyPNRInput struct {
	Id  string `json:"id" required:"true" format:"uuid"`
	PNR PNR    `json:"pnr" required:"true"`
}

type UpdateOnlyPNROutput struct {
}

type PurgeOnlyPNRDataInput struct {
	Id string `json:"id" required:"true" format:"uuid"`
}

type PurgeOnlyPNRDataOutput struct {
}

type InsertOnlyGCMetadataInput struct {
	PNR entities.PNR
	GC  entities.GCMetadata
}

type InsertOnlyGCMetadataOutput struct {
}

type UpdateOnlyGCMetadataInput struct {
	PNR entities.PNR
	GC  entities.GCMetadata
}

type UpdateOnlyGCMetadataOutput struct {
}

type DeleteOnlyGCMetadataInput struct {
	PNR entities.PNR
}

type DeleteOnlyGCMetadataOutput struct {
}
